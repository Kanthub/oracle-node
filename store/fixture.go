package store

import (
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"github.com/syndtr/goleveldb/leveldb"
)

type Stage struct {
	ID         int64  `json:"id"`
	SportID    int    `json:"sport_id"`
	LeagueID   int    `json:"league_id"`
	SeasonID   int    `json:"season_id"`
	TypeID     int    `json:"type_id"`
	Name       string `json:"name"`
	SortOrder  int    `json:"sort_order"`
	Finished   bool   `json:"finished"`
	IsCurrent  bool   `json:"is_current"`
	StartingAt string `json:"starting_at"`
	EndingAt   string `json:"ending_at"`
}

type FixtureDetail struct {
	ID                  int64   `json:"id"`
	SportID             int     `json:"sport_id"`
	LeagueID            int     `json:"league_id"`
	SeasonID            int     `json:"season_id"`
	StageID             int     `json:"stage_id"`
	GroupID             *int    `json:"group_id"`
	AggregateID         *int    `json:"aggregate_id"`
	RoundID             *int    `json:"round_id"`
	StateID             int     `json:"state_id"`
	VenueID             *int    `json:"venue_id"`
	Name                string  `json:"name"`
	StartingAt          string  `json:"starting_at"`
	ResultInfo          *string `json:"result_info"`
	Leg                 string  `json:"leg"`
	Details             *string `json:"details"`
	Length              *int    `json:"length"`
	Placeholder         bool    `json:"placeholder"`
	HasOdds             bool    `json:"has_odds"`
	HasPremiumOdds      bool    `json:"has_premium_odds"`
	StartingAtTimestamp int64   `json:"starting_at_timestamp"`
	Scores              []Score `json:"scores,omitempty"`
	Stage               *Stage  `json:"stage,omitempty"`
}

type Score struct {
	ID            int64     `json:"id"`
	FixtureID     int64     `json:"fixture_id"`
	TypeID        int       `json:"type_id"`
	ParticipantID int       `json:"participant_id"`
	Score         ScoreData `json:"score"`
	Description   string    `json:"description"`
}

type ScoreData struct {
	Goals       int    `json:"goals"`
	Participant string `json:"participant"`
}

// FixtureData 存储的比赛数据
type FixtureData struct {
	Fixture   FixtureDetail `json:"fixture"`
	Scores    []Score       `json:"scores,omitempty"`
	FetchedAt int64         `json:"fetched_at"`
}

// DateFixtureList 某一天的比赛ID列表
type DateFixtureList struct {
	Date       string  `json:"date"`
	FixtureIDs []int64 `json:"fixture_ids"`
}

// ProcessedFixture 已处理的比赛记录
type ProcessedFixture struct {
	FixtureID   int64  `json:"fixture_id"`
	Result      string `json:"result"`
	ProcessedAt int64  `json:"processed_at"`
}

func (s *Storage) StoreFixturesForDate(date string, newFixtures []FixtureDetail, fetchedAt int64) error {
	fixtureIDs := make([]int64, 0, len(newFixtures))
	for _, fixture := range newFixtures {
		if err := s.SetFixture(&fixture, fetchedAt); err != nil {
			return fmt.Errorf("failed to set fixture %d: %w", fixture.ID, err)
		}
		fixtureIDs = append(fixtureIDs, fixture.ID)
	}

	if err := s.SetDateFixtures(date, fixtureIDs); err != nil {
		return fmt.Errorf("failed to set date fixtures: %w", err)
	}

	return nil
}

// SetFixture 存储比赛数据
func (s *Storage) SetFixture(fixture *FixtureDetail, fetchedAt int64) error {
	fixtureData := FixtureData{
		Fixture:   *fixture,
		FetchedAt: fetchedAt,
	}
	bz, err := json.Marshal(fixtureData)
	if err != nil {
		return err
	}
	return s.db.Put(getFixtureKey(fixture.ID), bz, nil)
}

// GetFixture 获取比赛数据
func (s *Storage) GetFixture(fixtureID int64) (bool, *FixtureData) {
	bz, err := s.db.Get(getFixtureKey(fixtureID), nil)
	if err != nil {
		exists, fd := handleError2(FixtureData{}, err)
		if exists {
			return true, &fd
		}
		return false, nil
	}
	var fd FixtureData
	if err = json.Unmarshal(bz, &fd); err != nil {
		return false, nil
	}
	return true, &fd
}

// SetDateFixtures 存储某一天的所有比赛ID
func (s *Storage) SetDateFixtures(date string, fixtureIDs []int64) error {
	data := DateFixtureList{
		Date:       date,
		FixtureIDs: fixtureIDs,
	}
	bz, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return s.db.Put(getFixtureDateIndexKey(date), bz, nil)
}

// GetDateFixtures 获取某一天的所有比赛ID
func (s *Storage) GetDateFixtures(date string) ([]int64, error) {
	bz, err := s.db.Get(getFixtureDateIndexKey(date), nil)
	if err != nil {
		if errors.Is(err, leveldb.ErrNotFound) {
			return []int64{}, nil
		}
		return nil, err
	}
	var data DateFixtureList
	if err = json.Unmarshal(bz, &data); err != nil {
		return nil, err
	}
	return data.FixtureIDs, nil
}

// GetAllFixturesForDate 获取某一天的所有比赛数据
func (s *Storage) GetAllFixturesForDate(date string) ([]*FixtureData, error) {
	fixtureIDs, err := s.GetDateFixtures(date)
	if err != nil {
		return nil, err
	}

	fixtures := make([]*FixtureData, 0, len(fixtureIDs))
	for _, id := range fixtureIDs {
		exists, fixture := s.GetFixture(id)
		if exists {
			fixtures = append(fixtures, fixture)
		}
	}

	return fixtures, nil
}

func (s *Storage) MarkFixtureProcessed(fixtureID int64, result string, processedAt int64) error {
	data := ProcessedFixture{
		FixtureID:   fixtureID,
		Result:      result,
		ProcessedAt: processedAt,
	}
	bz, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return s.db.Put(getProcessedFixtureKey(fixtureID), bz, nil)
}

func (s *Storage) IsFixtureProcessed(fixtureID int64) (bool, *ProcessedFixture) {
	bz, err := s.db.Get(getProcessedFixtureKey(fixtureID), nil)
	if err != nil {
		exists, pf := handleError2(ProcessedFixture{}, err)
		if exists {
			return true, &pf
		}
		return false, nil
	}
	var pf ProcessedFixture
	if err = json.Unmarshal(bz, &pf); err != nil {
		return false, nil
	}
	return true, &pf
}

// UpdateFixturesForDate 更新某一天的比赛列表
func (s *Storage) UpdateFixturesForDate(date string, newFixtures []FixtureDetail, fetchedAt int64) error {
	// 存储每个比赛
	fixtureIDs := make([]int64, 0, len(newFixtures))
	for _, fixture := range newFixtures {
		if err := s.SetFixture(&fixture, fetchedAt); err != nil {
			return fmt.Errorf("failed to set fixture %d: %w", fixture.ID, err)
		}
		fixtureIDs = append(fixtureIDs, fixture.ID)
	}

	// 更新日期索引
	if err := s.SetDateFixtures(date, fixtureIDs); err != nil {
		return fmt.Errorf("failed to set date fixtures: %w", err)
	}

	return nil
}

func (f *FixtureDetail) IsFinished() bool {
	// 如果 stage 信息存在，使用 stage.finished
	if f.Stage != nil {
		return f.Stage.Finished
	}
	// 否则回退到使用 state_id (5 表示已结束)
	return f.StateID == 5
}

// GetResult 提取比赛结果信息
// 优先返回 result_info，如果没有则从 scores 中提取比分
func (f *FixtureDetail) GetResult() string {
	// 如果有 result_info，直接返回
	if f.ResultInfo != nil && *f.ResultInfo != "" {
		return *f.ResultInfo
	}

	// 从scores中提取比分 (type_id == 1525 且 description == "CURRENT")
	homeGoals := 0
	awayGoals := 0
	for _, score := range f.Scores {
		if score.TypeID == 1525 && score.Description == "CURRENT" {
			if score.Score.Participant == "home" {
				homeGoals = score.Score.Goals
			} else if score.Score.Participant == "away" {
				awayGoals = score.Score.Goals
			}
		}
	}

	// 返回比分格式
	return fmt.Sprintf("%d:%d", homeGoals, awayGoals)
}

// Serialize 序列化为JSON用于存储
func (f *FixtureDetail) Serialize() ([]byte, error) {
	return json.Marshal(f)
}
