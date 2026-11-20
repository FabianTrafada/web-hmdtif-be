package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterB(api huma.API, d *Deps) {
	// Public Read Endpoints
	huma.Register(api, huma.Operation{
		OperationID: "list-departments",
		Method:      http.MethodGet,
		Path:        "/api/departments",
		Summary:     "Daftar semua departemen",
		Tags:        []string{"Cabinet"},
	}, d.handleListDepartments)

	huma.Register(api, huma.Operation{
		OperationID: "get-cabinet",
		Method:      http.MethodGet,
		Path:        "/api/cabinet",
		Summary:     "Struktur lengkap kabinet beserta staff, bidang, fokus kerja, dan program kerja",
		Tags:        []string{"Cabinet"},
	}, d.handleGetCabinet)

	// Departments (Write)
	huma.Register(api, huma.Operation{
		OperationID: "update-department",
		Method:      http.MethodPatch,
		Path:        "/api/departments/{id}",
		Summary:     "Ubah data departemen",
		Tags:        []string{"Cabinet"},
	}, d.handleUpdateDepartment)

	huma.Register(api, huma.Operation{
		OperationID: "delete-department",
		Method:      http.MethodDelete,
		Path:        "/api/departments/{id}",
		Summary:     "Hapus departemen (khusus admin)",
		Tags:        []string{"Cabinet"},
	}, d.handleDeleteDepartment)

	// Staff (Write)
	huma.Register(api, huma.Operation{
		OperationID:   "create-staff",
		Method:        http.MethodPost,
		Path:          "/api/staff",
		Summary:       "Tambah anggota staff departemen",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Cabinet"},
	}, d.handleCreateStaff)

	huma.Register(api, huma.Operation{
		OperationID: "update-staff",
		Method:      http.MethodPatch,
		Path:        "/api/staff/{id}",
		Summary:     "Ubah data staff departemen",
		Tags:        []string{"Cabinet"},
	}, d.handleUpdateStaff)

	huma.Register(api, huma.Operation{
		OperationID: "delete-staff",
		Method:      http.MethodDelete,
		Path:        "/api/staff/{id}",
		Summary:     "Hapus data staff departemen",
		Tags:        []string{"Cabinet"},
	}, d.handleDeleteStaff)

	// Bidang (Write)
	huma.Register(api, huma.Operation{
		OperationID:   "create-bidang",
		Method:        http.MethodPost,
		Path:          "/api/bidang",
		Summary:       "Tambah bidang pada departemen",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Cabinet"},
	}, d.handleCreateBidang)

	huma.Register(api, huma.Operation{
		OperationID: "update-bidang",
		Method:      http.MethodPatch,
		Path:        "/api/bidang/{id}",
		Summary:     "Ubah data bidang",
		Tags:        []string{"Cabinet"},
	}, d.handleUpdateBidang)

	huma.Register(api, huma.Operation{
		OperationID: "delete-bidang",
		Method:      http.MethodDelete,
		Path:        "/api/bidang/{id}",
		Summary:     "Hapus data bidang",
		Tags:        []string{"Cabinet"},
	}, d.handleDeleteBidang)

	// Fokus Kerja (Write)
	huma.Register(api, huma.Operation{
		OperationID:   "create-fokus-kerja",
		Method:        http.MethodPost,
		Path:          "/api/fokus-kerja",
		Summary:       "Tambah fokus kerja pada bidang",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Cabinet"},
	}, d.handleCreateFokusKerja)

	huma.Register(api, huma.Operation{
		OperationID: "update-fokus-kerja",
		Method:      http.MethodPatch,
		Path:        "/api/fokus-kerja/{id}",
		Summary:     "Ubah data fokus kerja",
		Tags:        []string{"Cabinet"},
	}, d.handleUpdateFokusKerja)

	huma.Register(api, huma.Operation{
		OperationID: "delete-fokus-kerja",
		Method:      http.MethodDelete,
		Path:        "/api/fokus-kerja/{id}",
		Summary:     "Hapus data fokus kerja",
		Tags:        []string{"Cabinet"},
	}, d.handleDeleteFokusKerja)

	// Program Kerja (Write)
	huma.Register(api, huma.Operation{
		OperationID:   "create-program-kerja",
		Method:        http.MethodPost,
		Path:          "/api/program-kerja",
		Summary:       "Tambah program kerja departemen",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Cabinet"},
	}, d.handleCreateProgramKerja)

	huma.Register(api, huma.Operation{
		OperationID: "update-program-kerja",
		Method:      http.MethodPatch,
		Path:        "/api/program-kerja/{id}",
		Summary:     "Ubah data program kerja",
		Tags:        []string{"Cabinet"},
	}, d.handleUpdateProgramKerja)

	huma.Register(api, huma.Operation{
		OperationID: "delete-program-kerja",
		Method:      http.MethodDelete,
		Path:        "/api/program-kerja/{id}",
		Summary:     "Hapus data program kerja",
		Tags:        []string{"Cabinet"},
	}, d.handleDeleteProgramKerja)
}
