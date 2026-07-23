package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Jmastelpur/Blog-Aggregator/internal/config"
	"github.com/Jmastelpur/Blog-Aggregator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type state struct {
	db  *database.Queries
	CFG *config.Config
}

type command struct {
	Name string
	Args []string
}

type commands struct {
	Handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, exists := c.Handlers[cmd.Name]
	if !exists {
		return fmt.Errorf("command not found: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.Handlers[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("no username provided")
	}

	user, err := s.db.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		fmt.Printf("error fetching user: %v\n", err)
		os.Exit(1)
	}
	if user == (database.User{}) {
		fmt.Printf("User '%s' does not exist. Please register first.\n", cmd.Args[0])
		os.Exit(1)
	}

	if err := s.CFG.SetUser(cmd.Args[0]); err != nil {
		return fmt.Errorf("could not set user: %w", err)
	}

	fmt.Printf("User has been set to: %s\n", cmd.Args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {

	if len(cmd.Args) == 0 {
		return fmt.Errorf("no username provided")
	}

	name := cmd.Args[0]

	existingUser, err := s.db.GetUser(context.Background(), name)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("error checking for existing user: %w", err)
	}
	if existingUser != (database.User{}) {
		fmt.Printf("User '%s' already exists. Please choose a different username.\n", name)
		os.Exit(1)
	}

	newUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error creating user: %w", err)
	}

	if err := s.CFG.SetUser(name); err != nil {
		return fmt.Errorf("could not set user in config: %w", err)
	}

	fmt.Printf("User '%s' created successfully: %+v\n", name, newUser)
	return nil
}

func handlerResetUsers(s *state, cmd command) error {
	if err := s.db.ResetUsers(context.Background()); err != nil {
		fmt.Printf("error resetting users: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("All users have been reset.")
	return nil
}

func handlerListUsers(s *state, cmd command, user database.User) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		fmt.Printf("error fetching users: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Registered Users:")
	for _, user := range users {
		if s.CFG.CurrentUserName == user {
			fmt.Printf("- %s (current)\n", user)
		} else {
			fmt.Printf("- %s\n", user)
		}
	}
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {

	request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	request.Header.Set("User-Agent", "gator")

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("error fetching feed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var feed RSSFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("error unmarshaling XML: %w", err)
	}

	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

func handlerFetchFeed(s *state, cmd command, user database.User) error {

	if len(cmd.Args) < 1 {
		fmt.Printf("Usage: agg <time_between_reqs>\n")
		os.Exit(1)
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}
	/* It should print a message like Collecting feeds every 1m0s when it starts. */
	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	scrapeFeeds(s) // Run immediately
	for range ticker.C {
		scrapeFeeds(s)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	/* It should now automatically create a feed follow record for the current user when they add a feed. */

	if len(cmd.Args) < 2 {
		fmt.Printf("Usage: agg addfeed <feed_name> <feed_url>\n")
		os.Exit(1)
	}

	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	newFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   feedName,
		Url:    feedURL,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed: %w", err)
	}

	fmt.Printf("Feed '%s' added successfully with URL '%s'\n", newFeed.Name, newFeed.Url)

	// Automatically create a feed follow record for the current user
	follow, err := s.db.CreatedFeedFollow(context.Background(), database.CreatedFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    newFeed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %w", err)
	}

	for _, f := range follow {
		fmt.Printf("User '%s' is now following feed '%s'\n", f.UserName, f.FeedName)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	/* It takes a single url argument and creates a new feed follow record for the current user.
	It should print the name of the feed and the current user once the record is created (which the query we just made should support). You'll need a query to look up feeds by URL. */

	if len(cmd.Args) < 2 {
		fmt.Printf("Usage: agg follow <feed_url>\n")
		os.Exit(1)
	}

	feedURL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("error fetching feed by URL: %w", err)
	}
	if feed == (database.Feed{}) {
		return fmt.Errorf("feed with URL '%s' does not exist. Please add it first.\n", feedURL)
	}

	follow, err := s.db.CreatedFeedFollow(context.Background(), database.CreatedFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %w", err)
	}

	for _, f := range follow {
		fmt.Printf("User '%s' is now following feed '%s'\n", f.UserName, f.FeedName)
	}
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	/*  It should print all the names of the feeds the current user is following. This includes feeds the user has added. */

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error fetching feed follows for user: %w", err)
	}

	fmt.Printf("Feeds followed by '%s':\n", user.Name)
	for _, follow := range follows {
		fmt.Printf("- %s\n", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	/* accepts a feed's URL as an argument and unfollows it for the current user */
	if len(cmd.Args) < 1 {
		fmt.Printf("Usage: agg unfollow <feed_url>\n")
		os.Exit(1)
	}

	feedURL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("error fetching feed by URL: %w", err)
	}
	if feed == (database.Feed{}) {
		return fmt.Errorf("feed with URL '%s' does not exist.\n", feedURL)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error deleting feed follow: %w", err)
	}

	fmt.Printf("User '%s' has unfollowed feed '%s'\n", user.Name, feed.Name)
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	/* It should take an optional "limit" parameter. If it's not provided, default the limit to 2. Print the posts in the terminal. */

	limit := 2
	if len(cmd.Args) > 0 {
		if l, err := strconv.Atoi(cmd.Args[0]); err == nil {
			limit = l
		}
	}

	posts, err := s.db.GetAllPostsForUser(context.Background(), database.GetAllPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("error fetching posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)
		fmt.Printf("Summary: %s\n", post.Summary.String)
		fmt.Printf("Published At: %s\n", post.PublishedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}

	return nil
}

var pubDateLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	time.RFC822Z,
	time.RFC822,
	time.RFC3339,
	"2006-01-02T15:04:05Z07:00",
	"Mon, 2 Jan 2006 15:04:05 -0700",
}

func parsePubDate(pubDate string) (time.Time, error) {
	for _, layout := range pubDateLayouts {
		if t, err := time.Parse(layout, pubDate); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized published date format: %q", pubDate)
}

func scrapeFeeds(s *state) {
	/* Update your scraper to save posts. Instead of printing out the titles of the posts, save them to the database!
	If you encounter an error where the post with that URL already exists, just ignore it. That will happen a lot.
	If it's a different error, you should probably log it.
	Make sure that you're parsing the "published at" time properly from the feeds. Sometimes they might be in a different format than you expect, so you might need to handle that.
	You may have to manually convert the data into database/sql types.
	Nullable SQL columns generate database/sql nullable types in sqlc, like sql.NullString and sql.NullTime.
	Parse published_at into a sql.NullTime. If parsing fails, leave it invalid instead of crashing the scraper.*/

	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		fmt.Printf("error fetching next feed to scrape: %v\n", err)
		return
	}

	if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		fmt.Printf("error marking feed '%s' as fetched: %v\n", feed.Name, err)
		return
	}

	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		fmt.Printf("error fetching feed '%s': %v\n", feed.Name, err)
		return
	}

	for _, item := range rssFeed.Channel.Item {
		// published_at is NOT NULL in this schema, so a parse failure falls
		// back to the zero time rather than crashing the scraper.
		publishedAt, err := parsePubDate(item.PubDate)
		if err != nil {
			fmt.Printf("error parsing published date for post '%s': %v\n", item.Title, err)
		}

		summary := sql.NullString{}
		if item.Description != "" {
			summary = sql.NullString{String: item.Description, Valid: true}
		}

		_, err = s.db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Summary:     summary,
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		})
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				continue
			}
			fmt.Printf("error saving post '%s': %v\n", item.Title, err)
		}
	}
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.CFG.CurrentUserName)
		if err != nil {
			return fmt.Errorf("error fetching current user: %w", err)
		}
		if currentUser == (database.User{}) {
			return fmt.Errorf("current user '%s' does not exist", s.CFG.CurrentUserName)
		}
		return handler(s, cmd, currentUser)
	}
}

func main() {

	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	dbQueries := database.New(db)

	s := &state{db: dbQueries, CFG: &cfg}
	cmds := &commands{Handlers: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerResetUsers)
	cmds.register("users", middlewareLoggedIn(handlerListUsers))
	cmds.register("agg", middlewareLoggedIn(handlerFetchFeed))
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	args := os.Args
	if len(args) < 2 {
		fmt.Println("No command provided")
		os.Exit(1)
	}

	cmdName := args[1]
	cmdArgs := args[2:]
	cmd := command{Name: cmdName, Args: cmdArgs}
	if err := cmds.run(s, cmd); err != nil {
		fmt.Printf("Error running command: %v\n", err)
	}

}
