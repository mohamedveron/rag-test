package http

import (
	"fmt"
	"net/http"

	"github.com/mohamedveron/RAG-TEST/proxy"
)

func (*HTTP) GetParagraphByTopic(w http.ResponseWriter, r *http.Request, topic string) {
	gpt := proxy.NewOpenAI("token")
	msg := gpt.GetMessage(topic)
	fmt.Printf(msg)
	w.Write([]byte(msg))
}
