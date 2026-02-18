package engineconfig

import "strings"

func GetConflictKey(flagKey string) string {
	if idx := strings.LastIndex(flagKey, "."); idx != -1 {
		return flagKey[:idx]
	}
	return ""
}
