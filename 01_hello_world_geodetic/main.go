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

// 01_hello_world_geodetic ports meos/examples/01_hello_world_geodetic.c: each temporal
// geography point is read from its WKT, as #TGeomPointFromText reads those of 01_hello_world,
// and printed as its WKT and its MF-JSON, which names the reference system EPSG:4326.
package main

import (
	"fmt"
	"strings"

	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func main() {
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	srs := "EPSG:4326"
	for i, value := range []struct{ title, wkt string }{
		{"Temporal Instant", "POINT(1 1)@2000-01-01"},
		{"Temporal Sequence with Discrete Interpolation", "{POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02}"},
		{"Temporal Sequence with Linear Interpolation", "[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]"},
		{"Temporal Sequence with Step Interpolation",
			"Interp=Step;[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]"},
		{"Temporal Sequence Set with Linear Interpolation",
			"{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02],[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"},
		{"Temporal Sequence Set with Step Interpolation",
			"Interp=Step;{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02],[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"},
	} {
		point := check.Must(types.TGeogPointFromText(value.wkt))
		mfjson := check.Must(point.AsMFJSON(1, 3, 6, &srs))
		// The C program rules a title with Step interpolation one character shorter, and
		// follows the title of the instant with an empty line
		width, after := len(value.title)+4, ""
		if strings.Contains(value.title, "Step") {
			width--
		}
		if i == 0 {
			after = "\n"
		}
		rule := strings.Repeat("-", width)
		fmt.Printf("\n%s\n| %s |\n%s\n%sWKT:\n----\n%s\n\nMF-JSON:\n--------\n%s\n",
			rule, value.title, rule, after, value.wkt, mfjson)
	}

	check.Ok(functions.MeosFinalize())
}
