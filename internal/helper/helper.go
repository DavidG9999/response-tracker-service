package helper

import (
	"strconv"
	"strings"
)

func GetIdFromURL(url string) (int, error) {
	pathParts := strings.Split(strings.TrimPrefix(url, "/tasks/"), "/")

	idStr := pathParts[0]

	return strconv.Atoi(idStr)
}
