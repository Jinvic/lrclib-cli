package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

// LrcLibResponse 表示LRCLIB API的响应结构
type LrcLibResponse struct {
	ID           int     `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

// LrcLibSearchResponse 表示搜索API的响应结构
type LrcLibSearchResponse []LrcLibResponse

const (
	baseURL = "https://lrclib.net/api"
)

// searchLyrics 搜索歌词
func searchLyrics(trackName, artistName, albumName string) ([]LrcLibResponse, error) {
	// 构建搜索URL，albumName是可选的
	params := url.Values{}
	params.Add("track_name", trackName)
	params.Add("artist_name", artistName)
	if albumName != "" {
		params.Add("album_name", albumName)
	}
	
	searchURL := fmt.Sprintf("%s/search?%s", baseURL, params.Encode())

	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var results LrcLibSearchResponse
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	return results, nil
}

// getLyricsByID 通过ID获取歌词
func getLyricsByID(id int) (*LrcLibResponse, error) {
	// ID是整数，直接格式化是安全的
	apiURL := fmt.Sprintf("%s/get/%d", baseURL, id)
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("未找到ID为 %d 的歌词", id)
		}
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result LrcLibResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	return &result, nil
}

func main() {
	// 检查命令行参数
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  Search lyrics: go run main.go search <track_name> <artist_name> [album_name]")
		fmt.Println("  Get lyrics by ID: go run main.go get <id>")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "search":
		if len(os.Args) < 4 {
			fmt.Println("Search lyrics requires at least 2 arguments: track_name and artist_name")
			os.Exit(1)
		}
		
		trackName := os.Args[2]
		artistName := os.Args[3]
		var albumName string
		if len(os.Args) > 4 {
			albumName = os.Args[4]
		}
		
		fmt.Printf("Searching: %s by %s (Album: %s)\n", trackName, artistName, albumName)
		results, err := searchLyrics(trackName, artistName, albumName)
		if err != nil {
			fmt.Printf("Search failed: %v\n", err)
			os.Exit(1)
		}
		
		if len(results) == 0 {
			fmt.Println("No lyrics found")
			return
		}
		
		fmt.Printf("Found %d result(s):\n", len(results))
		for i, result := range results {
			fmt.Printf("\n--- Result %d ---\n", i+1)
			fmt.Printf("ID: %d\n", result.ID)
			fmt.Printf("Track: %s\n", result.TrackName)
			fmt.Printf("Artist: %s\n", result.ArtistName)
			fmt.Printf("Album: %s\n", result.AlbumName)
			fmt.Printf("Duration: %.2f seconds\n", result.Duration)
			fmt.Printf("Instrumental: %t\n", result.Instrumental)
			fmt.Printf("Lyrics preview: %.100s...\n", result.PlainLyrics)
		}
		
	case "get":
		if len(os.Args) < 3 {
			fmt.Println("Getting lyrics by ID requires 1 argument: id")
			os.Exit(1)
		}
		
		id := os.Args[2]
		parsedID, err := strconv.Atoi(id)
		if err != nil {
			fmt.Printf("ID must be a number: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Getting lyrics with ID %d...\n", parsedID)
		result, err := getLyricsByID(parsedID)
		if err != nil {
			fmt.Printf("Failed to get lyrics: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Println("\n--- Lyrics Details ---")
		fmt.Printf("ID: %d\n", result.ID)
		fmt.Printf("Track: %s\n", result.TrackName)
		fmt.Printf("Artist: %s\n", result.ArtistName)
		fmt.Printf("Album: %s\n", result.AlbumName)
		fmt.Printf("Duration: %.2f seconds\n", result.Duration)
		fmt.Printf("Instrumental: %t\n", result.Instrumental)
		fmt.Println("\nSynced Lyrics:")
		fmt.Println(result.SyncedLyrics)
		fmt.Println("\nPlain Lyrics:")
		fmt.Println(result.PlainLyrics)
		
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Usage:")
		fmt.Println("  Search lyrics: go run main.go search <track_name> <artist_name> [album_name]")
		fmt.Println("  Get lyrics by ID: go run main.go get <id>")
		os.Exit(1)
	}
}