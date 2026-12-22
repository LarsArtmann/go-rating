package rating_test

import "os"

func readmeDebug() string {
	content, _ := os.ReadFile(readmePath)
	return string(content)
}
