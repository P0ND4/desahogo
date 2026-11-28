//go:build darwin

package macos

import "C"

//export desahogoStatusAction
func desahogoStatusAction(action C.int) { dispatchStatusAction(int(action)) }
