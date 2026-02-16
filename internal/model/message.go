package model

// Message — запись из TSV файла (сообщение устройства)
type Message struct {
	N         int     `db:"n"`
	Mqtt      string  `db:"mqtt"`
	Invid     string  `db:"invid"`
	UnitGUID  string  `db:"unit_guid"`
	MsgID     string  `db:"msg_id"`
	Text      string  `db:"text"`
	Context   string  `db:"context"`
	Class     string  `db:"class"`
	Level     int     `db:"level"`
	Area      string  `db:"area"`
	Addr      string  `db:"addr"`
	Block     string  `db:"block"`
	Type      string  `db:"type"`
	Bit       *int    `db:"bit"`
	InvertBit *int    `db:"invert_bit"`
}

const (
	TSVColN         = 0
	TSVColMqtt      = 1
	TSVColInvid     = 2
	TSVColUnitGUID  = 3
	TSVColMsgID     = 4
	TSVColText      = 5
	TSVColContext   = 6
	TSVColClass     = 7
	TSVColLevel     = 8
	TSVColArea      = 9
	TSVColAddr      = 10
	TSVColBlock     = 11
	TSVColType      = 12
	TSVColBit       = 13
	TSVColInvertBit = 14
	TSVColCount     = 15
)
