package main

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	"github.com/golang/protobuf/proto"
	"google.golang.org/api/option"
	"kucharczyk.im/goKicker/database/bdb"
	"kucharczyk.im/goKicker/database/fdb"
)

func main() {
	ctx := context.Background()
	client, err := firestore.NewClient(ctx, "gcp-gokicker", option.WithCredentialsJSON(creds))
	if err != nil {
		log.Fatalf("Failed to connect to Firestore service: %v", err)
	}
	fDB := fdb.NewWithClient(client)
	defer fDB.Close()
	bDB, err := bdb.New("/home/kuchar/go/src/kucharczyk.im/goKicker/goKicker.db")
	if err != nil {
		log.Fatalf("Failed to connect to goKicker db: %v", err)
	}
	defer bDB.Close()
	resp, err := bDB.List(ctx, "")
	if err != nil {
		log.Fatalf("Failed to list: %v", err)
	}
	for _, r := range resp {
		fmt.Println(proto.MarshalTextString(r))
		if _, err := fDB.Add(ctx, r); err != nil {
			log.Fatalf("failed to add %q: %v", r.GetName(), err)
		}
	}
}
