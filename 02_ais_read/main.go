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

// 02_ais_read ports meos/examples/02_ais_read.c: the AIS records of data/ais_instants.csv
// are read, and one in every thousand is printed as a temporal
// point and a temporal float holding its location and its speed over ground (SOG).
package main

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS-Examples/internal/ais"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

// batchRecords is the number of records of which one is printed.
const batchRecords = 1000

func main() {
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	records, nulls := ais.Read(func(n int, r ais.Record) {
		if n%batchRecords != 0 {
			return
		}
		location := check.Must(types.TGeogPointFromText(r.Location()))
		speed := check.Must(types.TFloatFromText(r.Speed()))
		fmt.Printf("MMSI: %d, Location: %s SOG : %s\n", r.MMSI,
			check.Must(location.AsText(2)), check.Must(speed.AsText(2)))
	})
	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", records, nulls)

	check.Ok(functions.MeosFinalize())
}
