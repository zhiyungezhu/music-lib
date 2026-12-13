package kugou

import (
	"errors"
	"github.com/guohuiyuan/music-lib/model"
	"strings"
)

func GetDownloadURL(s *model.Song) (string, error) { return defaultKugou.GetDownloadURL(s) }

func GetDownloadURLBySonginfo(s *model.Song) (string, error) {
	return defaultKugou.GetDownloadURLBySonginfo(s)
}

// GetDownloadURL 获取下载链接
func (k *Kugou) GetDownloadURL(s *model.Song) (string, error) {
	if s.Source != "kugou" {
		return "", errors.New("source mismatch")
	}
	if s.URL != "" {
		return s.URL, nil
	}

	hash := s.ID
	if s.Extra != nil && s.Extra["hash"] != "" {
		hash = s.Extra["hash"]
	}

	privilege := getKugouPrivilege(s)

	// 概念版 11630 起改用 tracker v4/url_arr（旧 v5/v6/songinfo 均失效）：
	// 有 App Cookie 时优先按候选 hash（已按 level 排序）逐个走 v4 取址。
	if kugouHasAppCookie(parseKugouCookie(k.cookie)) {
		for _, cand := range collectCandidateHashes(s) {
			if info, err := k.fetchURLArrV4(s, cand); err == nil && info != nil && strings.TrimSpace(info.URL) != "" {
				return info.URL, nil
			}
		}
	}

	// 指定档位时按 level 重排候选 hash（ogg_128/hq/sq/res 等）优先取址；
	// 否则下面的 fetchSongInfo 只会返回源侧默认档位，无法区分音质。
	if s.Extra != nil && normalizeDownloadLevel(s.Extra["level"]) != "" {
		if dlURL, err := k.GetDownloadURLBySonginfo(s); err == nil && strings.TrimSpace(dlURL) != "" {
			return dlURL, nil
		}
	}

	if shouldTryKugouHighQualityDownload(k.cookie, privilege) {
		if info, err := k.fetchVIPSongInfo(s); err == nil && info != nil && info.URL != "" {
			return info.URL, nil
		}
	}

	isVip, vipErr := k.IsVipAccount()
	if vipErr == nil && isVip {
		if info, err := k.fetchTrackerSongInfo(hash); err == nil && info != nil && info.URL != "" {
			return info.URL, nil
		}
	}

	info, err := k.fetchSongInfo(hash)
	if err != nil {
		return "", err
	}
	return info.URL, nil
}

func (k *Kugou) GetDownloadURLBySonginfo(s *model.Song) (string, error) {
	var lastErr error
	for _, hash := range collectCandidateHashes(s) {
		info, err := k.fetchSonginfoV2(hash)
		if err != nil {
			lastErr = err
			continue
		}
		if info != nil && strings.TrimSpace(info.URL) != "" {
			return info.URL, nil
		}
		lastErr = errors.New("kugou songinfo v2 download url not found")
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", errors.New("kugou songinfo v2 download url not found")
}

func shouldTryKugouHighQualityDownload(cookie string, privilege int) bool {
	if privilege == 10 || privilege == 8 {
		return true
	}
	return kugouHasAppCookie(parseKugouCookie(cookie))
}
