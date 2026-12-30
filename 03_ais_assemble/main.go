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

// 03_ais_assemble ports meos/examples/03_ais_assemble.c: the AIS instants of
// data/ais_instants.csv are assembled into one trip and one speed over ground (SOG)
// sequence per ship, written to data/ais_trips_new.csv.
package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/MobilityDB/GoMEOS-Examples/internal/ais"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

const (
	// batchInstants is the number of instants of which one prints a '*'.
	batchInstants = 10000
	// maxTrips is the maximum number of ships in the input file.
	maxTrips = 5
)

// ship holds the instants of the trip and of the speed over ground of one ship.
type ship struct {
	mmsi      int64
	trip, sog []*types.Temporal
}

// text is the output of MEOS for a temporal value, as #numInstants of
// 08_berlinmod_simplify is its number of instants.
func text(temp *types.Temporal) string {
	defer runtime.KeepAlive(temp)
	return check.Must(functions.TemporalOut(functions.TemporalFromPointer(temp.Pointer()), 6))
}

func main() {
	start := time.Now()
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	// The ships in the order they first appear
	var ships []*ship
	byMMSI := map[int64]*ship{}
	fmt.Printf("Reading the instants (one '*' marker every %d instants)\n", batchInstants)
	records, nulls := ais.Read(func(n int, r ais.Record) {
		if n%batchInstants == 0 {
			fmt.Print("*")
		}
		s := byMMSI[r.MMSI]
		if s == nil {
			if len(ships) == maxTrips {
				fmt.Printf("The maximum number of ships in the input file is bigger than %d", maxTrips)
				os.Exit(1)
			}
			s = &ship{mmsi: r.MMSI}
			byMMSI[r.MMSI] = s
			ships = append(ships, s)
		}
		s.trip = append(s.trip, &check.Must(types.TGeogPointFromText(r.Location())).Temporal)
		s.sog = append(s.sog, &check.Must(types.TFloatFromText(r.Speed())).Temporal)
	})
	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", records, nulls)
	fmt.Printf("%d trips read.\n", len(ships))

	// Construct the trips and write them
	file := check.Must(os.Create("data/ais_trips_new.csv"))
	check.Must(fmt.Fprintln(file, "mmsi,trip,sog"))
	for _, s := range ships {
		trip := types.Cast[types.TGeogPoint](check.Must(types.TSequenceMake(s.trip, true, true, "linear", true)))
		sog := types.Cast[types.TFloat](check.Must(types.TSequenceMake(s.sog, true, true, "linear", true)))
		length, _, err := trip.Length(true)
		check.Ok(err)
		fmt.Printf("MMSI: %d, Number of input instants: %d\n", s.mmsi, len(s.trip))
		fmt.Printf("  Trip -> Number of instants: %d, Distance travelled %f\n",
			check.Must(trip.NumInstants()), length)
		fmt.Printf("  SOG -> Number of instants: %d, Time-weighted average %f\n",
			check.Must(sog.NumInstants()), check.Must(sog.TwAvg()))
		check.Must(fmt.Fprintf(file, "%d,%s,%s\n", s.mmsi, text(&trip.Temporal), text(&sog.Temporal)))
	}
	check.Ok(file.Close())
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
