package synthesizer

type Chapter struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

type Thread struct {
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

type Brief struct {
	ProjectIdentity string    `json:"project_identity"`
	Timeline        []Chapter `json:"timeline"`
	LastChapter     string    `json:"last_chapter"`
	OpenThreads     []Thread  `json:"open_threads"`
	NextScene       string    `json:"next_scene"`
}
