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

package ais

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/MobilityDB/GoMEOS-Examples/internal/check"
	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

const (
	// BatchInstants is the number of instants a trip holds when it is sent.
	BatchInstants = 1000
	// KeepInstants is the number of instants a trip keeps when it is restarted.
	KeepInstants = 2
	// MaxTrips is the maximum number of ships in the input file.
	MaxTrips = 5
)

// Stream appends each AIS record to the expandable sequence of its ship. Each time a
// sequence holds BatchInstants instants, it calls send with the ship and the text of the
// sequence, prints a '*' and restarts the sequence with its last KeepInstants instants. The
// sequences are handles of the package functions, which own nothing, so they are freed here.
// It answers the number of records read, of records ignored and of calls of send.
func Stream(send func(mmsi int64, trip string)) (records, nulls, writes int) {
	trips := map[int64]*functions.Temporal{}
	records, nulls = Read(func(_ int, r Record) {
		trip, found := trips[r.MMSI]
		if !found && len(trips) == MaxTrips {
			fmt.Printf("The maximum number of ships in the input file is bigger than %d", MaxTrips)
			os.Exit(1)
		}
		if found && check.Must(functions.TemporalNumInstants(trip)) == BatchInstants {
			seq := functions.TSequenceFromPointer(trip.Pointer())
			send(r.MMSI, check.Must(functions.TsequenceOut(seq, 15)))
			writes++
			fmt.Print("*")
			check.Ok(functions.TsequenceRestart(seq, KeepInstants))
		}
		inst := check.Must(types.TGeogPointFromText(r.Location()))
		defer runtime.KeepAlive(inst)
		if !found {
			first := inst.Pointer()
			seq := check.Must(functions.TsequenceMakeExp(unsafe.Pointer(&first), 1, BatchInstants, true, true,
				functions.LINEAR, false))
			trips[r.MMSI] = functions.TemporalFromPointer(seq.Pointer())
			return
		}
		// The answer replaces the sequence, which MEOS frees when it makes a larger one
		trips[r.MMSI] = check.Must(functions.TemporalAppendTinstant(trip,
			functions.TInstantFromPointer(inst.Pointer()), functions.LINEAR, 0, nil, true))
	})
	for _, trip := range trips {
		check.Ok(functions.MeosFree(trip.Pointer()))
	}
	return records, nulls, writes
}
