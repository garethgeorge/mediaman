package mcpmovemedia

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/garethgeorge/mediaman/internal/fsutil"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TODO LIST
// 1. Keep a log of moved files in a database (so we don't move them again)
// 2. Add a "list_unmoved" tool to list the unmoved children of a given directory (optionally recursively).
// 3. Implement move_series and move_movie tools.
// 4. Add a list recursively tool to recursively list the contents of a folder on the filesystem (or locate it with fuzzy search).

type MoveSeriesCommand struct {
	TheTVDBSeriesID int `json:"the_tvdb_series_id"`

	From              string `json:"from"`
	SeriesLibraryPath string `json:"series_library_path"`
	SeriesName        string `json:"series_name"`
	Season            int    `json:"season_number"`
	Episode           int    `json:"episode_number"`
	EpisodeName       string `json:"episode_name"`

	ResultError   string `json:"result_error"`
	ResultSuccess string `json:"result_success"`
}

type MoveMovieCommand struct {
	From              string `json:"from"`
	MoviesLibraryPath string `json:"movies_library_path"`
	MovieName         string `json:"movie_name"`
	MovieYear         int    `json:"movie_year"`
}

func RegisterMCP(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("move_series",
			mcp.WithDescription(```
Organize a the episodes of a TV or Anime series into a directory structure. 
This tool will move the files from the 'from' directory to the 'series_library_path' directory. 

The tool accepts an array of command objects describing the moves to attempt. It will return the same array with the 'result_error' and 'result_success' fields populated.

Command fields are: 
 * 'from' - the path to the file to move.
 * 'media_library_path' - the path to the directory where media should be moved to.
 * 'series_name' - the name of the series.
 * 'season_number' - the season number of the series.
 * 'episode_number' - the episode number of the series.
 * 'episode_name' - the episode name of the series.
 * 'the_tvdb_series_id' - the TheTVDB series ID of the series.

The files will be moved into the 'media_library_path' directory into a structure like this:

media_library_path/
	series_name/
		Season 01/
			Episode 01 - Episode Name.ext
			Episode 02 - Episode Name.ext
			...
		Season 02/
			Episode 01 - Episode Name.ext
			Episode 02 - Episode Name.ext
			...
```),
			mcp.WithInputSchema[[]MoveSeriesCommand](),
			mcp.WithOutputSchema[[]MoveSeriesCommand](),
		),
		moveSeriesHandler,
	)
}

func moveSeriesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var cmd []MoveSeriesCommand
	if err := request.BindArguments(&cmd); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("non retriable error, failed to read arguments: %s", err.Error())), nil
	}

	// TODO: call thetvdb to get the series info and match the commands against actual episode metadata by fuzzy matching.

	var sb strings.Builder
	output := []MoveSeriesCommand{}

	reportError := func(c MoveSeriesCommand, err error) {
		c.ResultError = err.Error()
		output = append(output, c)
		sb.WriteString(fmt.Sprintf("from: %q, series_library_path: %q, season: %d, episode: %d, episode_name: %q | error: %s\n", c.From, c.SeriesLibraryPath, c.Season, c.Episode, c.EpisodeName, err.Error()))
	}

	for _, c := range cmd {
		if c.From == "" {
			reportError(c, fmt.Errorf("missing 'from' argument"))
			continue
		}
		if c.SeriesLibraryPath == "" {
			reportError(c, fmt.Errorf("missing 'series_library_path' argument"))
			continue
		}
		if c.SeriesName == "" {
			reportError(c, fmt.Errorf("missing 'series_name' argument"))
			continue
		}
		if c.Season == 0 {
			reportError(c, fmt.Errorf("missing 'season_number' argument"))
			continue
		}
		if c.Episode == 0 {
			reportError(c, fmt.Errorf("missing 'episode_number' argument"))
			continue
		}
		if c.EpisodeName == "" {
			reportError(c, fmt.Errorf("missing 'episode_name' argument"))
			continue
		}

		fromActually, err := fsutil.FuzzyMatchPath(c.From, 5 /* maxLevenshteinDistance */)
		if err != nil {
			reportError(c, fmt.Errorf("couldn't find 'from' argument: %s", err.Error()))
			continue
		}

		seriesLibraryPathActually, err := fsutil.FuzzyMatchPath(c.SeriesLibraryPath, 5 /* maxLevenshteinDistance */)
		if err != nil {
			reportError(c, fmt.Errorf("couldn't find 'series_library_path' argument: %s", err.Error()))
			continue
		}

		formattedTargetPath := fmt.Sprintf("%s/%s/Season %02d/%s - S%02dE%02d%s", seriesLibraryPathActually, c.SeriesName, c.Season, c.SeriesName, c.Season, c.Episode, filepath.Ext(fromActually))

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(formattedTargetPath), 0755); err != nil {
			reportError(c, fmt.Errorf("couldn't create parent directories: %s", err.Error()))
			continue
		}

		// try to hardlink the file if possible
		if err := os.Link(fromActually, formattedTargetPath); err != nil {
			reportError(c, fmt.Errorf("couldn't hardlink file: %s", err.Error()))
			continue
		}

		// if we get here, we successfully moved the file
		c.ResultSuccess = fmt.Sprintf("moved to %q successfully", formattedTargetPath)
		sb.WriteString(fmt.Sprintf("from: %q, series_library_path: %q, season: %d, episode: %d, episode_name: %q | success: moved to %q\n", c.From, c.SeriesLibraryPath, c.Season, c.Episode, c.EpisodeName, formattedTargetPath))
		output = append(output, c)
	}

	return mcp.NewToolResultStructured(output, sb.String()), nil
}
