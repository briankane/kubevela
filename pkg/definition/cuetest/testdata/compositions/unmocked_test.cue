import "vela/test"

"an unmocked call fails the step": test.#CompositionRun & {
	definition: "thing"
	parameter: base: "https://things.example.com"
	steps: [{expect: healthy: false}]
}
