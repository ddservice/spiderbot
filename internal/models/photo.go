package models

import (
	"time"

	"github.com/google/uuid"
)

// PhotoCategory คือหมวดหมู่หลักของภาพ
type PhotoCategory string

const (
	CategoryCharacter PhotoCategory = "character"
	CategoryPerson    PhotoCategory = "person"
	CategoryAnimal    PhotoCategory = "animal"
	CategoryMeme      PhotoCategory = "meme"
	CategoryNews      PhotoCategory = "news"
	CategoryNature    PhotoCategory = "nature"
	CategoryInfo      PhotoCategory = "info"
	CategoryIllusion  PhotoCategory = "illusion"
	CategoryGame      PhotoCategory = "game"
	CategoryCelebrity PhotoCategory = "celebrity"
	CategoryScenery   PhotoCategory = "scenery"
	CategoryFood      PhotoCategory = "food"
	CategoryBaby      PhotoCategory = "baby"
	CategoryCouple    PhotoCategory = "couple"
	CategoryAbstract  PhotoCategory = "abstract"
)

// EmotionTag คือแท็กทางด้านอารมณ์
type EmotionTag string

const (
	EmotionCute      EmotionTag = "cute"
	EmotionLove      EmotionTag = "love"
	EmotionHappy     EmotionTag = "happy"
	EmotionSurprise  EmotionTag = "surprise"
	EmotionAwe       EmotionTag = "awe"
	EmotionWarm      EmotionTag = "warm"
	EmotionAngry     EmotionTag = "angry"
	EmotionSad       EmotionTag = "sad"
	EmotionScared    EmotionTag = "scared"
	EmotionShocked   EmotionTag = "shocked"
	EmotionCurious   EmotionTag = "curious"
	EmotionMystery   EmotionTag = "mystery"
	EmotionChallenge EmotionTag = "challenge"
)

// TargetGroup คือกลุ่มเป้าหมายของภาพ
type TargetGroup string

const (
	GroupTeens    TargetGroup = "teens"
	GroupYoung    TargetGroup = "young"
	GroupAdult    TargetGroup = "adult"
	GroupSenior   TargetGroup = "senior"
	GroupMothers  TargetGroup = "mothers"
	GroupPetLover TargetGroup = "pet_lover"
	GroupGamers   TargetGroup = "gamers"
	GroupSingles  TargetGroup = "singles"
	GroupOffice   TargetGroup = "office"
	GroupGeneral  TargetGroup = "general"
)

// Photo คือโครงสร้างข้อมูลหลักของรูปภาพในระบบ
type Photo struct {
	ID              uuid.UUID              `json:"id" db:"id"`
	NameTh          string                 `json:"name_th" db:"name_th"`
	NameEn          string                 `json:"name_en" db:"name_en"`
	PrimaryCategory PhotoCategory          `json:"primary_category" db:"primary_category"`
	Subtype         string                 `json:"sub_type" db:"sub_type"`
	EmotionTags     []string               `json:"emotion_tags" db:"emotion_tags"`   // เก็บเป็น JSON array ใน DB
	TargetGroups    []string               `json:"target_groups" db:"target_groups"` // เก็บเป็น JSON array ใน DB
	ViralScore      int                    `json:"viral_score" db:"viral_score"`
	SourceType      string                 `json:"source_type" db:"source_type"` // uploaded, generated, url
	SourceURL       string                 `json:"source_url" db:"source_url"`
	OriginalName    string                 `json:"original_name" db:"original_name"`
	FileSize        int64                  `json:"file_size" db:"file_size"`
	MimeType        string                 `json:"mime_type" db:"mime_type"`
	Width           int                    `json:"width" db:"width"`
	Height          int                    `json:"height" db:"height"`
	Thumbnails      map[string]string      `json:"thumbnails" db:"thumbnails"` // prefix/small, medium, large
	Analytics       map[string]interface{} `json:"analytics" db:"analytics"`   // JSONB
	Status          string                 `json:"status" db:"status"`
	UserID          uuid.UUID              `json:"user_id" db:"user_id"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}
