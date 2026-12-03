//go:build !darwin && !linux && !windows

package ide

import "context"

func systemEditors(context.Context, string) ([]Option, string) { return nil, "" }
