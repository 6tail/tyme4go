package tyme

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	EventManagerChars = "0123456789ABCDEFGHIJKLMNOPQRSTU_VWXYZabcdefghijklmnopqrstuvwxyz"
	EventManagerRegex = "(@[0-9A-Za-z_]{8})(%s)"
)

var EventManagerCharsRune = []rune(EventManagerChars)

var EventManagerData = ""

// EventManager 事件管理器
type EventManager struct {
}

func findEventMatches(data string, name string) [][]int {
	re := regexp.MustCompile(fmt.Sprintf(EventManagerRegex, regexp.QuoteMeta(name)))
	matches := re.FindAllStringSubmatchIndex(data, -1)
	var l [][]int
	for _, m := range matches {
		if m[1] != len(data) && data[m[1]] != '@' {
			continue
		}
		l = append(l, m)
	}
	return l
}

func replaceEventMatches(data string, matches [][]int, repl string) string {
	var sb strings.Builder
	pos := 0
	for _, m := range matches {
		sb.WriteString(data[pos:m[0]])
		sb.WriteString(repl)
		pos = m[1]
	}
	sb.WriteString(data[pos:])
	return sb.String()
}

// Remove 通过事件名称移除事件
func (EventManager) Remove(name string) {
	matches := findEventMatches(EventManagerData, name)
	if len(matches) > 0 {
		EventManagerData = replaceEventMatches(EventManagerData, matches, "")
	}
}

func saveOrUpdate(name string, data string) {
	matches := findEventMatches(EventManagerData, name)
	if len(matches) > 0 {
		EventManagerData = replaceEventMatches(EventManagerData, matches, data)
	} else {
		EventManagerData += data
	}
}

// UpdateEvent 新增或更新事件
func (EventManager) UpdateEvent(name string, event *Event) {
	eventName := event.GetName()
	if eventName == "" {
		eventName = name
	}
	saveOrUpdate(name, event.GetData()+eventName)
}

// UpdateEventData 新增或更新事件
func (EventManager) UpdateEventData(name string, data string) error {
	err := Event{}.Validate(data)
	if err != nil {
		return err
	}
	saveOrUpdate(name, data)
	return nil
}
