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

// 04_ais_stream_file ports meos/examples/04_ais_stream_file.c: the AIS records of
// data/ais_instants.csv are appended to one expandable sequence per
// ship, sent to the file data/ais_trips_new.csv each time it holds 1000 instants and
// restarted with its last two.
package main

import (
	"fmt"
	"os"

	"github.com/MobilityDB/GoMEOS-Examples/internal/ais"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
)

func main() {
	file := check.Must(os.Create("data/ais_trips_new.csv"))
	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))
	fmt.Printf("Accumulating %d instants before sending them to the output file\n"+
		"(one '*' marker every output file update)\n", ais.BatchInstants)
	records, nulls, writes := ais.Stream(func(mmsi int64, trip string) {
		check.Must(fmt.Fprintf(file, "%d, %s\n", mmsi, trip))
	})
	fmt.Printf("\n%d records read\n%d incomplete records ignored\n%d writes to the output file\n",
		records, nulls, writes)
	check.Ok(file.Close())

	check.Ok(functions.MeosFinalize())
}
