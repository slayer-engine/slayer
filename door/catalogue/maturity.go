package catalogue

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/slayer-engine/manufactory/manufacture"
)

// Maturity is catalogue maturity: the report as a table on the output.
func Maturity(call Call) error {
	return reportMaturity(call.Out(), func() ([]manufacture.Maturity, error) {
		return manufacture.MaturityReportFor(call.Value("family"), call.Args())
	}, call.On("numbers"))
}

// reportMaturity prints the selected report once all rows are ready.
func reportMaturity(out io.Writer, report func() ([]manufacture.Maturity, error), listed bool) error {
	rows, err := report()
	if err != nil {
		return fmt.Errorf("catalogue maturity: %w", err)
	}
	writeMaturity(out, rows, listed)
	return nil
}

// maturityColumns are the table's heading, tab apart.
const maturityColumns = "kind\tfamily\tparts\tpieces\tmesh faces\tlooks\t" +
	"lights\tdetails\tsize, metres\tmeasured\tpicked"

// columnPadding is the spaces the table puts after each column's widest
// cell.
const columnPadding = 2

// writeMaturity prints one line a kind, in columns, and with listed the
// names of its numbers beneath it.
func writeMaturity(out io.Writer, rows []manufacture.Maturity, listed bool) {
	table := tabwriter.NewWriter(out, 0, 0, columnPadding, ' ', 0)
	fmt.Fprintln(table, maturityColumns)
	for _, row := range rows {
		fmt.Fprintf(table,
			"%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%.1f x %.1f x %.1f\t%d\t%d\n",
			row.Name, row.Family, row.Parts, row.Pieces, row.MeshFaces,
			row.Looks, row.Lights, strings.Join(row.Details, " "),
			row.Size[0], row.Size[1], row.Size[2],
			len(row.Measured), len(row.Picked))
		if listed {
			for _, name := range row.Measured {
				fmt.Fprintf(table, "\tmeasured: %s\n", name)
			}
			for _, name := range row.Picked {
				fmt.Fprintf(table, "\tpicked: %s\n", name)
			}
		}
	}
	table.Flush()
}
