package main

import (
	"context"
	"errors"
	"sync"
	"time"

	pb "github.com/telmoDev/grpc-products/gen/products/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type productServer struct {
	pb.UnimplementedProductServiceServer
	mu       sync.RWMutex
	products map[int32]*pb.Product
	nextID   int32
	watchers []chan *pb.Product
}

func newProductServer() *productServer {
	s := &productServer{
		products: make(map[int32]*pb.Product),
		nextID:   1,
	}

	s.products[1] = &pb.Product{Id: 1, Name: "Teclado", Price: 89.99, Category: "tech"}
	s.products[2] = &pb.Product{Id: 2, Name: "Monitor 4K", Price: 450.00, Category: "tech"}
	s.products[3] = &pb.Product{Id: 3, Name: "Silla ergonómica", Price: 320.00, Category: "office"}
	s.nextID = 4
	return s
}

func (s *productServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	product, ok := s.products[req.Id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "producto %d no encontrado", req.Id)
	}

	return product, nil
}

func (s *productServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var products []*pb.Product
	for _, p := range s.products {
		if req.Category == "" || p.Category == req.Category {
			products = append(products, p)
		}
	}

	return &pb.ListProductsResponse{Products: products}, nil
}

func (s *productServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "Nombre requerido")
	}

	if req.Price <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Precio debe ser mayor a 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	product := &pb.Product{
		Id:       s.nextID,
		Name:     req.Name,
		Price:    req.Price,
		Category: req.Category,
	}

	s.products[s.nextID] = product
	s.nextID++

	for _, ch := range s.watchers {
		select {
		case ch <- product:
		default:
		}
	}

	return product, nil
}

func (s *productServer) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[req.Id]; !ok {
		return nil, status.Errorf(codes.NotFound, "producto %d no encontrado", req.Id)
	}

	delete(s.products, req.Id)

	return &pb.DeleteProductResponse{
		Success: true,
		Message: "producto eliminado",
	}, nil
}

// WatchProducts - streaming server-side
// el servidor manda un Product cada vez que se crea uno nuevo
func (s *productServer) WatchProducts(req *pb.WatchProductsRequest, stream pb.ProductService_WatchProductsServer) error {
	ch := make(chan *pb.Product, 10)

	s.mu.Lock()
	s.watchers = append(s.watchers, ch)
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		for i, w := range s.watchers {
			if w == ch {
				s.watchers = append(s.watchers[:i], s.watchers[i+1:]...)
				break
			}
		}
		s.mu.Unlock()
	}()

	for {
		select {
		case product := <-ch:
			if err := stream.Send(product); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return nil
		case <-time.After(30 * time.Second):
			return errors.New("stream timeout")
		}
	}
}
