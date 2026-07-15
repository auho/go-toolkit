package certificate

import (
	"crypto/tls"
	"fmt"
	"log"
	"time"

	"github.com/fatih/color"
)

// QuickCheckExpiry checks TLS certificate expiration for the given domains.
// Domains with fewer remaining days than alarmDays are reported as approaching expiration.
func QuickCheckExpiry(domains []string, alarmDays int) {

	var errorDomains []string
	expiredDomains := make(map[string]int)

	var nowTime = time.Now()
	for _, domain := range domains {
		conn, err := tls.Dial("tcp", domain+":443", nil)
		if err != nil {
			errorDomains = append(errorDomains, domain)
			continue
		}

		cert := conn.ConnectionState().PeerCertificates[0]
		err = conn.Close()
		if err != nil {
			log.Printf("Error closing connection: %s\n", err)
		}

		color.Black(fmt.Sprintf("Domain: %s, %v\n", domain, cert.Subject))
		color.Black(fmt.Sprintf("Expired: %s => %s\n", cert.NotBefore.Format(time.DateTime), cert.NotAfter.Format(time.DateTime)))
		color.Magenta(fmt.Sprintf("Expired Days: %f 天", cert.NotAfter.Sub(nowTime).Seconds()/86400))

		if alarmDays <= 10 {
			alarmDays = 10
		}

		_expiredDays := int(cert.NotAfter.Sub(nowTime).Seconds() / 86400)

		if _expiredDays <= alarmDays {
			expiredDomains[domain] = _expiredDays
		}

		fmt.Println()
	}

	fmt.Println("Error Domain:")
	for _, domain := range errorDomains {
		color.Red(domain)
	}

	fmt.Println()

	fmt.Println("Approaching Expired:")
	for _d, _i := range expiredDomains {
		color.Red(fmt.Sprintf("%s: %d 天", _d, _i))
	}
}
