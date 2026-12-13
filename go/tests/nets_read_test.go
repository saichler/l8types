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
	"net"
	"testing"

	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/nets"
	"github.com/saichler/l8types/go/types/l8sysconfig"
)

// TestReadSegmented sends one 8 MB frame in small writes, so the reader gets it
// in many partial reads, and checks the frame is read whole and intact.
func TestReadSegmented(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	payload := make([]byte, 8*1024*1024)
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	go func() {
		client.Write(ifs.Long2Bytes(int64(len(payload))))
		for i := 0; i < len(payload); i += 1500 {
			end := i + 1500
			if end > len(payload) {
				end = len(payload)
			}
			client.Write(payload[i:end])
		}
	}()

	config := &l8sysconfig.L8SysConfig{MaxDataSize: 64 * 1024 * 1024}
	data, err := nets.Read(server, config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("read %d bytes, not the %d bytes sent", len(data), len(payload))
	}
}

// TestReadClosedMidFrame checks a frame cut short by a closed connection is an
// error, not a short read.
func TestReadClosedMidFrame(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	go func() {
		client.Write(ifs.Long2Bytes(1000))
		client.Write(make([]byte, 400))
		client.Close()
	}()
	config := &l8sysconfig.L8SysConfig{MaxDataSize: 64 * 1024 * 1024}
	if data, err := nets.Read(server, config); err == nil {
		t.Fatalf("expected an error, read %d bytes", len(data))
	}
}
