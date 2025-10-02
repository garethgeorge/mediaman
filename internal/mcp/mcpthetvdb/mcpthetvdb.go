package mcpthetvdb

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/garethgeorge/mediaman/pkg/thetvdb"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type DetailedMediaInfo struct {
	Type     thetvdb.SearchResult
	Series   thetvdb.Series
	Episodes []thetvdb.Episode
}

func RegisterMCP(s *server.MCPServer) {
	s.AddTool(
		mcp.NewTool("thetvdb_search_series",
			mcp.WithDescription("Search for television series using TheTVDB API. This tool will return a list of search results. You can use the 'tvdb_id' from the results to get the series details using the 'thetvdb_get_series' tool."),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Show name to search for, keep it short and simple and don't season info etc."),
			),
			mcp.WithOutputSchema[[]thetvdb.SearchResult](),
		),
		thetvdbSearchSeriesHandler,
	)

	s.AddTool(
		mcp.NewTool("thetvdb_get_episodes",
			mcp.WithDescription("Get a episodes of a TV/Anime series using TheTVDB API. This tool will return a single series based on its 'tvdb_id' (as returned by the 'thetvdb_search_series' tool)."),
			mcp.WithNumber("tvdb_id",
				mcp.Required(),
				mcp.Description("Series tvdb_id to get episodes for (as returned by the 'thetvdb_search_series' tool)."),
			),
			mcp.WithOutputSchema[DetailedMediaInfo](),
		),
		thetvdbGetDetaiedSeriesInfoHandler,
	)
}

func thetvdbSearchSeriesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("missing 'query' argument to use when searching thetvdb: %s", err.Error())), nil
	}

	client, err := thetvdb.SharedClient()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("not retryable error, couldn't get client: %s", err.Error())), nil
	}

	var results []thetvdb.SearchResult
	results, err = client.Search(query)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("not retryable error, couldn't search for query %q: %s", query, err.Error())), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Search results for query %q:\n", query))
	for i, result := range results {
		sb.WriteString(fmt.Sprintf("%d: name=%q, tvdb_id=%q, year=%q, type=%q\n", i+1, result.Name, result.TVDBID, result.Year, result.Type))
	}

	return mcp.NewToolResultStructured(results, sb.String()), nil
}

func thetvdbGetDetaiedSeriesInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := request.RequireInt("tvdb_id")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("missing 'tvdb_id' argument to use when getting series info from thetvdb: %s", err.Error())), nil
	}

	client, err := thetvdb.SharedClient()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("not retryable error, couldn't get client: %s", err.Error())), nil
	}

	series, episodes, err := client.GetMetadataAndEpisodes(fmt.Sprintf("%d", id))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("couldn't get series info for tvdb_id %d (are you sure you provided the right ID?): %s", id, err.Error())), nil
	}

	sort.Slice(episodes, func(i, j int) bool {
		return episodes[i].AbsoluteNumber < episodes[j].AbsoluteNumber
	})

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Series info for tvdb_id %d, name=%q, first_aired_year=%q\n", id, series.Name, series.Year))
	for _, episode := range episodes {
		sb.WriteString(fmt.Sprintf("- s%02de%02d: episode=%q aired_date=%q\n", episode.SeasonNumber, episode.Number, episode.Name, episode.Aired))
	}

	return mcp.NewToolResultStructured(DetailedMediaInfo{
		Type:     thetvdb.SearchResult{},
		Series:   *series,
		Episodes: episodes,
	}, sb.String()), nil
}
