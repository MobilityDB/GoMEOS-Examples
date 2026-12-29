/*****************************************************************************
 *
 * This MobilityDB code is provided under The PostgreSQL License.
 * Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
 * contributors
 *
 * Permission to use, copy, modify, and distribute this software and its
 * documentation for any purpose, without fee, and without a written
 * agreement is hereby granted, provided that the above copyright notice and
 * this paragraph and the following two paragraphs appear in all copies.
 *
 * IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
 * DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
 * LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
 * EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
 * OF SUCH DAMAGE.
 *
 * UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
 * INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
 * AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
 * AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
 * PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
 *
 *****************************************************************************/

// Package berlinmod reads the trips of data/berlinmod_trips.csv, the input of the programs
// that tile and aggregate BerlinMOD trips.
package berlinmod

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/types"
)

// ReadTrips calls do on the trip of each record of the file, read from its HexWKB as
// #TGeomPointFromHexWKB reads the trips that 08_berlinmod_simplify simplifies, and answers
// the number of records read and of records ignored because a value is missing.
func ReadTrips(do func(trip *types.TGeomPoint)) (records, nulls int) {
	file := check.Must(os.Open("data/berlinmod_trips.csv"))
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	check.Must(reader.Read()) // the header line
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return records, nulls
		}
		check.Ok(err)
		if len(row) != 5 || slices.Contains(row, "") {
			fmt.Println("Record with missing values ignored")
			nulls++
			continue
		}
		records++
		do(check.Must(types.TGeomPointFromHexWKB(row[4])))
	}
}
