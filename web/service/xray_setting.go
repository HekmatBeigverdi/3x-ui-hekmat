package service

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"

	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/util/common"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// XraySettingService provides business logic for Xray configuration management.
// It handles validation and storage of Xray template configurations.
type XraySettingService struct {
	SettingService
}

const (
	templateKey = "xrayTemplateConfig"
	mirrorKey   = "xrayTemplateMirror"
	previousKey = "xrayTemplatePrevious"
)

var protectedXrayKeys = []string{templateKey, mirrorKey, previousKey}
var xrayWriteLock sync.Mutex

func XrayRevision(value string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}

func putTemplate(tx *gorm.DB, key, value string) error {
	return tx.Where("key = ?", key).Assign(model.Setting{Value: value}).
		FirstOrCreate(&model.Setting{Key: key}).Error
}

// Keep a second copy even for installations upgraded from a single template.
// Only a database with no template history may use the embedded defaults.
func readXrayTemplate(tx *gorm.DB, repair bool) (string, error) {
	var rows []model.Setting
	if err := tx.Where("key IN ?", protectedXrayKeys).Find(&rows).Error; err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return xrayTemplateConfig, nil
	}
	values := make(map[string]string)
	for _, row := range rows {
		if _, exists := values[row.Key]; exists {
			return "", fmt.Errorf("duplicate Xray setting %s", row.Key)
		}
		values[row.Key] = row.Value
	}
	value := values[mirrorKey]
	if value == "" {
		value = values[templateKey]
	}
	if value == "" {
		value = values[previousKey]
	}
	if !json.Valid([]byte(value)) {
		return "", fmt.Errorf("invalid stored Xray template")
	}
	if repair {
		for _, key := range []string{templateKey, mirrorKey} {
			if values[key] != value {
				if err := putTemplate(tx, key, value); err != nil {
					return "", err
				}
			}
		}
	}
	return value, nil
}

type protectedSections struct {
	Outbounds []map[string]any
	Routing   struct{ Rules []map[string]any }
}

func checkSections(old, next string, confirmed bool) error {
	var before, after, defaults protectedSections
	if json.Unmarshal([]byte(old), &before) != nil ||
		json.Unmarshal([]byte(next), &after) != nil ||
		json.Unmarshal([]byte(xrayTemplateConfig), &defaults) != nil {
		return fmt.Errorf("invalid Xray outbounds or routing rules")
	}
	check := func(name string, a, b, d []map[string]any) error {
		if len(b) == 0 {
			return fmt.Errorf("%s cannot be empty", name)
		}
		for _, item := range b {
			if len(item) == 0 {
				return fmt.Errorf("empty entry in %s", name)
			}
		}
		if reflect.DeepEqual(a, b) {
			return nil
		}
		// A partial or reordered set of built-ins is also a reset when
		// the saved configuration contains custom entries.
		onlyDefaults := func(items []map[string]any) bool {
			for _, item := range items {
				found := false
				for _, base := range d {
					if reflect.DeepEqual(item, base) {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
			return true
		}
		if reflect.DeepEqual(b, d) || (onlyDefaults(b) && !onlyDefaults(a)) {
			return fmt.Errorf("reset of %s to defaults blocked", name)
		}
		if !confirmed && len(a) > 0 && (len(b) < len(a) || !reflect.DeepEqual(a, b[:len(a)])) {
			return fmt.Errorf("confirm changes to existing %s", name)
		}
		return nil
	}
	if err := check("outbounds", before.Outbounds, after.Outbounds, defaults.Outbounds); err != nil {
		return err
	}
	return check("routing rules", before.Routing.Rules, after.Routing.Rules, defaults.Routing.Rules)
}

func (s *XraySettingService) SaveXraySetting(next, revision string, confirmed bool) error {
	if err := s.CheckXrayConfig(next); err != nil {
		return err
	}
	xrayWriteLock.Lock()
	defer xrayWriteLock.Unlock()
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		old, err := readXrayTemplate(tx, true)
		if err != nil {
			return err
		}
		if revision != XrayRevision(old) {
			return fmt.Errorf("xray configuration changed; reload before saving")
		}
		if err := checkSections(old, next, confirmed); err != nil {
			return err
		}
		if old == next {
			return nil
		}
		if err := putTemplate(tx, previousKey, old); err != nil {
			return err
		}
		if err := putTemplate(tx, mirrorKey, next); err != nil {
			return err
		}
		return putTemplate(tx, templateKey, next)
	})
}

func checkImportedTemplate(path string) error {
	current, err := (&SettingService{}).GetXrayConfigTemplate()
	if err != nil {
		return err
	}
	db, err := gorm.Open(sqlite.Open(path+"?mode=ro"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return err
	}
	conn, err := db.DB()
	if err != nil {
		return err
	}
	defer conn.Close()
	incoming, err := readXrayTemplate(db, false)
	if err != nil {
		return err
	}
	var old, next, defaults protectedSections
	if json.Unmarshal([]byte(current), &old) != nil || json.Unmarshal([]byte(incoming), &next) != nil ||
		json.Unmarshal([]byte(xrayTemplateConfig), &defaults) != nil {
		return fmt.Errorf("invalid Xray template during import")
	}
	if (!reflect.DeepEqual(old.Outbounds, defaults.Outbounds) && !reflect.DeepEqual(old.Outbounds, next.Outbounds)) ||
		(!reflect.DeepEqual(old.Routing, defaults.Routing) && !reflect.DeepEqual(old.Routing, next.Routing)) {
		return fmt.Errorf("database import would replace protected Xray outbounds or routing rules")
	}
	return nil
}

func (s *XraySettingService) CheckXrayConfig(XrayTemplateConfig string) error {
	xrayConfig := &xray.Config{}
	err := json.Unmarshal([]byte(XrayTemplateConfig), xrayConfig)
	if err != nil {
		return common.NewError("xray template config invalid:", err)
	}
	return nil
}
