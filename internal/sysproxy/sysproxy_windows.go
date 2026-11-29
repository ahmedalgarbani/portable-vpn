//go:build windows

package sysproxy

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const supported = true

var (
	modWininet               = windows.NewLazySystemDLL("wininet.dll")
	procInternetSetOptionW   = modWininet.NewProc("InternetSetOptionW")
	procInternetQueryOptionW = modWininet.NewProc("InternetQueryOptionW")

	modKernel32    = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalFree = modKernel32.NewProc("GlobalFree")
)

const (
	internetOptionRefresh              = 37
	internetOptionSettingsChanged      = 39
	internetOptionPerConnectionOption  = 75
	internetOptionProxySettingsChanged = 95

	perConnFlags         = 1
	perConnProxyServer   = 2
	perConnProxyBypass   = 3
	perConnAutoConfigURL = 4
	perConnFlagsUI       = 10
)

// perConnOption mirrors INTERNET_PER_CONN_OPTIONW. The union is 8 bytes and
// pointer aligned; a uint64 gives the same layout on 386, amd64 and arm64.
type perConnOption struct {
	option uint32
	value  uint64
}

// perConnOptionList mirrors INTERNET_PER_CONN_OPTION_LISTW.
type perConnOptionList struct {
	size       uint32
	connection *uint16
	count      uint32
	errorIndex uint32
	options    *perConnOption
}

func (o *perConnOption) setDWORD(v uint32)   { *(*uint32)(unsafe.Pointer(&o.value)) = v }
func (o *perConnOption) dword() uint32       { return *(*uint32)(unsafe.Pointer(&o.value)) }
func (o *perConnOption) setString(p *uint16) { *(**uint16)(unsafe.Pointer(&o.value)) = p }
func (o *perConnOption) stringPtr() *uint16  { return *(**uint16)(unsafe.Pointer(&o.value)) }
func (o *perConnOption) freeString()         { freeGlobal(o.stringPtr()) }
func (o *perConnOption) takeString() string {
	s := windows.UTF16PtrToString(o.stringPtr())
	o.freeString()
	return s
}
func freeGlobal(p *uint16) {
	if p != nil {
		procGlobalFree.Call(uintptr(unsafe.Pointer(p)))
	}
}

func query() (Settings, error) {
	if err := modWininet.Load(); err != nil {
		return Settings{}, fmt.Errorf("wininet.dll is not available: %w", err)
	}
	// INTERNET_PER_CONN_FLAGS_UI reports auto-detect correctly on Windows 7+;
	// fall back to INTERNET_PER_CONN_FLAGS on older systems.
	for _, flagsOption := range []uint32{perConnFlagsUI, perConnFlags} {
		opts := [4]perConnOption{
			{option: flagsOption},
			{option: perConnProxyServer},
			{option: perConnProxyBypass},
			{option: perConnAutoConfigURL},
		}
		list := perConnOptionList{
			count:   uint32(len(opts)),
			options: &opts[0],
		}
		list.size = uint32(unsafe.Sizeof(list))
		size := list.size
		r, _, err := procInternetQueryOptionW.Call(0, internetOptionPerConnectionOption,
			uintptr(unsafe.Pointer(&list)), uintptr(unsafe.Pointer(&size)))
		runtime.KeepAlive(&opts)
		if r == 0 {
			if flagsOption == perConnFlagsUI {
				continue
			}
			return Settings{}, fmt.Errorf("InternetQueryOption failed: %w", err)
		}
		return Settings{
			Flags:         opts[0].dword(),
			Server:        opts[1].takeString(),
			Bypass:        opts[2].takeString(),
			AutoConfigURL: opts[3].takeString(),
		}, nil
	}
	return Settings{}, fmt.Errorf("InternetQueryOption failed")
}

func apply(s Settings) error {
	if err := modWininet.Load(); err != nil {
		return fmt.Errorf("wininet.dll is not available: %w", err)
	}
	str := func(v string) *uint16 {
		if v == "" {
			return nil
		}
		p, err := windows.UTF16PtrFromString(v)
		if err != nil {
			return nil
		}
		return p
	}
	server, bypass, pac := str(s.Server), str(s.Bypass), str(s.AutoConfigURL)
	flags := s.Flags
	if flags == 0 {
		flags = FlagDirect
	}
	var opts [4]perConnOption
	opts[0].option = perConnFlags
	opts[0].setDWORD(flags)
	opts[1].option = perConnProxyServer
	opts[1].setString(server)
	opts[2].option = perConnProxyBypass
	opts[2].setString(bypass)
	opts[3].option = perConnAutoConfigURL
	opts[3].setString(pac)
	list := perConnOptionList{
		count:   uint32(len(opts)),
		options: &opts[0],
	}
	list.size = uint32(unsafe.Sizeof(list))
	r, _, err := procInternetSetOptionW.Call(0, internetOptionPerConnectionOption,
		uintptr(unsafe.Pointer(&list)), uintptr(list.size))
	runtime.KeepAlive(&opts)
	runtime.KeepAlive(server)
	runtime.KeepAlive(bypass)
	runtime.KeepAlive(pac)
	if r == 0 {
		return fmt.Errorf("InternetSetOption failed: %w", err)
	}
	// Tell running programs that the settings changed.
	procInternetSetOptionW.Call(0, internetOptionProxySettingsChanged, 0, 0)
	procInternetSetOptionW.Call(0, internetOptionSettingsChanged, 0, 0)
	procInternetSetOptionW.Call(0, internetOptionRefresh, 0, 0)
	return nil
}
