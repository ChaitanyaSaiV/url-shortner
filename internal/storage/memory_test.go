package storage

import (
	"context"
	"fmt"
	"log"
	"sync"
	"testing"
	"time"
)

func TestSaveAndGet(t *testing.T) {
	data := []struct {
		Name         string
		SaveShortURL ShortURL
		GetKey       string
		GetErr       error
		GetUrl       string
	}{
		{
			Name: "Passing Test Data",
			SaveShortURL: ShortURL{
				URL:       "example.com",
				Code:      "123.com",
				Count:     0,
				TimeStamp: time.Now(),
			},
			GetKey: "123.com",
			GetErr: nil,
			GetUrl: "example.com",
		},
		{
			Name: "Fail Test Data",
			SaveShortURL: ShortURL{
				URL:       "example.com",
				Code:      "123.com",
				Count:     0,
				TimeStamp: time.Now(),
			},
			GetKey: "124.com",
			GetErr: ErrNotFound,
			GetUrl: "",
		},
	}

	for _, tt := range data {
		t.Run(tt.Name, func(t *testing.T) {
			mockStore := NewMemoryStore()
			ctx := context.Background()
			err := mockStore.Save(ctx, &tt.SaveShortURL)
			mockStore.IncrementClicks(ctx, tt.SaveShortURL.Code)
			if err != nil {
				t.Fatal("error saving the short url")
			}
			su, err := mockStore.Get(ctx, tt.GetKey)
			if err != tt.GetErr {
				t.Fatal("error retrieving the short url")
			}

			if su.URL != tt.GetUrl {
				t.Fatal("error while retrieving the short url")
			}
		})
	}
}

func TestConcurrentSaves(t *testing.T) {
	mockStore := NewMemoryStore()
	ctx := context.Background()
	totalSaves := 100
	var wg sync.WaitGroup

	for i := 0; i < totalSaves; i++ {
		wg.Add(1)
		go func(id int) {
			err := mockStore.Save(ctx, &ShortURL{
				URL:       "123.com",
				Code:      fmt.Sprintf("%v", id),
				Count:     0,
				TimeStamp: time.Now().UTC(),
			})
			if err != nil {
				log.Fatal("error saving the url")
			}
			wg.Done()
		}(i)
	}
	wg.Wait()

	for i := 0; i < totalSaves; i++ {
		_, err := mockStore.Get(ctx, fmt.Sprintf("%v", i))
		if err != nil {
			t.Fatalf("error saving the URL")
		}
	}
}
