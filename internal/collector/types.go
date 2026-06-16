package collector

import "time"

type Commit struct {
	Hash      string    `json:"hash"`
	ShortHash string    `json:"short_hash"`
	Author    string    `json:"author"`
	Email     string    `json:"email"`
	Date      time.Time `json:"date"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body,omitempty"`
}

type Tag struct {
	Name    string    `json:"name"`
	Date    time.Time `json:"date"`
	Subject string    `json:"subject,omitempty"`
}

type Branch struct {
	Name         string    `json:"name"`
	LastCommit   time.Time `json:"last_commit"`
	AheadBehind  string    `json:"ahead_behind,omitempty"`
}

type RepoContext struct {
	Name            string   `json:"name"`
	RemoteURL       string   `json:"remote_url,omitempty"`
	Description     string   `json:"description,omitempty"`
	TotalCommits    int      `json:"total_commits"`
	FirstCommit     Commit   `json:"first_commit"`
	LastCommit      Commit   `json:"last_commit"`
	TopAuthors      []string `json:"top_authors"`
	RecentCommits   []Commit `json:"recent_commits"`
	Tags            []Tag    `json:"tags"`
	Branches        []Branch `json:"branches"`
	PrimaryLanguage string   `json:"primary_language,omitempty"`
	DaysSinceLastCommit int  `json:"days_since_last_commit"`
}
