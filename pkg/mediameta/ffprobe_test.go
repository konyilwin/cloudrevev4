package mediameta

import (
	"testing"

	"github.com/cloudreve/Cloudreve/v4/pkg/filemanager/driver"
)

func metaMap(metas []driver.MediaMeta) map[string]string {
	res := make(map[string]string, len(metas))
	for _, m := range metas {
		res[m.Key] = m.Value
	}
	return res
}

func TestProbeMetaTransformSeriesTags(t *testing.T) {
	tests := []struct {
		name string
		tags map[string]string
		want map[string]string
	}{
		{
			name: "mp4 tags",
			tags: map[string]string{
				"title":         "Pilot",
				"show":          "Some Show",
				"season_number": "1",
				"episode_sort":  "3",
				"episode_id":    "S01E03",
			},
			want: map[string]string{
				StreamMetaTitle:     "Pilot",
				StreamMetaShow:      "Some Show",
				StreamMetaSeason:    "1",
				StreamMetaEpisode:   "3",
				StreamMetaEpisodeID: "S01E03",
			},
		},
		{
			name: "upper case matroska tags",
			tags: map[string]string{"SHOW": " Some Show ", "SEASON": "2", "EPISODE": "10"},
			want: map[string]string{
				StreamMetaShow:    "Some Show",
				StreamMetaSeason:  "2",
				StreamMetaEpisode: "10",
			},
		},
		{
			name: "preferred alias wins",
			tags: map[string]string{"episode_sort": "4", "episode": "40"},
			want: map[string]string{StreamMetaEpisode: "4"},
		},
		{
			name: "no series tags",
			tags: map[string]string{"title": "Holiday", "show": "  "},
			want: map[string]string{StreamMetaTitle: "Holiday"},
		},
	}

	seriesKeys := []string{StreamMetaTitle, StreamMetaShow, StreamMetaSeason, StreamMetaEpisode, StreamMetaEpisodeID}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metas := ProbeMetaTransform(&FFProbeMeta{Format: &Format{Tags: tt.tags}})
			got := metaMap(metas)
			for _, key := range seriesKeys {
				if got[key] != tt.want[key] {
					t.Errorf("%s = %q, want %q", key, got[key], tt.want[key])
				}
			}
			for _, m := range metas {
				if m.Type != driver.MetaTypeStreamMedia {
					t.Errorf("%s has type %q, want %q", m.Key, m.Type, driver.MetaTypeStreamMedia)
				}
			}
		})
	}
}

func TestProbeMetaTransformTruncatesLongShow(t *testing.T) {
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a'
	}
	got := metaMap(ProbeMetaTransform(&FFProbeMeta{Format: &Format{Tags: map[string]string{"show": string(long)}}}))
	if len(got[StreamMetaShow]) != 255 {
		t.Errorf("show length = %d, want 255", len(got[StreamMetaShow]))
	}
}
