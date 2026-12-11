package appearance

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"luckytv/backend/internal/model"

	"gorm.io/gorm"
)

func (s *Service) read() (*model.SystemSetting, Setting, error) {
	if s == nil || s.settings == nil {
		return nil, Setting{}, errors.New("外观配置尚未初始化")
	}
	setting, err := s.settings.SystemSetting(SettingKey)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, DefaultSetting(), nil
	}
	if err != nil {
		return nil, Setting{}, err
	}
	if strings.TrimSpace(setting.ValueJSON) == "" {
		return nil, Setting{}, errors.New("外观配置格式无效")
	}
	value, err := decodeSetting(setting.ValueJSON)
	if err != nil {
		return nil, Setting{}, errors.New("外观配置格式无效")
	}
	return setting, value, nil
}

func decodeSetting(raw string) (Setting, error) {
	value := DefaultSetting()
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return Setting{}, err
	}
	var probe legacyAppearanceProbe
	// Probe failures leave the stored document untouched; the value decode above
	// already rejected anything unreadable.
	_ = json.Unmarshal([]byte(raw), &probe)
	if probe.isLegacyBuiltInAppearance() {
		value = DefaultSetting()
	}
	return normalizeDocument(value), nil
}

// legacyAppearanceProbe records which fields the stored document actually set,
// so a missing field can be told apart from one holding the new default.
type legacyAppearanceProbe struct {
	BrandName                 *string                `json:"brandName"`
	BrandSlug                 *string                `json:"brandSlug"`
	AuthHeroTitle             *string                `json:"authHeroTitle"`
	AuthHeroDescription       *string                `json:"authHeroDescription"`
	LogoResourceID            *string                `json:"logoResourceId"`
	DarkLogoResourceID        *string                `json:"darkLogoResourceId"`
	LogoFrameEnabled          *bool                  `json:"logoFrameEnabled"`
	AuthVideoResourceID       *string                `json:"authVideoResourceId"`
	AuthVideoPosterResourceID *string                `json:"authVideoPosterResourceId"`
	AuthVideoAutoplay         *bool                  `json:"authVideoAutoplay"`
	SkinID                    *string                `json:"skinId"`
	SkinThemes                *[]AppearanceSkinTheme `json:"skinThemes"`
	SEOTitle                  *string                `json:"seoTitle"`
	SEODescription            *string                `json:"seoDescription"`
	SEOKeywords               *string                `json:"seoKeywords"`
	FooterCopyright           *string                `json:"footerCopyright"`
	ICPFilingEnabled          *bool                  `json:"icpFilingEnabled"`
	ICPFilingNumber           *string                `json:"icpFilingNumber"`
}

func (p legacyAppearanceProbe) isLegacyBuiltInAppearance() bool {
	return legacyValue(p.BrandName, legacyBrandName) &&
		legacyValue(p.BrandSlug, legacyBrandSlug) &&
		legacyValue(p.AuthHeroTitle, legacyHeroTitle) &&
		legacyValue(p.AuthHeroDescription, "") &&
		legacyValue(p.LogoResourceID, "") &&
		legacyValue(p.DarkLogoResourceID, "") &&
		legacyValue(p.AuthVideoResourceID, "") &&
		legacyValue(p.AuthVideoPosterResourceID, "") &&
		(p.LogoFrameEnabled == nil || *p.LogoFrameEnabled) &&
		(p.AuthVideoAutoplay == nil || *p.AuthVideoAutoplay) &&
		legacyValue(p.SkinID, legacySkinID) &&
		p.legacySkinThemes() &&
		legacyValue(p.SEOTitle, legacyBrandName) &&
		legacyValue(p.SEODescription, "") &&
		legacyValue(p.SEOKeywords, "") &&
		legacyValue(p.FooterCopyright, "") &&
		(p.ICPFilingEnabled == nil || !*p.ICPFilingEnabled) &&
		legacyValue(p.ICPFilingNumber, "")
}

func (p legacyAppearanceProbe) legacySkinThemes() bool {
	if p.SkinThemes == nil {
		return true
	}
	themes := *p.SkinThemes
	expectedIDs := strings.Split(legacySkinThemeIDs, ",")
	if len(themes) != len(expectedIDs) {
		return false
	}

	// Compare the complete normalized built-in themes. IDs alone are not
	// enough: users can keep a built-in skin ID while customizing its tokens.
	// Normalization fills fields introduced after the legacy document was
	// written, so an untouched older document still compares equal.
	normalized := NormalizeSkinThemes(themes)
	builtins := DefaultSkinThemes()
	for index, theme := range normalized {
		if strings.TrimSpace(strings.ToLower(theme.ID)) != expectedIDs[index] || !reflect.DeepEqual(theme, builtins[index]) {
			return false
		}
	}
	return true
}

func legacyValue(value *string, allowed string) bool {
	if value == nil {
		return true
	}
	return strings.TrimSpace(*value) == allowed
}

func normalizeDocument(value Setting) Setting {
	value.SchemaVersion = SchemaVersion
	value.BrandName = strings.TrimSpace(value.BrandName)
	if value.BrandName == "" {
		value.BrandName = DefaultBrandName
	}
	value.BrandSlug = strings.ToLower(strings.TrimSpace(value.BrandSlug))
	if value.BrandSlug == "" {
		value.BrandSlug = DefaultBrandSlug
	}
	value.AuthHeroTitle = normalizeCopy(value.AuthHeroTitle)
	if value.AuthHeroTitle == "" {
		value.AuthHeroTitle = DefaultHeroTitle
	}
	value.AuthHeroDescription = normalizeCopy(value.AuthHeroDescription)
	value.SkinID = strings.TrimSpace(value.SkinID)
	if value.SkinID == "" {
		value.SkinID = DefaultSkinID
	}
	if len(value.SkinThemes) == 0 {
		value.SkinThemes = DefaultSkinThemes()
	}
	value.SkinThemes = NormalizeSkinThemes(value.SkinThemes)
	value.SEOTitle = normalizeSingleLine(value.SEOTitle)
	value.SEODescription = normalizeCopy(value.SEODescription)
	value.SEOKeywords = normalizeSingleLine(value.SEOKeywords)
	value.FooterCopyright = normalizeSingleLine(value.FooterCopyright)
	value.ICPFilingNumber = normalizeSingleLine(value.ICPFilingNumber)
	return value
}

func normalizeCopy(value string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n"))
}

func normalizeSingleLine(value string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", " "), "\r", " "))
}

func resourceID(value Setting, slot string) string {
	switch slot {
	case AssetLogo:
		return value.LogoResourceID
	case AssetDarkLogo:
		return value.DarkLogoResourceID
	case AssetVideo:
		return value.AuthVideoResourceID
	case AssetPoster:
		return value.AuthVideoPosterResourceID
	default:
		return ""
	}
}

func referencedIDs(value Setting) []string {
	return []string{
		value.LogoResourceID,
		value.DarkLogoResourceID,
		value.AuthVideoResourceID,
		value.AuthVideoPosterResourceID,
	}
}
