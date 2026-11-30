package webui_test

import "testing"

func TestReaderHeadingTOCFallback(t *testing.T) {
	runNodeTests(t, "readertocheadings.test.mjs")
}
