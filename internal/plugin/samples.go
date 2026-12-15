package plugin

import (
	"encoding/json"
	"strings"
)

const PluginID = "longmorse-text"

type DocumentRun struct {
	Kind           string `json:"kind"`
	Text           string `json:"text,omitempty"`
	AnnotationType string `json:"annotationType,omitempty"`
	Label          string `json:"label,omitempty"`
	Playability    string `json:"playability,omitempty"`
	Prosign        string `json:"prosign,omitempty"`
	Display        string `json:"display,omitempty"`
}

type DocumentBlock struct {
	BlockID string          `json:"blockId"`
	Kind    string          `json:"kind"`
	Level   int             `json:"level,omitempty"`
	Runs    []DocumentRun   `json:"runs,omitempty"`
	Lines   [][]DocumentRun `json:"lines,omitempty"`
}

type DocumentHeader struct {
	Display         string `json:"display"`
	AnnounceInMorse string `json:"announceInMorse,omitempty"`
}

type LongMorseDocument struct {
	SchemaVersion int             `json:"schemaVersion"`
	PluginID      string          `json:"pluginId"`
	UnitID        string          `json:"unitId"`
	ParserVersion int             `json:"parserVersion"`
	Language      string          `json:"language"`
	Title         string          `json:"title"`
	Role          string          `json:"role"`
	Header        *DocumentHeader `json:"header,omitempty"`
	Blocks        []DocumentBlock `json:"blocks"`
	Warnings      []string        `json:"warnings"`
}

type sampleEntry struct {
	unitID      string
	workID      string
	workTitle   string
	groupID     string
	title       string
	subtitle    string
	language    string
	doc         LongMorseDocument
	encodedJSON []byte
	searchBlob  string
}

func buildSamples() []sampleEntry {
	docs := []struct {
		workID    string
		workTitle string
		groupID   string
		subtitle  string
		doc       LongMorseDocument
	}{
		{
			workID:    "gettysburg-address",
			workTitle: "Gettysburg Address",
			subtitle:  "Abraham Lincoln (1863) · English prose",
			doc: LongMorseDocument{
				SchemaVersion: 1,
				PluginID:      PluginID,
				UnitID:        "en/gettysburg-address",
				ParserVersion: 1,
				Language:      "en",
				Title:         "Gettysburg Address",
				Role:          "bodymatter",
				Header: &DocumentHeader{
					Display: "The Gettysburg Address — Abraham Lincoln",
				},
				Blocks: []DocumentBlock{
					{
						BlockID: "b-0001",
						Kind:    "prose",
						Runs: []DocumentRun{
							{Kind: "annotation", AnnotationType: "marker", Label: "1", Playability: "visual-only"},
							{Kind: "text", Text: "Four score and seven years ago our fathers brought forth on this continent, a new nation, conceived in Liberty, and dedicated to the proposition that all men are created equal."},
						},
					},
					{
						BlockID: "b-0002",
						Kind:    "prose",
						Runs: []DocumentRun{
							{Kind: "annotation", AnnotationType: "marker", Label: "2", Playability: "visual-only"},
							{Kind: "text", Text: "Now we are engaged in a great civil war, testing whether that nation, or any nation so conceived and so dedicated, can long endure. We are met on a great battle-field of that war. We have come to dedicate a portion of that field, as a final resting place for those who here gave their lives that that nation might live. It is altogether fitting and proper that we should do this."},
						},
					},
					{
						BlockID: "b-0003",
						Kind:    "divider",
					},
					{
						BlockID: "b-0004",
						Kind:    "prose",
						Runs: []DocumentRun{
							{Kind: "annotation", AnnotationType: "marker", Label: "3", Playability: "visual-only"},
							{Kind: "text", Text: "But, in a larger sense, we can not dedicate — we can not consecrate — we can not hallow — this ground. The brave men, living and dead, who struggled here, have consecrated it, far above our poor power to add or detract. The world will little note, nor long remember what we say here, but it can never forget what they did here. It is for us the living, rather, to be dedicated here to the unfinished work which they who fought here have thus far so nobly advanced. It is rather for us to be here dedicated to the great task remaining before us — that from these honored dead we take increased devotion to that cause for which they gave the last full measure of devotion — that we here highly resolve that these dead shall not have died in vain — that this nation, under God, shall have a new birth of freedom — and that government of the people, by the people, for the people, shall not perish from the earth."},
						},
					},
				},
				Warnings: []string{},
			},
		},
		{
			workID:    "ozymandias",
			workTitle: "Ozymandias",
			groupID:   "classic-poetry",
			subtitle:  "Percy Bysshe Shelley (1818) · Verse",
			doc: LongMorseDocument{
				SchemaVersion: 1,
				PluginID:      PluginID,
				UnitID:        "en/poetry/ozymandias",
				ParserVersion: 1,
				Language:      "en",
				Title:         "Ozymandias",
				Role:          "bodymatter",
				Header: &DocumentHeader{
					Display: "Ozymandias — Percy Bysshe Shelley",
				},
				Blocks: []DocumentBlock{
					{
						BlockID: "b-0001",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "I met a traveller from an antique land,"}},
							{{Kind: "text", Text: "Who said — \"Two vast and trunkless legs of stone"}},
							{{Kind: "text", Text: "Stand in the desert.... Near them, on the sand,"}},
							{{Kind: "text", Text: "Half sunk a shattered visage lies, whose frown,"}},
							{{Kind: "text", Text: "And wrinkled lip, and sneer of cold command,"}},
							{{Kind: "text", Text: "Tell that its sculptor well those passions read"}},
							{{Kind: "text", Text: "Which yet survive, stamped on these lifeless things,"}},
							{{Kind: "text", Text: "The hand that mocked them, and the heart that fed;"}},
							{{Kind: "text", Text: "And on the pedestal, these words appear:"}},
							{{Kind: "text", Text: "My name is Ozymandias, King of Kings;"}},
							{{Kind: "text", Text: "Look on my Works, ye Mighty, and despair!"}},
							{{Kind: "text", Text: "Nothing beside remains. Round the decay"}},
							{{Kind: "text", Text: "Of that colossal Wreck, boundless and bare"}},
							{{Kind: "text", Text: "The lone and level sands stretch far away.\""}},
						},
					},
				},
				Warnings: []string{},
			},
		},
		{
			workID:    "the-road-not-taken",
			workTitle: "The Road Not Taken",
			groupID:   "classic-poetry",
			subtitle:  "Robert Frost (1916) · Verse",
			doc: LongMorseDocument{
				SchemaVersion: 1,
				PluginID:      PluginID,
				UnitID:        "en/poetry/the-road-not-taken",
				ParserVersion: 1,
				Language:      "en",
				Title:         "The Road Not Taken",
				Role:          "bodymatter",
				Header: &DocumentHeader{
					Display: "The Road Not Taken — Robert Frost",
				},
				Blocks: []DocumentBlock{
					{
						BlockID: "b-0001",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "Two roads diverged in a yellow wood,"}},
							{{Kind: "text", Text: "And sorry I could not travel both"}},
							{{Kind: "text", Text: "And be one traveler, long I stood"}},
							{{Kind: "text", Text: "And looked down one as far as I could"}},
							{{Kind: "text", Text: "To where it bent in the undergrowth;"}},
						},
					},
					{
						BlockID: "b-0002",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "Then took the other, as just as fair,"}},
							{{Kind: "text", Text: "And having perhaps the better claim,"}},
							{{Kind: "text", Text: "Because it was grassy and wanted wear;"}},
							{{Kind: "text", Text: "Though as for that the passing there"}},
							{{Kind: "text", Text: "Had worn them really about the same,"}},
						},
					},
					{
						BlockID: "b-0003",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "And both that morning equally lay"}},
							{{Kind: "text", Text: "In leaves no step had trodden black."}},
							{{Kind: "text", Text: "Oh, I kept the first for another day!"}},
							{{Kind: "text", Text: "Yet knowing how way leads on to way,"}},
							{{Kind: "text", Text: "I doubted if I should ever come back."}},
						},
					},
					{
						BlockID: "b-0004",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "I shall be telling this with a sigh"}},
							{{Kind: "text", Text: "Somewhere ages and ages hence:"}},
							{{Kind: "text", Text: "Two roads diverged in a wood, and I —"}},
							{{Kind: "text", Text: "I took the one less traveled by,"}},
							{{Kind: "text", Text: "And that has made all the difference."}},
						},
					},
				},
				Warnings: []string{},
			},
		},
		{
			workID:    "cw-practice",
			workTitle: "CW Prosigns & Practice",
			subtitle:  "Inline CW prosign drill (<AR>, <KN>, <SK>, <AA>)",
			doc: LongMorseDocument{
				SchemaVersion: 1,
				PluginID:      PluginID,
				UnitID:        "en/cw-practice",
				ParserVersion: 1,
				Language:      "en",
				Title:         "CW Prosigns & Practice",
				Role:          "bodymatter",
				Header: &DocumentHeader{
					Display: "CW Prosigns & Practice",
				},
				Blocks: []DocumentBlock{
					{
						BlockID: "b-0001",
						Kind:    "prose",
						Runs: []DocumentRun{
							{Kind: "text", Text: "CQ CQ de W1AW K. Notice each prosign below keys without inter-character spaces."},
						},
					},
					{
						BlockID: "b-0002",
						Kind:    "prose",
						Runs: []DocumentRun{
							{Kind: "text", Text: "Message complete"},
							{Kind: "prosign", Prosign: "AR", Display: "<AR>"},
							{Kind: "text", Text: "Over to named station only"},
							{Kind: "prosign", Prosign: "KN", Display: "<KN>"},
							{Kind: "text", Text: "Wait briefly"},
							{Kind: "prosign", Prosign: "AS", Display: "<AS>"},
							{Kind: "text", Text: "End of contact"},
							{Kind: "prosign", Prosign: "SK", Display: "<SK>"},
						},
					},
				},
				Warnings: []string{},
			},
		},
		{
			workID:    "becquer-rima-53",
			workTitle: "Rima LIII",
			subtitle:  "Gustavo Adolfo Bécquer (1871) · Poesía en español",
			doc: LongMorseDocument{
				SchemaVersion: 1,
				PluginID:      PluginID,
				UnitID:        "es/becquer-rima-53",
				ParserVersion: 1,
				Language:      "es",
				Title:         "Rima LIII",
				Role:          "bodymatter",
				Header: &DocumentHeader{
					Display: "Rima LIII — Gustavo Adolfo Bécquer",
				},
				Blocks: []DocumentBlock{
					{
						BlockID: "b-0001",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "Volverán las oscuras golondrinas"}},
							{{Kind: "text", Text: "en tu balcón sus nidos a colgar,"}},
							{{Kind: "text", Text: "y otra vez con el ala a sus cristales"}},
							{{Kind: "text", Text: "jugando llamarán."}},
						},
					},
					{
						BlockID: "b-0002",
						Kind:    "poetry",
						Lines: [][]DocumentRun{
							{{Kind: "text", Text: "Pero aquellas que el vuelo refrenaban"}},
							{{Kind: "text", Text: "tu hermosura y mi dicha a contemplar,"}},
							{{Kind: "text", Text: "aquellas que aprendieron nuestros nombres..."}},
							{{Kind: "text", Text: "¡esas... no volverán!"}},
						},
					},
				},
				Warnings: []string{},
			},
		},
	}

	out := make([]sampleEntry, 0, len(docs))
	for _, item := range docs {
		raw, err := json.Marshal(item.doc)
		if err != nil {
			panic(err)
		}
		var sb strings.Builder
		sb.WriteString(strings.ToLower(item.doc.Title))
		sb.WriteByte(' ')
		sb.WriteString(strings.ToLower(item.subtitle))
		for _, blk := range item.doc.Blocks {
			for _, run := range blk.Runs {
				sb.WriteByte(' ')
				sb.WriteString(strings.ToLower(run.Text))
			}
			for _, line := range blk.Lines {
				for _, run := range line {
					sb.WriteByte(' ')
					sb.WriteString(strings.ToLower(run.Text))
				}
			}
		}
		out = append(out, sampleEntry{
			unitID:      item.doc.UnitID,
			workID:      item.workID,
			workTitle:   item.workTitle,
			groupID:     item.groupID,
			title:       item.doc.Title,
			subtitle:    item.subtitle,
			language:    item.doc.Language,
			doc:         item.doc,
			encodedJSON: raw,
			searchBlob:  sb.String(),
		})
	}
	return out
}
