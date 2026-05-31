// client/main.go
package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "github.com/telmoDev/grpc-products/gen/products/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// conectar al servidor
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal("Error conectando:", err)
	}
	defer conn.Close()

	client := pb.NewProductServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("\n=== GetProduct ===")
	product, err := client.GetProduct(ctx, &pb.GetProductRequest{Id: 1})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Producto: %s ($%.2f)", product.Name, product.Price)

	log.Println("\n=== ListProducts (tech) ===")
	list, err := client.ListProducts(ctx, &pb.ListProductsRequest{Category: "tech"})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range list.Products {
		log.Printf("  #%d %s - $%.2f", p.Id, p.Name, p.Price)
	}

	// --- CreateProduct ---
	log.Println("\n=== CreateProduct ===")
	nuevo, err := client.CreateProduct(ctx, &pb.CreateProductRequest{
		Name:     "Mouse inalámbrico",
		Price:    45.99,
		Category: "tech",
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Creado: #%d %s", nuevo.Id, nuevo.Name)

	log.Println("\n=== DeleteProduct ===")
	resp, err := client.DeleteProduct(ctx, &pb.DeleteProductRequest{Id: 2})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Eliminado: %s", resp.Message)

	log.Println("\n=== WatchProducts (streaming 10s) ===")
	streamCtx, streamCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer streamCancel()

	stream, err := client.WatchProducts(streamCtx, &pb.WatchProductsRequest{})
	if err != nil {
		log.Fatal(err)
	}

	// en otra goroutine, crear productos mientras el stream escucha
	go func() {
		for i := 0; i < 3; i++ {
			time.Sleep(2 * time.Second)
			client.CreateProduct(context.Background(), &pb.CreateProductRequest{
				Name:  "Producto nuevo " + string(rune('A'+i)),
				Price: float64(10 + i*5),
			})
		}
	}()

	// recibir del stream hasta que el contexto expire
	for {
		p, err := stream.Recv()
		if err == io.EOF || streamCtx.Err() != nil {
			log.Println("Stream terminado")
			break
		}
		if err != nil {
			log.Printf("Error en stream: %v", err)
			break
		}
		log.Printf("Stream → nuevo producto: %s", p.Name)
	}
}
