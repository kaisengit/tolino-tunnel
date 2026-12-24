package main

import "strings"

// Delete only the saved host route. A Wi-Fi reset can remove it first.
// Keep the arguments for retry until a successful lookup confirms absence.
func clearEndpoint(route []string, run func(...string) (string, error)) bool {
	family := "-4"
	if strings.Contains(route[0], ":") {
		family = "-6"
	}
	expected := routeFields(route)
	for attempt := 0; attempt < 2; attempt++ {
		out, err := run(family, "route", "show", "exact", route[0])
		if err != nil {
			return false
		}
		present := false
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			// A host prefix may be printed without its mask.
			if fields[0] != route[0] && fields[0] != strings.Split(route[0], "/")[0] {
				return false
			}
			got := routeFields(fields)
			if got["dev"] == "" || strings.Contains(line, "nexthop") {
				return false
			}
			if got["dev"] == expected["dev"] && got["via"] == expected["via"] && got["metric"] == expected["metric"] {
				present = true
			}
		}
		if !present {
			return true
		}
		if attempt == 0 {
			// Read back even after an error in case Wi-Fi changed mid-command.
			run(append([]string{family, "route", "del"}, route...)...)
		}
	}
	return false
}

func routeFields(fields []string) map[string]string {
	result := map[string]string{}
	for i := 1; i+1 < len(fields); i++ {
		switch fields[i] {
		case "dev", "via", "metric":
			result[fields[i]] = fields[i+1]
			i++
		}
	}
	return result
}
