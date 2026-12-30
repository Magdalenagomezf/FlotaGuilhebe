package acceso

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	// maxFallos is how many wrong passwords a connection can send per ventanaFallos.
	maxFallos     = 10
	ventanaFallos = 15 * time.Minute
)

// limitador counts the wrong passwords of each connection. It lives in memory:
// the app runs as a single instance, and a restart only forgets the counts.
type limitador struct {
	mu       sync.Mutex
	fallos   map[string]conteo
	limpieza time.Time // when expired counts were last removed
	ahora    func() time.Time
}

type conteo struct {
	n     int
	vence time.Time
}

func nuevoLimitador() *limitador {
	return &limitador{fallos: map[string]conteo{}, ahora: time.Now}
}

// reservar counts an attempt before its password is checked, so parallel
// attempts cannot exceed the limit. When the limit was already reached it
// counts nothing and returns how long to wait.
func (l *limitador) reservar(clave string) (espera time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	ahora := l.ahora()
	l.limpiar(ahora)

	c := l.fallos[clave]
	if !ahora.Before(c.vence) {
		c = conteo{vence: ahora.Add(ventanaFallos)}
	}
	if c.n >= maxFallos {
		return c.vence.Sub(ahora), false
	}
	c.n++
	l.fallos[clave] = c
	return 0, true
}

// devolver takes back an attempt that never got to check the password.
func (l *limitador) devolver(clave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if c := l.fallos[clave]; c.n > 0 {
		c.n--
		l.fallos[clave] = c
	}
}

// olvidar clears the count after a right password.
func (l *limitador) olvidar(clave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fallos, clave)
}

// limpiar removes expired counts, at most once a minute. l.mu must be held.
func (l *limitador) limpiar(ahora time.Time) {
	if ahora.Sub(l.limpieza) < time.Minute {
		return
	}
	l.limpieza = ahora
	for clave, c := range l.fallos {
		if !ahora.Before(c.vence) {
			delete(l.fallos, clave)
		}
	}
}

// conexion identifies where r comes from: its IPv4 address or, since one IPv6
// client usually owns a whole /64, that network.
//
// Behind proxies, each one appends the address it saw to X-Forwarded-For, so
// the client is the proxies-th entry from the right. Anything further left was
// sent by the client and may be forged.
func conexion(r *http.Request, proxies int) string {
	if proxies > 0 {
		saltos := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if i := len(saltos) - proxies; i >= 0 {
			if ip, err := netip.ParseAddr(strings.TrimSpace(saltos[i])); err == nil {
				return red(ip)
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	return red(ip)
}

func red(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if ip.Is4() {
		return ip.String()
	}
	return netip.PrefixFrom(ip, 64).Masked().String()
}
