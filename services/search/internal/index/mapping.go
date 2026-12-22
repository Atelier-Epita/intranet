package index

import "encoding/json"

// Analysis: "folded" (lowercase + ASCII folding + French elision) for exact words and prefixes,
// "french_folded" (adds French stop words and light stemming), "edge" (index-time edge n-grams
// for search-as-you-type on titles and keywords).
const analysis = `{
  "filter": {
    "fr_elision": {"type": "elision", "articles_case": true,
      "articles": ["l", "m", "t", "qu", "n", "s", "j", "d", "c", "jusqu", "quoiqu", "lorsqu", "puisqu"]},
    "fr_stop": {"type": "stop", "stopwords": "_french_"},
    "fr_stemmer": {"type": "stemmer", "language": "light_french"},
    "edge_2_20": {"type": "edge_ngram", "min_gram": 2, "max_gram": 20}
  },
  "analyzer": {
    "folded": {"tokenizer": "standard", "filter": ["fr_elision", "lowercase", "asciifolding"]},
    "french_folded": {"tokenizer": "standard", "filter": ["fr_elision", "lowercase", "fr_stop", "asciifolding", "fr_stemmer"]},
    "edge": {"tokenizer": "standard", "filter": ["fr_elision", "lowercase", "asciifolding", "edge_2_20"]}
  },
  "normalizer": {
    "folded": {"type": "custom", "filter": ["lowercase", "asciifolding"]}
  }
}`

const mappings = `{
  "dynamic": false,
  "properties": {
    "key": {"type": "keyword"},
    "type": {"type": "keyword"},
    "id": {"type": "keyword"},
    "title": {"type": "search_as_you_type", "analyzer": "folded", "fields": {
      "fr": {"type": "text", "analyzer": "french_folded"},
      "edge": {"type": "text", "analyzer": "edge", "search_analyzer": "folded"}
    }},
    "subtitle": {"type": "text", "analyzer": "folded", "fields": {
      "fr": {"type": "text", "analyzer": "french_folded"}
    }},
    "keywords": {"type": "text", "analyzer": "folded", "fields": {
      "edge": {"type": "text", "analyzer": "edge", "search_analyzer": "folded"},
      "exact": {"type": "keyword", "normalizer": "folded"}
    }},
    "body": {"type": "text", "analyzer": "french_folded"},
    "site_id": {"type": "keyword"},
    "project_id": {"type": "keyword"},
    "url": {"type": "keyword", "index": false},
    "indexed_at": {"type": "date"},
    "acl": {"properties": {
      "visibility": {"type": "keyword"},
      "creator_id": {"type": "keyword"},
      "invitee_ids": {"type": "keyword"},
      "invitee_role_ids": {"type": "keyword"},
      "invitee_project_role_ids": {"type": "keyword"},
      "read_private_holders": {"type": "boolean"},
      "member_ids": {"type": "keyword"},
      "borrower_id": {"type": "keyword"}
    }}
  }
}`

// template returns the index template body for indices matching name.
func template(name string) json.RawMessage {
	return json.RawMessage(`{
  "index_patterns": ["` + name + `*"],
  "priority": 100,
  "template": {
    "settings": {
      "number_of_shards": 1,
      "auto_expand_replicas": "0-1",
      "gc_deletes": "1h",
      "max_ngram_diff": 18,
      "analysis": ` + analysis + `
    },
    "mappings": ` + mappings + `
  }
}`)
}
