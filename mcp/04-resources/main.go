package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	// ------------------------------------------
	// Server setup
	// ------------------------------------------
	server := mcp.NewServer(&mcp.Implementation{Name: "resources-demo-server", Version: "1.0.0"}, nil)
	registerResources(server)

	// ------------------------------------------
	// Client setup + in-memory connection
	// ------------------------------------------
	client := mcp.NewClient(&mcp.Implementation{Name: "resources-demo-client", Version: "1.0.0"}, nil)

	t1, t2 := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		log.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		log.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	// ------------------------------------------
	// List all resources and templates
	// ------------------------------------------
	fmt.Println("=== ListResources ===")
	listRes, err := clientSession.ListResources(ctx, nil)
	if err != nil {
		log.Fatalf("ListResources: %v", err)
	}
	for _, r := range listRes.Resources {
		fmt.Printf("  [resource]  %s  —  %s\n", r.URI, r.Name)
	}

	templateRes, err := clientSession.ListResourceTemplates(ctx, nil)
	if err != nil {
		log.Fatalf("ListResourceTemplates: %v", err)
	}
	for _, t := range templateRes.ResourceTemplates {
		fmt.Printf("  [template]  %s  —  %s\n", t.URITemplate, t.Name)
	}

	// ------------------------------------------
	// Read the static resource
	// ------------------------------------------
	fmt.Println("\n=== ReadResource: config://app/settings ===")
	res1, err := clientSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "config://app/settings",
	})
	if err != nil {
		log.Fatalf("ReadResource settings: %v", err)
	}
	for _, c := range res1.Contents {
		fmt.Println(c.Text)
	}

	// ------------------------------------------
	// Read the dynamic resource template for user 1001
	// ------------------------------------------
	fmt.Println("\n=== ReadResource: db://users/1001/profile ===")
	res2, err := clientSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "db://users/1001/profile",
	})
	if err != nil {
		log.Fatalf("ReadResource profile 1001: %v", err)
	}
	for _, c := range res2.Contents {
		fmt.Println(c.Text)
	}

	// ------------------------------------------
	// Read the dynamic resource template for user 2048
	// ------------------------------------------
	fmt.Println("\n=== ReadResource: db://users/2048/profile ===")
	res3, err := clientSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "db://users/2048/profile",
	})
	if err != nil {
		log.Fatalf("ReadResource profile 2048: %v", err)
	}
	for _, c := range res3.Contents {
		fmt.Println(c.Text)
	}
}
