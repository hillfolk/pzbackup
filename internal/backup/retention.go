package backup

// DailyKeepDays is how many days get one backup kept each, on top of the
// newest `keep` backups.
const DailyKeepDays = 7

// SelectPrunable decides which of one world's backups to delete.
//
// backups is newest-first (as returned by Store.List). Policy:
//   - keep the newest `keep` backups;
//   - plus the newest backup of each of the DailyKeepDays most recent days that
//     have backups (days with backups, not calendar days, so a break from the
//     game doesn't wipe out the older history);
//   - "pre-restore" safety backups are never pruned;
//   - keep <= 0 means unlimited: nothing is pruned.
func SelectPrunable(backups []Backup, keep int) []Backup {
	if keep <= 0 {
		return nil
	}
	var prune []Backup
	days := map[string]bool{}
	kept := 0 // regular (non pre-restore) backups seen so far
	for _, b := range backups {
		if b.Tag == TagPreRestore {
			continue
		}
		day := b.Created.Format("2006-01-02")
		firstOfDay := !days[day] && len(days) < DailyKeepDays
		if firstOfDay {
			days[day] = true
		}
		kept++
		if kept <= keep || firstOfDay {
			continue
		}
		prune = append(prune, b)
	}
	return prune
}
