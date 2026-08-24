package main

import "fmt"

type Signal struct { Project string; Owner string; Profile string }

func main() {
  signal := Signal{Project: "inventory-ledger-pdhm", Owner: "uoamfnwjx", Profile: "0030"}
  fmt.Printf("%s is ready for %s (profile %s)", signal.Project, signal.Owner, signal.Profile)
}
