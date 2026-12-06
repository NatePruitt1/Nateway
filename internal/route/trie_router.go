package route

import (
	"github.com/valyala/fasthttp"
)

type TrieRouter struct {
	PrefixTree *Trie
}

func NewPrefixTreeRouter(epMap map[string]*Endpoint) (*TrieRouter, error) {
	trie := NewTrie()
	for k, v := range epMap {

		if err := trie.Add([]byte(k), v); err != nil {
			return nil, err
		}
	}

	return &TrieRouter{
		PrefixTree: trie,
	}, nil
}

func (tr *TrieRouter) GetEndpoint(r *fasthttp.RequestCtx) (*Endpoint, error) {
	ep := tr.PrefixTree.Find(r.URI().Path())

	if ep == nil {
		return nil, ErrNoRoute
	} else {
		return ep, nil
	}
}
