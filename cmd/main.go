package main

import (
	"MusicSearch/internal/yandex"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Create Yandex Music client
	client, err := yandex.NewClient()
	if err != nil {
		fmt.Printf("Failed to create Yandex client: %v\n", err)
		return
	}

	res, err := client.UserLikesTracksAdd([]string{"26413511"})
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(res)

	for {
		fmt.Println("\nEnter search query (or 'q' to quit, 'likes' to get liked tracks): ")
		query, _ := reader.ReadString('\n')
		query = strings.TrimSpace(query)

		if query == "q" {
			break
		}

		if query == "likes" {
			// Get user's liked tracks
			fmt.Println("Fetching your liked tracks...")
			tracks, err := client.UserLikesTracks()
			if err != nil {
				fmt.Printf("Failed to fetch liked tracks: %v\n", err)
				continue
			}

			fmt.Printf("Found %d liked tracks:\n", len(tracks))
			for i, track := range tracks {
				artistNames := ""
				for j, artist := range track.Artists {
					if j > 0 {
						artistNames += ", "
					}
					artistNames += artist.Name
				}

				albumTitle := ""
				if len(track.Albums) > 0 {
					albumTitle = track.Albums[0].Title
				}

				durationSec := track.DurationMs / 1000
				minutes := durationSec / 60
				seconds := durationSec % 60

				fmt.Printf("%d. %s - %s (%s) [%d:%02d]\n",
					i+1, artistNames, track.Title, albumTitle, minutes, seconds)
			}
			continue
		}

		// Search for tracks
		fmt.Printf("Searching for: %s\n", query)
		results, err := client.Search(query)
		if err != nil {
			fmt.Printf("Search failed: %v\n", err)
			continue
		}

		// Print results
		results.PrintTracks()

		// If we have tracks, demonstrate the fetch_tracks functionality
		if len(results.Tracks.Tracks) > 0 {
			// Get the first track ID
			trackID64, err := results.Tracks.Tracks[0].ID.Int64()
			if err != nil {
				fmt.Printf("Cannot convert track id to int64: %v\n", err)
				return
			}

			// Fetch detailed track information
			trackID := strconv.FormatInt(trackID64, 10)
			fmt.Printf("\nFetching detailed information for track ID: %s\n", trackID)
			tracks, err := client.FetchTracks([]string{trackID})
			if err != nil {
				fmt.Printf("Failed to fetch track details: %v\n", err)
				continue
			}

			if len(tracks) > 0 {
				track := tracks[0]
				fmt.Printf("Detailed track info:\n")
				fmt.Printf("Title: %s\n", track.Title)
				fmt.Printf("Available: %t\n", track.Available)

				// Print artist names
				artistNames := make([]string, len(track.Artists))
				for i, artist := range track.Artists {
					artistNames[i] = artist.Name
				}
				fmt.Printf("Artists: %s\n", strings.Join(artistNames, ", "))

				// Print album titles
				albumTitles := make([]string, len(track.Albums))
				for i, album := range track.Albums {
					albumTitles[i] = album.Title
				}
				fmt.Printf("Albums: %s\n", strings.Join(albumTitles, ", "))

				// Print duration
				durationSec := track.DurationMs / 1000
				minutes := durationSec / 60
				seconds := durationSec % 60
				fmt.Printf("Duration: %d:%02d\n", minutes, seconds)

				fmt.Printf("\nDownloading track: %s_%s\n", track.Title, strings.Join(artistNames, "_"))
				err = client.DownloadTrack(trackID, fmt.Sprintf("%s_%s.mp3", track.Title, strings.Join(artistNames, "_")), "mp3", 192)
				if err != nil {
					fmt.Printf("Failed to download file: %v\n", err)
				}
				fmt.Printf("Download of track %s completed\n", trackID)

			}

		}
	}
}
