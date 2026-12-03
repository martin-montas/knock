package cmd

import (
	"knock/knockcrawl"
	// "nock/nockfuzz"
	"knock/knockdir"
)

var Version = "1.0.0"

type Parser interface {
	Run(version string)
}

// modules should be call here
var registry = map[string]Parser{
	"dir": &knockdir.knockDir{},
	"crawl": &knockcrawl.knockCrawl{},
	// "fuzz":  &nockfuzz.NockFuzz{},
}

func Parse(c Parser) {
	c.Run(Version)
}
