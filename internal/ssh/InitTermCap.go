//go:build !windows

package ssh

type RestoreTermCap func()
func InitTermCap() RestoreTermCap {
  return func() {
  }
}
