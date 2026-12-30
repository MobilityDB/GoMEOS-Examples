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

// 04_ais_stream_db ports meos/examples/04_ais_stream_db.c: the AIS records of
// data/ais_instants.csv are appended to one expandable sequence per
// ship, sent to a MobilityDB database each time it holds 1000 instants and restarted with its
// last two. The argument is the connection string of a database with the MobilityDB extension.
package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/MobilityDB/GoMEOS-Examples/internal/ais"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	_ "github.com/lib/pq"
)

func main() {
	start := time.Now()
	conninfo := "host=localhost user=postgres dbname=test sslmode=disable"
	if len(os.Args) > 1 {
		conninfo = os.Args[1]
	}
	db := check.Must(sql.Open("postgres", conninfo))
	// The search path is a setting of a connection, so the program holds one
	db.SetMaxOpenConns(1)
	// Only the names of the system catalog are read without their schema
	check.Must(db.Exec("SELECT pg_catalog.set_config('search_path', '', false)"))

	fmt.Println("Creating the table AISTrips in the database")
	check.Must(db.Exec("DROP TABLE IF EXISTS public.AISTrips"))
	check.Must(db.Exec("CREATE TABLE public.AISTrips(MMSI integer PRIMARY KEY, trip public.tgeogpoint)"))

	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))
	fmt.Printf("Accumulating %d instants before sending them to the database\n"+
		"(one '*' marker every database update)\n", ais.BatchInstants)
	records, nulls, writes := ais.Stream(func(mmsi int64, trip string) {
		check.Must(db.Exec("INSERT INTO public.AISTrips(MMSI, trip) VALUES ($1, $2) ON CONFLICT (MMSI) DO "+
			"UPDATE SET trip = public.update(AISTrips.trip, EXCLUDED.trip, true)", mmsi, trip))
	})
	fmt.Printf("\n%d records read\n%d incomplete records ignored\n%d writes to the database\n",
		records, nulls, writes)

	query := "SELECT MMSI, public.numInstants(trip) FROM public.AISTrips;"
	rows := check.Must(db.Query(query))
	fmt.Printf("Result of the query '%s'\n\n", query)
	fmt.Println("   mmsi    | numinstants")
	fmt.Println("-----------+-------------")
	for rows.Next() {
		var mmsi, instants int64
		check.Ok(rows.Scan(&mmsi, &instants))
		fmt.Printf(" %d |     %d\n", mmsi, instants)
	}
	check.Ok(rows.Err())
	check.Ok(db.Close())
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
