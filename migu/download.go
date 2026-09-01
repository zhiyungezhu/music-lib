package migu

import (
	"errors"
	"github.com/guohuiyuan/music-lib/model"
	"net/http"
	"net/url"
	"strings"
)

func GetDownloadURL(s *model.Song) (string, error) { return defaultMigu.GetDownloadURL(s) }

// GetDownloadURL 获取下载链接
func (m *Migu) GetDownloadURL(s *model.Song) (string, error) {
	if s.Source != "migu" {
		return "", errors.New("source mismatch")
	}
	if s.URL != "" {
		return s.URL, nil
	}

	var contentID, resourceType, formatType string
	if s.Extra != nil {
		contentID = s.Extra["content_id"]
		resourceType = s.Extra["resource_type"]
		formatType = s.Extra["format_type"]
	}

	if contentID == "" || resourceType == "" || formatType == "" {
		parts := strings.Split(s.ID, "|")
		if len(parts) == 3 {
			contentID = parts[0]
			resourceType = parts[1]
			formatType = parts[2]
		} else {
			return "", errors.New("invalid id structure and missing extra data")
		}
	}

	// 音质档位：standard/exhigh/lossless/hires，空或非法值走默认逻辑
	levelToneFlag := ""
	if s.Extra != nil {
		levelToneFlag = miguLevelToneFlag(s.Extra["level"])
	}

	// 指定档位时先按映射出的 toneFlag 请求；命中 302（拿到音频 Location）才采用，
	// 否则回落 Extra 原有 format_type 走默认请求路径。
	if levelToneFlag != "" && levelToneFlag != formatType {
		if location, hit, err := m.requestMiguListenSong(contentID, resourceType, levelToneFlag); err == nil && hit {
			return location, nil
		}
	}

	result, _, err := m.requestMiguListenSong(contentID, resourceType, formatType)
	return result, err
}

// normalizeDownloadLevel 规范化音质档位：仅接受 standard/exhigh/lossless/hires
// （大小写不敏感，忽略首尾空白），其他值（含空）返回空串表示走默认逻辑。
func normalizeDownloadLevel(level string) string {
	level = strings.ToLower(strings.TrimSpace(level))
	switch level {
	case "standard", "exhigh", "lossless", "hires":
		return level
	}
	return ""
}

// miguLevelToneFlag 返回 level 对应的 toneFlag：
// standard→PQ（128k）、exhigh→HQ（320k）、lossless/hires→SQ（flac）。
// level 为空或非法时返回空串，调用方沿用原有 format_type。
func miguLevelToneFlag(level string) string {
	switch normalizeDownloadLevel(level) {
	case "standard":
		return "PQ"
	case "exhigh":
		return "HQ"
	case "lossless", "hires":
		return "SQ"
	}
	return ""
}

// buildMiguListenSongURL 构造咪咕取流请求 URL（纯函数）。
func buildMiguListenSongURL(contentID, resourceType, formatType string) string {
	params := url.Values{}
	params.Set("toneFlag", formatType)
	params.Set("netType", "00")
	params.Set("userId", MagicUserID)
	params.Set("ua", "Android_migu")
	params.Set("version", "5.1")
	params.Set("copyrightId", "0")
	params.Set("contentId", contentID)
	params.Set("resourceType", resourceType)
	params.Set("channel", "0")

	return "http://app.pd.nf.migu.cn/MIGUM2.0/v1.0/content/sub/listenSong.do?" + params.Encode()
}

// requestMiguListenSong 发起咪咕取流请求：
// 命中 302 时返回 (Location, true)；未命中时返回 (apiURL, false)；网络错误返回 ("", false, err)。
func (m *Migu) requestMiguListenSong(contentID, resourceType, formatType string) (string, bool, error) {
	apiURL := buildMiguListenSongURL(contentID, resourceType, formatType)

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", false, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Referer", Referer)
	req.Header.Set("Cookie", m.cookie)

	resp, err := client.Do(req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 302 {
		location := resp.Header.Get("Location")
		if location != "" {
			return location, true, nil
		}
	}

	return apiURL, false, nil
}
