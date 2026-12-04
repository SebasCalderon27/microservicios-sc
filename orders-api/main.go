package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	_ "modernc.org/sqlite"
)

type Order struct {
	ID      int     `json:"id" dynamodbav:"id"`
	Item    string  `json:"item" dynamodbav:"item"`
	Total   float64 `json:"total" dynamodbav:"total"`
	Status  string  `json:"status" dynamodbav:"status"`
	Created string  `json:"created" dynamodbav:"created"`
}

func main() {
	dbMode := os.Getenv("DB_MODE")
	if dbMode == "" {
		dbMode = "local"
	}
	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "orders_table"
	}

	var db *sql.DB
	var ddb *dynamodb.Client

	if dbMode == "aws" {
		cfg, _ := config.LoadDefaultConfig(context.TODO())
		ddb = dynamodb.NewFromConfig(cfg)
	} else {
		os.MkdirAll("/data", 0755)
		db, _ = sql.Open("sqlite", "/data/orders.db")
		db.Exec("CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY AUTOINCREMENT, item TEXT, total REAL, status TEXT, created TEXT)")
	}

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			if o.Status == "" {
				o.Status = "PENDIENTE"
			}
			o.Created = time.Now().Format("2006-01-02 15:04:05")

			if dbMode == "aws" {
				o.ID = int(time.Now().UnixMilli())
				av, _ := attributevalue.MarshalMap(o)
				ddb.PutItem(context.TODO(), &dynamodb.PutItemInput{TableName: &tableName, Item: av})
			} else {
				res, _ := db.Exec("INSERT INTO orders (item, total, status, created) VALUES (?,?,?,?)", o.Item, o.Total, o.Status, o.Created)
				id, _ := res.LastInsertId()
				o.ID = int(id)
			}
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(o)
		} else {
			list := []Order{}
			if dbMode == "aws" {
				out, _ := ddb.Scan(context.TODO(), &dynamodb.ScanInput{TableName: &tableName})
				attributevalue.UnmarshalListOfMaps(out.Items, &list)
			} else {
				rows, _ := db.Query("SELECT id, item, total, status, created FROM orders")
				defer rows.Close()
				for rows.Next() {
					var o Order
					rows.Scan(&o.ID, &o.Item, &o.Total, &o.Status, &o.Created)
					list = append(list, o)
				}
			}
			json.NewEncoder(w).Encode(list)
		}
	})

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		idStr := strings.TrimPrefix(r.URL.Path, "/orders/")
		switch r.Method {
		case "GET":
			var o Order
			if dbMode == "aws" {
				out, _ := ddb.GetItem(context.TODO(), &dynamodb.GetItemInput{
					TableName: &tableName,
					Key:       map[string]types.AttributeValue{"id": &types.AttributeValueMemberN{Value: idStr}},
				})
				if out.Item == nil {
					w.WriteHeader(404)
					w.Write([]byte(`{"error":"No encontrado"}`))
					return
				}
				attributevalue.UnmarshalMap(out.Item, &o)
			} else {
				err := db.QueryRow("SELECT id, item, total, status, created FROM orders WHERE id=?", idStr).Scan(&o.ID, &o.Item, &o.Total, &o.Status, &o.Created)
				if err != nil {
					w.WriteHeader(404)
					w.Write([]byte(`{"error":"No encontrado"}`))
					return
				}
			}
			json.NewEncoder(w).Encode(o)
		case "PUT":
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			if dbMode == "aws" {
				ddb.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
					TableName:                 &tableName,
					Key:                       map[string]types.AttributeValue{"id": &types.AttributeValueMemberN{Value: idStr}},
					UpdateExpression:          aws.String("SET #s = :s"),
					ExpressionAttributeNames:  map[string]string{"#s": "status"},
					ExpressionAttributeValues: map[string]types.AttributeValue{":s": &types.AttributeValueMemberS{Value: o.Status}},
				})
			} else {
				db.Exec("UPDATE orders SET status=? WHERE id=?", o.Status, idStr)
			}
			w.Write([]byte(`{"updated":true}`))
		case "DELETE":
			if dbMode == "aws" {
				idNum, _ := strconv.Atoi(idStr)
				ddb.DeleteItem(context.TODO(), &dynamodb.DeleteItemInput{
					TableName: &tableName,
					Key:       map[string]types.AttributeValue{"id": &types.AttributeValueMemberN{Value: strconv.Itoa(idNum)}},
				})
			} else {
				db.Exec("DELETE FROM orders WHERE id=?", idStr)
			}
			w.Write([]byte(`{"deleted":true}`))
		}
	})

	fmt.Printf("Orders API escuchando en puerto 8002 (Modo: %s)...\n", dbMode)
	http.ListenAndServe(":8002", nil)
}
