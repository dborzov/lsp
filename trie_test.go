package main

import "testing"

func TestPopulateTrieSkipsHiddenFiles(t *testing.T) {
	originalTrie, originalFiles := Trie, FileList
	defer func() { Trie, FileList = originalTrie, originalFiles }()
	Trie = Node{}
	FileList = []FileInfo{{hidden: true}, {special: "Text File"}}
	populateTrie()

	regulars := Trie.GetNode("regulars")
	if len(regulars.Fls) != 0 {
		t.Error("hidden .git entry would produce an empty Regular files heading")
	}
	if got := regulars.GetNode("text").Fls; len(got) != 1 || got[0] != &FileList[1] {
		t.Errorf("text group = %v, want the visible text file", got)
	}
}
