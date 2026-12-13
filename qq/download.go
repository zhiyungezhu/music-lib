package qq

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/guohuiyuan/music-lib/model"
	"github.com/guohuiyuan/music-lib/utils"
	"math/rand"
	"time"
)

func GetDownloadURL(s *model.Song) (string, error) { return defaultQQ.GetDownloadURL(s) }

// GetDownloadURL returns a download URL.
func (q *QQ) GetDownloadURL(s *model.Song) (string, error) {
	if s.Source != "qq" {
		return "", errors.New("source mismatch")
	}

	songMID := s.ID
	if s.Extra != nil && s.Extra["songmid"] != "" {
		songMID = s.Extra["songmid"]
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	guid := fmt.Sprintf("%d", r.Int63n(9000000000)+1000000000)

	// 音质档位：standard/exhigh/lossless/hires/atmos/atmos_plus/master，
	// 空或非法值走默认逻辑
	level := ""
	if s.Extra != nil {
		level = s.Extra["level"]
	}

	// Request qualities from best to worst and use the first successful one.
	var prefixes []string
	var exts []string

	isVip, _ := q.IsVipAccount()
	if isVip {
		prefixes = []string{"AI00", "Q001", "Q000", "RS01", "F000", "O801", "M800", "M500"} // Master, Atmos5.1, Atmos2.0, Hi-Res, FLAC, 640k, 320k, 128k
		exts = []string{"flac", "flac", "flac", "flac", "flac", "ogg", "mp3", "mp3"}
	} else {
		prefixes = []string{"M800", "M500"} // Non-VIPs typically only reach 128kbps natively unless the track is free 320k
		exts = []string{"mp3", "mp3"}
	}

	// 指定档位时重排梯子起点：把目标档提到最前，其余档保持原有从高到低的降级顺序；
	// 目标档不在梯子中（如非 VIP 指定 lossless/hires）时保持原样。
	if start := qqLevelStartPrefix(level); start != "" {
		prefixes, exts = moveQualityToFront(prefixes, exts, start)
	}

	var filenames []string
	var songmids []string
	var songtypes []int

	for i := range prefixes {
		filename := fmt.Sprintf("%s%s%s.%s", prefixes[i], songMID, songMID, exts[i])
		filenames = append(filenames, filename)
		songmids = append(songmids, songMID)
		songtypes = append(songtypes, 0)
	}

	reqData := map[string]interface{}{
		"comm": map[string]interface{}{
			"cv":          4747474,
			"ct":          24,
			"format":      "json",
			"inCharset":   "utf-8",
			"outCharset":  "utf-8",
			"notice":      0,
			"platform":    "yqq.json",
			"needNewCode": 1,
			"uin":         0,
		},
		"req_1": map[string]interface{}{
			"module": "music.vkey.GetVkey",
			"method": "UrlGetVkey",
			"param": map[string]interface{}{
				"guid":      guid,
				"songmid":   songmids,
				"songtype":  songtypes,
				"uin":       "0",
				"loginflag": 1,
				"platform":  "20",
				"filename":  filenames,
			},
		},
	}

	jsonData, _ := json.Marshal(reqData)
	headers := []utils.RequestOption{
		utils.WithHeader("User-Agent", UserAgent),
		utils.WithHeader("Referer", DownloadReferer),
		utils.WithHeader("Content-Type", "application/json"),
		utils.WithHeader("Cookie", q.cookie),
		utils.WithRandomIPHeader(),
	}

	body, err := utils.Post("https://u.y.qq.com/cgi-bin/musicu.fcg", bytes.NewReader(jsonData), headers...)
	if err != nil {
		return "", err
	}

	var result struct {
		Req1 struct {
			Data struct {
				MidUrlInfo []struct {
					Filename string `json:"filename"`
					Purl     string `json:"purl"`
				} `json:"midurlinfo"`
			} `json:"data"`
		} `json:"req_1"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("qq geturl json parse error: %w", err)
	}

	// Because we passed the filenames cleanly prioritized down from best to worst, the mapped return array technically aligns 1:1.
	// We'll iterate the initial array order we asked for and grab the first `Filename` that successfully gave a `Purl`.
	for _, expectedFilename := range filenames {
		for _, info := range result.Req1.Data.MidUrlInfo {
			if info.Filename == expectedFilename && info.Purl != "" {
				return "https://ws.stream.qqmusic.qq.com/" + info.Purl, nil
			}
		}
	}

	return "", errors.New("no valid download url found or vip required")
}

// normalizeDownloadLevel 规范化音质档位：接受 standard/exhigh/lossless/hires/
// atmos/atmos_plus/master（大小写不敏感，忽略首尾空白），
// 其他值（含空）返回空串表示走默认逻辑。
func normalizeDownloadLevel(level string) string {
	level = strings.ToLower(strings.TrimSpace(level))
	switch level {
	case "standard", "exhigh", "lossless", "hires", "atmos", "atmos_plus", "master":
		return level
	}
	return ""
}

// qqLevelStartPrefix 返回 level 对应的 vkey filename prefix 梯子起点：
// standard→M500（128k）、exhigh→M800（320k）、lossless→F000（FLAC）、
// hires→RS01（Hi-Res）、atmos→Q000（全景声 2.0）、atmos_plus→Q001（全景声 5.1）、
// master→AI00（超清母带）。
// level 为空或非法时返回空串，调用方保持原有梯子顺序。
func qqLevelStartPrefix(level string) string {
	switch normalizeDownloadLevel(level) {
	case "standard":
		return "M500"
	case "exhigh":
		return "M800"
	case "lossless":
		return "F000"
	case "hires":
		return "RS01"
	case "atmos":
		return "Q000"
	case "atmos_plus":
		return "Q001"
	case "master":
		return "AI00"
	}
	return ""
}

// moveQualityToFront 将 prefixes 中等于 target 的档位提到最前，其余档位保持原相对顺序，
// exts 随 prefixes 同步重排。target 不在梯子中或已是最前时原样返回（纯函数）。
func moveQualityToFront(prefixes []string, exts []string, target string) ([]string, []string) {
	for i, prefix := range prefixes {
		if prefix != target {
			continue
		}
		if i == 0 {
			return prefixes, exts
		}
		orderedPrefixes := make([]string, 0, len(prefixes))
		orderedExts := make([]string, 0, len(exts))
		orderedPrefixes = append(orderedPrefixes, prefixes[i])
		orderedPrefixes = append(orderedPrefixes, prefixes[:i]...)
		orderedPrefixes = append(orderedPrefixes, prefixes[i+1:]...)
		orderedExts = append(orderedExts, exts[i])
		orderedExts = append(orderedExts, exts[:i]...)
		orderedExts = append(orderedExts, exts[i+1:]...)
		return orderedPrefixes, orderedExts
	}
	return prefixes, exts
}
