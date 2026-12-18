// Service to write the encrypted systems file from the plain one.
//
// Convert
//
//	@input name:systems,type:file=json
//
// to
//
//	@output name:systems,type:file=json.pgp
//
// used by
//
//	*reporter-connector, which reads only the encrypted form at startup
//
// Why this exists as a command
//
//	Re-keying is repeated: every time PGP_PASSPHRASE changes, the file has to
//	be written again with the new key, or the service reads nothing.
//
// usage:
//
//	PGP_PASSPHRASE=... go run ./reporter/cmd/encryptsystems \
//	    -in  /path/to/systems.json \
//	    -out /path/to/systems.json.pgp
package main

import (
	"flag"
	"fmt"
	"os"

	model "github.com/treporting/connector/reporter/model"
)

func main() {

	in := flag.String("in", "", "the plain systems file to read")
	out := flag.String("out", "", "the encrypted systems file to write")
	flag.Parse()

	if *in == "" || *out == "" {
		fmt.Println("usage: -in systems.json -out systems.json.pgp")
		fmt.Println("the passphrase comes from PGP_PASSPHRASE")
		os.Exit(-1)
	}

	// the same refusal the service makes: no passphrase, no work
	if err := model.LoadPgpPassword(); err != nil {
		fmt.Println(err.Error())
		os.Exit(-1)
	}

	// SystemsReadFromFile fills model.Systems.List and says nothing when the
	// file is missing, so the count below is what tells us it worked
	model.SystemsReadFromFile(*in)
	if len(model.Systems.List) == 0 {
		fmt.Println("no systems read from " + *in + " - is it the plain json, and an array?")
		os.Exit(-1)
	}
	fmt.Printf(". read %d system(s) from %s\n", len(model.Systems.List), *in)

	model.SystemsWriteToFileEncrypted(*out)

	// written is not the same as readable, so read it back with the same key
	model.Systems.List = nil
	model.SystemsReadFromFileDecrypt(*out)
	fmt.Printf(". %s holds %d system(s), and this key opens it\n", *out, len(model.Systems.List))
}
