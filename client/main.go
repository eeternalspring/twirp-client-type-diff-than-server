package main

import (
	"context"
	"fmt"
	"net/http"

	"example/gen/v1/go/proto/api"
)

func main() {
	var client = api.NewAPIJSONClient("http://localhost:8080", http.DefaultClient)
	var resp *api.PostDataResponse
	var err error

	resp, err = client.PostData(context.Background(), &api.PostDataRequest{
		Data: []*api.Payload{
			{Content: "hello world"},
			{Content: "hello world"},
			{Content: "hello world"},
			{Content: "hello world"},
			{Content: "hello world"},
		},
	})

	fmt.Printf("resp: %+v\nerr: %+v\n", resp, err)
}
