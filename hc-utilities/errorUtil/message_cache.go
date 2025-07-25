package errorutil

import (
	"log"

	"gorm.io/gorm"
)

type SysMessage struct {
	Code string `gorm:"column:mesg_code_id;primaryKey"`
	Lang string `gorm:"column:lang_code"`
	Desc string `gorm:"column:mesg_code_desc"`
}

func (SysMessage) TableName() string {
	return "sys_mesg_codes"
}

// MessageCache[code][lang] = "actual message"
var MessageCache = map[string]map[string]string{}

// Call this during app startup
func LoadMessagesToCache(db *gorm.DB) error {
	var messages []SysMessage

	if err := db.Find(&messages).Error; err != nil {
		if err != nil {
			log.Fatal(" Failed to load message cache: ", err)
		}
		return err
	}

	for _, msg := range messages {
		if _, exists := MessageCache[msg.Code]; !exists {
			MessageCache[msg.Code] = map[string]string{}
		}
		MessageCache[msg.Code][msg.Lang] = msg.Desc
	}

	log.Println("✅ sys_mesg_codes loaded into memory")
	return nil
}
