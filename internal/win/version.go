// Package win 封装 Windows 平台能力
package win

import (
	"errors"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var ErrNoVersionResource = errors.New("win: 目标文件没有版本资源")

var (
	modVersionDLL               = windows.NewLazySystemDLL("version.dll")
	procGetFileVersionInfoSizeW = modVersionDLL.NewProc("GetFileVersionInfoSizeW")
	procGetFileVersionInfoW     = modVersionDLL.NewProc("GetFileVersionInfoW")
	procVerQueryValueW          = modVersionDLL.NewProc("VerQueryValueW")
)

type Version struct {
	Major uint16
	Minor uint16
	Patch uint16
	Build uint16
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func (v Version) String4() string {
	return fmt.Sprintf("%d.%d.%d.%d", v.Major, v.Minor, v.Patch, v.Build)
}

func (v Version) IsZero() bool {
	return v == Version{}
}

func newVersion(ms, ls uint32) Version {
	return Version{
		Major: uint16(ms >> 16),
		Minor: uint16(ms & 0xFFFF),
		Patch: uint16(ls >> 16),
		Build: uint16(ls & 0xFFFF),
	}
}

// vsFixedFileInfo 对应 VS_FIXEDFILEINFO，VerQueryValueW 查询 "\" 时返回。
type vsFixedFileInfo struct {
	Signature        uint32
	StrucVersion     uint32
	FileVersionMS    uint32
	FileVersionLS    uint32
	ProductVersionMS uint32
	ProductVersionLS uint32
	FileFlagsMask    uint32
	FileFlags        uint32
	FileOS           uint32
	FileType         uint32
	FileSubtype      uint32
	FileDateMS       uint32
	FileDateLS       uint32
}

// Info 的部分键名与 build/config.yml 的 info 段不同：Description 对应 FileDescription，
// Copyright 对应 LegalCopyright，ProductIdentifier 在版本资源里不存在。
type Info struct {
	CompanyName    string
	ProductName    string
	Description    string // 资源键 FileDescription
	Copyright      string // 资源键 LegalCopyright
	Comments       string
	ProductVersion string // 资源键 ProductVersion，缺失时回退为固定版本

	FileVersion         Version // 固定信息里的文件版本
	ProductVersionFixed Version // 固定信息里的产品版本
	Language            string  // 命中的语言表，如 040904b0
	Path                string  // 被读取的文件路径
}

func Load() (*Info, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("win: 获取自身 exe 路径失败: %w", err)
	}
	return LoadFrom(exe)
}

func LoadFrom(path string) (*Info, error) {
	block, err := versionBlock(path)
	if err != nil {
		return nil, err
	}

	info := &Info{Path: path}

	if ptr, length, err := queryValue(block, `\`); err == nil && length >= uint32(unsafe.Sizeof(vsFixedFileInfo{})) {
		fixed := (*vsFixedFileInfo)(ptr)
		info.FileVersion = newVersion(fixed.FileVersionMS, fixed.FileVersionLS)
		info.ProductVersionFixed = newVersion(fixed.ProductVersionMS, fixed.ProductVersionLS)
	}

	// 语言表不能硬编码：资源可能只写了 0409，系统语言是别的值时按系统语言查会全部读空。
	languages := translations(block)
	if len(languages) == 0 {
		languages = []string{"040904b0"}
	}

	for _, lang := range languages {
		prefix := `\StringFileInfo\` + lang + `\`
		read := func(key string) string {
			ptr, length, err := queryValue(block, prefix+key)
			if err != nil {
				return ""
			}
			return utf16String(ptr, length)
		}

		if info.CompanyName == "" {
			info.CompanyName = read("CompanyName")
		}
		if info.ProductName == "" {
			info.ProductName = read("ProductName")
		}
		if info.Description == "" {
			info.Description = read("FileDescription")
		}
		if info.Copyright == "" {
			info.Copyright = read("LegalCopyright")
		}
		if info.Comments == "" {
			info.Comments = read("Comments")
		}
		if info.ProductVersion == "" {
			info.ProductVersion = read("ProductVersion")
		}
		if info.Language == "" && info.ProductName != "" {
			info.Language = lang
		}
	}

	// wails3 目前不写 FileVersion 字符串，缺失时用固定版本兜底。
	if info.ProductVersion == "" && !info.ProductVersionFixed.IsZero() {
		info.ProductVersion = info.ProductVersionFixed.String()
	}
	if info.ProductVersion == "" && !info.FileVersion.IsZero() {
		info.ProductVersion = info.FileVersion.String()
	}

	return info, nil
}

func versionBlock(path string) ([]byte, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, fmt.Errorf("win: 路径无效: %w", err)
	}

	size, _, _ := procGetFileVersionInfoSizeW.Call(uintptr(unsafe.Pointer(pathPtr)), 0)
	if size == 0 {
		return nil, ErrNoVersionResource
	}

	block := make([]byte, size)
	ret, _, callErr := procGetFileVersionInfoW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		uintptr(size),
		uintptr(unsafe.Pointer(&block[0])),
	)
	if ret == 0 {
		return nil, fmt.Errorf("win: GetFileVersionInfoW 失败: %w", callError(callErr))
	}
	return block, nil
}

func queryValue(block []byte, sub string) (unsafe.Pointer, uint32, error) {
	subPtr, err := windows.UTF16PtrFromString(sub)
	if err != nil {
		return nil, 0, fmt.Errorf("win: 查询路径无效: %w", err)
	}

	var data unsafe.Pointer
	var length uint32
	ret, _, callErr := procVerQueryValueW.Call(
		uintptr(unsafe.Pointer(&block[0])),
		uintptr(unsafe.Pointer(subPtr)),
		uintptr(unsafe.Pointer(&data)),
		uintptr(unsafe.Pointer(&length)),
	)
	if ret == 0 {
		return nil, 0, fmt.Errorf("win: 查询 %q 失败: %w", sub, callError(callErr))
	}
	return data, length, nil
}

// translations 返回形如 040904b0 的语言标识。
func translations(block []byte) []string {
	ptr, length, err := queryValue(block, `\VarFileInfo\Translation`)
	if err != nil || length < 4 {
		return nil
	}

	// 每 4 字节是一对 WORD：langID + codePage
	count := int(length) / 4
	words := unsafe.Slice((*uint16)(ptr), count*2)
	languages := make([]string, 0, count)
	for i := 0; i < count; i++ {
		languages = append(languages, fmt.Sprintf("%04x%04x", words[i*2], words[i*2+1]))
	}
	return languages
}

func utf16String(ptr unsafe.Pointer, chars uint32) string {
	if ptr == nil || chars == 0 {
		return ""
	}
	buf := unsafe.Slice((*uint16)(ptr), int(chars))
	for len(buf) > 0 && buf[len(buf)-1] == 0 {
		buf = buf[:len(buf)-1]
	}
	if len(buf) == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func callError(err error) error {
	if err == nil {
		return errors.New("调用失败")
	}
	if errno, ok := err.(windows.Errno); ok && errno == 0 {
		return errors.New("调用失败")
	}
	return err
}
