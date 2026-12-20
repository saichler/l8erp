/*
 * © 2025 Sharon Aicler (saichler@gmail.com)
 *
 * Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
 * You may obtain a copy of the License at:
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package tests

import (
	"encoding/base64"
	"github.com/saichler/l8bus/go/overlay/health"
	"github.com/saichler/l8erp/go/erp/ui"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/sec"
	"github.com/saichler/l8web/go/web/server"
)

func startWebServer(port int, nic ifs.IVNic) ifs.IWebServer {
	// Register UI types on the vNic's resources
	ui.RegisterTypes(nic.Resources())

	domain, private, _ := nic.Resources().Certificate()
	if domain == "" || private == "" {
		d, p, _ := sec.CreateCertBundle()
		domainBytes, _ := base64.StdEncoding.DecodeString(d)
		privateBytes, _ := base64.StdEncoding.DecodeString(p)
		domain = string(domainBytes)
		private = string(privateBytes)
	}

	serverConfig := &server.RestServerConfig{
		Host:           "localhost",
		Port:           port,
		Authentication: true,
		Prefix:         "/erp/", // the prefix the mock uploader posts to (l8secure erp.json)
		CertDomain:     domain,
		CertPrivate:    private,
	}
	svr, err := server.NewRestServer(serverConfig)
	if err != nil {
		panic(err)
	}

	hs, ok := nic.Resources().Services().ServiceHandler(health.ServiceName, 0)
	if ok {
		ws := hs.WebService()
		svr.RegisterWebService(ws, nic)
	}

	// Activate the webpoints service
	sla := ifs.NewServiceLevelAgreement(&server.WebService{}, ifs.WebService, 0, false, nil)
	sla.SetArgs(svr)
	nic.Resources().Services().Activate(sla, nic)

	nic.Resources().Logger().Info("Web Server Started!")

	go svr.Start()

	return svr
}
