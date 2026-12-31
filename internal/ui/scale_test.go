package ui

import (
	"math"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/fmidev/kubetin/internal/cluster"
	"github.com/fmidev/kubetin/internal/model"
)

func TestScaleConfirmReplicaRange(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int32 // -1 means no dispatch
	}{
		{"0", 0},
		{"7", 7},
		{"0007", 7},
		{"2147483647", math.MaxInt32},
		{"2147483648", -1},
		{"4294967296", -1},
		{"4294967299", -1},
		{"-1", -1},
		{"", -1},
		{"3", -1},
	} {
		t.Run("replicas="+tc.input, func(t *testing.T) {
			m := New("alpha", model.NewStore(), []string{"alpha"})
			next, _ := m.openScaleConfirm(cluster.DescribeRef{Kind: "Deployment", Namespace: "default", Name: "api"})
			m = next.(Model)
			defer m.scaleConfirm.request.stop()
			m.scaleConfirm.current = 3
			m.scaleConfirm.typed = tc.input
			var calls []int32
			m.OnScale = func(_ string, _ cluster.DescribeRef, replicas int32) tea.Msg {
				calls = append(calls, replicas)
				return nil
			}

			next, cmd := m.handleScaleConfirmKey(tea.KeyMsg{Type: tea.KeyEnter})
			m = next.(Model)
			if cmd != nil {
				cmd()
			}
			if tc.want < 0 {
				if tc.input != "3" && m.scaleConfirm.errMsg == "already at this size" {
					t.Fatal("compared an invalid count with the current size")
				}
				if cmd != nil || m.scaleConfirm.pending || len(calls) != 0 || m.scaleConfirm.errMsg == "" {
					t.Fatalf("expected validation error without dispatch, got calls %v, error %q", calls, m.scaleConfirm.errMsg)
				}
				return
			}
			if !m.scaleConfirm.pending || len(calls) != 1 || calls[0] != tc.want {
				t.Fatalf("expected one call with %d, got %v", tc.want, calls)
			}
			display := strconv.Itoa(int(calls[0]))
			if m.scaleConfirm.typed != display || !strings.Contains(m.renderScaleConfirm(100, 30), display) {
				t.Fatalf("displayed %q, submitted %s", m.scaleConfirm.typed, display)
			}
		})
	}
}
