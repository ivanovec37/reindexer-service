package main

import (
    "log"
    "github.com/restream/reindexer/v3"
    _ "github.com/restream/reindexer/v3/bindings/cproto"
)

type TempDoc struct {
    ID string `reindex:"id,,pk"`
}

func main() {
    log.Println("Connecting to Reindexer...")
    db := reindexer.NewReindex("cproto://127.0.0.1:6534/test_db")
    if db == nil {
        log.Fatal("Failed to create Reindexer client")
    }
    defer db.Close()
    
    // Универсальная проверка: Status() возвращает структуру с полем Err
    status := db.Status()
    if status.Err != nil {
        log.Fatalf("Connection failed: %v", status.Err)
    }
    
    log.Println("Connected, creating namespace...")
    opts := reindexer.DefaultNamespaceOptions()
    if err := db.OpenNamespace("test_collection", opts, TempDoc{}); err != nil {
        log.Fatal("Namespace creation failed:", err)
    }
    
    log.Println("Inserting test document...")
    _, err := db.Insert("test_collection", &TempDoc{ID: "test"})
    if err != nil {
        log.Fatal("Insert failed:", err)
    }
    
    log.Println("✅ Test database created successfully!")
}