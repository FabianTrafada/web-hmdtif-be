package api

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/FabianTrafada/web-hmdtif-be/internal/auth"
	"github.com/FabianTrafada/web-hmdtif-be/internal/store"
)

func requireCabinetWrite(ctx context.Context, targetDeptID *uuid.UUID) error {
	u, err := auth.MustUser(ctx)
	if err != nil {
		return huma.Error401Unauthorized("login diperlukan")
	}
	if !auth.CanWrite(u, "cabinet", targetDeptID) {
		return huma.Error403Forbidden("anda tidak memiliki izin untuk mengubah data departemen ini")
	}
	return nil
}

func mapCabinetStoreError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return huma.Error404NotFound("data tidak ditemukan")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return huma.Error400BadRequest("referensi department_id atau bidang_id tidak ditemukan")
		case "23505":
			return huma.Error409Conflict("data sudah ada (duplikat)")
		}
	}
	return huma.Error500InternalServerError("terjadi kesalahan pada server", err)
}

func parseUUIDParam(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, huma.Error400BadRequest("format id UUID tidak valid")
	}
	return id, nil
}

type UUIDPathInput struct {
	ID string `path:"id" format:"uuid" doc:"UUID resource"`
}

type DepartmentListOutput struct {
	Body Envelope[[]store.Department]
}

type CabinetOutput struct {
	Body Envelope[[]store.CabinetDepartment]
}

type DepartmentOutput struct {
	Body Envelope[store.Department]
}

type UpdateDepartmentRequest struct {
	UUIDPathInput
	Body store.UpdateDepartmentInput
}

type StaffOutput struct {
	Body Envelope[store.Staff]
}

type CreateStaffRequest struct {
	Body store.CreateStaffInput
}

type UpdateStaffRequest struct {
	UUIDPathInput
	Body store.UpdateStaffInput
}

type BidangOutput struct {
	Body Envelope[store.Bidang]
}

type CreateBidangRequest struct {
	Body store.CreateBidangInput
}

type UpdateBidangRequest struct {
	UUIDPathInput
	Body store.UpdateBidangInput
}

type FokusKerjaOutput struct {
	Body Envelope[store.FokusKerja]
}

type CreateFokusKerjaRequest struct {
	Body store.CreateFokusKerjaInput
}

type UpdateFokusKerjaRequest struct {
	UUIDPathInput
	Body store.UpdateFokusKerjaInput
}

type ProgramKerjaOutput struct {
	Body Envelope[store.ProgramKerja]
}

type CreateProgramKerjaRequest struct {
	Body store.CreateProgramKerjaInput
}

type UpdateProgramKerjaRequest struct {
	UUIDPathInput
	Body store.UpdateProgramKerjaInput
}

func (d *Deps) handleListDepartments(ctx context.Context, _ *struct{}) (*DepartmentListOutput, error) {
	items, err := store.ListDepartments(ctx, d.Pool)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &DepartmentListOutput{
		Body: Envelope[[]store.Department]{Data: items},
	}, nil
}

func (d *Deps) handleGetCabinet(ctx context.Context, _ *struct{}) (*CabinetOutput, error) {
	items, err := store.GetCabinet(ctx, d.Pool)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &CabinetOutput{
		Body: Envelope[[]store.CabinetDepartment]{Data: items},
	}, nil
}

func (d *Deps) handleUpdateDepartment(ctx context.Context, in *UpdateDepartmentRequest) (*DepartmentOutput, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}
	if err := requireCabinetWrite(ctx, &id); err != nil {
		return nil, err
	}

	updated, err := store.UpdateDepartment(ctx, d.Pool, id, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &DepartmentOutput{
		Body: Envelope[store.Department]{Data: updated},
	}, nil
}

func (d *Deps) handleDeleteDepartment(ctx context.Context, in *UUIDPathInput) (*struct{}, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}
	if err := requireCabinetWrite(ctx, nil); err != nil {
		return nil, err
	}

	if err := store.DeleteDepartment(ctx, d.Pool, id); err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return nil, nil
}

func (d *Deps) handleCreateStaff(ctx context.Context, in *CreateStaffRequest) (*StaffOutput, error) {
	if err := requireCabinetWrite(ctx, &in.Body.DepartmentID); err != nil {
		return nil, err
	}

	created, err := store.CreateStaff(ctx, d.Pool, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &StaffOutput{
		Body: Envelope[store.Staff]{Data: created},
	}, nil
}

func (d *Deps) handleUpdateStaff(ctx context.Context, in *UpdateStaffRequest) (*StaffOutput, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetStaffDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}
	if in.Body.DepartmentID != nil {
		if err := requireCabinetWrite(ctx, in.Body.DepartmentID); err != nil {
			return nil, err
		}
	}

	updated, err := store.UpdateStaff(ctx, d.Pool, id, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &StaffOutput{
		Body: Envelope[store.Staff]{Data: updated},
	}, nil
}

func (d *Deps) handleDeleteStaff(ctx context.Context, in *UUIDPathInput) (*struct{}, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetStaffDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}

	if err := store.DeleteStaff(ctx, d.Pool, id); err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return nil, nil
}

func (d *Deps) handleCreateBidang(ctx context.Context, in *CreateBidangRequest) (*BidangOutput, error) {
	if err := requireCabinetWrite(ctx, &in.Body.DepartmentID); err != nil {
		return nil, err
	}

	created, err := store.CreateBidang(ctx, d.Pool, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &BidangOutput{
		Body: Envelope[store.Bidang]{Data: created},
	}, nil
}

func (d *Deps) handleUpdateBidang(ctx context.Context, in *UpdateBidangRequest) (*BidangOutput, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetBidangDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}
	if in.Body.DepartmentID != nil {
		if err := requireCabinetWrite(ctx, in.Body.DepartmentID); err != nil {
			return nil, err
		}
	}

	updated, err := store.UpdateBidang(ctx, d.Pool, id, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &BidangOutput{
		Body: Envelope[store.Bidang]{Data: updated},
	}, nil
}

func (d *Deps) handleDeleteBidang(ctx context.Context, in *UUIDPathInput) (*struct{}, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetBidangDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}

	if err := store.DeleteBidang(ctx, d.Pool, id); err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return nil, nil
}

func (d *Deps) handleCreateFokusKerja(ctx context.Context, in *CreateFokusKerjaRequest) (*FokusKerjaOutput, error) {
	deptID, err := store.GetBidangDepartmentID(ctx, d.Pool, in.Body.BidangID)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}

	created, err := store.CreateFokusKerja(ctx, d.Pool, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &FokusKerjaOutput{
		Body: Envelope[store.FokusKerja]{Data: created},
	}, nil
}

func (d *Deps) handleUpdateFokusKerja(ctx context.Context, in *UpdateFokusKerjaRequest) (*FokusKerjaOutput, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetFokusKerjaDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}
	if in.Body.BidangID != nil {
		targetDeptID, err := store.GetBidangDepartmentID(ctx, d.Pool, *in.Body.BidangID)
		if err != nil {
			return nil, mapCabinetStoreError(err)
		}
		if err := requireCabinetWrite(ctx, &targetDeptID); err != nil {
			return nil, err
		}
	}

	updated, err := store.UpdateFokusKerja(ctx, d.Pool, id, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &FokusKerjaOutput{
		Body: Envelope[store.FokusKerja]{Data: updated},
	}, nil
}

func (d *Deps) handleDeleteFokusKerja(ctx context.Context, in *UUIDPathInput) (*struct{}, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetFokusKerjaDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}

	if err := store.DeleteFokusKerja(ctx, d.Pool, id); err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return nil, nil
}

func (d *Deps) handleCreateProgramKerja(ctx context.Context, in *CreateProgramKerjaRequest) (*ProgramKerjaOutput, error) {
	if err := requireCabinetWrite(ctx, &in.Body.DepartmentID); err != nil {
		return nil, err
	}

	created, err := store.CreateProgramKerja(ctx, d.Pool, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &ProgramKerjaOutput{
		Body: Envelope[store.ProgramKerja]{Data: created},
	}, nil
}

func (d *Deps) handleUpdateProgramKerja(ctx context.Context, in *UpdateProgramKerjaRequest) (*ProgramKerjaOutput, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetProgramKerjaDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}
	if in.Body.DepartmentID != nil {
		if err := requireCabinetWrite(ctx, in.Body.DepartmentID); err != nil {
			return nil, err
		}
	}

	updated, err := store.UpdateProgramKerja(ctx, d.Pool, id, in.Body)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return &ProgramKerjaOutput{
		Body: Envelope[store.ProgramKerja]{Data: updated},
	}, nil
}

func (d *Deps) handleDeleteProgramKerja(ctx context.Context, in *UUIDPathInput) (*struct{}, error) {
	id, err := parseUUIDParam(in.ID)
	if err != nil {
		return nil, err
	}

	deptID, err := store.GetProgramKerjaDepartmentID(ctx, d.Pool, id)
	if err != nil {
		return nil, mapCabinetStoreError(err)
	}
	if err := requireCabinetWrite(ctx, &deptID); err != nil {
		return nil, err
	}

	if err := store.DeleteProgramKerja(ctx, d.Pool, id); err != nil {
		return nil, mapCabinetStoreError(err)
	}
	return nil, nil
}
