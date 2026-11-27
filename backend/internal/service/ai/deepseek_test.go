package ai

import "testing"

func TestDecodeLenientAcceptsWrappedLists(t *testing.T) {
	type item struct {
		TopicAr string `json:"topic_ar"`
	}
	var topics []item
	if err := decodeLenient(`[{"topic_ar":"أ","direction":"rising","score":0.8}]`, &topics); err != nil || len(topics) != 1 {
		t.Fatalf("plain list: %v %v", topics, err)
	}
	topics = nil
	if err := decodeLenient(`{"topics":[{"topic_ar":"ب","direction":"stable"}]}`, &topics); err != nil || len(topics) != 1 || topics[0].TopicAr != "ب" {
		t.Fatalf("wrapped list: %v %v", topics, err)
	}
	if err := decodeLenient(`not json`, &topics); err == nil {
		t.Fatal("garbage must fail")
	}
}
