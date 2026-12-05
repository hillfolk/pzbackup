package backup

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// mk builds newest-first backups: perDay[d] backups on day d (d=0 is newest),
// hourly within the day.
func mk(perDay ...int) []Backup {
	base := time.Date(2026, 12, 20, 23, 0, 0, 0, time.Local)
	var out []Backup
	for d, n := range perDay {
		for h := 0; h < n; h++ {
			out = append(out, Backup{WorldID: "S/W", Created: base.AddDate(0, 0, -d).Add(-time.Duration(h) * time.Hour)})
		}
	}
	return out
}

func ids(bs []Backup) []string {
	var s []string
	for _, b := range bs {
		s = append(s, b.Created.Format("01-02 15h"))
	}
	return s
}

func TestSelectPrunableNewestN(t *testing.T) {
	// 12 backups all today: keep newest 10, the other 2 are same-day -> pruned.
	b := mk(12)
	require.Equal(t, ids(b[10:]), ids(SelectPrunable(b, 10)))
}

func TestSelectPrunableDaily(t *testing.T) {
	// Today 12 backups, then 9 older days with 3 each.
	b := mk(12, 3, 3, 3, 3, 3, 3, 3, 3, 3)
	pruned := SelectPrunable(b, 10)

	kept := map[string]bool{}
	for _, x := range b {
		kept[x.Created.Format("01-02 15h")] = true
	}
	for _, p := range pruned {
		delete(kept, p.Created.Format("01-02 15h"))
	}
	// 10 newest (today) + newest of the 6 older days within the 7-day window.
	require.Len(t, kept, 16)
	for d := 1; d <= 6; d++ {
		day := b[0].Created.AddDate(0, 0, -d).Format("01-02 15h")
		require.True(t, kept[day], "daily backup for day -%d kept", d)
	}
	require.False(t, kept[b[0].Created.AddDate(0, 0, -7).Format("01-02 15h")], "day 8 dropped")
}

func TestSelectPrunableDaysWithBackupsNotCalendar(t *testing.T) {
	// Only 3 backups, a month apart: all within newest N anyway; and with keep=1
	// each one is the only backup of its day -> all kept.
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)
	b := []Backup{{Created: base}, {Created: base.AddDate(0, -1, 0)}, {Created: base.AddDate(0, -2, 0)}}
	require.Empty(t, SelectPrunable(b, 1))
}

func TestSelectPrunablePreRestoreAndUnlimited(t *testing.T) {
	b := mk(5)
	b[4].Tag = TagPreRestore
	require.Empty(t, SelectPrunable(b, 0), "keep<=0 is unlimited")

	pruned := SelectPrunable(b, 1)
	for _, p := range pruned {
		require.NotEqual(t, TagPreRestore, p.Tag)
	}
	// newest kept (also today's daily), pre-restore kept, 3 pruned.
	require.Len(t, pruned, 3)
}
