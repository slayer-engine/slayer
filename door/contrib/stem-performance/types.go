// Package stemperformance authors shot-local facial keys and percussion events from isolated stems.
package stemperformance

type Phone struct {
	Phone         string   `json:"phone"`
	Start         float64  `json:"start"`
	End           float64  `json:"end"`
	Vowel         *bool    `json:"vowel,omitempty"`
	OnsetLogitGap *float64 `json:"onsetLogitGap,omitempty"`
}

type Word struct {
	Text   string  `json:"text"`
	Start  float64 `json:"start"`
	End    float64 `json:"end"`
	Phones []Phone `json:"phones"`
}

type Performer struct {
	ID         string `json:"id"`
	Stem       string `json:"stem"`
	Transcript []Word `json:"transcript,omitempty"`
	Lyrics     string `json:"lyrics,omitempty"`
}

type Score struct {
	SourceOffset float64     `json:"sourceOffset"`
	Duration     float64     `json:"duration"`
	Performers   []Performer `json:"performers"`
	Drums        string      `json:"drums,omitempty"`
}

type Jaw struct {
	At     float64 `json:"at"`
	Gape   float64 `json:"gape"`
	Accent float64 `json:"accent"`
	Reach  float64 `json:"reach"`
	Lift   float64 `json:"lift"`
}

type Articulation struct {
	At          float64 `json:"at"`
	State       string  `json:"state"`
	Word        *string `json:"word"`
	Phone       *string `json:"phone"`
	Voiced      bool    `json:"voiced"`
	Periodicity float64 `json:"periodicity"`
	RMSDb       float64 `json:"rmsDb"`
}

type Evidence struct {
	Path          string `json:"path"`
	MonoPcmSha256 string `json:"monoPcmSha256"`
	Method        string `json:"method,omitempty"`
}

type Track struct {
	ID           string         `json:"id"`
	Evidence     Evidence       `json:"evidence"`
	Words        []Word         `json:"words"`
	Jaw          []Jaw          `json:"jaw"`
	Articulation []Articulation `json:"articulation"`
	GateDb       float64        `json:"gateDb"`
}

type Clock struct {
	SourceOffset               float64 `json:"sourceOffset"`
	Duration                   float64 `json:"duration"`
	AnalysisRate               int     `json:"analysisRate"`
	FirstAnalysisSample        int     `json:"firstAnalysisSample"`
	EndAnalysisSampleExclusive int     `json:"endAnalysisSampleExclusive"`
}

type DrumEvidence struct {
	FrontDb      float64 `json:"frontDb"`
	PreDb        float64 `json:"preDb"`
	TailDb       float64 `json:"tailDb"`
	TailComplete bool    `json:"tailComplete"`
	PreComplete  bool    `json:"preComplete"`
	HopSeconds   float64 `json:"hopSeconds"`
}

type Event struct {
	At       float64      `json:"at"`
	SourceAt float64      `json:"sourceAt"`
	Kind     string       `json:"kind"`
	Strength float64      `json:"strength"`
	Evidence DrumEvidence `json:"evidence"`
}

type Performance struct {
	Clock      Clock     `json:"clock"`
	Performers []Track   `json:"performers"`
	Events     []Event   `json:"events"`
	Drums      *Evidence `json:"drums,omitempty"`
}
