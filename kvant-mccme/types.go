package kvantmccme

// Issue represents a single issue of the Kvant journal.
type Issue struct {
	Rank   int    `json:"rank"   csv:"rank"   tsv:"rank"`
	Year   int    `json:"year"   csv:"year"   tsv:"year"`
	Number int    `json:"number" csv:"number" tsv:"number"`
	URL    string `json:"url"    csv:"url"    tsv:"url"`
}

// Article is a single article from the Kvant journal archive.
type Article struct {
	Rank   int    `json:"rank"   csv:"rank"   tsv:"rank"`
	Year   int    `json:"year"   csv:"year"   tsv:"year"`
	Issue  int    `json:"issue"  csv:"issue"  tsv:"issue"`
	Author string `json:"author" csv:"author" tsv:"author"`
	Title  string `json:"title"  csv:"title"  tsv:"title"`
	URL    string `json:"url"    csv:"url"    tsv:"url"`
}
