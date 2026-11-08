package tree

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gosimple/slug"
)

var reservedSlugs = map[string]bool{
	"e":        true,
	"edit":     true,
	"api":      true,
	"assets":   true,
	"branding": true,
	"index":    true,
	"users":    true,
	"user":     true,
	"login":    true,
	"history":  true,
	"settings": true,
}

// 允许中文、英文、数字、点和中划线（Slug 内部不允许空格，符合原测试预期）
var slugPattern = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9\.]+(-[\p{Han}a-zA-Z0-9\.]+)*$`)
var hanRegex = regexp.MustCompile(`\p{Han}`)

type SlugService struct {
}

func NewSlugService() *SlugService {
	return &SlugService{}
}

// GenerateUniqueChildSlug returns a slug that is both valid and unique under the given parent.
func (s *SlugService) GenerateUniqueChildSlug(parent *PageNode, currentID, desired string) string {
	slugStr := normalizeSlug(desired)
	original := slugStr
	i := 1

	for hasSlugConflict(parent, currentID, slugStr) || s.IsValidSlug(slugStr) != nil {
		slugStr = fmt.Sprintf("%s-%d", original, i)
		i++
	}

	return slugStr
}

func (s *SlugService) IsValidSlug(slugStr string) error {
	if slugStr == "" {
		return errors.New("slug must not be empty")
	}

	lowerSlug := strings.ToLower(slugStr)
	if reservedSlugs[lowerSlug] {
		return fmt.Errorf("slug '%s' is reserved", slugStr)
	}

	if !slugPattern.MatchString(slugStr) {
		return errors.New("slug must contain only letters, numbers, Chinese characters, dots and hyphens")
	}

	if strings.HasPrefix(slugStr, "-") || strings.HasSuffix(slugStr, "-") {
		return errors.New("slug must not start or end with a hyphen")
	}

	return nil
}

func (s *SlugService) GenerateValidSlug(desired string) string {
	slugStr := normalizeSlug(desired)
	if slugStr == "" {
		return ""
	}

	original := slugStr
	i := 1
	for s.IsValidSlug(slugStr) != nil {
		slugStr = fmt.Sprintf("%s-%d", original, i)
		i++
	}

	return slugStr
}

// normalizeSlug 混合策略：无中文时走 slug.Make（兼容欧文测试），有中文时保留中文不转拼音
func normalizeSlug(title string) string {
	title = strings.ReplaceAll(title, "_", "-")

	// 如果没有中文字符，直接使用原有的 slug.Make 以兼容所有英文/欧洲语言测试
	if !hanRegex.MatchString(title) {
		return slug.Make(title)
	}

	// 包含中文时：保留中文、小写字母、数字、点、中划线，空格转连字符
	var sb strings.Builder
	for _, r := range title {
		switch {
		case r >= 'A' && r <= 'Z':
			sb.WriteRune(r + 32)
		case r == ' ' || r == '\t':
			sb.WriteRune('-')
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '.' || (r >= 0x4e00 && r <= 0x9fa5):
			sb.WriteRune(r)
		}
	}

	result := sb.String()
	for strings.Contains(result, "--") {
		result = strings.ReplaceAll(result, "--", "-")
	}
	result = strings.Trim(result, " .-")
	return result
}

func hasSlugConflict(parent *PageNode, currentID string, slug string) bool {
	for _, child := range parent.Children {
		if strings.EqualFold(child.Slug, slug) && child.ID != currentID {
			return true
		}
	}
	return false
}

func (s *SlugService) NormalizePath(path string, validate bool) (string, error) {
	segments := make([]string, 0)

	for _, segment := range strings.Split(path, string("/")) {
		if segment == "" {
			continue
		}

		if validate {
			seg := normalizeSlug(segment)
			if err := s.IsValidSlug(seg); err != nil {
				return "", fmt.Errorf("segment '%s' is not a valid slug: %v", segment, err)
			}
			segment = seg
		} else {
			segment = normalizeSlug(segment)
		}
		segments = append(segments, segment)
	}
	return strings.Join(segments, string("/")), nil
}

func (s *SlugService) NormalizeFilename(filename string) string {
	ext := filepath.Ext(filename)
	base := filename[:len(filename)-len(ext)]
	return normalizeSlug(base) + ext
}

func (s *SlugService) NormalizePathToValidSlugs(value string) (string, error) {
	segments := make([]string, 0)

	for _, segment := range strings.Split(value, "/") {
		if segment == "" {
			continue
		}

		safe := s.GenerateValidSlug(segment)
		if safe == "" {
			return "", fmt.Errorf("segment '%s' is not a valid slug: slug must not be empty", segment)
		}
		segments = append(segments, safe)
	}

	return strings.Join(segments, "/"), nil
}

func (s *SlugService) NormalizeFilenameToValidSlug(filename string) (string, error) {
	ext := filepath.Ext(filename)
	base := filename[:len(filename)-len(ext)]
	safe := s.GenerateValidSlug(base)
	if safe == "" {
		return "", fmt.Errorf("filename '%s' is not a valid slug: slug must not be empty", filename)
	}
	return safe + ext, nil
}

func (s *SlugService) GenerateUniqueFilename(existing []string, desired string) string {
	ext := filepath.Ext(desired)
	base := desired[:len(desired)-len(ext)]
	slugged := normalizeSlug(base)
	name := slugged + ext
	i := 1

	conflicts := make(map[string]bool)
	for _, f := range existing {
		conflicts[f] = true
	}
	for conflicts[name] {
		name = fmt.Sprintf("%s-%d%s", slugged, i, ext)
		i++
	}

	return name
}