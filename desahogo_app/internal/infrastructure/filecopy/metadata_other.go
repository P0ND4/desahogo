//go:build !darwin

package filecopy

import "os"

func copyACL(string, string) error              { return nil }
func aclText(string) (string, error)            { return "", nil }
func xattrNames(string) ([]string, error)       { return nil, nil }
func xattrValue(string, string) ([]byte, error) { return nil, nil }
func setXattr(string, string, []byte) error     { return nil }
func flagsOf(os.FileInfo) uint32                { return 0 }
func setFileFlags(string, uint32) error         { return nil }
func fsTypeOf(string) string                    { return "" }
