package extra

import "time"

func GetTime() string {
	now := time.Now().UTC()
	return now.Format(time.RFC3339)

}
