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

// Package ais reads the AIS records of data/ais_instants.csv, the input of the AIS programs.
package ais

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"

	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
)

// Record is one AIS record. Its coordinates, WGS84 longitude and latitude, its speed over
// ground and its timestamp, in UTC, are the text of the file, which MEOS reads.
type Record struct {
	T, Latitude, Longitude, SOG string
	MMSI                        int64
}

// Location is the text of the temporal instant holding the location of the ship.
func (r Record) Location() string {
	return fmt.Sprintf("SRID=4326;Point(%s %s)@%s", r.Longitude, r.Latitude, r.T)
}

// Speed is the text of the temporal instant holding the speed over ground of the ship.
func (r Record) Speed() string {
	return fmt.Sprintf("%s@%s", r.SOG, r.T)
}

// Read calls do on each record of the file with its number, from 1, and answers the number
// of records read and of records ignored because a value is missing.
func Read(do func(n int, r Record)) (records, nulls int) {
	file := check.Must(os.Open("data/ais_instants.csv"))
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
		mmsi := check.Must(strconv.ParseInt(row[1], 10, 64))
		do(records, Record{T: row[0], MMSI: mmsi, Latitude: row[2], Longitude: row[3], SOG: row[4]})
	}
}
