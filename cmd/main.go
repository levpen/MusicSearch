package main

import (
	"MusicSearch/internal/yandex"
	"bufio"
	"fmt"
	"os"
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

	fmt.Println("Music Search CLI - Available commands:")
	fmt.Println("  search <query> - Search for tracks")
	fmt.Println("  liked tracks - Get liked tracks")
	fmt.Println("  like <track_id> - Like a track by ID")
	fmt.Println("  download <track_id> - Download a track by ID")
	fmt.Println("  fetch <object_type> <id1,id2,...> - Fetch objects by type and IDs (tracks, albums, artists, playlists)")
	fmt.Println("  tracks <id1,id2,...> - Fetch tracks by IDs")
	fmt.Println("  albums <id1,id2,...> - Fetch albums by IDs")
	fmt.Println("  artists <id1,id2,...> - Fetch artists by IDs")
	fmt.Println("  playlists <id1,id2,...> - Fetch playlists by IDs")
	fmt.Println("  quit - Exit the application")

	for {
		fmt.Print("\nEnter command: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" || input == "q" {
			break
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		command := parts[0]

		switch command {
		case "search":
			if len(parts) < 2 {
				fmt.Println("Usage: search <query>")
				continue
			}
			query := strings.Join(parts[1:], " ")

			// Search for tracks
			fmt.Printf("Searching for: %s\n", query)
			results, err := client.Search(query)
			if err != nil {
				fmt.Printf("Search failed: %v\n", err)
				continue
			}

			// Print results
			results.PrintTracks()

		case "liked":
			if len(parts) < 2 {
				fmt.Println("Usage: liked tracks")
				continue
			}
			subCommand := parts[1]

			if subCommand == "tracks" {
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
			} else if subCommand == "albums" {
				_, err := client.UserLikesAlbums()
				if err != nil {
					fmt.Printf("Failed to fetch liked albums: %v\n", err)
					continue
				}
			}

		case "like":
			if len(parts) < 2 {
				fmt.Println("Usage: like <track_id>")
				continue
			}

			trackID := parts[1]
			fmt.Printf("Liking track with ID: %s\n", trackID)

			// Add the track to liked tracks
			success, err := client.UserLikesTracksAdd([]string{trackID})
			if err != nil {
				fmt.Printf("Failed to like track: %v\n", err)
				continue
			}

			if success {
				fmt.Printf("Successfully liked track with ID: %s\n", trackID)
			} else {
				fmt.Printf("Failed to like track with ID: %s\n", trackID)
			}

		case "download":
			if len(parts) < 2 {
				fmt.Println("Usage: download <track_id>")
				continue
			}

			trackID := parts[1]
			// Fetch detailed track information to get the title and artist for filename
			tracks, err := client.Tracks([]string{trackID})
			if err != nil {
				fmt.Printf("Failed to fetch track details: %v\n", err)
				continue
			}

			if len(tracks) == 0 {
				fmt.Printf("No track found with ID: %s\n", trackID)
				continue
			}

			track := tracks[0]
			// Print artist names
			artistNames := make([]string, len(track.Artists))
			for i, artist := range track.Artists {
				artistNames[i] = artist.Name
			}

			filename := fmt.Sprintf("%s_%s.mp3", track.Title, strings.Join(artistNames, "_"))
			fmt.Printf("Downloading track: %s\n", filename)

			err = client.DownloadTrack(trackID, filename, "mp3", 192)
			if err != nil {
				fmt.Printf("Failed to download track: %v\n", err)
				continue
			}

			fmt.Printf("Download of track %s completed\n", trackID)

		case "fetch":
			if len(parts) < 3 {
				fmt.Println("Usage: fetch <object_type> <id1,id2,...>")
				fmt.Println("  object_type: tracks, albums, artists, playlists")
				continue
			}

			objectType := parts[1]
			objectIDs := strings.Split(parts[2], ",")

			switch objectType {
			case "tracks":
				fmt.Printf("Fetching tracks with IDs: %v\n", objectIDs)
				tracks, err := client.Tracks(objectIDs)
				if err != nil {
					fmt.Printf("Failed to fetch tracks: %v\n", err)
					continue
				}

				fmt.Printf("Found %d tracks:\n", len(tracks))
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
			case "albums":
				fmt.Printf("Fetching albums with IDs: %v\n", objectIDs)
				albums, err := client.Albums(objectIDs)
				if err != nil {
					fmt.Printf("Failed to fetch albums: %v\n", err)
					continue
				}

				fmt.Printf("Found %d albums:\n", len(albums))
				for i, album := range albums {
					fmt.Printf("%d. %s (ID: %s)\n", i+1, album.Title, album.ID)
				}
			case "artists":
				fmt.Printf("Fetching artists with IDs: %v\n", objectIDs)
				artists, err := client.Artists(objectIDs)
				if err != nil {
					fmt.Printf("Failed to fetch artists: %v\n", err)
					continue
				}

				fmt.Printf("Found %d artists:\n", len(artists))
				for i, artist := range artists {
					fmt.Printf("%d. %s (ID: %s)\n", i+1, artist.Name, artist.ID)
				}
			case "playlists":
				fmt.Printf("Fetching playlists with IDs: %v\n", objectIDs)
				// Note: The playlists method returns albums, based on the yandex.go implementation
				playlists, err := client.PlaylistsList(objectIDs)
				if err != nil {
					fmt.Printf("Failed to fetch playlists: %v\n", err)
					continue
				}

				fmt.Printf("Found %d playlists:\n", len(playlists))
				for i, playlist := range playlists {
					fmt.Printf("%d. %s (ID: %s)\n", i+1, playlist.Title, playlist.ID)
				}
			default:
				fmt.Printf("Unknown object type: %s\n", objectType)
				fmt.Println("Supported object types: tracks, albums, artists, playlists")
			}

		default:
			fmt.Printf("Unknown command: %s\n", command)
			fmt.Println("Available commands:")
			fmt.Println("  search <query> - Search for tracks")
			fmt.Println("  liked tracks - Get liked tracks")
			fmt.Println("  like <track_id> - Like a track by ID")
			fmt.Println("  download <track_id> - Download a track by ID")
			fmt.Println("  fetch <object_type> <id1,id2,...> - Fetch objects by type and IDs (tracks, albums, artists, playlists)")
			fmt.Println("  tracks <id1,id2,...> - Fetch tracks by IDs")
			fmt.Println("  albums <id1,id2,...> - Fetch albums by IDs")
			fmt.Println("  artists <id1,id2,...> - Fetch artists by IDs")
			fmt.Println("  playlists <id1,id2,...> - Fetch playlists by IDs")
			fmt.Println("  quit - Exit the application")
		}
	}
}
