package main

import "regexp"

// scheduleListRe mengenali balasan yang berisi daftar jadwal, misalnya "- 09:00-10:00 ..." atau "Today:".
var scheduleListRe = regexp.MustCompile(`(?m)^- \d{1,2}:\d{2}|\b(Today|Tomorrow):`)

func looksLikeScheduleList(s string) bool {
	return scheduleListRe.MatchString(s)
}
