//go:build !windows

package apple

import (
	"context"
	"fmt"
)

func Restart(context.Context) (bool, error) { return false, fmt.Errorf("Windows だけ") }

func CloseApp(context.Context) {}
