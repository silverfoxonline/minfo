package bdinfo

import "testing"

const testBDInfoReport = `header

[code]
DISC INFO:

Disc Title: TEST DISC

PLAYLIST REPORT:

Name: 00001.MPLS

FILES:

00001.M2TS

CHAPTERS:

1 0:00:00.000
[/code]

QUICK SUMMARY:

Disc Title: TEST DISC
Playlist: 00001.MPLS


********************
trailer`

func TestExtractQuickSummary(t *testing.T) {
	want := "QUICK SUMMARY:\n\nDisc Title: TEST DISC\nPlaylist: 00001.MPLS"
	if got := ExtractQuickSummary(testBDInfoReport); got != want {
		t.Fatalf("ExtractQuickSummary() = %q, want %q", got, want)
	}
}

func TestExtractRegularReport(t *testing.T) {
	want := "DISC INFO:\n\nDisc Title: TEST DISC\n\nPLAYLIST REPORT:\n\nName: 00001.MPLS\n\nFILES:\n\n00001.M2TS"
	if got := ExtractRegularReport(testBDInfoReport); got != want {
		t.Fatalf("ExtractRegularReport() = %q, want %q", got, want)
	}
}

func TestBuildReportOutputs(t *testing.T) {
	outputs := BuildReportOutputs(testBDInfoReport)
	if outputs.Full != testBDInfoReport {
		t.Fatal("BuildReportOutputs().Full did not preserve the original report")
	}
	if outputs.Quick != ExtractQuickSummary(testBDInfoReport) {
		t.Fatal("BuildReportOutputs().Quick did not use the quick summary")
	}
	if outputs.Regular != ExtractRegularReport(testBDInfoReport) {
		t.Fatal("BuildReportOutputs().Regular did not use the regular report")
	}
}

func TestReportExtractionFallsBackToOriginal(t *testing.T) {
	const report = "unrecognized report"
	if got := ExtractQuickSummary(report); got != report {
		t.Fatalf("ExtractQuickSummary() = %q, want original report", got)
	}
	if got := ExtractRegularReport(report); got != report {
		t.Fatalf("ExtractRegularReport() = %q, want original report", got)
	}
}
