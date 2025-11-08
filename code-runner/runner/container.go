package runner

type Settings struct {
	Image string
	Cmd   []string
}

var Containers = map[string]Settings{
	"nodejs": {
		Image: "node:23-alpine",
		Cmd:   []string{"node", "-e"},
	},
	"python": {
		Image: "python:3.12-alpine",
		Cmd:   []string{"python", "-c"},
	},
	"go": {
		Image: "golang:1.23-alpine",
		Cmd:   []string{"sh", "-c"},
	},
	"java": {
		Image: "openjdk:17-alpine",
		Cmd:   []string{"sh", "-c"},
	},
	"cpp": {
		Image: "gcc:13-alpine",
		Cmd:   []string{"sh", "-c"},
	},
	"c": {
		Image: "gcc:13-alpine",
		Cmd:   []string{"sh", "-c"},
	},
	"rust": {
		Image: "rust:1.75-alpine",
		Cmd:   []string{"sh", "-c"},
	},
}
