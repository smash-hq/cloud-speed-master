package handler

import (
	"context"

	"csm-protocol/pb"
)

// CreateBulletin 创建公告
func (s *Notify) CreateBulletin(ctx context.Context, req *pb.CreateBulletinRequest) (*pb.CreateBulletinResponse, error) {
	bulletin, err := s.bulletin.CreateBulletin(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.CreateBulletinResponse{
		Header:   newHeader(ctx),
		Bulletin: bulletin,
	}, nil
}

// UpdateBulletin 更新公告
func (s *Notify) UpdateBulletin(ctx context.Context, req *pb.UpdateBulletinRequest) (*pb.UpdateBulletinResponse, error) {
	bulletin, err := s.bulletin.UpdateBulletin(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateBulletinResponse{
		Header:   newHeader(ctx),
		Bulletin: bulletin,
	}, nil
}

// DeleteBulletin 删除公告
func (s *Notify) DeleteBulletin(ctx context.Context, req *pb.DeleteBulletinRequest) (*pb.DeleteBulletinResponse, error) {
	err := s.bulletin.DeleteBulletin(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.DeleteBulletinResponse{
		Header: newHeader(ctx),
	}, nil
}

// GetBulletin 获取公告详情
func (s *Notify) GetBulletin(ctx context.Context, req *pb.GetBulletinRequest) (*pb.GetBulletinResponse, error) {
	bulletin, err := s.bulletin.GetBulletin(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.GetBulletinResponse{
		Header:   newHeader(ctx),
		Bulletin: bulletin,
	}, nil
}

// ListBulletins 查询公告列表
func (s *Notify) ListBulletins(ctx context.Context, req *pb.ListBulletinsRequest) (*pb.ListBulletinsResponse, error) {
	bulletins, total, err := s.bulletin.ListBulletins(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListBulletinsResponse{
		Header:    newHeader(ctx),
		Bulletins: bulletins,
		Pagination: &pb.PaginationResponse{
			Total:      total,
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			TotalPages: int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize)),
		},
	}, nil
}

// GetPopupBulletin 获取弹窗公告
func (s *Notify) GetPopupBulletin(ctx context.Context, req *pb.GetPopupBulletinRequest) (*pb.GetPopupBulletinResponse, error) {
	bulletin, err := s.bulletin.GetPopupBulletin(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.GetPopupBulletinResponse{
		Header:   newHeader(ctx),
		Bulletin: bulletin,
	}, nil
}

// ListPublishedBulletins 查询已发布的公告列表（用户端接口）
func (s *Notify) ListPublishedBulletins(ctx context.Context, req *pb.ListPublishedBulletinsRequest) (*pb.ListPublishedBulletinsResponse, error) {
	bulletins, total, err := s.bulletin.ListPublishedBulletins(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListPublishedBulletinsResponse{
		Header:    newHeader(ctx),
		Bulletins: bulletins,
		Pagination: &pb.PaginationResponse{
			Total:      total,
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			TotalPages: int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize)),
		},
	}, nil
}
