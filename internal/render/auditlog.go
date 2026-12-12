package render

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/alrayyes/hush-hush-cli/internal/client"
)

// AuditLogJSON prints audit entries as one JSON array, `[]` for none.
func AuditLogJSON(out io.Writer, entries []client.AuditLogEntry) error {
	if entries == nil {
		entries = []client.AuditLogEntry{}
	}

	if err := json.NewEncoder(out).Encode(entries); err != nil {
		return fmt.Errorf("write audit-log as json: %w", err)
	}

	return nil
}

// AuditLogTable prints audit entries as an aligned table, "-" for a missing caller.
func AuditLogTable(out io.Writer, entries []client.AuditLogEntry) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	if _, err := fmt.Fprintln(w, "TIMESTAMP\tACTION\tOBJECT ID\tCALLER\tIP"); err != nil {
		return fmt.Errorf("write audit-log header: %w", err)
	}

	for _, e := range entries {
		caller := "-"
		if e.Caller != nil {
			caller = *e.Caller
		}

		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			e.Timestamp.Local().Format(time.DateTime), e.Action, e.ObjectID, caller, e.IP); err != nil {
			return fmt.Errorf("write audit-log row: %w", err)
		}
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("flush audit-log table: %w", err)
	}

	return nil
}

// AuditLogFilterOptionsJSON prints the filterable values as one JSON object.
func AuditLogFilterOptionsJSON(out io.Writer, options client.AuditLogFilterOptions) error {
	if err := json.NewEncoder(out).Encode(options); err != nil {
		return fmt.Errorf("write audit-log filters as json: %w", err)
	}

	return nil
}

// AuditLogFilterOptionsTable prints the three lists one after another. An
// actor's value is what --actor takes, so it comes first.
func AuditLogFilterOptionsTable(out io.Writer, options client.AuditLogFilterOptions) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	lines := []string{"ACTORS", "VALUE\tLABEL"}
	for _, a := range options.Actors {
		lines = append(lines, a.Value+"\t"+a.Label)
	}

	lines = append(append(lines, "", "CALLERS"), options.Callers...)
	lines = append(append(lines, "", "OBJECT IDS"), options.ObjectIDs...)

	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return fmt.Errorf("write audit-log filters line: %w", err)
		}
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("flush audit-log filters table: %w", err)
	}

	return nil
}
