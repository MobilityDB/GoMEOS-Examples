# GoMEOS Examples

Go ports, on [GoMEOS](https://github.com/MobilityDB/GoMEOS), of the C programs in
[meos/examples](https://github.com/MobilityDB/MobilityDB/tree/master/meos/examples) of MobilityDB,
which the [tutorial programs of MEOS](https://www.libmeos.org/tutorialprograms/) explain. Each
folder has the name of its C program, and its program prints and writes the same output:

| Program | What it does |
|---|---|
| [01_hello_world](./01_hello_world/main.go), [01_hello_world_geodetic](./01_hello_world_geodetic/main.go) | Prints temporal points as WKT and MF-JSON |
| [02_ais_read](./02_ais_read/main.go) | Reads AIS records from a CSV file |
| [03_ais_assemble](./03_ais_assemble/main.go), [03_berlinmod_assemble](./03_berlinmod_assemble/main.go) | Assembles instants into trips |
| [04_ais_store](./04_ais_store/main.go) | Stores AIS records in a MobilityDB database |
| [04_ais_stream_db](./04_ais_stream_db/main.go), [04_ais_stream_file](./04_ais_stream_file/main.go) | Streams AIS records to a database or a file through expandable sequences |
| [05_berlinmod_disassemble](./05_berlinmod_disassemble/main.go) | Disassembles trips into instants |
| [06_berlinmod_clip](./06_berlinmod_clip/main.go) | Clips trips to the communes of Brussels |
| [07_berlinmod_tile](./07_berlinmod_tile/main.go) | Splits trips and their speed by tiles |
| [08_berlinmod_simplify](./08_berlinmod_simplify/main.go) | Simplifies trips |
| [09_berlinmod_aggregate](./09_berlinmod_aggregate/main.go) | Computes the extent and the temporal count of trips |
| [ais_transform](./ais_transform/main.go), [floatspanset_agg](./floatspanset_agg/main.go), [geo_inout](./geo_inout/main.go) | Transforms coordinates, aggregates span sets, reads and writes geometries |

The folder `internal` holds what several programs share: the readers of the AIS and BerlinMOD
files and the check of an error.

## Notebooks

| Notebook | What it does |
|---|---|
| [Getting started](./notebooks/01-getting-started.ipynb) | Reads a moving point, computes its length and its speed, moves it in time and clips it to a polygon |
| [The trips of ships](./notebooks/02-ais.ipynb) | Assembles AIS records into trips, draws them and stores them in a MobilityDB database |
| [The trips of cars in Brussels](./notebooks/03-berlinmod.ipynb) | Draws BerlinMOD trips, clips them to the communes, simplifies them, counts them by the hour and splits them into tiles |

They run in Jupyter on the kernel [GoNB](https://github.com/janpfeifer/gonb), with MEOS installed as
below, and read the data of a clone of MobilityDB beside this repository, or in the folder that the
environment variable `MEOS_EXAMPLES` names:

```shell
go install github.com/janpfeifer/gonb@v0.11.5
go install golang.org/x/tools/cmd/goimports@v0.54.0
go install golang.org/x/tools/gopls@v0.25.0
export PATH="$(go env GOPATH)/bin:$PATH"
gonb --install
jupyter lab notebooks
```

## Running a program

The programs use the main branch of GoMEOS and MEOS built with every type family from the master
branch of MobilityDB, which `pkg-config` finds under the name `meos`:

```shell
git clone https://github.com/MobilityDB/MobilityDB.git
cmake -S MobilityDB -B MobilityDB/build -DMEOS=on -DALL=on
cmake --build MobilityDB/build --parallel
sudo cmake --install MobilityDB/build
```

They read the data of MobilityDB, so they run from its folder `meos/examples`:

```shell
git clone https://github.com/MobilityDB/GoMEOS-Examples.git
cd GoMEOS-Examples
go build -o 02_ais_read.out ./02_ais_read
cd ../MobilityDB/meos/examples
../../../GoMEOS-Examples/02_ais_read.out
```

`04_ais_store` and `04_ais_stream_db` store their data in a database with the MobilityDB
extension, whose connection string is their argument, such as
`"host=localhost user=postgres dbname=test sslmode=disable"`. They create the tables `AISInstants`
and `AISTrips` again.

## Comparing the programs with their C programs

`tools/compare_examples.py` runs each C program and its Go port and fails when their output
differs. The CI runs it on every pull request and every day, over the master branch of MobilityDB
and the main branch of GoMEOS:

```shell
python3 tools/compare_examples.py --conninfo "<connection string>" ../MobilityDB
```

## License

The programs are provided under the [PostgreSQL License](./LICENSE).
