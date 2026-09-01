package jamendo

import (
	"errors"
	"github.com/guohuiyuan/music-lib/model"
)

func GetDownloadURL(s *model.Song) (string, error) { return defaultJamendo.GetDownloadURL(s) }

func (j *Jamendo) GetDownloadURL(s *model.Song) (string, error) {
	if s.Source != "jamendo" {
		return "", errors.New("source mismatch")
	}
	if s.URL != "" {
		return s.URL, nil
	}

	trackID := s.ID
	if s.Extra != nil && s.Extra["track_id"] != "" {
		trackID = s.Extra["track_id"]
	}
	if trackID == "" {
		return "", errors.New("id missing")
	}

	// 音质档位：standard/exhigh/lossless/hires，空或非法值走默认逻辑
	level := ""
	if s.Extra != nil {
		level = s.Extra["level"]
	}

	info, err := j.getTrackByIDWithLevel(trackID, jamendoTrackMeta{
		ArtistName: s.Artist,
		AlbumName:  s.Album,
		AlbumID:    s.AlbumID,
	}, level)
	if err != nil {
		return "", err
	}
	return info.URL, nil
}
