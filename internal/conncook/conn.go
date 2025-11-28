package conncook

import (
	"net"
	"time"
)

// Conn establishes a TCP connection on port 5000 to target IP
func Conn(ip string, payloads ...[]byte) ([]string, error) {
	address := ip + ":5000"
	response := []string{}
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		/*netErr, ok := err.(net.Error)
		if ok && netErr.Timeout() {
			for i := 0; i < len(payloads); i++ {
				response = append(response, "timeout")
			}
			return response, nil
		}*/
		return response, err
	}
	defer conn.Close()

	for _, payload := range payloads {
		_, err := conn.Write(payload)
		if err != nil {
			return response, err
		}

		buf := make([]byte, 2048)
		n, err := conn.Read(buf)
		if err != nil {

			return response, err
		}

		response = append(response, string(buf[1:n-1]))
	}

	return response, nil
}
