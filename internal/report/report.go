package report

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/andrey-backend-dev/notifier/internal/notify"
)

func Write(path string, rows []string) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("Создание отчёта %s: %w", path, err)
	}

	firstErrorFunc := func(inner func() error) {
		if err != nil {
			inner()
			return
		}

		err = inner()
	}

	defer firstErrorFunc(file.Close)

	writer := bufio.NewWriter(file)
	defer firstErrorFunc(writer.Flush)

	for _, row := range rows {
		if _, err = fmt.Fprint(writer, row); err != nil {
			break
		}
	}

	return err
}

func Generate(list []notify.Notification) string {
	groups := GroupBy(list, func(n notify.Notification) string { return n.Channel })
	byName := func(a, b notify.Status) int { return cmp.Compare(a.String(), b.String()) }

	var sb strings.Builder
	for _, ch := range slices.Sorted(maps.Keys(groups)) {
		counts := CountBy(groups[ch], func(n notify.Notification) notify.Status { return n.Status })
		fmt.Fprintf(&sb, "%-9s ", ch)
		for _, st := range slices.SortedFunc(maps.Keys(counts), byName) {
			fmt.Fprintf(&sb, "%s=%-4d ", st, counts[st])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
