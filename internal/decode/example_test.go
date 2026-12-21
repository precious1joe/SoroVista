package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleRenderTopics() {
	raw := json.RawMessage(`[{"symbol":"transfer"},{"address":"GABC"}]`)
	topics := decode.RenderTopics(raw)
	fmt.Println(topics)
	// Output:
	// [transfer GABC]
}
