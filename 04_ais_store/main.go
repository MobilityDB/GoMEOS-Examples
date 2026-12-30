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

// 04_ais_store ports meos/examples/04_ais_store.c: the AIS records of data/ais_instants.csv
// are stored in a MobilityDB database, one row per record holding its location and its
// speed over ground (SOG) as temporal instants. The argument is the connection string of a
// database with the MobilityDB extension.
package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/MobilityDB/GoMEOS-Examples/internal/ais"
	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
	_ "github.com/lib/pq"
)

const (
	// batchInstants is the number of instants of which one prints a '*'.
	batchInstants = 10000
	// bulkInsert is the number of records stored by one INSERT.
	bulkInsert = 20
)

func main() {
	start := time.Now()
	conninfo := "host=localhost user=postgres dbname=test sslmode=disable"
	if len(os.Args) > 1 {
		conninfo = os.Args[1]
	}
	db := check.Must(sql.Open("postgres", conninfo))
	// One transaction holds the whole program
	tx := check.Must(db.Begin())
	// Only the names of the system catalog are read without their schema
	check.Must(tx.Exec("SELECT pg_catalog.set_config('search_path', '', false)"))

	check.Ok(functions.MeosInitialize())
	zone := "UTC"
	check.Ok(functions.MeosInitializeTimezone(&zone))

	fmt.Println("Creating the table in the database")
	check.Must(tx.Exec("DROP TABLE IF EXISTS public.AISInstants"))
	check.Must(tx.Exec("CREATE TABLE public.AISInstants(MMSI integer, location public.tgeogpoint, SOG public.tfloat)"))

	// The rows of the next INSERT and their values, a temporal value sent as its text
	var rows []string
	var values []any
	insert := func() {
		check.Must(tx.Exec("INSERT INTO public.AISInstants(MMSI, location, SOG) VALUES "+
			strings.Join(rows, ", "), values...))
		rows, values = nil, nil
	}
	fmt.Printf("Reading the instants (one '*' marker every %d instants)\n", batchInstants)
	records, nulls := ais.Read(func(n int, r ais.Record) {
		if n%batchInstants == 0 {
			fmt.Print("*")
		}
		location := check.Must(types.TGeogPointFromText(r.Location()))
		speed := check.Must(types.TFloatFromText(r.Speed()))
		k := len(values)
		rows = append(rows, fmt.Sprintf("($%d, $%d, $%d)", k+1, k+2, k+3))
		values = append(values, r.MMSI, check.Must(location.AsEWKT(15)), check.Must(speed.AsText(15)))
		if len(rows) == bulkInsert {
			insert()
		}
	})
	if len(rows) > 0 {
		insert()
	}
	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", records, nulls)

	var count int
	check.Ok(tx.QueryRow("SELECT COUNT(*) FROM public.AISInstants").Scan(&count))
	check.Ok(tx.Commit())
	fmt.Printf("Query 'SELECT COUNT(*) FROM public.AISInstants' returned %d\n", count)
	check.Ok(db.Close())
	fmt.Printf("The program took %f seconds to execute\n", time.Since(start).Seconds())

	check.Ok(functions.MeosFinalize())
}
