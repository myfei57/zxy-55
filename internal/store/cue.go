package store

import "strings"

func (s *Store) SaveCue(cueID string, value any) error {
	return s.SaveJSON("cues/"+cueID+".json", value)
}

func (s *Store) LoadCue(cueID string, dst any) error {
	return s.LoadJSON("cues/"+cueID+".json", dst)
}

func (s *Store) CueIDs() ([]string, error) {
	names, err := s.List("cues")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}

func (s *Store) SaveLastCue(cueID string) error {
	return s.SaveJSON("last-cue.json", map[string]string{"cue_id": cueID})
}

func (s *Store) LastCueID() (string, error) {
	var marker map[string]string
	if err := s.LoadJSON("last-cue.json", &marker); err != nil {
		return "", err
	}
	return marker["cue_id"], nil
}

func (s *Store) ClearLastCue() error {
	return s.Remove("last-cue.json")
}

func (s *Store) SaveCueJournal(entryID string, value any) error {
	return s.SaveJSON("journal/"+entryID+".json", value)
}

func (s *Store) CueJournalIDs() ([]string, error) {
	names, err := s.List("journal")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}

func (s *Store) ClearCueJournal() error {
	ids, err := s.CueJournalIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.Remove("journal/" + id + ".json"); err != nil {
			return err
		}
	}
	return nil
}
