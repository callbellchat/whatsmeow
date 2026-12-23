package whatsmeow

import (
	"context"
	"testing"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// An undecryptable payload makes decryptMessages dispatch events.UndecryptableMessage,
// so the event shows whether the client tried to decrypt the stanza.
func TestStoriesAreNotDecrypted(t *testing.T) {
	ownID := types.NewJID("111111111", types.DefaultUserServer)
	ownID.Device = 5
	contact := types.NewJID("222222222", types.DefaultUserServer)
	group := types.NewJID("333333333-444", types.GroupServer)

	tests := []struct {
		name        string
		tag         string
		from        types.JID
		participant types.JID
		decrypted   bool
	}{
		{name: "story in a status stanza", tag: "status", from: types.StatusBroadcastJID, participant: contact},
		{name: "story in a message stanza", tag: "message", from: types.StatusBroadcastJID, participant: contact},
		{name: "group story in a status stanza", tag: "status", from: group, participant: contact},
		{name: "group message", tag: "message", from: group, participant: contact, decrypted: true},
		{name: "direct message", tag: "message", from: contact, decrypted: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			device := *store.NoopDevice
			device.ID = &ownID
			cli := NewClient(&device, nil)

			var attempts int
			cli.AddEventHandler(func(evt any) {
				if _, ok := evt.(*events.UndecryptableMessage); ok {
					attempts++
				}
			})

			attrs := waBinary.Attrs{"id": "ABC", "t": "1798021561", "type": "text", "from": tc.from}
			if !tc.participant.IsEmpty() {
				attrs["participant"] = tc.participant
			}
			cli.nodeHandlers[tc.tag](context.Background(), &waBinary.Node{
				Tag:     tc.tag,
				Attrs:   attrs,
				Content: []waBinary.Node{{Tag: "enc", Attrs: waBinary.Attrs{"v": "2", "type": "msg"}, Content: []byte("not a signal message")}},
			})

			if decrypted := attempts > 0; decrypted != tc.decrypted {
				t.Fatalf("decryption attempted: got %t, want %t", decrypted, tc.decrypted)
			}
		})
	}
}
