// Command token mencetak cookie sesi yang valid tanpa lewat /api/login.
// Dipakai supaya tiap orang bisa mengetes endpoint-nya sendiri tanpa
// menunggu modul login selesai.
//
//	task token EMAIL=infokom@hmdtif.test
package main

import (
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
)

// Data contoh, cukup untuk testing lokal. Bukan pengganti tabel users.
var fixtures = map[string]auth.User{
	"ketua@hmdtif.test":     {ID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), Email: "ketua@hmdtif.test", Name: "Ketua HMDTIF", IsAdmin: true},
	"wakil@hmdtif.test":     {ID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), Email: "wakil@hmdtif.test", Name: "Wakil Ketua", IsAdmin: true},
	"pit@hmdtif.test":       {ID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), Email: "pit@hmdtif.test", Name: "PIT Maintenance", IsAdmin: true},
	"infokom@hmdtif.test":   {ID: uuid.MustParse("00000000-0000-0000-0000-000000000011"), Email: "infokom@hmdtif.test", Name: "Staf INFOKOM", DeptSlug: "infokom", DeptID: deptID("infokom")},
	"advokesma@hmdtif.test": {ID: uuid.MustParse("00000000-0000-0000-0000-000000000012"), Email: "advokesma@hmdtif.test", Name: "Staf ADVOKESMA", DeptSlug: "advokesma", DeptID: deptID("advokesma")},
	"psdm@hmdtif.test":      {ID: uuid.MustParse("00000000-0000-0000-0000-000000000013"), Email: "psdm@hmdtif.test", Name: "Staf PSDM", DeptSlug: "psdm", DeptID: deptID("psdm")},
	"bisnis@hmdtif.test":    {ID: uuid.MustParse("00000000-0000-0000-0000-000000000014"), Email: "bisnis@hmdtif.test", Name: "Staf BISNIS", DeptSlug: "bisnis", DeptID: deptID("bisnis")},
	"senat@hmdtif.test":     {ID: uuid.MustParse("00000000-0000-0000-0000-000000000016"), Email: "senat@hmdtif.test", Name: "Senat", DeptSlug: "senat", DeptID: deptID("senat")},
}

// deptID harus sama dengan UUID departemen di db/migrations/000_core.up.sql.
func deptID(slug string) *uuid.UUID {
	ids := map[string]string{
		"infokom":   "10000000-0000-0000-0000-000000000001",
		"advokesma": "10000000-0000-0000-0000-000000000002",
		"psdm":      "10000000-0000-0000-0000-000000000003",
		"bisnis":    "10000000-0000-0000-0000-000000000004",
		"pit":       "10000000-0000-0000-0000-000000000005",
		"senat":     "10000000-0000-0000-0000-000000000006",
	}
	id, ok := ids[slug]
	if !ok {
		return nil
	}
	u := uuid.MustParse(id)
	return &u
}

func main() {
	// Alat bantu dev: bisa menerbitkan sesi admin tanpa password, jadi
	// menolak jalan di produksi.
	if os.Getenv("APP_ENV") == "production" {
		fmt.Fprintln(os.Stderr, "cmd/token tidak boleh dijalankan di produksi")
		os.Exit(1)
	}

	_ = godotenv.Load(".env.local", ".env")

	email := os.Getenv("EMAIL")
	if len(os.Args) > 1 {
		email = os.Args[1]
	}
	if email == "" {
		fmt.Fprintln(os.Stderr, "pakai: task token EMAIL=infokom@hmdtif.test")
		fmt.Fprintln(os.Stderr, "pilihan:", keys())
		os.Exit(1)
	}

	u, ok := fixtures[email]
	if !ok {
		fmt.Fprintf(os.Stderr, "email tidak dikenal: %s\npilihan: %v\n", email, keys())
		os.Exit(1)
	}

	token, err := auth.Mint(&u)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal membuat token:", err)
		os.Exit(1)
	}

	fmt.Printf("session=%s\n", token)
	fmt.Fprintf(os.Stderr, "\ncurl -H \"Cookie: session=%s\" http://localhost:8080/api/me\n", token)
}

func keys() []string {
	out := make([]string, 0, len(fixtures))
	for k := range fixtures {
		out = append(out, k)
	}
	return out
}
