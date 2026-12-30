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

// 07_berlinmod_tile ports meos/examples/07_berlinmod_tile.c: the trips of
// data/berlinmod_trips.csv, read as #TGeomPointFromHexWKB reads those of 08_berlinmod_simplify,
// are split by spatial tiles of 5 km and their speed by tiles of 10 m/s and one day, and the
// count, the duration and the distance of each tile are printed.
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

// total holds the count, the duration and, for a trip, the distance in km in a tile.
type total struct {
	count    int
	duration *functions.Interval
	distance float64
}

// add counts a part of a trip or of a speed and adds its duration.
func (t *total) add(part *types.Temporal) {
	t.count++
	t.duration = check.Must(functions.AddIntervalInterval(check.Must(part.Duration(false)), t.duration))
}

// totals answers n empty totals.
func totals(n int, zero *functions.Interval) []total {
	res := make([]total, n)
	for i := range res {
		res[i].duration = zero
	}
	return res
}

// span is the output of MEOS for a span, without decimals.
func span(s *types.Span) string {
	defer runtime.KeepAlive(s)
	return check.Must(functions.SpanOut(functions.SpanFromPointer(s.Pointer()), 0))
}

func main() {
	start := time.Now()
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	// The spatial tiles of the trips
	tripExtent := check.Must(types.STBoxFromText(
		"SRID=3857;STBOX X((473212.810151,6578740.528027),(499152.544688,6607165.513683))"))
	origin := check.Must(types.GeometryFromEWKT("SRID=3857;Point(0 0)"))
	tripTiles := check.Must(tripExtent.SpaceTiles(5e3, 5e3, 0, origin, true))
	// The value and time tiles of the speed of the trips
	speedExtent := check.Must(types.TBoxFromText("TBox XT([0, 35),[2020-06-01, 2020-06-05))"))
	day := check.Must(functions.IntervalIn("1 day", -1))
	timeOrigin := check.Must(functions.TimestamptzIn("2020-06-01", -1))
	speedTiles := check.Must(speedExtent.ValueTimeTilesFloat(10, day, 0, timeOrigin, true, "UTC"))

	zero := check.Must(functions.IntervalIn("0", -1))
	tripTotals := totals(len(tripTiles), zero)
	speedTotals := totals(len(speedTiles), zero)
	fmt.Println("Processing records (one marker per trip)")
	records, nulls := berlinmod.ReadTrips(func(trip *types.TGeomPoint) {
		fmt.Print("*")
		// Split the trip by the tiles and accumulate the aggregate values
		for i, tile := range tripTiles {
			if part := check.Must(trip.AtStbox(tile.Tile, false)); part != nil {
				length, _, err := types.Cast[types.TGeomPoint](part).Length(true)
				check.Ok(err)
				tripTotals[i].add(part)
				tripTotals[i].distance += length / 1e3
			}
		}
		// Split the speed by the tiles and accumulate the aggregate values
		speed := types.Cast[types.TFloat](check.Must(trip.Speed(true)))
		for i, tile := range speedTiles {
			if part := check.Must(speed.AtTbox(tile.Tile)); part != nil {
				speedTotals[i].add(part)
			}
		}
	})
	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", records, nulls)

	fmt.Print("-------------\n Trip tiles\n-------------\n")
	for i, t := range tripTotals {
		if check.Must(functions.IntervalCmp(t.duration, zero)) != 0 {
			fmt.Printf("Tile: %d, Box: %s, Count: %d, Duration: %s, Distance: %f\n", i,
				check.Must(tripTiles[i].Tile.AsEWKT(0)), t.count,
				check.Must(functions.IntervalOut(t.duration)), t.distance)
		}
	}
	fmt.Print("\n-------------\n Speed tiles\n-------------\n")
	for i, t := range speedTotals {
		tile := speedTiles[i].Tile
		fmt.Printf("Tile: %d, Span: %s, Period: %s, Count: %d, Duration: %s\n", i,
			span(check.Must(tile.ToFloatspan())), span(check.Must(tile.ToTstzspan())), t.count,
			check.Must(functions.IntervalOut(t.duration)))
	}
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
