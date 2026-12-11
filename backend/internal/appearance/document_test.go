package appearance

import (
	"encoding/json"
	"testing"
)

const legacyBuiltInDocument = `{"schemaVersion":1,"brandName":"LuckyTV","brandSlug":"luckytv","authHeroTitle":"让一个故事，\n从文字走向银幕。","logoFrameEnabled":true,"authVideoAutoplay":true,"skinId":"classic"}`

func TestDecodeSettingMigratesUntouchedLegacyDefault(t *testing.T) {
	value, err := decodeSetting(legacyBuiltInDocument)
	if err != nil {
		t.Fatal(err)
	}
	if value.SchemaVersion != SchemaVersion || value.BrandName != DefaultBrandName || value.BrandSlug != DefaultBrandSlug || value.SkinID != DefaultSkinID || value.AuthHeroTitle != DefaultHeroTitle {
		t.Fatalf("migrated value = %#v", value)
	}
	if active := activeAppearanceSkin(value.SkinThemes, value.SkinID); active.ID != DefaultSkinID {
		t.Fatalf("migrated active skin = %#v", active)
	}
}

func TestDecodeSettingKeepsCustomBrand(t *testing.T) {
	raw := `{"schemaVersion":1,"brandName":"旧品牌","brandSlug":"old-brand","skinId":"classic"}`
	value, err := decodeSetting(raw)
	if err != nil {
		t.Fatal(err)
	}
	if value.BrandName != "旧品牌" || value.BrandSlug != "old-brand" {
		t.Fatalf("custom brand = %#v", value)
	}
}

func TestDecodeSettingKeepsCustomSkin(t *testing.T) {
	raw := `{"schemaVersion":7,"brandName":"LuckyTV","brandSlug":"luckytv","skinId":"studio-indigo"}`
	value, err := decodeSetting(raw)
	if err != nil {
		t.Fatal(err)
	}
	if value.SkinID != "studio-indigo" {
		t.Fatalf("custom skin = %#v", value)
	}
}

func TestDecodeSettingKeepsCustomLogo(t *testing.T) {
	raw := `{"schemaVersion":7,"brandName":"LuckyTV","brandSlug":"luckytv","skinId":"classic","logoResourceId":"brand-logo"}`
	value, err := decodeSetting(raw)
	if err != nil {
		t.Fatal(err)
	}
	if value.BrandName != legacyBrandName || value.LogoResourceID != "brand-logo" {
		t.Fatalf("custom logo appearance = %#v", value)
	}
}

func TestDecodeSettingKeepsCustomizedBuiltInSkin(t *testing.T) {
	themes := DefaultSkinThemes()
	themes[0].Tokens.Light.Primary = "#123456"
	raw, err := json.Marshal(Setting{SchemaVersion: 7, BrandName: legacyBrandName, BrandSlug: legacyBrandSlug, SkinID: legacySkinID, SkinThemes: themes})
	if err != nil {
		t.Fatal(err)
	}
	value, err := decodeSetting(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if value.BrandName != legacyBrandName || value.SkinThemes[0].Tokens.Light.Primary != "#123456" {
		t.Fatalf("customized built-in skin = %#v", value)
	}
}

func TestDecodeSettingKeepsCustomSkinLibrary(t *testing.T) {
	themes := DefaultSkinThemes()
	custom := CloneSkin(themes[0], "my-skin", "我的皮肤", "")
	raw, err := json.Marshal(Setting{SchemaVersion: 7, BrandName: legacyBrandName, BrandSlug: legacyBrandSlug, SkinID: legacySkinID, SkinThemes: append(themes, custom)})
	if err != nil {
		t.Fatal(err)
	}
	value, err := decodeSetting(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if value.BrandName != legacyBrandName || len(value.SkinThemes) != len(themes)+1 {
		t.Fatalf("custom skin library appearance = %#v", value)
	}
}

func TestDecodeSettingKeepsCustomCopy(t *testing.T) {
	raw := `{"schemaVersion":7,"brandName":"LuckyTV","brandSlug":"luckytv","skinId":"classic","seoTitle":"LuckyTV 工作台"}`
	value, err := decodeSetting(raw)
	if err != nil {
		t.Fatal(err)
	}
	if value.BrandName != legacyBrandName || value.SEOTitle != "LuckyTV 工作台" {
		t.Fatalf("custom copy appearance = %#v", value)
	}
}
