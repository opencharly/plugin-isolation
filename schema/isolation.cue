package schema

import "github.com/opencharly/spec/schema"

// #IsolationType — the row of the capability type `isolation` (D-ISOLATION-1). Its words are the contract's, because the
// venue of a pod names them too (D-ISOLATION-1).
#IsolationType: {
	key: schema.#IsolationWord
	need: {}
	use: {}
}
