package pinp

import "testing"

func fullEffectiveConfig() *EffectiveConfig {
	cfg := &EffectiveConfig{}
	cfg.Containers.Containers.NetNS = "host"
	cfg.Containers.Containers.IPCNs = "host"
	cfg.Containers.Containers.UTSNs = "host"
	cfg.Containers.Containers.CgroupNS = "host"
	cfg.Containers.Containers.PIDNS = "host"
	cfg.Containers.Containers.Cgroups = "enabled"
	cfg.Containers.Containers.LogDriver = "k8s-file"
	cfg.Containers.Engine.Runtime = "crun"
	cfg.Containers.Engine.CgroupManager = "cgroupfs"
	cfg.Containers.Engine.EventsLogger = "file"
	cfg.Storage.Storage.Driver = "overlay"
	cfg.Storage.Storage.Options.Overlay.MountProgram = "/usr/bin/fuse-overlayfs"
	return cfg
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsToken(args []string, token string) bool {
	for _, a := range args {
		if a == token {
			return true
		}
	}
	return false
}

func TestHasFlag(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		names []string
		want  bool
	}{
		{"exact-match", []string{"--network", "host"}, []string{"--network"}, true},
		{"equals-form", []string{"--network=bridge"}, []string{"--network"}, true},
		{"no-prefix-match", []string{"--network-alias", "x"}, []string{"--network"}, false},
		{"alias-match", []string{"--net", "host"}, []string{"--network", "--net"}, true},
		{"before-subcommand", []string{"--network", "bridge", "run", "img"}, []string{"--network"}, true},
		{"absent", []string{"run", "img"}, []string{"--network"}, false},
		{"value-token-not-name", []string{"host"}, []string{"--network"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HasFlag(c.args, c.names...); got != c.want {
				t.Fatalf("HasFlag(%v, %v) = %v, want %v", c.args, c.names, got, c.want)
			}
		})
	}
}

func TestConfigArgs(t *testing.T) {
	wantRun := []string{
		"--network", "host",
		"--ipc", "host",
		"--uts", "host",
		"--cgroupns", "host",
		"--pid", "host",
		"--cgroups", "enabled",
		"--log-driver", "k8s-file",
		"--runtime", "crun",
		"--cgroup-manager", "cgroupfs",
		"--events-backend", "file",
	}
	wantBuild := []string{
		"--network", "host",
		"--ipc", "host",
		"--uts", "host",
		"--cgroupns", "host",
		"--pid", "host",
		"--runtime", "crun",
		"--cgroup-manager", "cgroupfs",
		"--events-backend", "file",
	}

	if got := ConfigArgs(fullEffectiveConfig(), nil, "run"); len(got) != 0 {
		t.Fatalf("ConfigArgs(full, run) = %v, want empty", got)
	}

	if got := ConfigArgs(&EffectiveConfig{}, nil, "run"); !equalSlices(got, wantRun) {
		t.Fatalf("ConfigArgs(empty, run) = %v, want %v", got, wantRun)
	}

	if got := ConfigArgs(&EffectiveConfig{}, nil, "build"); !equalSlices(got, wantBuild) {
		t.Fatalf("ConfigArgs(empty, build) = %v, want %v", got, wantBuild)
	} else if containsToken(got, "--cgroups") || containsToken(got, "--log-driver") {
		t.Fatalf("ConfigArgs(empty, build) must not contain --cgroups or --log-driver: %v", got)
	}

	if got := ConfigArgs(&EffectiveConfig{}, nil, "build", "pidns"); containsToken(got, "--pid") {
		t.Fatalf("ConfigArgs(empty, build, skip pidns) must not inject --pid: %v", got)
	}
}
