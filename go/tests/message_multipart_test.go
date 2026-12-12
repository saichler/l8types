/*
© 2025 Sharon Aicler (saichler@gmail.com)

Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
You may obtain a copy of the License at:

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tests

import (
	"bytes"
	"testing"

	"github.com/saichler/l8types/go/ifs"
)

const trId = "0123456789abcdef0123456789abcdef0123"

func newMultiPartTestMessage(trState ifs.TransactionState) *ifs.Message {
	msg := &ifs.Message{}
	msg.Init("test-destination", "test-svc", 1, ifs.P1, ifs.M_All, ifs.POST,
		"test-source", "test-vnet", []byte("part-data"), true, false, 777,
		trState, trId, "tr-err", 1, 2, 3, 4, 5, 6, true)
	return msg
}

func roundTrip(t *testing.T, msg *ifs.Message) (*ifs.Message, int) {
	resources := newMockResources()
	data, err := msg.Marshal(nil, resources)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	out := &ifs.Message{}
	if _, err = out.Unmarshal(data, resources); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	return out, len(data)
}

func TestMessageMultiPartRoundTrip(t *testing.T) {
	for _, trState := range []ifs.TransactionState{ifs.NotATransaction, ifs.Running} {
		msg := newMultiPartTestMessage(trState)
		msg.SetMultiPart(42, 3, 7)
		out, _ := roundTrip(t, msg)
		if !out.IsMultiPart() || out.Mp_Id() != 42 || out.Mp_Index() != 3 || out.Mp_Count() != 7 {
			t.Fatalf("tr=%v: multi-part got id=%d index=%d count=%d", trState, out.Mp_Id(), out.Mp_Index(), out.Mp_Count())
		}
		if !out.Request() || out.Reply() {
			t.Fatalf("tr=%v: request/reply got %v/%v", trState, out.Request(), out.Reply())
		}
		if !bytes.Equal(out.Data(), []byte("part-data")) || out.Sequence() != 777 {
			t.Fatalf("tr=%v: data or sequence changed", trState)
		}
		if trState != ifs.NotATransaction && (out.Tr_Id() != trId || out.Tr_ErrMsg() != "tr-err" || out.Tr_Timeout() != 5 || !out.Tr_IsReplica()) {
			t.Fatalf("tr=%v: transaction fields changed", trState)
		}
	}
}

func TestMessageNotMultiPartUnchanged(t *testing.T) {
	plain := newMultiPartTestMessage(ifs.NotATransaction)
	out, plainSize := roundTrip(t, plain)
	if out.IsMultiPart() || out.Mp_Count() != 0 {
		t.Fatal("a regular message reads as multi-part")
	}
	part := newMultiPartTestMessage(ifs.NotATransaction)
	part.SetMultiPart(1, 0, 2)
	_, partSize := roundTrip(t, part)
	if partSize <= plainSize {
		t.Fatalf("multi-part block not written: plain=%d part=%d", plainSize, partSize)
	}
}

func TestMessageMultiPartClone(t *testing.T) {
	msg := newMultiPartTestMessage(ifs.NotATransaction)
	msg.SetMultiPart(9, 1, 4)
	c := msg.Clone()
	if c.Mp_Id() != 9 || c.Mp_Index() != 1 || c.Mp_Count() != 4 {
		t.Fatal("Clone dropped the multi-part fields")
	}
	if r := msg.CloneReply("local", "remote"); r.IsMultiPart() {
		t.Fatal("CloneReply must be a whole message")
	}
}
