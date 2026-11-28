//go:build darwin

package statusitem

import "C"

//export desahogoStatusAction
func desahogoStatusAction(action C.int) { dispatchStatusAction(int(action)) }
