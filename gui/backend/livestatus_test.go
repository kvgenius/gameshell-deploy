package backend

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"gameshell-deploy-gui/deployconf"
	"gameshell-deploy-gui/scriptrunner"
)

func liveGameDir(t *testing.T) (opsDir, game string) {
	t.Helper()
	opsDir = t.TempDir()
	game = "track-timeline"
	if err := os.MkdirAll(gameConfigDir(opsDir, game), 0o755); err != nil {
		t.Fatal(err)
	}
	return opsDir, game
}

func upOnHolocron() holocronProbe {
	return holocronProbe{Info: scriptrunner.HolocronInfo{App: "running", Database: true, EnvFile: true, Created: "2026-12-05T18:19:38Z"}}
}

// A game set up for Digital Ocean, with no record, that is really up on the
// home server: the home server's status is used and the record is written.
func TestLiveStatusRecordsWhereTheGameReallyIs(t *testing.T) {
	opsDir, game := liveGameDir(t)
	a := New(Options{})
	conf := deployconf.DeployConf{AppName: game}

	got, err := a.liveStatus(opsDir, game, conf, scriptrunner.StatusResult{}, nil, upOnHolocron())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Holocron || !got.AppExists || !got.DropletExists {
		t.Fatalf("expected the home server's status, got %+v", got)
	}
	if rec := deployconf.ReadDeployedTo(gameConfigDir(opsDir, game)); rec != "holocron" {
		t.Fatalf("deployed-to = %q, want holocron", rec)
	}
	if len(got.Targets) != 2 || got.Targets[0].State != "down" || got.Targets[1].State != "up" {
		t.Fatalf("unexpected targets: %+v", got.Targets)
	}
}

// An existing record is never overwritten, a partial copy elsewhere is not
// enough, and an unanswered target changes nothing.
func TestLiveStatusLeavesTheRecordAlone(t *testing.T) {
	a := New(Options{})
	cases := map[string]struct {
		conf  deployconf.DeployConf
		doErr error
		hl    holocronProbe
	}{
		"record exists":    {conf: deployconf.DeployConf{AppName: "g", DeployedTo: "digitalocean"}, hl: upOnHolocron()},
		"only partial":     {conf: deployconf.DeployConf{AppName: "g"}, hl: holocronProbe{Info: scriptrunner.HolocronInfo{App: "absent", EnvFile: true}}},
		"primary unknown":  {conf: deployconf.DeployConf{AppName: "g"}, doErr: errors.New("doctl failed"), hl: upOnHolocron()},
		"home server down": {conf: deployconf.DeployConf{AppName: "g"}, hl: holocronProbe{Err: errors.New("no answer")}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			opsDir, game := liveGameDir(t)
			_, _ = a.liveStatus(opsDir, game, c.conf, scriptrunner.StatusResult{}, c.doErr, c.hl)
			if _, err := os.Stat(filepath.Join(gameConfigDir(opsDir, game), deployconf.DeployedToFile)); err == nil {
				t.Fatal("deployed-to was written")
			}
		})
	}
}

// A copy left on the other target keeps the game from being renamed or deleted.
func TestStillDeployedSeesOtherTargets(t *testing.T) {
	if stillDeployed(scriptrunner.StatusResult{}) {
		t.Fatal("nothing anywhere should not count")
	}
	s := scriptrunner.StatusResult{Targets: []scriptrunner.TargetStatus{{Target: "digitalocean", State: "down"}, {Target: "holocron", State: "partial"}}}
	if !stillDeployed(s) {
		t.Fatal("a partial copy on the home server should count")
	}
}

func TestHolocronTargetStatus(t *testing.T) {
	if got := holocronTargetStatus(scriptrunner.HolocronInfo{App: "absent"}, nil); got.State != "down" {
		t.Fatalf("got %+v", got)
	}
	if got := holocronTargetStatus(scriptrunner.HolocronInfo{App: "absent", EnvFile: true}, nil); got.State != "partial" || got.Detail != "Found: env file." {
		t.Fatalf("got %+v", got)
	}
	if got := holocronTargetStatus(scriptrunner.HolocronInfo{}, errors.New("x")); got.State != "unknown" || got.Error != "x" {
		t.Fatalf("got %+v", got)
	}
}
