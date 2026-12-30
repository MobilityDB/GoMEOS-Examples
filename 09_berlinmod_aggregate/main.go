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

// 09_berlinmod_aggregate ports meos/examples/09_berlinmod_aggregate.c: the extent of the
// trips of data/berlinmod_trips.csv and their temporal count by hour, an aggregate over the
// span sets of the trips as #SpanSetSpansetUnionAgg is in floatspanset_agg.
package main

import (
	"fmt"
	"runtime"
	"time"

	"github.com/MobilityDB/GoMEOS-Examples/internal/berlinmod"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func main() {
	start := time.Now()
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	hour := check.Must(functions.IntervalIn("1 hour", -1))
	origin := check.Must(functions.TimestamptzIn("2020-06-01", -1))
	// The extent of the trips read, and the time of each trip at an hour granularity
	var extent *functions.STBox
	var hours []*types.SpanSet
	records, _ := berlinmod.ReadTrips(func(trip *types.TGeomPoint) {
		extent = check.Must(functions.TspatialExtentTransfn(extent, functions.TemporalFromPointer(trip.Pointer())))
		ps := check.Must(trip.Time())
		precise := check.Must(functions.TstzspansetTprecision(functions.SpanSetFromPointer(ps.Pointer()), hour, origin,
			"UTC"))
		hours = append(hours, types.SpanSetFromPointer(precise.Pointer()))
		runtime.KeepAlive(trip)
		runtime.KeepAlive(ps)
	})
	fmt.Printf("\n%d trip records read\n\n", records)

	fmt.Printf("Extent\n------\n\n%s\n\n", check.Must(functions.STBOXOut(extent, 6)))
	check.Ok(functions.MeosFree(extent.Pointer()))

	fmt.Print("Temporal count\n--------------\n\n")
	count := check.Must(types.SpanSetTCount(hours))
	for _, seq := range check.Must(count.Sequences()) {
		fmt.Println(check.Must(functions.TemporalOut(functions.TemporalFromPointer(seq.Pointer()), 0)))
		runtime.KeepAlive(seq)
	}
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
