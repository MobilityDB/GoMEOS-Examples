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

// 03_berlinmod_assemble ports meos/examples/03_berlinmod_assemble.c: the instants of
// data/berlinmod_instants.csv, which 05_berlinmod_disassemble writes, are assembled into one
// trip per trip identifier as #TSequenceMake assembles those of 03_ais_assemble, written to
// data/berlinmod_trips_new.csv.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

const (
	// batchInstants is the number of instants of which one prints a '*'.
	batchInstants = 1000
	// wkbExtended is the variant of WKB that states the SRID, WKB_EXTENDED in meos_geo.h.
	wkbExtended = 0x04
)

// trip holds the values of a trip record as the file states them, and its instants.
type trip struct {
	tripid, vehid, day, seq string
	instants                []*types.Temporal
}

func main() {
	start := time.Now()
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	// The trips in the order they first appear
	var trips []*trip
	byID := map[string]*trip{}
	records, nulls := 0, 0
	fmt.Printf("Reading the instants (one '*' marker every %d instants)\n", batchInstants)
	file := check.Must(os.Open("data/berlinmod_instants.csv"))
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	check.Must(reader.Read()) // the header line
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		check.Ok(err)
		if len(row) != 6 || slices.Contains(row, "") {
			fmt.Println("Record with missing values ignored")
			nulls++
			continue
		}
		records++
		if records%batchInstants == 0 {
			fmt.Print("*")
		}
		t := byID[row[0]]
		if t == nil {
			t = &trip{tripid: row[0], vehid: row[1], day: row[2], seq: row[3]}
			byID[row[0]] = t
			trips = append(trips, t)
		}
		// The point is in the coordinate system 3857, the timestamp has its time zone offset
		inst := check.Must(types.TGeomPointFromText(row[4] + "@" + row[5]))
		t.instants = append(t.instants, &inst.Temporal)
	}
	check.Ok(file.Close())
	fmt.Printf("\n%d records read from file 'berlinmod_instants.csv'.\n%d incomplete records ignored.\n",
		records, nulls)
	fmt.Printf("%d trips read.\n", len(trips))

	// Construct the trips and write them
	fmt.Println("Assembled trips written to file 'berlinmod_trips_new.csv'")
	out := check.Must(os.Create("data/berlinmod_trips_new.csv"))
	check.Must(fmt.Fprintln(out, "tripid,vehid,day,seqno,trip"))
	for _, t := range trips {
		seq := types.Cast[types.TGeomPoint](check.Must(types.TSequenceMake(t.instants, true, true, "linear", true)))
		length, _, err := seq.Length(true)
		check.Ok(err)
		fmt.Printf("TripId: %s, Number of input instants: %d, Distance travelled %f\n",
			t.tripid, len(t.instants), length)
		check.Must(fmt.Fprintf(out, "%s,%s,%s,%s,%s\n", t.tripid, t.vehid, t.day, t.seq,
			check.Must(seq.AsHexWKB(wkbExtended))))
	}
	check.Ok(out.Close())
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
