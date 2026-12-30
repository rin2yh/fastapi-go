//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p59"
	"math"
	"unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))))
	if l != 3 {
		goto b
	}
	h = f + 509500
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41940, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 511536
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+509460, o+18, e+41940, 12, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
	if l != 3 {
		goto b
	}
	h = f + 512684
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41872, int32(26))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 513056
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+512644, o+19, e+41872, 26, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
	if l != 3 {
		goto b
	}
	h = f + 514284
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41898, int32(36))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 514988
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+514244, o+20, e+41898, 36, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, g, c, e, p, h, q, r, i, s, t, d int32
	var j, k, u int32
	var v, w, x, y int64
	l = m.G0
	b = l - 48
	m.G0 = b
	f = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	if n != 3 {
		goto b
	}
	i = f + 512824
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	d = m.Env.PyUnicode_FromStringAndSize(m, s+41761, int32(21))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, t)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	u = m.G1
	Fn167(m, u+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 513200
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	p = m.G2
	h = 21
	Fn196(m, b+8, e+512784, p+h, e+41761, h, c+4)
	a = m.M
	m.G0 = c + g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = r
	goto c
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	if l != 3 {
		goto b
	}
	h = f + 512180
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41970, int32(18))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 512968
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+512140, o+22, e+41970, 18, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	if l != 3 {
		goto b
	}
	h = f + 509752
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41659, int32(11))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 511720
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+509712, o+23, e+41659, 11, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, g, l, n, f, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	g = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))))
	if l != 3 {
		goto b
	}
	h = g + 509260
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41670, int32(16))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	f = 16
	c = n - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 510024
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+509220, o+24, e+41670, f, c+4)
	a = m.M
	m.G0 = c + f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	if l != 3 {
		goto b
	}
	h = f + 512776
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41616, int32(15))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 513796
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 512720
	o = m.G2
	Fn196(m, b+8, e+512736, o+25, e+41616, 15, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))))
	if l != 3 {
		goto b
	}
	h = f + 512872
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+41934, int32(6))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 513520
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+512832, o+26, e+41934, 6, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, g, c, e, o, p, q, h, r, s, d, i int32
	var j, t int32
	var u, v, w, x int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	if l != 3 {
		goto b
	}
	h = f + 510144
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = m.Env.PyUnicode_FromStringAndSize(m, r+42018, int32(15))
	a = m.M
	if d == 0 {
		goto d
	}
	Fn166(m, l0, l1, d, s)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 512124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 68004
	o = m.G2
	Fn196(m, b+8, e+510104, o+27, e+42018, 15, c+4)
	a = m.M
	m.G0 = c + g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	goto c
}
func Fn212(m *base.Module) {
	a := m.M
	var j, b, k, l, d, n, f, g, h, o, p, e, q, r, i, s int32
	var c, t int32
	var u int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))))
	switch l {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	d = m.G1
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint8(n)
	f = 6
	g = 1
	Fn216(m, b+20, d+43091, f, d+43097, f, d+43103, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn216(m, b+8, h, o, d+43104, 5, d+43109, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto c
	}
	m.Env.Free(m, h)
	a = m.M
c:
	e = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = u
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = q
	r = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = uint8(r)
b:
	m.G0 = b + 32
	return
a:
	i = m.G1
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 204526
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i + 526044
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, h, c, p, q, i, r, d, s, b, t, j, k, f, l int32
	var u, n, e, v int32
	g = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = h
d:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if q != p+10 {
		goto e
	}
	i = c
f:
	r = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if d != 0 {
		goto g
	}
	j = 0
	k = r + 10
h:
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if j != 0 {
		e = f
		goto a
	}
	if f != 0 {
		e = f
		goto a
	}
	l = k
i:
	u = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	e = u
a:
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13]))) = o
	return e
b:
	e = 0
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if n != 0 {
		c = n
		goto d
	}
	goto b
j:
	if b == 0 {
		goto b
	}
	l = b
	goto i
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if t&2 != 0 {
		goto j
	}
	j = base.B2i32(b == 0)
	k = b
	goto h
g:
	s = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if b == s+10 {
		i = d
		goto f
	}
	goto c
	goto c
}
func Fn263(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G13
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 509876
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 508900
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+37, d+10, d+11, b+31186, e, a+4, b+41686, 22, b+41708, 43, 40)
	c = m.M
	m.G0 = a + f
	return
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, j, e, k, C, c, l, n, o, f, p, q, D, E int32
	var g, F, r, G, d, s, t, u, h, v, w, H, I, J, i, x int32
	var y, K int32
	var L, N, O, P, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	Fn273(m, b+8, l2, l3)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 1 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	z = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 48
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(e) < 9 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != e {
		g = k
		goto a
	}
	C = m.G0
	c = C - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(l) < 9 {
		o = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < 0 {
		goto g
	}
	o = n
f:
	Fn295(m, c+8, l1, int32(1)<<(uint(32-base.I32_clz(o))%32))
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == -1 {
		goto h
	}
	if f != 0 {
		goto i
	}
	p = m.G1
	Fn296(m, p+202154, 17, p+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = 0
	goto d
e:
	r = l1 + 4
	if e == 8 {
		goto j
	}
	i = l1 + 36
	x = e
	y = r
k:
	*(*int32)(unsafe.Add(a, uint32(y+x<<2))) = j
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = j
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = E
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn194(m, f, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = m.G1
	Fn191(m, q+202154, 17, q+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 16
	goto l
j:
	G = m.G0
	d = G - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(s) < 9 {
		u = s
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t < 0 {
		goto n
	}
	u = t
m:
	Fn295(m, d+8, l1, int32(1)<<(uint(32-base.I32_clz(u))%32))
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == -1 {
		goto o
	}
	if h != 0 {
		goto p
	}
	v = m.G1
	Fn296(m, v+202154, 17, v+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = r
	x = I
	y = J
	goto k
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn194(m, h, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = m.G1
	Fn191(m, w+202154, 17, w+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = d + 16
	goto q
}
func Fn309(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, f, c, n, o, p, q, g, r, h, i, s, d, t int32
	var u, j, k, v, w int32
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.Env.PyEval_RestoreThread(m, q)
	a = m.M
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	if r == e {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	h = m.Env.PyUnicode_FromStringAndSize(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	if 0 < u {
		goto d
	}
	Fn224(m, d)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	m.G0 = b + 16
	return 1
b:
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn310(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, c, n, o, p, q, f, r, g, h, i, s, d, t int32
	var u, j, k, v, w int32
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.Env.PyEval_RestoreThread(m, q)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	if r == e {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	g = m.Env.PyUnicode_FromStringAndSize(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	if 0 < u {
		goto d
	}
	Fn224(m, d)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	m.G0 = b + 16
	return 1
b:
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, d, g, h, i, j, k, l, c, n, o, p int32
	var q, r int64
	e = m.G0
	b = e - 16
	m.G0 = b
	switch l2 + -7 {
	case 0:
		goto c
	default:
	case 5:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l+c)<<32 | base.I64_extend_i32_u(b)
	n = m.G1
	Fn975(m, l0+c, n+34177, b+c)
	a = m.M
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
a:
	m.G0 = b + 16
	return
e:
	p = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto a
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if q^7162257679030446445|(r^1935961711) == 0 {
		goto e
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 + 3
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if f^946828137|(g^825243192) == 0 {
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if i^1868785011|(j^1935961711) != 0 {
		goto b
	}
	k = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(k)
	goto a
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k, l, n int32
	var o, p int64
	d = m.G0
	b = d - 16
	m.G0 = b
	switch l2 + -4 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(j+c)<<32 | base.I64_extend_i32_u(b)
	k = m.G1
	Fn975(m, l0+c, k+34089, b+c)
	a = m.M
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
b:
	m.G0 = b + 16
	return
f:
	n = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if h^1769108595|(i^1936158313) == 0 {
		goto f
	}
	goto a
e:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if o^8389750308618530659|(p^115) != 0 {
		goto a
	}
	g = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 1819047278 {
		goto a
	}
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f)
	goto b
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_IsInstance(m, l1, l2)
	a = m.M
	if -1 < g {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if n == q {
		goto d
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
e:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(g == 1))
	j = 0
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn338(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, c, d, e, o, p, q, f, g, r, h, s, i int32
	var t, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if d == 0 {
				p = m.G1
				q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
				if 0 < q {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if e == 0 {
				} else {
					m.T0[e].(func(*base.Module, int32))(m, d)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					m.Env.Free(m, d)
					a = m.M
				}
			}
		}
	}
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if h != i {
		t = m.Env.PyType_IsSubtype(m, h, i)
		a = m.M
		j = base.B2i32(t != 0)
	} else {
		j = 1
	}
	m.G0 = b + 48
	return j
}
func Fn339(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, c, d, e, o, p, q, f, g, r, h, s, i int32
	var t, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if d == 0 {
				p = m.G1
				q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
				if 0 < q {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if e == 0 {
				} else {
					m.T0[e].(func(*base.Module, int32))(m, d)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					m.Env.Free(m, d)
					a = m.M
				}
			}
		}
	}
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if h != i {
		t = m.Env.PyType_IsSubtype(m, h, i)
		a = m.M
		j = base.B2i32(t != 0)
	} else {
		j = 1
	}
	m.G0 = b + 48
	return j
}
func Fn340(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, c, d, e, o, p, q, f, g, r, h, s, i int32
	var t, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if d == 0 {
				p = m.G1
				q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
				if 0 < q {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if e == 0 {
				} else {
					m.T0[e].(func(*base.Module, int32))(m, d)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					m.Env.Free(m, d)
					a = m.M
				}
			}
		}
	}
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	i = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if h != i {
		t = m.Env.PyType_IsSubtype(m, h, i)
		a = m.M
		j = base.B2i32(t != 0)
	} else {
		j = 1
	}
	m.G0 = b + 48
	return j
}
func Fn341(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, c, d, e, o, p, q, f, g, r, h, s, i int32
	var t, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if d == 0 {
				p = m.G1
				q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
				if 0 < q {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if e == 0 {
				} else {
					m.T0[e].(func(*base.Module, int32))(m, d)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					m.Env.Free(m, d)
					a = m.M
				}
			}
		}
	}
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h != i {
		t = m.Env.PyType_IsSubtype(m, h, i)
		a = m.M
		j = base.B2i32(t != 0)
	} else {
		j = 1
	}
	m.G0 = b + 48
	return j
}
func Fn354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, f, g, l, n, d, o, c, h, i, p, q int32
	var r, s, t, u, j, v int64
	e = 0
	k = m.G0
	b = k - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	f = m.Env.PyObject_Str(m, l1)
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		g = e
	} else {
		Fn239(m, b+72)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
		g = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = m.G1
	n = Fn425(m, l1, b+24, b+12, l+518148)
	a = m.M
	if n == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
		v = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 112
		return
	}
	d = m.G1
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	h = m.G2
	j = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	p = m.G1
	Fn217(m, p+3518, c+16, d+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, k, l, n, d, o, e, b, p, f, g, q, h, r, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = m.G27
	if c == j {
		goto a
	}
	k = m.G27
	l = m.Env.PyType_IsSubtype(m, c, k)
	a = m.M
	if l != 0 {
		goto a
	}
	n = m.G27
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto b
	}
	o = m.G27
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
c:
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		p = m.G27
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		q = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q + 526564
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
d:
	r = m.Env.PyDict_Size(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	return
}
func Fn376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, g, d, n, o, p, q, r, e, h, s, i, b, t, f int32
	var j, u, k int32
	var v, w, x, y, z, A, B, C int64
	l = m.G0
	c = l - 48
	m.G0 = c
	g = m.Env.PyMapping_Items(m, l1)
	a = m.M
	if g != 0 {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto d
	}
	e = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = b + i
e:
	f = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	k = j
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn403(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, i, j, k, l, e, f int32
	var n, o, p, q int64
	g = m.G0
	b = g - 80
	m.G0 = b
	d = 11
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 42205
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if h != 2 {
		goto a
	}
	i = m.G1
	e = i + 604592
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 80
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	f = 1
	goto c
a:
	j = m.G1
	Fn449(m, b+24, j+604588, b+64)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = l
	goto b
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, g, d, o, p, q, r, s, e, h, t, i, b, u, f int32
	var j, k, l int32
	var v, w, x, y, z, A, B, C int64
	n = m.G0
	c = n - 48
	m.G0 = c
	g = m.Env.PyObject_CallOneArg(m, l2, l1)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	m.G0 = c + 48
	return
b:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if q == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if p == s {
		goto f
	}
	e = c + 8
	h = 0
	t = m.G0
	i = 48
	b = t - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = b + i
g:
	f = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	j = 1
	goto c
f:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto g
}
func Fn405(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, e int32
	var l, n, o, p int64
	f = m.G0
	b = f - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 42229
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if g != 2 {
		goto a
	}
	h = m.G1
	d = h + 604616
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 80
	return
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	e = 1
	goto c
a:
	i = m.G1
	Fn449(m, b+24, i+604612, b+64)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = k
	goto b
}
func Fn408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, g, c, d, p, q, r, h, s, t, i, u int32
	var e, j, k, v int32
	var w, x, y, z int64
	l = m.G0
	b = l - 48
	m.G0 = b
	f = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	if n != 3 {
		goto a
	}
	h = f + 509860
b:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = m.G8
	Fn222(m, b+8, t, s)
	a = m.M
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != i {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	Fn487(m, l1)
	a = m.M
	k = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 48
	return
e:
	v = m.G1
	Fn225(m, b+16, v+42071, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 511840
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 509804
	p = m.G2
	Fn196(m, b+8, d+509820, p+55, d+42071, 21, c+4)
	a = m.M
	m.G0 = c + g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, e+8, l1, int32(248))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = j
	k = j
	goto d
}
func Fn436(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, p, q, g, r, h, s, i, t, u, d int32
	var v, j, e, k, w int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if c <= -1 {
		u = m.G0
		d = u - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(v+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		p = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(p+33)<<32 | base.I64_extend_i32_u(l0+36)
		q = m.G1
		Fn214(m, b+12, q+32793, b+24)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+16))
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, r)
		a = m.M
		if h == 0 {
			w = m.G1
			Fn167(m, w+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if s == 0 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = t + -1
			m.G0 = b + 32
			return h
		}
	}
}
func Fn446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn259(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, e, f, l, c, n, g, h, o, i, p, j int32
	var q, r, s, t, u, v int64
	k = m.G0
	b = k - 64
	m.G0 = b
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l1 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 2 {
		Fn769(m, b+24, l1, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if r != 1 {
			i = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p != 0 {
				j = c
			} else {
				j = i
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = e
		o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
		if o == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, e, f, l, c, n, g, h, o, i, p, j int32
	var q, r, s, t, u, v int64
	k = m.G0
	b = k - 64
	m.G0 = b
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l1 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 2 {
		Fn606(m, b+24, l1, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if r != 1 {
			i = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p != 0 {
				j = c
			} else {
				j = i
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = e
		o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
		if o == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn455(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, g, h, i, j, o, b, e, k, p, q, r, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 2 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		m.Env.X_Py_Dealloc(m, c)
		a = m.M
		return
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto e
	}
	m.T0[k].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	return
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if !(0 < r) {
		Fn224(m, b)
		a = m.M
		return
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, d, n, o, p, q, r, s, h, e, i, t, j, b int32
	var u, f, g int32
	var v, w, x, y, z, A, B, C int64
	k = m.G0
	c = k - 48
	m.G0 = c
	l = m.Env.PySet_Contains(m, l1, l2)
	a = m.M
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o != r {
		goto g
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = c + 48
	return
b:
	f = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	g = 1
	goto a
e:
	Fn189(m, c+8)
	a = m.M
	goto b
g:
	e = c + 8
	i = 0
	t = m.G0
	j = 48
	b = t - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = b + j
	goto b
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(h)
	g = h
	goto a
d:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(s)
	g = 0
	goto a
}
func Fn510(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, e, f, g, h, i, c, p, d, q, r, j, k, l int32
	var s int32
	n = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if 0 < o {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	} else {
		Fn224(m, b)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
	} else {
		i = h
		c = g
		for {
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p != 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(c+4)))
				q = m.G1
				r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
				if 0 < r {
					j = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < j {
					} else {
						k = j + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = k
						if k != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				} else {
					Fn224(m, d)
					a = m.M
				}
			}
			l = i + -1
			if l != 0 {
				i = l
				c = c + 16
				continue
			}
			break
			break
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
	} else {
		m.Env.Free(m, g)
		a = m.M
	}
	return
}
func Fn511(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, w, x int32
	var s, t, y int32
	var z, i, A, u, v, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			z = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (z ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -96
						A = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = A & u
						if v == u {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = v ^ -9187201950435737472
				}
				q = 0
				r = h + (q-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
				w = *(*int32)(unsafe.Add(a, uint32(r+-12)))
				if w == q {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(r+-8)))
					m.Env.Free(m, x)
					a = m.M
				}
				s = k + -1
				if s != 0 {
					k = s
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		t = c * 12 & -8
		if t+c == -25 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, y-t+-16)
			a = m.M
		}
	}
	return
}
func Fn538(m *base.Module, l0 int32) {
	a := m.M
	var o, c, e, f, g, h, i, j, p, b, d, k, q, r, s, l int32
	var n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if 1 < uint32(e) {
		goto c
	}
	f = 0
d:
	switch f {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
f:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto h
	}
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto f
	}
	goto a
c:
	f = e + -1
	goto d
g:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if !(0 < s) {
		Fn224(m, b)
		a = m.M
		return
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, f, o, j, p, g, q, e, r, c, h, k, s, l, i int32
	var t, u, v, w, x, d, y int32
	var z, A, B, C int64
	n = m.G0
	b = n - 48
	m.G0 = b
	f = m.Env.Malloc(m, int32(114))
	a = m.M
	if f == 0 {
		goto b
	}
	o = m.G1
	base.MemoryCopy(m, f, o+55377, int32(114))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967182
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	if p != 0 {
		goto d
	}
	Fn422(m, b+12)
	a = m.M
e:
	m.G0 = b + 48
	return
b:
	Fn194(m, 1, 114)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if g != q {
		goto a
	}
	e = l1 + 144
	r = m.G0
	c = r - 16
	m.G0 = c
	h = 4
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = k << 1
	if uint32(h) < uint32(l) {
		goto f
	}
	i = h
g:
	Fn259(m, c+h, k, s, i, 4, 36)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+152)) = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	d = x + g*36
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	goto e
f:
	i = l
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	m.G0 = c + 16
	goto a
}
func Fn561(m *base.Module, l0 int32) {
	a := m.M
	var j, k, c, l, e, f, n, b, d, g, o, p, q, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto b
	}
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if 0 < l {
		goto c
	}
	Fn224(m, c)
	a = m.M
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto e
	}
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if !(0 < q) {
		Fn224(m, b)
		a = m.M
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, g, d, n, o, p, q, r, e, h, s, i, b, t, f int32
	var j, k int32
	var u, v, w, x, y, z, A, B int64
	l = m.G0
	c = l - 48
	m.G0 = c
	g = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if -1 < g {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto d
	}
	e = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	m.G0 = b + i
e:
	f = c + 8
	y = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(g != j))
	k = j
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	var k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn219(m, l1, b+68, f+493232)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn634(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var J, K, L, N, i, t, u, O, b, j, v, w, P, x, y, k int32
	var l, Q, R, S, T, U, n, V, W, d, z, X, c, Y, o, A int32
	var Z, p, aa, B, C, D, e, ab, g, E, ac, h, ad, q, ae, r int32
	var F, af, s, ag, G, H, ah, ai int32
	var f, I int64
	_ = X
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	W = m.G0
	d = W - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	I = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if I != 9218868437227405312 {
		goto b
	}
	z = m.G1
	X = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(Y-o) {
		p = o
		goto l
	}
	A = 1
	Fn255(m, l2, o, c, A, A)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = Z
l:
	if c == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	B = z + 42092
o:
	base.MemoryCopy(m, aa+p, B, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(N-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	O = m.G0
	b = O - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	K = m.G1
	Fn647(m, l0, l2, K+42092, 9)
	a = m.M
	return
s:
	J = m.G1
	Fn647(m, l0, l2, J+75225, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	L = m.G1
	Fn647(m, l0, l2, L+42101, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(V+n))) = 1819047278
	return
t:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = U
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn259(m, b+4, w, P, l, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 1 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	m.G0 = b + 16
	goto t
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(ae-r) {
		s = r
		goto A
	}
	F = 1
	Fn255(m, l2, r, 3, F, F)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = af
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = ag + s
	H = m.G1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(ai)
	goto c
b:
	C = d + 8
	D = Fn823(m, l1, C)
	a = m.M
	e = D - C
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(ab-g) {
		goto B
	}
	E = 1
	Fn255(m, l2, g, e, E, E)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = ac
C:
	if e == 0 {
		q = h
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, ad+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if I == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	B = z + 42101
	goto o
B:
	if D == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, f, g int32
	var o, p, q, r int64
	h = m.G0
	b = h - 112
	m.G0 = b
	c = m.Env.PyObject_Str(m, l1)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		e = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+40)
		a = m.M
		if e != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+40))
			Fn647(m, b, l2, e, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l == -1 {
				*(*int32)(unsafe.Add(a, uint32(l0))) = -1
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
				r = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = r
			}
		} else {
			Fn239(m, b+8)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
			o = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+52)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
			Fn626(m, l0, b+40)
			a = m.M
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		d = b + 80
		Fn239(m, d)
		a = m.M
		Fn626(m, l0, d)
		a = m.M
	}
	m.G0 = b + 112
	return
}
func Fn670(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var J, K, L, N, i, t, u, O, b, j, v, w, P, x, y, k int32
	var l, Q, R, S, T, U, n, V, W, d, z, X, c, Y, o, A int32
	var Z, p, aa, B, C, D, e, ab, g, E, ac, h, ad, q, ae, r int32
	var F, af, s, ag, G, H, ah, ai int32
	var f, I int64
	_ = X
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	W = m.G0
	d = W - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	I = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if I != 9218868437227405312 {
		goto b
	}
	z = m.G1
	X = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(Y-o) {
		p = o
		goto l
	}
	A = 1
	Fn255(m, l2, o, c, A, A)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = Z
l:
	if c == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	B = z + 42092
o:
	base.MemoryCopy(m, aa+p, B, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(N-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	O = m.G0
	b = O - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	K = m.G1
	Fn676(m, l0, l2, K+42092, 9)
	a = m.M
	return
s:
	J = m.G1
	Fn676(m, l0, l2, J+75225, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	L = m.G1
	Fn676(m, l0, l2, L+42101, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(V+n))) = 1819047278
	return
t:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = U
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn259(m, b+4, w, P, l, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 1 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	m.G0 = b + 16
	goto t
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(ae-r) {
		s = r
		goto A
	}
	F = 1
	Fn255(m, l2, r, 3, F, F)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = af
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = ag + s
	H = m.G1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(ai)
	goto c
b:
	C = d + 8
	D = Fn823(m, l1, C)
	a = m.M
	e = D - C
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(ab-g) {
		goto B
	}
	E = 1
	Fn255(m, l2, g, e, E, E)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = ac
C:
	if e == 0 {
		q = h
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, ad+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if I == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	B = z + 42101
	goto o
B:
	if D == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, f, g int32
	var o, p, q, r int64
	h = m.G0
	b = h - 112
	m.G0 = b
	c = m.Env.PyObject_Str(m, l1)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		e = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+40)
		a = m.M
		if e != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+40))
			Fn676(m, b, l2, e, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l == -1 {
				*(*int32)(unsafe.Add(a, uint32(l0))) = -1
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
				r = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = r
			}
		} else {
			Fn239(m, b+8)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
			o = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+52)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
			Fn626(m, l0, b+40)
			a = m.M
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		d = b + 80
		Fn239(m, d)
		a = m.M
		Fn626(m, l0, d)
		a = m.M
	}
	m.G0 = b + 112
	return
}
func Fn697(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var J, K, L, N, i, t, u, O, b, j, v, w, P, x, y, k int32
	var l, Q, R, S, T, U, n, V, W, d, z, X, c, Y, o, A int32
	var Z, p, aa, B, C, D, e, ab, g, E, ac, h, ad, q, ae, r int32
	var F, af, s, ag, G, H, ah, ai int32
	var f, I int64
	_ = X
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	W = m.G0
	d = W - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	I = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if I != 9218868437227405312 {
		goto b
	}
	z = m.G1
	X = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(Y-o) {
		p = o
		goto l
	}
	A = 1
	Fn255(m, l2, o, c, A, A)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = Z
l:
	if c == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	B = z + 42092
o:
	base.MemoryCopy(m, aa+p, B, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(N-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	O = m.G0
	b = O - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	K = m.G1
	Fn718(m, l0, l2, K+42092, 9)
	a = m.M
	return
s:
	J = m.G1
	Fn718(m, l0, l2, J+75225, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	L = m.G1
	Fn718(m, l0, l2, L+42101, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(V+n))) = 1819047278
	return
t:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = U
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn259(m, b+4, w, P, l, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 1 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	m.G0 = b + 16
	goto t
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(ae-r) {
		s = r
		goto A
	}
	F = 1
	Fn255(m, l2, r, 3, F, F)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = af
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = ag + s
	H = m.G1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(ai)
	goto c
b:
	C = d + 8
	D = Fn823(m, l1, C)
	a = m.M
	e = D - C
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(ab-g) {
		goto B
	}
	E = 1
	Fn255(m, l2, g, e, E, E)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = ac
C:
	if e == 0 {
		q = h
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, ad+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if I == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	B = z + 42101
	goto o
B:
	if D == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, u, v, b, w, e, j, k, x, c, f, l, n, y, o int32
	var p, g, h, z, A, B, C, D, i, E, F, G, q, H, I, J int32
	var K, L, N, r, O, P, d, Q, R int32
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn1221(m, l0, l1, s, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != -1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(w-e) {
		i = e
		goto b
	}
	j = 2
	k = 1
	x = m.G0
	c = x - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto d
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G1
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = m.G2
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(Q+69)<<32 | base.I64_extend_i32_u(d+15)
	R = m.G1
	Fn217(m, R+3861, d, O+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = 8250
	*(*uint16)(unsafe.Add(a, uint32(E+i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 0 {
		goto e
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn621(m, l0, H, I, b, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != q {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(N)
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = D
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, n, y, h, k, k)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, A, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	m.G0 = c + 16
	goto f
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, f, g int32
	var o, p, q, r int64
	h = m.G0
	b = h - 112
	m.G0 = b
	c = m.Env.PyObject_Str(m, l1)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		e = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+40)
		a = m.M
		if e != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+40))
			Fn718(m, b, l2, e, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l == -1 {
				*(*int32)(unsafe.Add(a, uint32(l0))) = -1
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
				r = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = r
			}
		} else {
			Fn239(m, b+8)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
			o = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+52)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
			Fn626(m, l0, b+40)
			a = m.M
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		d = b + 80
		Fn239(m, d)
		a = m.M
		Fn626(m, l0, d)
		a = m.M
	}
	m.G0 = b + 112
	return
}
func Fn725(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var J, K, L, N, i, t, u, O, b, j, v, w, P, x, y, k int32
	var l, Q, R, S, T, U, n, V, W, d, z, X, c, Y, o, A int32
	var Z, p, aa, B, C, D, e, ab, g, E, ac, h, ad, q, ae, r int32
	var F, af, s, ag, G, H, ah, ai int32
	var f, I int64
	_ = X
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	W = m.G0
	d = W - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	I = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if I != 9218868437227405312 {
		goto b
	}
	z = m.G1
	X = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(Y-o) {
		p = o
		goto l
	}
	A = 1
	Fn255(m, l2, o, c, A, A)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = Z
l:
	if c == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	B = z + 42092
o:
	base.MemoryCopy(m, aa+p, B, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(N-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	O = m.G0
	b = O - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	K = m.G1
	Fn745(m, l0, l2, K+42092, 9)
	a = m.M
	return
s:
	J = m.G1
	Fn745(m, l0, l2, J+75225, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	L = m.G1
	Fn745(m, l0, l2, L+42101, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(V+n))) = 1819047278
	return
t:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = U
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn259(m, b+4, w, P, l, u, u)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 1 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	m.G0 = b + 16
	goto t
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(ae-r) {
		s = r
		goto A
	}
	F = 1
	Fn255(m, l2, r, 3, F, F)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = af
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = ag + s
	H = m.G1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(ai)
	goto c
b:
	C = d + 8
	D = Fn823(m, l1, C)
	a = m.M
	e = D - C
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(ab-g) {
		goto B
	}
	E = 1
	Fn255(m, l2, g, e, E, E)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = ac
C:
	if e == 0 {
		q = h
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, ad+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if I == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	B = z + 42101
	goto o
B:
	if D == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, u, v, b, w, e, j, k, x, c, f, l, n, y, o int32
	var p, g, h, z, A, B, C, D, i, E, F, G, q, H, I, J int32
	var K, L, N, r, O, P, d, Q, R int32
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn774(m, l0, l1, s, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != -1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(w-e) {
		i = e
		goto b
	}
	j = 2
	k = 1
	x = m.G0
	c = x - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto d
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G1
	P = m.G0
	d = P - 16
	m.G0 = d
	Q = m.G2
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(Q+69)<<32 | base.I64_extend_i32_u(d+15)
	R = m.G1
	Fn217(m, R+3861, d, O+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = 8250
	*(*uint16)(unsafe.Add(a, uint32(E+i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 0 {
		goto e
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn622(m, l0, H, I, b, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != q {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(N)
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = D
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, n, y, h, k, k)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, A, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	m.G0 = c + 16
	goto f
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, f, g int32
	var o, p, q, r int64
	h = m.G0
	b = h - 112
	m.G0 = b
	c = m.Env.PyObject_Str(m, l1)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		e = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+40)
		a = m.M
		if e != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+40))
			Fn745(m, b, l2, e, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l == -1 {
				*(*int32)(unsafe.Add(a, uint32(l0))) = -1
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
				r = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = r
			}
		} else {
			Fn239(m, b+8)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			j = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
			o = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+52)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
			Fn626(m, l0, b+40)
			a = m.M
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		d = b + 80
		Fn239(m, d)
		a = m.M
		Fn626(m, l0, d)
		a = m.M
	}
	m.G0 = b + 112
	return
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, h, z, A, Z, b, i, B, C, aa, D, E, j, k, ab, ac int32
	var ad, ae, af, l, F, ag, ah, n, f, ai, c, o, G, H, aj, I int32
	var J, p, q, ak, al, am, an, ao, r, K, ap, s, L, N, d, aq int32
	var ar, t, g, O, P, Q, as, e, u, R, S, at, T, U, v, w int32
	var au, av, aw, ax, ay, az, aA, V, x, y, W, X, aB int32
	if l3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint32(Y-h) {
		l = h
		goto b
	}
	z = 2
	A = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	i = z + h
	if uint32(z) <= uint32(i) {
		goto g
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = ar
	g = s
	O = L
	P = N
h:
	if uint32(d) <= uint32(t-g) {
		V = t
		x = g
		y = O
		goto d
	}
	Q = 1
	as = m.G0
	e = as - 16
	m.G0 = e
	u = d + g
	if uint32(d) <= uint32(u) {
		goto i
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != n {
		r = n
		goto e
	}
	f = 1
	ai = m.G0
	c = ai - 16
	m.G0 = c
	o = f + n
	if uint32(f) <= uint32(o) {
		goto j
	}
	G = 0
	Fn257(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 2604
	*(*uint16)(unsafe.Add(a, uint32(F+l))) = uint16(ag)
	s = l + 2
	L = F
	goto c
k:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = af
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = 8
	E = C << 1
	if uint32(i) < uint32(E) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(D) {
		goto n
	}
	k = j
o:
	Fn259(m, b+4, C, aa, k, A, A)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = E
	goto m
n:
	k = D
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto k
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(K+r))) = uint8(ap)
	s = r + 1
	L = K
	goto c
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = ao
	goto e
j:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = 8
	J = H << 1
	if uint32(o) < uint32(J) {
		goto r
	}
	p = o
s:
	if uint32(p) < uint32(I) {
		goto t
	}
	q = p
u:
	Fn259(m, c+4, H, aj, q, f, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak != 1 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = J
	goto s
t:
	q = I
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
	m.G0 = c + 16
	goto q
a:
	aB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	return
d:
	if d == 0 {
		goto w
	}
	base.MemoryCopy(m, y+x, aq, d)
w:
	W = x + d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W
	X = P + -1
	if X != 0 {
		t = V
		g = W
		O = y
		P = X
		goto h
	}
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = az
	x = aA
	y = ay
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(u) < uint32(U) {
		goto y
	}
	v = u
z:
	if uint32(v) < uint32(T) {
		goto A
	}
	w = v
B:
	Fn259(m, e+4, S, at, w, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 1 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	v = U
	goto z
A:
	w = T
	goto B
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ax
	m.G0 = e + 16
	goto x
}
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	var k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn219(m, l1, b+68, f+493212)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn830(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, e int32
	var l, n, o, p int64
	f = m.G0
	b = f - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 54803
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 54814
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if g != 2 {
		goto a
	}
	h = m.G1
	d = h + 604724
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 80
	return
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	e = 1
	goto c
a:
	i = m.G1
	Fn453(m, b+24, i+604720, b+64)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = k
	goto b
}
func Fn856(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, c, f, q, g, r, h, s, i, t, j, u, v, d int32
	var w, k, e, l, x int32
	var n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if c <= -1 {
		v = m.G0
		d = v - 16
		m.G0 = d
		if c != -1 {
			l = m.G1
			Fn217(m, l+205496, 125, l+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			w = m.G2
			k = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(w+k)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+k, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = c + 1
		q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
		if q == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		g = m.G2
		n = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(g+82)<<(uint(n)%64) | base.I64_extend_i32_u(l0+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(g+83)<<(uint(n)%64) | base.I64_extend_i32_u(l0+64)
		r = m.G1
		Fn214(m, b+4, r+52491, b+16)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, s)
		a = m.M
		if i == 0 {
			x = m.G1
			Fn167(m, x+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if t == 0 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			j = m.G1
			u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
			*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = u + -1
			m.G0 = b + 32
			return i
		}
	}
}
func Fn859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 80
	a = h - d
	m.G0 = a
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 517876
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 516084
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515740
	e = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515332
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 36
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 38
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 32
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 28
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 24
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 37
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 8
	i = Fn947(m, l1, c+65697, 23, c+517892, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 80
	a = i - d
	m.G0 = a
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 517876
	e = c + 515740
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515332
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 36
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 38
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 32
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 28
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 24
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 37
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 8
	j = Fn947(m, l1, c+67413, 22, c+518332, h, a+g, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+62912, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+62930, 17, b+4, p+88)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, y, z, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn302(m, b+8, l3, l4, l5, l6)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+208778, 1)
				a = m.M
				d = z
			} else {
				q = m.G1
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, q+75474, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+67395, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+55675, 9, b+4, p+97)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, e, f, g, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn302(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn302(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn302(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn302(m, q, l15, l16, l17, l18)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+65649, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+56196, 7, b+4, p+99)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, j, k, z, l, n, e, o, p, q, r, s, A, B, t int32
	var f, b, u, C, v, w, x, D, g, h, y, E, F, i int32
	if uint32(l1) < 1000 {
		f = 10
		b = l1
		goto a
	}
	d = 10
	c = l1
b:
	j = l2 + d
	k = -4
	z = m.G1
	l = z + 489912
	n = 10000
	e = base.I32_div_u_s(c, n)
	o = c - e*n
	p = 65535
	q = 100
	r = base.I32_div_u_s(o&p, q)
	s = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l+r<<(uint(s)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l+(o-r*q)&p<<(uint(s)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(j+-2))) = uint16(B)
	t = d + k
	if 9999999 < uint32(c) {
		d = t
		c = e
		goto b
	}
	f = t
	b = e
a:
	if 9 < uint32(b) {
		goto c
	}
	g = f
	h = b
d:
	if l1 == 0 {
		goto e
	}
	if h == 0 {
		i = g
		goto f
	}
e:
	y = g + -1
	E = m.G1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+489912+h<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l2+y))) = uint8(F)
	i = y
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 10 - i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2 + i
	return
c:
	u = f + -2
	C = m.G1
	v = 65535
	w = 100
	x = base.I32_div_u_s(b&v, w)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+489912+(b-x*w)&v<<1))))
	*(*uint16)(unsafe.Add(a, uint32(l2+u))) = uint16(D)
	g = u
	h = x
	goto d
}
func Fn1025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, u, j, k, e, l, n, o, p, q, g, c, f, v int32
	var r, s, t, w, b, x int32
	h = (l0 + 3) & -4
	if h == l0 {
		k = 0
		goto c
	}
	i = h - l0
	d = 0
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if u == 0 {
		s = d
		goto a
	}
	j = d + 1
	if i != j {
		d = j
		goto d
	}
	k = i
c:
	e = k
e:
	l = 16843008
	n = l0 + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(n+4)))
	q = -2139062144
	if (l-o|o)&(l-p|p)&q != q {
		c = e
		goto f
	}
	g = e + 8
	if uint32(g) <= uint32(l1+-8) {
		e = g
		goto e
	}
	c = g
f:
	if l1 == c {
		goto b
	}
	f = 0
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c+f))))
	if v == 0 {
		goto h
	}
	r = f + 1
	if l1-c != r {
		f = r
		goto g
	}
b:
	t = m.G1
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 206558
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t + 526692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if s+1 != l1 {
		goto b
	}
	return l0
h:
	s = f + c
	goto a
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, e, k, l, b, d, f, n, o, p, g, h int32
	var i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G2
	i = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(e+60)<<(uint(i)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(e+33)<<(uint(i)%64) | base.I64_extend_i32_u(l1)
	k = m.G1
	Fn975(m, l0, k+3760, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if d == 0 {
			o = m.G1
			p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
			if 0 < p {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if f == 0 {
			} else {
				m.T0[f].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			n = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if n == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn1096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, i, j, k, e, l, n, c, f, g int32
	var o, p, q, r, s int64
	h = m.G0
	b = h - 64
	m.G0 = b
	d = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if i != 2 {
		j = m.G1
		k = Fn272(m, j+511304, b+48)
		a = m.M
		e = k
	} else {
		e = d + 511308
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+8, l, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		Fn850(m, l0, b+48, l2, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, i, j, k, e, l, n, c, f, g int32
	var o, p, q, r, s int64
	h = m.G0
	b = h - 64
	m.G0 = b
	d = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if i != 2 {
		j = m.G1
		k = Fn272(m, j+511368, b+48)
		a = m.M
		e = k
	} else {
		e = d + 511372
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+8, l, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		Fn850(m, l0, b+48, l2, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, i, j, k, e, l, n, c, f, g int32
	var o, p, q, r, s int64
	h = m.G0
	b = h - 64
	m.G0 = b
	d = m.G1
	o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if i != 2 {
		j = m.G1
		k = Fn272(m, j+509356, b+48)
		a = m.M
		e = k
	} else {
		e = d + 509360
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+8, l, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		Fn850(m, l0, b+48, l2, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, n, c, i, j, d, o, p, q, r, s, t, e, k, u, l int32
	var b, v, f, g int32
	var w, x, y, z, A, B, C, D int64
	h = 0
	n = m.G0
	c = n - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, c+12)
	a = m.M
	if i < h {
		goto c
	}
	if i != 0 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 64
	return
b:
	f = c + 24
	A = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	g = 1
	goto a
e:
	Fn189(m, c+24)
	a = m.M
	goto b
f:
	e = c + 24
	k = 0
	u = m.G0
	l = 48
	b = u - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	m.G0 = b + l
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	g = 0
	goto a
c:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if q == 2 {
		goto g
	}
	Fn187(m, c+63)
	a = m.M
g:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if p != s {
		goto f
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, d, e, i, j int32
	var k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn1159(m, b+8, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn1159(m, b+8, l2)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h != 1 {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		} else {
			p = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
			s = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			if c == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(c+4)))
				if d == 0 {
				} else {
					e = d << 2 & -8
					if e+d == -17 {
					} else {
						i = *(*int32)(unsafe.Add(a, uint32(c)))
						m.Env.Free(m, i-e+-8)
						a = m.M
					}
				}
				m.Env.Free(m, c)
				a = m.M
			}
		}
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, e, k, l, b, d, f, n, o, p, g, h int32
	var i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G2
	i = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(e+60)<<(uint(i)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(e+33)<<(uint(i)%64) | base.I64_extend_i32_u(l1)
	k = m.G1
	Fn975(m, l0, k+3760, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if d == 0 {
			o = m.G1
			p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
			if 0 < p {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if f == 0 {
			} else {
				m.T0[f].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			n = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if n == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, e, k, l, b, d, f, n, o, p, g, h int32
	var i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G2
	i = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(e+60)<<(uint(i)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(e+32)<<(uint(i)%64) | base.I64_extend_i32_u(l1)
	k = m.G1
	Fn975(m, l0, k+3760, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if d == 0 {
			o = m.G1
			p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
			if 0 < p {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if f == 0 {
			} else {
				m.T0[f].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			n = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if n == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, c, p, q, r int32
	e = m.G0
	b = e - 16
	m.G0 = b
	switch l2 + -5 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	o = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(o+c)<<32 | base.I64_extend_i32_u(b)
	p = m.G1
	Fn975(m, l0+c, p+30104, b+c)
	a = m.M
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
b:
	m.G0 = b + 16
	return
e:
	r = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 + 4
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if i^1651666790|(j^25705) != 0 {
		goto f
	}
	k = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(k)
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if f^1869376609|(g^119) != 0 {
		goto a
	}
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l^1869506409|(n^25970) == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, o, p, q, r, f, h, s, i, b, t, g int32
	var j, k int32
	var u, v, w, x, y, z, A, B int64
	l = m.G0
	c = l - 48
	m.G0 = c
	d = m.Env.PyTuple_GetItem(m, l1, l2)
	a = m.M
	if d != 0 {
		goto a
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto d
	}
	f = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	m.G0 = b + i
e:
	g = c + 8
	y = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
d:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	k = 0
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, o, f, e, p, b, g, q, h, r, i, j, k, s int32
	var t, u, v, w, d, x, y int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		v = m.G1
		w = m.G0
		d = w - 16
		m.G0 = d
		x = m.G2
		*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(x+69)<<32 | base.I64_extend_i32_u(d+15)
		y = m.G1
		Fn217(m, y+3861, d, v+494496)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
		o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = *(*int32)(unsafe.Add(a, uint32(o)+180))
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(p)+4))
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		q = Fn318(m, f, e, c+12)
		a = m.M
		h = q & 255
		if h != 39 {
			i = h
		} else {
			r = Fn319(m, f, e)
			a = m.M
			i = r & 255
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		Fn698(m, l0, i, s, l2, t)
		a = m.M
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u + 1
		m.G0 = c + 16
		return
	}
}
func Fn1277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, o, p, e, f, q, g, h, r, s, t int32
	var d, u, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if k&24 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		if uint32(c) < 128 {
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
			d = 1
		} else {
			e = c&63 | -128
			f = int32(uint32(c) >> 6)
			if 2048 <= uint32(c) {
				g = int32(uint32(c) >> 12)
				h = f&63 | -128
				if 65535 < uint32(c) {
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(h)
					s = g&63 | -128
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
					t = int32(uint32(c)>>18) | -16
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
					d = 4
				} else {
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
					r = g | 224
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
					d = 3
				}
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
				q = f | 192
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				d = 2
			}
		}
		u = Fn439(m, l1, b+12, d)
		a = m.M
		i = u
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+16))
		p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l, c)
		a = m.M
		i = p
	}
	m.G0 = b + 16
	return i
}
func Fn1293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, l, c, n, d, e, g, b, o, f, h int32
	var p int64
	var q float64
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 0 {
		goto c
	}
	k = i
d:
	switch k {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	return
h:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		h = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = m.Env.Malloc(m, b)
	a = m.M
	if f == 0 {
		goto h
	}
	if b == 0 {
		h = f
		goto a
	}
	base.MemoryCopy(m, f, o, b)
	h = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = q
	return
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto j
	}
	g = 4
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	k = j ^ -2147483648
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c << 2
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto i
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, n, d)
	g = e
	goto b
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, g, e, D, c, h, r, s, E, t, u, i, j int32
	var F, G, H, I, J, k, K, L, N, O, P, l, f, Q, d, n int32
	var v, w, R, x, y, o, p, S, T, U, V, W, q, X, Y, z int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if B == 1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != g {
		k = g
		goto b
	}
	e = 1
	D = m.G0
	c = D - 16
	m.G0 = c
	h = e + g
	if uint32(e) <= uint32(h) {
		goto f
	}
	r = 0
	Fn257(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = m.G1
	Fn217(m, z+211340, 81, z+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(N)
	Fn647(m, l0, b, l2, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != -1 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != l {
		q = l
		goto d
	}
	f = 1
	Q = m.G0
	d = Q - 16
	m.G0 = d
	n = f + l
	if uint32(f) <= uint32(n) {
		goto g
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 44
	*(*uint8)(unsafe.Add(a, uint32(K+k))) = uint8(L)
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = J
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = 8
	u = s << 1
	if uint32(h) < uint32(u) {
		goto i
	}
	i = h
j:
	if uint32(i) < uint32(t) {
		goto k
	}
	j = i
l:
	Fn259(m, c+4, s, E, j, e, e)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 1 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = u
	goto j
k:
	j = t
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	m.G0 = c + 16
	goto h
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = 58
	*(*uint8)(unsafe.Add(a, uint32(X+q))) = uint8(Y)
	Fn647(m, l0, b, l4, l5)
	a = m.M
	goto c
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = W
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = 8
	y = w << 1
	if uint32(n) < uint32(y) {
		goto o
	}
	o = n
p:
	if uint32(o) < uint32(x) {
		goto q
	}
	p = o
r:
	Fn259(m, d+4, w, R, p, f, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 1 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = y
	goto p
q:
	p = x
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	m.G0 = d + 16
	goto n
}
func Fn1323(m *base.Module, l0 int32) {
	b := m.M
	var p, a, c, q, h, d, r, s, t, u, v, w, i, j, e, k int32
	var x, l, y, n, z, o, A, B, C, f, g int32
	p = m.G0
	a = p - 96
	m.G0 = a
	c = m.G1
	Fn253(m, a, c+42960, 21, c+42981, 2)
	b = m.M
	q = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+72)) = uint16(q)
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 90194313216
	h = c
	d = 0
c:
	r = *(*int32)(unsafe.Add(b, uint32(a)+48))
	Fn254(m, a+84, a)
	b = m.M
	s = *(*int32)(unsafe.Add(b, uint32(a)+84))
	if s != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+73)))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+72)))
	if u != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+68))
	w = *(*int32)(unsafe.Add(b, uint32(a)+64))
	e = w
	k = v
f:
	x = *(*int32)(unsafe.Add(b, uint32(a)+48))
	f = k - e
	g = x + e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 96
	return
a:
	if d != 0 {
		f = h
		g = d
		goto b
	}
	B = m.G1
	C = m.G1
	Fn296(m, C+76355, 43, B+494624)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(b, uint32(a)+64))
	y = *(*int32)(unsafe.Add(b, uint32(a)+92))
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = y
	n = r + l
	z = *(*int32)(unsafe.Add(b, uint32(a)+88))
	o = z - l
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+73)))
	if A != 1 {
		h = o
		d = n
		goto c
	}
	f = o
	g = n
	goto b
e:
	i = *(*int32)(unsafe.Add(b, uint32(a)+68))
	j = *(*int32)(unsafe.Add(b, uint32(a)+64))
	if i == j {
		goto a
	}
	e = j
	k = i
	goto f
}
func Fn1334(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, e, n, c, g, h, o, d, p, q, i, f int32
	var r, s, t, u, j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 1 {
		d = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = *(*int32)(unsafe.Add(a, uint32(p)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 513520
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 68004
		i = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		f = m.G2
		Fn230(m, l0, q, f+164, f+10, f+11, d+38165, i, b+8, d+41934, 6, d+41631, 28, 12)
		a = m.M
		m.G0 = b + 80
		return
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	e = m.G1
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	g = m.G2
	j = 32
	h = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+h)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	o = m.G1
	Fn217(m, o+3518, c+16, e+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1338(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, p, q, g, r, h, s, i, t, u, d int32
	var v, j, e, k, w int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if c <= -1 {
		u = m.G0
		d = u - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(v+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		p = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(p+66)<<32 | base.I64_extend_i32_u(l0+8)
		q = m.G1
		Fn214(m, b+12, q+32842, b+24)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+16))
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, r)
		a = m.M
		if h == 0 {
			w = m.G1
			Fn167(m, w+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if s == 0 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = t + -1
			m.G0 = b + 32
			return h
		}
	}
}
func Fn1344(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, c, d, e, o, p, q, f, g, r, h, s, i int32
	var t, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if d == 0 {
				p = m.G1
				q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
				if 0 < q {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if e == 0 {
				} else {
					m.T0[e].(func(*base.Module, int32))(m, d)
					a = m.M
				}
				o = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if o == 0 {
				} else {
					m.Env.Free(m, d)
					a = m.M
				}
			}
		}
	}
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	i = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if h != i {
		t = m.Env.PyType_IsSubtype(m, h, i)
		a = m.M
		j = base.B2i32(t != 0)
	} else {
		j = 1
	}
	m.G0 = b + 48
	return j
}
func Fn1351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, h, p, q, d, i, j, e, b, k, r, s, f, t, l int32
	var g, n, u, v, w int32
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if c <= -1 {
		s = m.G0
		f = s - 16
		m.G0 = f
		if c != -1 {
			n = m.G1
			Fn217(m, n+205496, 125, n+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = m.G2
			l = 8
			g = m.G1
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(t+l)<<32 | base.I64_extend_i32_u(g+525876)
			Fn217(m, g+3861, f+l, g+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		}
		j = m.Env.PyLong_FromLong(m, q)
		a = m.M
		if j == 0 {
			u = m.G1
			Fn167(m, u+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = m.Env.PyTuple_New(m, int32(1))
			a = m.M
			if e == 0 {
				v = m.G1
				Fn167(m, v+525588)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
				b = m.Env.PyTuple_New(m, int32(2))
				a = m.M
				if b == 0 {
					w = m.G1
					Fn167(m, w+525588)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
					k = m.G1
					r = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
					*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = r + -1
					return b
				}
			}
		}
	}
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, a, c, d, f, g, h, i, k int32
	j = m.G0
	e = 80
	a = j - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515804
	f = c + 515908
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 31
	g = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 29
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515420
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515892
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 30
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515876
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	h = 12
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + h
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	i = 8
	k = Fn947(m, l1, c+63971, 18, c+515924, i, a+h, i)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, j, d, f, g, h, k int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	g = 60
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 48
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 517812
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 84
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 518076
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 517484
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 72
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + g
	h = 7
	k = Fn947(m, l1, c+65759, 20, c+518092, h, a+4, h)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, d, c, e, g, h, j int32
	i = m.G0
	f = 80
	a = i - f
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d + 515436
	e = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 47
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 46
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 45
	g = d + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d + 517364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 49
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 9
	j = Fn947(m, l1, d+65345, 23, d+517380, h, a+4, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn1454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, f, a, c, d, e, g, i int32
	h = m.G0
	f = 64
	a = h - f
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 36
	e = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515452
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 48
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 49
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+64725, 14, c+516516, g, a+4, g)
	b = m.M
	m.G0 = a + f
	return i
}
func Fn1455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, a, d, c, f, g, h, i, k int32
	j = m.G0
	e = 64
	a = j - e
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 493440
	f = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	g = d + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	h = d + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	i = 7
	k = Fn947(m, l1, d+63640, 13, d+515820, i, a+4, i)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, a, d, c, f, g, h, i, k int32
	j = m.G0
	e = 64
	a = j - e
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 493440
	f = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	g = d + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	h = d + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	i = 7
	k = Fn947(m, l1, d+63551, 19, d+515820, i, a+4, i)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, a, d, c, f, g, h, i, k int32
	j = m.G0
	e = 64
	a = j - e
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 493440
	f = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	g = d + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	h = d + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	i = 7
	k = Fn947(m, l1, d+63580, 20, d+515820, i, a+4, i)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, e, a, d, c, f, g, h, i, j, l int32
	k = m.G0
	e = 64
	a = k - e
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 493440
	f = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	g = d + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	h = d + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + i
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	j = 7
	l = Fn947(m, l1, d+63683, i, d+515820, j, a+4, j)
	b = m.M
	m.G0 = a + e
	return l
}
func Fn1463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, e, a, c, d, f, g, h, i, k int32
	j = m.G0
	e = 80
	a = j - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515436
	f = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 29
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 516420
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	g = c + 515332
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515404
	h = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + h
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 30
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	i = 8
	k = Fn947(m, l1, c+67914, 21, c+518532, i, a+h, i)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517156
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 517140
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65307, 13, c+517172, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517156
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 517228
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65307, 13, c+517172, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517156
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 517244
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65307, 13, c+517172, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517156
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 517260
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65307, 13, c+517172, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493536
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	f = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 29
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515404
	g = 20
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 517564
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 30
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 515772
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 7
	j = Fn947(m, l1, c+65452, g, c+517580, h, a+4, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, b, f, u, h, i, j, k, l, n, o, v, w, x, p int32
	var q, y, d, e, r, z, A, g, s, B int32
	t = m.G0
	c = t - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto b
	}
	f = 1
	u = m.G1
	h = u + 489912
	i = 10000
	j = base.I32_div_u_s(b, i)
	k = b - j*i
	l = 65535
	n = 100
	o = base.I32_div_u_s(k&l, n)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+o<<(uint(f)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h+(k-o*n)&l<<(uint(f)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(w)
	d = f
	e = j
a:
	if b == 0 {
		goto c
	}
	if e == 0 {
		g = d
		goto d
	}
c:
	r = d + -1
	z = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+489912+e<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+r))) = uint8(A)
	g = r
d:
	s = 1
	B = Fn789(m, l1, s, s, 0, c+11+g, 5-g)
	a = m.M
	m.G0 = c + 16
	return B
b:
	if uint32(b) < 10 {
		d = 5
		e = b
		goto a
	}
	x = m.G1
	p = 100
	q = base.I32_div_u_s(b, p)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x+489912+(b-q*p)&65535<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(y)
	d = 3
	e = q
	goto a
}
func Fn1506(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, d, l, e, f, n, g, o, p, h, q, r, s, x int32
	var y, t, u, z, A int32
	var B, i, C, v, w, b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == -1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if k == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)))
				B = *(*int64)(unsafe.Add(a, uint32(d)))
				l = k
				e = d
				f = d + 8
				i = (B ^ -1) & -9187201950435737472
				for {
					if i != 0 {
						h = e
						q = f
						b = i
					} else {
						n = e
						g = f
						for {
							o = g + 8
							p = n + -96
							C = *(*int64)(unsafe.Add(a, uint32(g)))
							v = -9187201950435737472
							w = C & v
							if w == v {
								n = p
								g = o
								continue
							}
							break
							break
						}
						h = p
						q = o
						b = w ^ -9187201950435737472
					}
					r = 0
					s = h + (r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
					x = *(*int32)(unsafe.Add(a, uint32(s+-12)))
					if x == r {
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(s+-8)))
						m.Env.Free(m, y)
						a = m.M
					}
					t = l + -1
					if t != 0 {
						l = t
						e = h
						f = q
						i = (b + -1) & b
						continue
					}
					break
					break
				}
			}
			u = c * 12 & -8
			if u+c == -25 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)))
				m.Env.Free(m, z-u+-16)
				a = m.M
			}
		}
		if j == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			m.Env.Free(m, A)
			a = m.M
		}
	}
	return
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, z, A, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn302(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn302(m, o, l7, l8, l9, l10)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+208778, 1)
				a = m.M
				d = A
			} else {
				r = m.G1
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, r+75474, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, e, f, g, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn302(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn302(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn302(m, p, l11, l12, l13, l14)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 517004
	f = c + 516900
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 140
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 516916
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 136
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 516884
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 516868
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 516852
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 112
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65142, 13, c+516948, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1568(m *base.Module, l0 int32) {
	a := m.M
	var b, d, j, e, k, f, l, g, n, o, h, p, q, v, w, r int32
	var s int32
	var x, i, y, t, u, c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if d == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if j == 0 {
			} else {
				x = *(*int64)(unsafe.Add(a, uint32(b)))
				e = b
				k = j
				f = b + 8
				i = (x ^ -1) & -9187201950435737472
				for {
					if i != 0 {
						h = e
						p = f
						c = i
					} else {
						l = e
						g = f
						for {
							n = g + 8
							o = l + -128
							y = *(*int64)(unsafe.Add(a, uint32(g)))
							t = -9187201950435737472
							u = y & t
							if u == t {
								l = o
								g = n
								continue
							}
							break
							break
						}
						h = o
						p = n
						c = u ^ -9187201950435737472
					}
					q = h - base.I32_wrap_i64(base.I64_ctz(c))<<1&240
					v = *(*int32)(unsafe.Add(a, uint32(q+-16)))
					if v == 0 {
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(q+-12)))
						m.Env.Free(m, w)
						a = m.M
					}
					r = k + -1
					if r != 0 {
						e = h
						k = r
						f = p
						i = (c + -1) & c
						continue
					}
					break
					break
				}
			}
			s = d << 4
			if s+d == -25 {
			} else {
				m.Env.Free(m, b-s+-16)
				a = m.M
			}
		}
	}
	return
}
func Fn1614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 516932
	f = c + 516900
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 140
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 516916
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 136
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 516884
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 516868
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 516852
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 112
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn947(m, l1, c+65142, 13, c+516948, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, e, f, l, n, c, d, g, o, p, q, h, i int32
	var j int64
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = m.G2
	j = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(e+60)<<(uint(j)%64) | base.I64_extend_i32_u(l3)
	f = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(e+f)<<(uint(j)%64) | base.I64_extend_i32_u(b+f)
	l = m.G1
	Fn975(m, l0, l+3564, b+16)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if n == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l3)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
		if d == 0 {
			p = m.G1
			q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
			if 0 < q {
				h = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if g == 0 {
			} else {
				m.T0[g].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if o == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, a, d, e, c, j, k, l, n, g, o, p, q, h, r, s int32
	var t, f int32
	i = m.G0
	a = i - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	switch j {
	default:
		k = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(k+33)<<32 | base.I64_extend_i32_u(c+4)
		l = m.G1
		n = Fn306(m, e, d, l+33891, a+8)
		b = m.M
		f = n
	case 1:
		g = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + g
		o = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(o+293)<<32 | base.I64_extend_i32_u(a+g)
		p = m.G1
		q = Fn306(m, e, d, p+3861, a+8)
		b = m.M
		f = q
	case 2:
		h = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + h
		r = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(r+293)<<32 | base.I64_extend_i32_u(a+h)
		s = m.G1
		t = Fn306(m, e, d, s+486, a+8)
		b = m.M
		f = t
	}
	m.G0 = a + 16
	return f
}
func Fn1698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, h, d, n, o, p, q, r, e, i, s, j, b, t int32
	var f, k, u, v, w int32
	var x, y, z, A, B, C, D, E int64
	l = m.G0
	c = l - 96
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = m.Env.PyObject_Repr(m, g)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = Fn425(m, g, c+8, u, v)
	a = m.M
	m.G0 = c + 96
	return w
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto e
	}
	Fn187(m, c+95)
	a = m.M
e:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto c
	}
	e = c + 56
	i = 0
	s = m.G0
	j = 48
	b = s - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	m.G0 = b + j
f:
	f = c + 56
	B = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	k = 1
	goto b
d:
	Fn189(m, c+56)
	a = m.M
	goto f
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o int32
	var p, q, r int64
	d = m.G0
	b = d - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	switch l2 + -5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 13:
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(k+c)<<32 | base.I64_extend_i32_u(b)
	l = m.G1
	Fn975(m, l0+c, l+2898, b+c)
	a = m.M
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
b:
	m.G0 = b + 16
	return
g:
	o = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(o)
	goto b
f:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	r = int64(*(*uint16)(unsafe.Add(a, uint32(l1+16))))
	if p^8319100054835197299|(q^7164771209973754157)|(r^29541) == 0 {
		goto g
	}
	goto a
c:
	j = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(j)
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if h^1702258030|(i^114) != 0 {
		goto a
	}
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if e^1635216481|(f^29561) != 0 {
		goto a
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	goto b
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, g, s, t, e, j, f, k, l, u, c, v int32
	var n, w, d, x, h, i int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != q {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
		l = m.G1
		u = m.G0
		c = u - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 50908
		v = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(v)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + 495620
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2772(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if r == -1 {
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
			n = m.G1
			w = m.G0
			d = w - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 50868
			x = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(x)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = n + 495604
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn2772(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = 0
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
			s = m.Env.PyDict_Next(m, l2, l1, b+8, b+12)
			a = m.M
			if s != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t + -1
				e = *(*int32)(unsafe.Add(a, uint32(b)+8))
				j = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741824 <= j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+12))
				k = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < k {
					h = f
					i = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
					h = f
					i = e
				}
			} else {
				h = l1
				i = g
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			m.G0 = b + 16
			return
		}
	}
}
func Fn1715(m *base.Module) {
	a := m.M
	var l, b, n, o, p, f, q, g, d, r, s, h, i, j, t, e int32
	var u, c, v, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))))
	if o == 3 {
		goto b
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p + 500192
	Fn1826(m, b+8)
	a = m.M
b:
	f = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = uint8(g)
	if q != g {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = 0
	s = m.Env.PyEval_SaveThread(m)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	if h == i {
		goto c
	}
	m.Env.PyEval_RestoreThread(m, s)
	a = m.M
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	if t == 0 {
		goto a
	}
	Fn186(m)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	e = m.G1
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 39091
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 15
	v = m.G1
	k = v + 595224
	Fn784(m, 0, c+8, k, c+12, k, e+474870, 65, e+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, d, e, j, k, b, f, g int32
	var l, n int64
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn1791(m, c, l2, l3, 0, l4)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 2 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e+598352+d<<2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+(e+490476)))))
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
c:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 16
	return
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
}
func Fn1826(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, e, k, l, c, f, g, n, o, h, p, d, q, r int32
	var s, t int32
	var u, v, w, x, y, z int64
	i = m.G0
	b = i - 48
	m.G0 = b
	j = m.G1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))))
	if uint32(e) < 2 {
		goto b
	}
	switch e + -2 {
	default:
	case 1:
		goto a
	}
	h = m.G1
	p = m.G0
	d = p - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 204526
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h + 526044
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	s = m.G1
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = uint8(t)
	goto a
b:
	k = m.G1
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = uint8(l)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if c == f {
		goto d
	}
	if e != 1 {
		goto c
	}
	g = m.G1
	Fn217(m, g+475254, 93, g+595764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = m.G1
	o = m.G1
	Fn296(m, o+76355, 43, n+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, f, d, g, h, i, j, k, e, c, n int32
	var o, p, q int64
	l = m.G0
	b = l - 48
	m.G0 = b
	Fn1987(m, b+8, l1, l2, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == -1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 48
	return
d:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d != 0 {
		e = d
		goto a
	}
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		e = i
		goto a
	}
	k = m.G15
	*(*int32)(unsafe.Add(a, uint32(k))) = j + 1
	e = k
a:
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, f, g, l, h, i, n, j, c, o, d, e, p int32
	var q, r, s, t, u int64
	k = m.G0
	b = k - 48
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if f == 2 {
		goto d
	}
	g = f
e:
	Fn1260(m, b+8, l3, g&1, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
g:
	m.G0 = b + 48
	return
d:
	g = l1
	goto e
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch n {
	default:
	case 1:
		goto h
	case 2:
		j = h
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != -2 {
		goto i
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto g
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(j)
	goto b
h:
	if h&255 != 0 {
		goto b
	}
	j = 0
	goto a
j:
	p = m.G1
	Fn167(m, p+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.PyBytes_FromStringAndSize(m, c, o)
	a = m.M
	if d == 0 {
		goto j
	}
	if i < 1 {
		e = d
		goto c
	}
	m.Env.Free(m, c)
	a = m.M
	e = d
	goto c
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, i, j, k, f, d, q, c, g, l, r, n, h, s, t int32
	var u, v, w, o, e int32
	var x, y, z, A int64
	p = m.G0
	b = p - 16
	m.G0 = b
	Fn1314(m, b, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if f != k {
		goto b
	}
	d = l1 + 56
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 4
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = l << 1
	if uint32(g) < uint32(n) {
		goto e
	}
	h = g
f:
	Fn259(m, c+g, l, r, h, 8, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.MemoryCopy(m, l0, l1, int32(72))
	m.G0 = b + 16
	return
d:
	e = m.Env.Malloc(m, int32(48))
	a = m.M
	if e == 0 {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 3
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = w + f<<4
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(o))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = y
	goto c
e:
	h = n
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	m.G0 = c + 16
	goto b
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, e, f, d, g, h int32
	var k, l, n, o, p, q, r, s, t int64
	i = m.G0
	b = i - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	Fn816(m, b, l2, l1, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn2041(m, b+72, b+40, l3)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	c = b + 80
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, o, p, q, r, f, h, s, i, b, t, u int32
	var g, j, k int32
	var v, w, x, y, z, A, B, C int64
	l = m.G0
	c = l - 48
	m.G0 = c
	d = m.Env.PyObject_RichCompare(m, l1, l2, int32(1))
	a = m.M
	if d != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto e
	}
	f = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	m.G0 = b + i
f:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	g = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn605(m, l0, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, o, p, q, r, f, h, s, i, b, t, u int32
	var g, j, k int32
	var v, w, x, y, z, A, B, C int64
	l = m.G0
	c = l - 48
	m.G0 = c
	d = m.Env.PyObject_RichCompare(m, l1, l2, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto e
	}
	f = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	m.G0 = b + i
f:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	g = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn605(m, l0, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, o, p, q, r, f, h, s, i, b, t, u int32
	var g, j, k int32
	var v, w, x, y, z, A, B, C int64
	l = m.G0
	c = l - 48
	m.G0 = c
	d = m.Env.PyObject_RichCompare(m, l1, l2, int32(5))
	a = m.M
	if d != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto e
	}
	f = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	m.G0 = b + i
f:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	g = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn605(m, l0, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, o, p, q, r, f, h, s, i, b, t, u int32
	var g, j, k int32
	var v, w, x, y, z, A, B, C int64
	l = m.G0
	c = l - 48
	m.G0 = c
	d = m.Env.PyObject_RichCompare(m, l1, l2, int32(4))
	a = m.M
	if d != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if p == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if o == r {
		goto e
	}
	f = c + 8
	h = 0
	s = m.G0
	i = 48
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	m.G0 = b + i
f:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	g = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn605(m, l0, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2033(m *base.Module, l0 int32) {
	a := m.M
	var c, b, k, l, n, d, e, f, g, o, h, p, q, r, s, t int32
	var i, u, j, v, w, x, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if uint32(l) < uint32(c) {
			n = 0
		} else {
			n = c
		}
		d = l - n
		e = c - d
		if uint32(e) < uint32(b) {
			f = c
		} else {
			f = d + b
		}
		if f == d {
		} else {
			g = k + d<<2
			o = f - d
			for {
				h = *(*int32)(unsafe.Add(a, uint32(g)))
				p = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(h))) = q
					if q != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, h)
						a = m.M
					}
				}
				r = o + -1
				if r != 0 {
					g = g + 4
					o = r
					continue
				}
				break
				break
			}
		}
		if uint32(b) <= uint32(e) {
		} else {
			s = b - e
			if uint32(b) < uint32(s) {
				t = 0
			} else {
				t = s
			}
			i = k
			u = t
			for {
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				v = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < v {
				} else {
					w = v + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = w
					if w != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, j)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					i = i + 4
					u = x
					continue
				}
				break
				break
			}
		}
	}
	if c == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, y)
		a = m.M
	}
	return
}
func Fn2047(m *base.Module, l0 int32) {
	a := m.M
	var n, c, d, f, g, h, i, o, b, e, j, p, q, r, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		m.Env.X_Py_Dealloc(m, c)
		a = m.M
		return
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto e
	}
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	return
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if !(0 < r) {
		Fn224(m, b)
		a = m.M
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2051(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, d, n, o, p, q, e, r, c, f, s, g, h, i, j int32
	var k int32
	l = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n == 3 {
		goto e
	}
	o = Fn615(m, l0)
	a = m.M
	e = o
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
g:
	s = m.Env.PyErr_GivenExceptionMatches(m, c, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return base.B2i32(s != 0)
c:
	k = m.G1
	Fn217(m, k+211340, 81, k+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto c
	}
	e = l0 + 24
	goto f
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, d, c, e, i, j, k, f, s, g, l, h, n, t, o int32
	var p, q int32
	var u, v, w, x int64
	r = m.G0
	b = r - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(c) < uint32(i) {
		goto b
	}
	j = i
c:
	if uint32(j) <= uint32(d) {
		goto a
	}
	k = d
	f = d << 2
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(s+f)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
e:
	h = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn2388(m, b, l2, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 80
	return
a:
	q = -1
	goto g
b:
	j = c
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(c) < uint32(o) {
		goto h
	}
	p = o
i:
	if uint32(h) < uint32(p) {
		k = h
		f = f + 4
		goto d
	}
	goto a
h:
	p = c
	goto i
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, f, o, p, g, q, h int32
	var r, s, t, u, i, v, w, x, y int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
c:
	Fn297(m, b+40, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch l {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	d = m.G1
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 206343
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = m.G2
	i = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+f)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e+f)<<(uint(i)%64) | base.I64_extend_i32_u(c)
	o = m.G1
	Fn217(m, o+3518, c+16, d+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
e:
	h = -1
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	v = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	h = g
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn2388(m, b, l2, b+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == -1 {
		goto c
	}
	goto b
	goto b
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, f, o, p, g, q, h int32
	var r, s, t, u, i, v, w, x, y int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
c:
	Fn297(m, b+40, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch l {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	d = m.G1
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 206377
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = m.G2
	i = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+f)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e+f)<<(uint(i)%64) | base.I64_extend_i32_u(c)
	o = m.G1
	Fn217(m, o+3518, c+16, d+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
e:
	h = -1
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	v = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	h = g
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn2388(m, b, l2, b+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == -1 {
		goto c
	}
	goto b
	goto b
}
func Fn2083(m *base.Module, l0 int32) {
	a := m.M
	var d, b, k, c, l, e, f, n, o, g, h, i, j, p int32
	d = l0 + 220
	b = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if b == 0 {
		goto d
	}
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if 0 < l {
		goto e
	}
	Fn224(m, b)
	a = m.M
b:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if 0 < o {
		goto c
	}
	Fn224(m, c)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 2 {
		goto f
	}
	Fn2044(m, l0+16)
	a = m.M
f:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto a
	}
	Fn1271(m, d)
	a = m.M
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn2105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, e, f, i, g, d, j, k int32
	var l, n, o, p, q int64
	h = m.G0
	b = h - 64
	m.G0 = b
	c = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if i != 2 {
		Fn2106(m, b+24, b+12)
		a = m.M
		l = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if l != 1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			k = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 604716
		} else {
			n = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
			o = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 604716
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = e
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
		if j == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn2106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k, l, n, o, p, q int64
	e = m.G0
	b = e - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 604716
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn219(m, c+604712, b+68, c+493252)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn2111(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, e, d, f, g, n, h, i, o, b, p, q, r, s int32
	var j int32
	k = m.G0
	c = k - 112
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 2 {
		goto c
	}
	e = 8
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2115(m, c+e, d+e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	base.MemoryCopy(m, l0, c+8, int32(104))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto d
	}
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(h) < 2 {
		goto a
	}
	switch h + -2 {
	default:
	case 1:
		goto e
	}
	i = m.G1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 474617
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = m.G1
	Fn217(m, j+211340, 81, j+517636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 112
	return l0
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 4294967293 < uint32(r+-1) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.Env.Free(m, s)
	a = m.M
	goto a
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, f, d, g, h, i, j, k, e, c, n int32
	var o, p, q int64
	l = m.G0
	b = l - 48
	m.G0 = b
	Fn2198(m, b+8, l1, l2, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == -1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 48
	return
d:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d != 0 {
		e = d
		goto a
	}
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		e = i
		goto a
	}
	k = m.G15
	*(*int32)(unsafe.Add(a, uint32(k))) = j + 1
	e = k
a:
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn2145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, d, e, f, c, j, g, k, l int32
	var n, o, p, q, r int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == -2147483648 {
		goto a
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto b
	}
	e = b + 80
	Fn2183(m, e, l1)
	a = m.M
	f = b + 8
	Fn2184(m, f, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	c = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	base.MemoryCopy(m, d, f, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 96
	return
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= g {
		goto d
	}
	k = m.G15
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	l = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto c
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, f, g, k, h, c, l, d, e, n int32
	var o, p, q, r, s int64
	i = m.G0
	b = i - 48
	m.G0 = b
	Fn2222(m, b+8, l3, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 48
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch k {
	default:
	case 1:
		goto f
	case 2:
		h = f
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != -2 {
		goto g
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(h)
	goto b
f:
	if f&255 != 0 {
		goto b
	}
	h = 0
	goto a
h:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.PyBytes_FromStringAndSize(m, c, l)
	a = m.M
	if d == 0 {
		goto h
	}
	if g < 1 {
		e = d
		goto c
	}
	m.Env.Free(m, c)
	a = m.M
	e = d
	goto c
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, f, d, e, c int32
	var h, i, j, k, l, n, o int64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = b + 16
	Fn2183(m, f, l2)
	a = m.M
	Fn2184(m, b, f)
	a = m.M
	if l4 != 0 {
		goto b
	}
	e = 1
a:
	c = m.Env.Malloc(m, int32(48))
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
		h = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = o
		m.G0 = b + 32
		return
	}
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = m.Env.Malloc(m, l4)
	a = m.M
	if d == 0 {
		goto c
	}
	if l4 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l3, l4)
	e = d
	goto a
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, k, d, e, f, g, h int32
	i = m.G0
	b = i - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -2 {
		goto b
	}
	Fn2231(m, l0, l1, l2)
	a = m.M
c:
	m.G0 = b + 96
	return
d:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c != 0 {
		goto f
	}
	e = 1
a:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto d
	}
	g = b + 80
	Fn2183(m, g, l2)
	a = m.M
	h = b + 8
	Fn2184(m, h, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483560
	base.MemoryCopy(m, f, h, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, k, c)
	e = d
	goto a
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, n, d, o, p, q, r, s, e, g, t, h, b, u, f int32
	var i, j int32
	var v, w, x, y, z, A, B, C, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	n = m.Env.PyObject_GenericSetAttr(m, l1, l2, l3)
	a = m.M
	if n != -1 {
		k = 0
		goto b
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if q == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if p == s {
		goto e
	}
	e = c + 8
	g = 0
	t = m.G0
	h = 48
	b = t - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = b + h
f:
	f = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	k = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, e, f, d, g, h int32
	var k, l, n, o, p, q, r, s, t int64
	i = m.G0
	b = i - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	Fn816(m, b, l2, l1, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn2194(m, b+72, b+40, l3)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	c = b + 80
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, h, d, o, p, q, r, s, e, i, t, j, b int32
	var u, f, k, v, w, x, y int32
	var z, A, B, C, D, E, F, G int64
	l = m.G0
	c = l - 96
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	h = m.Env.PyObject_Repr(m, n)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = Fn425(m, v, c+8, w, x)
	a = m.M
	m.G0 = c + 96
	return y
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if q == 2 {
		goto e
	}
	Fn187(m, c+95)
	a = m.M
e:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if p == s {
		goto c
	}
	e = c + 56
	i = 0
	t = m.G0
	j = 48
	b = t - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	Fn3039(m, b+36, b+47)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = C
	m.G0 = b + j
f:
	f = c + 56
	D = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	k = 1
	goto b
d:
	Fn189(m, c+56)
	a = m.M
	goto f
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, f, d, g, h, i, j, k, e, c, n int32
	var o, p, q int64
	l = m.G0
	b = l - 48
	m.G0 = b
	Fn2345(m, b+8, l1, l2, l3, l4)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == -1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 48
	return
d:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d != 0 {
		e = d
		goto a
	}
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		e = i
		goto a
	}
	k = m.G15
	*(*int32)(unsafe.Add(a, uint32(k))) = j + 1
	e = k
a:
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, b, d, f int32
	if l4 != 0 {
		goto c
	}
	e = 1
a:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto d
	}
	if l2 == 0 {
		f = 1
		goto b
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto e
	}
	if l2 == 0 {
		f = d
		goto b
	}
	base.MemoryCopy(m, d, l1, l2)
	f = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483634
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
e:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = m.Env.Malloc(m, l4)
	a = m.M
	if c == 0 {
		goto f
	}
	if l4 == 0 {
		e = c
		goto a
	}
	base.MemoryCopy(m, c, l3, l4)
	e = c
	goto a
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, f, g, k, h, c, l, d, e, n int32
	var o, p, q, r, s int64
	i = m.G0
	b = i - 48
	m.G0 = b
	Fn2353(m, b+8, l3, l4, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 48
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch k {
	default:
	case 1:
		goto f
	case 2:
		h = f
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != -2 {
		goto g
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
a:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(h)
	goto b
f:
	if f&255 != 0 {
		goto b
	}
	h = 0
	goto a
h:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.PyBytes_FromStringAndSize(m, c, l)
	a = m.M
	if d == 0 {
		goto h
	}
	if g < 1 {
		e = d
		goto c
	}
	m.Env.Free(m, c)
	a = m.M
	e = d
	goto c
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, c, e, f, d, g, h int32
	var k, l, n, o, p, q, r, s, t int64
	i = m.G0
	b = i - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	Fn816(m, b, l2, l1, l5)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn2351(m, b+72, b+40, l3, l4)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	c = b + 80
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, g, b, d, e, h, i int32
	var j, k, l, n, o, p int64
	f = m.G0
	c = f - 48
	m.G0 = c
	Fn1266(m, c+8, l3, l1, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == -1 {
		goto b
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = c + 48
	return
d:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	p = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, d, o, p, q, r, s, e, g, t, h, b, u, f int32
	var i, j int32
	var v, w, x, y, z, A, B, C, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	n = m.Env.PySet_Add(m, l1, l2)
	a = m.M
	if -1 < n {
		k = 0
		goto b
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if q == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if p == s {
		goto e
	}
	e = c + 8
	g = 0
	t = m.G0
	h = 48
	b = t - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	Fn3039(m, b+36, b+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = b + h
f:
	f = c + 8
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	k = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, d, o, f, p, e, q, c, g, h, r int32
	var s, t, i int64
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	l = Fn439(m, b+28, l1, l2)
	a = m.M
	if l != 0 {
		e = m.G1
		q = m.G0
		c = q - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		r = m.G1
		Fn217(m, r+3518, c+16, e+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		d = m.Env.Malloc(m, int32(12))
		a = m.M
		if d == 0 {
			Fn2748(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
			t = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(d))) = t
			f = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
			p = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p + 493648
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
			m.G0 = b + 48
			return
		}
	}
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, f, d, g, h, i, j, k, e, c, n int32
	var o, p, q int64
	l = m.G0
	b = l - 48
	m.G0 = b
	Fn2526(m, b+8, l1, l2, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == -1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 48
	return
d:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d != 0 {
		e = d
		goto a
	}
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		e = i
		goto a
	}
	k = m.G15
	*(*int32)(unsafe.Add(a, uint32(k))) = j + 1
	e = k
a:
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn2475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, b, f, g, d, e, h int32
	var p, i, j, k, l, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		g = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		d = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = c + 48
		return
	}
}
func Fn2476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, e, f, d int32
	var n, g, h, i, j, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		d = m.G1
		g = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn2477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, b, f, g, d, e, h int32
	var p, i, j, k, l, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		g = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		d = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = c + 48
		return
	}
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, p, c, b, g, h, d, e, i int32
	var q, j, k, l, n, o int64
	f = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l2)+37)) = uint8(f)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == f {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		h = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		q = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
		d = m.G1
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
		n = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
		o = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = c + 48
		return
	}
}
func Fn2483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, e, f, d int32
	var n, g, h, i, j, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		d = m.G1
		g = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, f, g, k, h, c, l, d, e, n int32
	var o, p, q, r, s int64
	i = m.G0
	b = i - 48
	m.G0 = b
	Fn2534(m, b+8, l3, l4, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == -1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 48
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch k {
	default:
	case 1:
		goto f
	case 2:
		h = f
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != -2 {
		goto g
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
a:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(h)
	goto b
f:
	if f&255 != 0 {
		goto b
	}
	h = 0
	goto a
h:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.PyBytes_FromStringAndSize(m, c, l)
	a = m.M
	if d == 0 {
		goto h
	}
	if g < 1 {
		e = d
		goto c
	}
	m.Env.Free(m, c)
	a = m.M
	e = d
	goto c
}
func Fn2501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, b, f, g, d, e, h int32
	var p, i, j, k, l, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		g = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		d = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = c + 48
		return
	}
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, o, b, e, f, d int32
	var p, g, h, i, j, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((n+-1)&255) {
	} else {
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(o)
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		d = m.G1
		g = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, n, c, b, f, g, d int32
	var o, h, i, j, k, l int64
	e = 0
	n = m.G0
	c = n - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l2)+37)) = uint8(e)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == e {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		g = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		d = m.G1
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn2511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, n, c, b, f, g, d int32
	var o, h, i, j, k, l int64
	e = 0
	n = m.G0
	c = n - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l2)+37)) = uint8(e)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == e {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		g = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		d = m.G1
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn2569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, l, i, j, k, n, o, e, f, p, q, g, h, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		goto d
	}
	if b == c {
		goto a
	}
e:
	s = m.G1
	Fn2785(m, d, b, c, b, s+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = 1
	j = 0
	if uint32(b-c) < 3 {
		g = i
		h = j
		goto b
	}
	k = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if (n^12090|(o^47))&65535 != 0 {
		g = i
		h = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = c + 3
	if uint32(e) <= uint32(f) {
		g = i
		h = j
		goto b
	}
	if uint32(b) < uint32(e) {
		goto c
	}
	if f == 0 {
		goto f
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if p <= -65 {
		goto c
	}
f:
	if e == b {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	if q <= -65 {
		goto c
	}
g:
	g = d + f
	h = e - f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if l < -64 {
		goto e
	}
	goto a
c:
	r = m.G1
	Fn2785(m, d, b, f, e, r+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, c, d, f, q, h, r, s, t, u, v, i, w, x, y int32
	var z, j, e, k, l, n, g, A, B, o, C int32
	p = m.G0
	b = p - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(d) < uint32(f) {
		goto d
	}
	if d == f {
		goto b
	}
e:
	C = m.G1
	Fn2785(m, c, f, 0, d, C+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 0
	switch d + -2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		j = h
	}
j:
	e = j
a:
	if e == 0 {
		o = h
		goto k
	}
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(k)
	n = 46
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
c:
	Fn996(m, b, b+8)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(A) < 4 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 757952120 {
		goto c
	}
l:
	o = base.B2i32(g != 0)
k:
	m.G0 = b + 48
	return o
d:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if q < -64 {
		goto e
	}
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	j = base.B2i32(z == 1701603686)
	goto j
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = c + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if (v^29559|(w^115))&65535 != 0 {
		goto n
	}
	e = 1
	goto a
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e = base.B2i32(u == 29559)
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	e = base.B2i32(s^1886680168|(t^115) == 0)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1886680168 {
		goto m
	}
	e = 1
	goto a
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.B2i32((x^29798|(y^112))&65535 == 0)
	goto a
}
func Fn2580(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, i, a, c, d, j, k, l, e, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 1 {
		goto e
	}
	f = 0
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	a = i + 1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j != 0 {
		goto f
	}
	if a == 0 {
		goto b
	}
	if uint32(a) < uint32(c) {
		goto g
	}
	if c == a {
		goto b
	}
h:
	l = m.G1
	Fn2785(m, d, c, a, c, l+596088)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(e) < uint32(a) {
		goto a
	}
	if uint32(c) < uint32(e) {
		goto a
	}
	if c == a {
		goto d
	}
	if a == 0 {
		goto i
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(d+a))))
	if n <= -65 {
		goto a
	}
i:
	if e == c {
		goto d
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(d+e))))
	if o <= -65 {
		goto a
	}
d:
	f = d + a
	g = e - a
	goto c
b:
	f = d + a
	g = c - a
	goto c
g:
	k = int32(*(*int8)(unsafe.Add(b, uint32(d+a))))
	if k < -64 {
		goto h
	}
	goto b
a:
	p = m.G1
	Fn2785(m, d, c, a, e, p+596728)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, d, h, t, i, u, v, w, e, j, k, x, c, y int32
	var l, z, A, B, n, o, C, D, f, E, p, g, q int32
	r = m.G0
	b = r - 48
	m.G0 = b
	s = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if d <= -1 {
		goto a
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = d + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	if t == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	i = 8
	Fn2582(m, b+i, l0+i)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = v
d:
	o = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = C + -1
	m.G0 = b + 48
	return n
a:
	D = m.G0
	f = D - 16
	m.G0 = f
	if d != -1 {
		goto e
	}
	E = m.G2
	p = 8
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(E+p)<<32 | base.I64_extend_i32_u(g+525876)
	Fn217(m, g+3861, f+p, g+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w != 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
h:
	n = 0
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, j, A, B)
	a = m.M
	goto h
f:
	k = m.G1
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 205295
	y = m.G2
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(y+l)<<32 | base.I64_extend_i32_u(c)
	z = m.G1
	Fn217(m, z+3861, c+l, k+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = m.G1
	Fn217(m, q+205496, 125, q+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, c, g, p, q, h, r, i, d, j, s, t, e, u int32
	var k, f, l, v, w int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if c <= -1 {
		t = m.G0
		e = t - 16
		m.G0 = e
		if c != -1 {
			l = m.G1
			Fn217(m, l+205496, 125, l+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			u = m.G2
			k = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u+k)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+k, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn568(m, b+4, l0+8)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, r)
		a = m.M
		if i == 0 {
			v = m.G1
			Fn167(m, v+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if q < 1 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			d = m.Env.PyTuple_New(m, int32(1))
			a = m.M
			if d == 0 {
				w = m.G1
				Fn167(m, w+525588)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
				j = m.G1
				s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
				*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = s + -1
				m.G0 = b + 16
				return d
			}
		}
	}
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, t, n, u, o, j, v, w, aQ, aR, aS, x, y, z, A, aT int32
	var ai, f, B, C, D, E, aj, ak, al, am, an, ao, aU, aV, aW, p int32
	var q, k, F, G, aX, aY, aZ, H, I, J, K, a0, ap, g, L, N int32
	var O, P, aq, ar, as, at, au, av, a1, a2, a3, r, s, l, Q, R int32
	var a4, a5, a6, S, T, U, V, a7, aw, h, W, X, Y, Z, ax, ay int32
	var az, aA, aB, aC, a8, a9, ba, aa, ab, ac, ad, bb, aD, i, ae, af int32
	var ag, ah, aE, aF, aG, aH, aI, aJ, bc, bd, aK, c, be, bf, bg, bh int32
	var aL, d, bi, bj, bk, bl, aM, e, bm, bn int32
	var aN, aO, aP int64
	if uint32(l3) < 8 {
		aa = l0
		ab = l1
		ac = l2
		goto a
	}
	b = int32(uint32(l3) >> 3)
	t = b << 4
	n = l0 + t
	u = b * 28
	o = l0 + u
	if uint32(b) < 8 {
		x = l0
		y = n
		z = o
		goto b
	}
	j = int32(uint32(b) >> 3)
	v = j << 4
	w = j * 28
	aQ = Fn2643(m, l0, l0+v, l0+w, j, l4)
	a = m.M
	aR = Fn2643(m, n, n+v, n+w, j, l4)
	a = m.M
	aS = Fn2643(m, o, o+v, o+w, j, l4)
	a = m.M
	x = aQ
	y = aR
	z = aS
b:
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)))
	f = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(f) <= uint32(A) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(f) <= uint32(B) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(f) <= uint32(C) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	E = 12
	aj = *(*int32)(unsafe.Add(a, uint32(D+B*E)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(D+A*E)+8))
	al = base.B2i32(uint32(aj) < uint32(ak))
	am = *(*int32)(unsafe.Add(a, uint32(D+C*E)+8))
	if al^base.B2i32(uint32(am) < uint32(aj)) != 0 {
		goto f
	}
	an = y
g:
	if al^base.B2i32(uint32(am) < uint32(ak)) != 0 {
		goto h
	}
	ao = an
i:
	p = l1 + t
	q = l1 + u
	if uint32(b) < 8 {
		H = l1
		I = p
		J = q
		goto j
	}
	k = int32(uint32(b) >> 3)
	F = k << 4
	G = k * 28
	aX = Fn2643(m, l1, l1+F, l1+G, k, l4)
	a = m.M
	aY = Fn2643(m, p, p+F, p+G, k, l4)
	a = m.M
	aZ = Fn2643(m, q, q+F, q+G, k, l4)
	a = m.M
	H = aX
	I = aY
	J = aZ
j:
	K = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(g) <= uint32(K) {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(g) <= uint32(L) {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(g) <= uint32(N) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	P = 12
	aq = *(*int32)(unsafe.Add(a, uint32(O+L*P)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(O+K*P)+8))
	as = base.B2i32(uint32(aq) < uint32(ar))
	at = *(*int32)(unsafe.Add(a, uint32(O+N*P)+8))
	if as^base.B2i32(uint32(at) < uint32(aq)) != 0 {
		goto n
	}
	au = I
o:
	if as^base.B2i32(uint32(at) < uint32(ar)) != 0 {
		goto p
	}
	av = au
q:
	r = l2 + t
	s = l2 + u
	if uint32(b) < 8 {
		S = l2
		T = r
		U = s
		goto r
	}
	l = int32(uint32(b) >> 3)
	Q = l << 4
	R = l * 28
	a4 = Fn2643(m, l2, l2+Q, l2+R, l, l4)
	a = m.M
	a5 = Fn2643(m, r, r+Q, r+R, l, l4)
	a = m.M
	a6 = Fn2643(m, s, s+Q, s+R, l, l4)
	a = m.M
	S = a4
	T = a5
	U = a6
r:
	V = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(h) <= uint32(V) {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(h) <= uint32(W) {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(h) <= uint32(X) {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Z = 12
	ax = *(*int32)(unsafe.Add(a, uint32(Y+W*Z)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Y+V*Z)+8))
	az = base.B2i32(uint32(ax) < uint32(ay))
	aA = *(*int32)(unsafe.Add(a, uint32(Y+X*Z)+8))
	if az^base.B2i32(uint32(aA) < uint32(ax)) != 0 {
		goto v
	}
	aB = T
w:
	if az^base.B2i32(uint32(aA) < uint32(ay)) != 0 {
		goto x
	}
	aC = aB
y:
	aa = ao
	ab = av
	ac = aC
a:
	ad = *(*int32)(unsafe.Add(a, uint32(aa)))
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	aD = *(*int32)(unsafe.Add(a, uint32(bb)))
	i = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(i) <= uint32(ad) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(i) <= uint32(ae) {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(i) <= uint32(af) {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ah = 12
	aE = *(*int32)(unsafe.Add(a, uint32(ag+ae*ah)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag+ad*ah)+8))
	aG = base.B2i32(uint32(aE) < uint32(aF))
	aH = *(*int32)(unsafe.Add(a, uint32(ag+af*ah)+8))
	if aG^base.B2i32(uint32(aH) < uint32(aE)) != 0 {
		goto C
	}
	aI = ab
D:
	if aG^base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto E
	}
	aJ = aI
F:
	return aJ
e:
	aW = m.G1
	Fn234(m, C, f, aW+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G1
	Fn234(m, B, f, aV+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = m.G1
	Fn234(m, A, f, aU+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = z
	goto g
h:
	ao = x
	goto i
m:
	a3 = m.G1
	Fn234(m, N, g, a3+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = m.G1
	Fn234(m, L, g, a2+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a1 = m.G1
	Fn234(m, K, g, a1+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = J
	goto o
p:
	av = H
	goto q
u:
	ba = m.G1
	Fn234(m, X, h, ba+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a9 = m.G1
	Fn234(m, W, h, a9+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a8 = m.G1
	Fn234(m, V, h, a8+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = U
	goto w
x:
	aC = S
	goto y
B:
	bk = m.G1
	bl = m.G0
	aM = 32
	e = bl - aM
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	bm = m.G2
	aP = base.I64_extend_i32_u(bm+aM) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP | base.I64_extend_i32_u(e+12)
	bn = m.G1
	Fn217(m, bn+1375, e+16, bk+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bg = m.G1
	bh = m.G0
	aL = 32
	d = bh - aL
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	bi = m.G2
	aO = base.I64_extend_i32_u(bi+aL) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aO | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aO | base.I64_extend_i32_u(d+12)
	bj = m.G1
	Fn217(m, bj+1375, d+16, bg+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bc = m.G1
	bd = m.G0
	aK = 32
	c = bd - aK
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	be = m.G2
	aN = base.I64_extend_i32_u(be+aK) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN | base.I64_extend_i32_u(c+12)
	bf = m.G1
	Fn217(m, bf+1375, c+16, bc+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aI = ac
	goto D
E:
	aJ = aa
	goto F
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, w, d, x, b, f, o, y, p, g, q, z, A, B, C int32
	var D, h, i, E, F, c, j, r, G, s, k, H, I, J, K, L int32
	var l, N, t, u, v int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 65536 <= uint32(n) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != w {
		goto a
	}
	d = l0 + 12
	x = m.G0
	b = x - 16
	m.G0 = b
	f = 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = o << 1
	if uint32(f) < uint32(p) {
		goto d
	}
	g = f
e:
	q = 4
	Fn2655(m, b+f, o, y, g, q, q)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, A, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = m.G1
	Fn217(m, v+68676, 111, v+519188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D+e<<2))) = n
	h = m.Env.Malloc(m, l2)
	a = m.M
	if h == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, h, l1, l2)
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != E {
		goto b
	}
	F = m.G0
	c = F - 16
	m.G0 = c
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = r << 1
	if uint32(j) < uint32(s) {
		goto i
	}
	k = j
j:
	Fn2655(m, c+j, r, G, k, 4, 12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, I, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto a
d:
	g = p
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	m.G0 = b + 16
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = L + i*12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N + l2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(t) < uint32(l2) {
		goto m
	}
	u = l2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	return
i:
	k = s
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	m.G0 = c + 16
	goto b
m:
	u = t
	goto n
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, c, am, an, ao, H, u, g, f, I, ap, p, aq, q, ar, r int32
	var v, j, w, J, x, K, L, N, O, P, Q, R, S, T, y, k int32
	var z, U, V, A, W, l, B, X, Y, Z, aa, ab, ac, C, i, D int32
	var n, E, ad, F, d, e, as, at, o, au, av, ae, G, af, ag, aw int32
	var s, ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG, ah, h, aH, aI int32
	var t, ai, aj, ak int64
	al = m.G0
	c = al - 32
	m.G0 = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+256)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+257)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+258)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ao)
	if uint32(l5) < uint32(l4) {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 19
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 18
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 17
	H = c + 8
	u = c + 20
	g = l2 + l4
	f = l2 + l5
	I = 0
	if uint32(g) < uint32(f) {
		goto f
	}
	d = g
	e = I
a:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if as&1 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = at - g + l4
	if uint32(l3) <= uint32(o) {
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+au))))
	ae = o - av
	if uint32(o) < uint32(ae) {
		goto i
	}
	G = ae
j:
	if uint32(G) < uint32(l4) {
		goto k
	}
	af = G
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = c + 32
	return
h:
	aF = m.G1
	aG = m.G0
	ah = 32
	h = aG - ah
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	aH = m.G2
	ak = base.I64_extend_i32_u(aH+ah) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ak | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ak | base.I64_extend_i32_u(h+12)
	aI = m.G1
	Fn217(m, aI+1375, h+16, aF+519172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G1
	s = aw + 521396
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto n
	}
	if uint32(l3) < uint32(l5) {
		goto o
	}
	ay = m.G2
	t = base.I64_extend_i32_u(ay+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	az = m.G1
	Fn217(m, az+1206, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 3 < uint32(f-g) {
		goto q
	}
	v = 1
	j = g
r:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == w {
		d = j
		e = v
		goto a
	}
	if r == w {
		d = j
		e = v
		goto a
	}
	if q == w {
		d = j
		e = v
		goto a
	}
	J = j + 1
	if J != f {
		j = J
		goto r
	}
	F = f + -1
d:
	d = F
	e = 0
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	K = r * 16843009
	L = x ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto e
	}
	O = q * 16843009
	P = x ^ O
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		goto e
	}
	R = p * 16843009
	S = x ^ R
	T = -2139062144
	if (16843008-S|S)&T == T {
		goto s
	}
e:
	y = 1
	k = g
t:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == z {
		d = k
		e = y
		goto a
	}
	if r == z {
		d = k
		e = y
		goto a
	}
	if q == z {
		d = k
		e = y
		goto a
	}
	U = k + 1
	if U != f {
		k = U
		goto t
	}
	F = f + -1
	goto d
s:
	V = -4
	A = g&V + 4
	W = f + V
	if uint32(W) < uint32(A) {
		i = A
		goto b
	}
	l = A
u:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	X = B ^ K
	Y = -2139062144
	if (16843008-X|X)&Y != Y {
		i = l
		goto b
	}
	Z = B ^ O
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		i = l
		goto b
	}
	ab = B ^ R
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		i = l
		goto b
	}
	C = l + 4
	if uint32(C) <= uint32(W) {
		l = C
		goto u
	}
	i = C
b:
	if !(uint32(i) < uint32(f)) {
		d = i
		e = I
		goto a
	}
	D = 1
	n = i
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == E {
		d = n
		e = D
		goto a
	}
	if r == E {
		d = n
		e = D
		goto a
	}
	if q == E {
		d = n
		e = D
		goto a
	}
	ad = n + 1
	if ad != f {
		n = ad
		goto v
	}
	F = f + -1
	goto d
g:
	ag = 0
	goto m
i:
	G = 0
	goto j
k:
	af = l4
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	aE = m.G1
	Fn217(m, aE+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aC = m.G2
	aj = base.I64_extend_i32_u(aC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj | base.I64_extend_i32_u(b+8)
	aD = m.G1
	Fn217(m, aD+1881, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aA = m.G2
	ai = base.I64_extend_i32_u(aA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai | base.I64_extend_i32_u(b+8)
	aB = m.G1
	Fn217(m, aB+1824, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, r, f, g, h, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+69220, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, e+460009, 3, b+4, q+272)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+69294, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+69246, 5, b+4, p+272)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, d, i, g, r, s, t, u, j, h, k, v, e, w, b, x int32
	var y, z, A, B, C, D, l, E, c, F, n int32
	var f, o, p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	i = l5 - l4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(i) < uint32(g) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, d, l1, d+8, l2+l4, i, r, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if u&1 == j {
		goto c
	}
	h = t + l4
	k = h + g
	if uint32(k) < uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
c:
	m.G0 = d + 16
	return
d:
	l = m.G1
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 206688
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + 527568
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = 0
	goto e
a:
	v = m.G1
	e = v + 521332
	w = m.G0
	b = w - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto f
	}
	if uint32(l3) < uint32(l5) {
		goto g
	}
	x = m.G2
	f = base.I64_extend_i32_u(x+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	y = m.G1
	Fn217(m, y+1206, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	D = m.G1
	Fn217(m, D+1881, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	B = m.G2
	p = base.I64_extend_i32_u(B+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	C = m.G1
	Fn217(m, C+1881, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	z = m.G2
	o = base.I64_extend_i32_u(z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	A = m.G1
	Fn217(m, A+1824, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, n, h, o, B, b, C, g, i, p, q, D, j, E, F, f int32
	var k, r, G, s, l, t, H, I, J, K, L, N, O, P, Q, u int32
	var c, R, S, v, T, d, U, w, V, W, x, e, X, Y int32
	var y, z int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = int32(uint32(l1) >> (uint(A) % 32))
	if uint32(n) < 2 {
		goto c
	}
	if l4 == 0 {
		goto d
	}
	h = n + -2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) <= uint32(h) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = B + h*12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = l4
	i = C + 4
f:
	if uint32(l3) <= uint32(g) {
		w = g
		goto a
	}
	p = l2 + g<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != E {
		goto b
	}
	F = m.G0
	f = F - 16
	m.G0 = f
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = r << 1
	if uint32(k) < uint32(s) {
		goto g
	}
	l = k
h:
	t = 4
	Fn2655(m, f+k, r, G, l, t, t)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, I, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = m.G1
	W = m.G0
	x = 32
	e = W - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	X = m.G2
	z = base.I64_extend_i32_u(X+x) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z | base.I64_extend_i32_u(e+12)
	Y = m.G1
	Fn217(m, Y+1375, e+16, V+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G1
	T = m.G0
	d = T - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 68596
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v + 518756
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(l3) <= uint32(l4) {
		w = l4
		goto a
	}
	P = m.G1
	Q = m.G0
	u = 32
	c = Q - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	R = m.G2
	y = base.I64_extend_i32_u(R+u) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+12)
	S = m.G1
	Fn217(m, S+1375, c+16, P+518772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G1
	O = m.G1
	Fn296(m, O+76355, 43, N+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(L+j<<2))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	if q != 0 {
		g = q
		i = i + 4
		goto f
	}
	goto j
g:
	l = s
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	m.G0 = f + 16
	goto b
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, z, A, n, e, g, o, B, h, C, f, i, p, D, q, j int32
	var E, F, G, H, I, k, r, s, J, K, L, t, b, N, O, P int32
	var Q, u, c, R, S, T, U, v, d, V, W int32
	var w, x, y int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) <= uint32(l2) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+l2*20)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	g = A
c:
	if uint32(e) <= uint32(g) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+g<<3)+4))
	if o != 0 {
		g = o
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e != B {
		k = n
		goto a
	}
	h = l1 + 36
	C = m.G0
	f = C - 16
	m.G0 = f
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = p << 1
	if uint32(i) < uint32(q) {
		goto e
	}
	j = i
f:
	Fn2655(m, f+i, p, D, j, 4, 8)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E != 1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G1
	U = m.G0
	v = 32
	d = U - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	V = m.G2
	y = base.I64_extend_i32_u(V+v) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y | base.I64_extend_i32_u(d+12)
	W = m.G1
	Fn217(m, W+1375, d+16, T+520936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G1
	Q = m.G0
	u = 32
	c = Q - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	R = m.G2
	x = base.I64_extend_i32_u(R+u) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+12)
	S = m.G1
	Fn217(m, S+1375, c+16, P+520920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e + 1
	r = k + e<<3
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = l3
	if g != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(s) <= uint32(l2) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(J+l2*20)+8)) = e
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = I
	goto a
e:
	j = q
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	m.G0 = f + 16
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(k+g<<3)+4)) = e
	goto j
i:
	K = m.G1
	L = m.G0
	t = 32
	b = L - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	N = m.G2
	w = base.I64_extend_i32_u(N+t) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+12)
	O = m.G1
	Fn217(m, O+1375, b+16, K+520952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2756(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, c, d, g, h, i, s, t, j, u, v, w, k, b, x int32
	var y, l int32
	var n, z, o, p, A, q, e int64
	if 125951 < uint32(l0) {
		l = 0
		goto b
	}
	f = m.G1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f+74589+int32(uint32(l0)>>10)))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f+81624+r<<4+int32(uint32(l0)>>6)&15))))
	if uint32(c) < 62 {
		goto c
	}
	d = c + -62
	if 83 <= uint32(c) {
		goto d
	}
	g = m.G1
	h = 1
	i = g + 81080 + d<<(uint(h)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	n = base.I64_extend_i32_u(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = *(*int64)(unsafe.Add(a, uint32(g+81128+t<<3)))
	j = h << (uint(d) % 32)
	if j&1046526 != 0 {
		goto e
	}
	o = -1
f:
	p = z ^ o
	if j&1247233 == 0 {
		goto g
	}
	e = base.I64_rotl(p, n&255)
a:
	l = base.I32_wrap_i64(int64(uint64(e) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
b:
	return l & 1
d:
	v = m.G1
	w = m.G0
	k = 32
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	x = m.G2
	q = base.I64_extend_i32_u(x+k) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
	y = m.G1
	Fn217(m, y+1375, b+16, v+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(u+81128+c<<3)))
	e = A
	goto a
e:
	o = 0
	goto f
g:
	e = int64(uint64(p) >> (uint(n) % 64))
	goto a
}
func Fn2757(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, c, d, g, h, i, s, t, j, u, v, w, k, b, x int32
	var y, l int32
	var n, z, o, p, A, q, e int64
	if 127807 < uint32(l0+-192) {
		l = 0
		goto b
	}
	f = m.G1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f+74712+int32(uint32(l0)>>10)))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f+82368+r<<4+int32(uint32(l0)>>6)&15))))
	if uint32(c) < 46 {
		goto c
	}
	d = c + -46
	if 71 <= uint32(c) {
		goto d
	}
	g = m.G1
	h = 1
	i = g + 81944 + d<<(uint(h)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	n = base.I64_extend_i32_u(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = *(*int64)(unsafe.Add(a, uint32(g+82000+t<<3)))
	j = h << (uint(d) % 32)
	if j&33539069 != 0 {
		goto e
	}
	o = -1
f:
	p = z ^ o
	if j&4258818 == 0 {
		goto g
	}
	e = base.I64_rotl(p, n&255)
a:
	l = base.I32_wrap_i64(int64(uint64(e) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
b:
	return l & 1
d:
	v = m.G1
	w = m.G0
	k = 32
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	x = m.G2
	q = base.I64_extend_i32_u(x+k) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
	y = m.G1
	Fn217(m, y+1375, b+16, v+521852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(u+82000+c<<3)))
	e = A
	goto a
e:
	o = 0
	goto f
g:
	e = int64(uint64(p) >> (uint(n) % 64))
	goto a
}
func Fn2762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn2750(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, c, d, y, h, p, q, r, e, f, s, t, z, u, A, v int32
	var w, i, a, j, g, B, k, x, l, n int32
	o = (l2 + 3) & -4
	if o == l2 {
		goto d
	}
	c = o - l2
	d = 0
e:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d))))
	if y == l1&255 {
		l = d
		n = 1
		goto a
	}
	h = d + 1
	if c != h {
		d = h
		goto e
	}
	p = l3 + -8
	if uint32(p) < uint32(c) {
		a = c
		j = h
		goto b
	}
	q = c
	r = p
f:
	e = l1 & 255 * 16843009
	f = q
g:
	s = 16843008
	t = l2 + f
	z = *(*int32)(unsafe.Add(b, uint32(t)))
	u = z ^ e
	A = *(*int32)(unsafe.Add(b, uint32(t+4)))
	v = A ^ e
	w = -2139062144
	if (s-u|u)&(s-v|v)&w != w {
		a = f
		j = e
		goto b
	}
	i = f + 8
	if uint32(i) <= uint32(r) {
		f = i
		goto g
	}
	a = i
	j = e
b:
	if l3 == a {
		x = j
		goto c
	}
	g = 0
h:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a+g))))
	if B == l1&255 {
		goto i
	}
	k = g + 1
	if l3-a == k {
		x = k
		goto c
	}
	g = k
	goto h
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	return
d:
	q = 0
	r = l3 + -8
	goto f
c:
	l = x
	n = 0
	goto a
i:
	l = g + a
	n = 1
	goto a
}
func Fn2817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, e, h, n, i, j, o, p, q, d, f, g, r, k int32
	var s int32
	c = l1
	l = m.G0
	b = l - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		d = 1
	} else {
		e = c&63 | -128
		h = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			i = int32(uint32(c) >> 12)
			j = h&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
				p = i&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
				q = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
				o = i | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
			n = h | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
			d = 2
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f + d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = base.B2i32(uint32(g) < uint32(f)) | base.B2i32(uint32(r) < uint32(g))
	if k != 0 {
	} else {
		if d == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			base.MemoryCopy(m, s+f, b+12, d)
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	}
	return k
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, a, d, k, e, l, f, n, g, o, h, i, c int32
	j = m.G0
	a = j - 32
	m.G0 = a
	if uint32(l2) < 65536 {
		e = l2
		goto b
	}
	Fn2828(m, a+24, l0, int32(uint32(l2)>>10)+-10304)
	b = m.M
	d = -1
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	switch k + d {
	case 0, 2:
		goto d
	default:
		c = d
	}
a:
	m.G0 = a + 32
	return c
b:
	Fn2828(m, a+16, l0, e)
	b = m.M
	l = *(*int32)(unsafe.Add(b, uint32(a)+16))
	if l != 1 {
		c = -1
		goto a
	}
	if uint32(l1) < 65536 {
		g = l1
		goto c
	}
	Fn2828(m, a+8, l0, int32(uint32(l1)>>10)+-10304)
	b = m.M
	f = -1
	n = *(*int32)(unsafe.Add(b, uint32(a)+8))
	switch n + f {
	case 0, 2:
		goto e
	default:
		c = f
		goto a
	}
d:
	e = l2&1023 | -9216
	goto b
c:
	Fn2828(m, a, l0, g)
	b = m.M
	o = *(*int32)(unsafe.Add(b, uint32(a)))
	if o != 2 {
		c = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if uint32(h^55296+-1114112) < 4293855232 {
		goto f
	}
	i = h
g:
	c = i
	goto a
e:
	g = l1&1023 | -9216
	goto c
f:
	i = -1
	goto g
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, e, f, l, c, n, g, h, o, i, p, j int32
	var q, r, s, t, u, v int64
	k = m.G0
	b = k - 64
	m.G0 = b
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l1 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 2 {
		Fn2901(m, b+24, l1, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if r != 1 {
			i = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p != 0 {
				j = c
			} else {
				j = i
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = e
		o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
		if o == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn2887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch f {
	default:
		g = m.G1
		h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, g+203453, 4)
		a = m.M
		return h
	case 1:
		i = m.G1
		j = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, i+205062, 4)
		a = m.M
		return j
	case 2:
		k = m.G1
		l = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, k+203457, 3)
		a = m.M
		return l
	case 3:
		n = m.G1
		o = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, n+203292, 5)
		a = m.M
		return o
	case 4:
		p = m.G1
		q = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, p+203460, 6)
		a = m.M
		return q
	case 5:
		r = m.G1
		s = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, r+203466, 5)
		a = m.M
		return s
	case 6:
		t = m.G1
		u = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, t+203471, 6)
		a = m.M
		return u
	}
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	var k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn219(m, l1, b+68, f+523744)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn2965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn2967(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn3011(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, q, e, f, r, g, b, h, k, l, n, o, s, c int32
	var t, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto c
	}
	b = 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(h)>>2)) <= uint32(b) {
		goto b
	}
	if uint32(h) < uint32(b) {
		goto d
	}
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
	m.Env.Free(m, k)
	a = m.M
	p = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = d << 2
	q = *(*int32)(unsafe.Add(a, uint32(i+j+-4)))
	if q != 0 {
		b = d
		goto a
	}
	e = j
	f = d & 1073741823
g:
	if e != 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	b = g
	goto a
j:
	if uint32(d) < uint32(f) {
		b = d
		goto a
	}
	g = f
	goto i
h:
	r = *(*int32)(unsafe.Add(a, uint32(i+-4+e)))
	if r == 0 {
		e = e + -4
		f = f + -1
		goto g
	}
	goto j
b:
	return
d:
	o = m.G1
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 208000
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + 530776
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = b << 2
	n = m.Env.Realloc(m, k, l)
	a = m.M
	if n != 0 {
		p = n
		goto f
	}
	Fn194(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, g, h, d, p, q, r, s, t, e, i, u, j, b, v int32
	var w, k, f, l, n, x, y, z int32
	var A, B, C, D, E, F, G, H int64
	o = m.G0
	c = o - 96
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = m.Env.PyObject_Repr(m, g)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	l = 0
	n = g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Fn425(m, n, c+8, x, y)
	a = m.M
	m.G0 = c + 96
	return z
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if r == 2 {
		goto e
	}
	Fn187(m, c+95)
	a = m.M
e:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if q == t {
		goto c
	}
	e = c + 56
	i = 0
	u = m.G0
	j = 48
	b = u - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	m.G0 = b + j
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = w
f:
	f = c + 56
	E = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	l = 1
	n = k
	goto b
d:
	Fn189(m, c+56)
	a = m.M
	k = g
	goto f
}
func Fn3029(m *base.Module, l0 int32) {
	a := m.M
	var l, e, n, o, p, q, r, s, g, h, f, t, d, u, i, v int32
	var w, j, x, b, y, z, A, k, B, c, C int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = m.G1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))))
	switch o {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto a
	}
	p = m.G1
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	if r != 1 {
		goto d
	}
	g = m.Env.Py_IsInitialized(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if g != 0 {
		goto e
	}
	h = 12
	f = m.G1
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 212140
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + h
	u = m.G1
	i = u + 595256
	Fn784(m, 1, d+8, i, d+h, i, 0, f, f+525748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = m.G1
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 204484
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k + 525700
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return
e:
	z = m.G1
	A = 3
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[78]))) = uint8(A)
	goto a
c:
	j = m.G1
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 204526
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 525700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G1
	w = m.G1
	Fn296(m, w+76355, 43, v+525668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3030(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, f, n, o, p, q, g, h, e, r, c, s, i, t int32
	var u, j, v, b, w, x, y int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = m.G1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))))
	if uint32(f) < 2 {
		goto b
	}
	switch f + -2 {
	default:
	case 1:
		goto a
	}
	j = m.G1
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 204526
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
c:
	x = m.G1
	y = 3
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[78]))) = uint8(y)
	goto a
b:
	n = m.G1
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	if p != 1 {
		goto d
	}
	g = m.Env.Py_IsInitialized(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g != 0 {
		goto c
	}
	h = 12
	e = m.G1
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 212140
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + h
	s = m.G1
	i = s + 595256
	Fn784(m, 1, c+8, i, c+h, i, e+204669, 341, e+525732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = m.G1
	u = m.G1
	Fn296(m, u+76355, 43, t+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3052(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, c, n, o, p, q, f, r, g, h, i, s, d, t int32
	var u, j, k, v, w int32
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.Env.PyEval_RestoreThread(m, q)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	if r == e {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	g = m.Env.PyUnicode_FromStringAndSize(m, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	if 0 < u {
		goto d
	}
	Fn224(m, d)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	m.G0 = b + 16
	return 1
b:
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn3040(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t int64
	e = m.G0
	b = e - 64
	m.G0 = b
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		k = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(c))) = k
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g + 526220
		h = Fn615(m, b)
		a = m.M
		l = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
		i = Fn1888(m, b+32)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(h)))
		m.Env.PyException_SetCause(m, j, i)
		a = m.M
		q = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 64
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k, l, n, o, p, q, r int64
	e = m.G0
	b = e - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 604896
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn219(m, c+604892, b+68, c+525440)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn3088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k, l, n, o, p, q, r int64
	e = m.G0
	b = e - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 500564
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn219(m, c+500560, b+68, c+525460)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 80
	return
}
func Fn3122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn3120(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, e, b, f, l, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, f+210193, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, f+209819, 9, b+4, q+259)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, j, F, G, H, f, g, h, p, q, b, c, r, s, k int32
	var t, u, l, v, d, w, x, n, y, z, A, B, o, C, D, E int32
	if uint32(l3) < 8 {
		f = l0
		g = l1
		h = l2
	} else {
		e = int32(uint32(l3) >> 3)
		i = e << 6
		j = e * 112
		F = Fn3192(m, l0, l0+i, l0+j, e)
		a = m.M
		G = Fn3192(m, l1, l1+i, l1+j, e)
		a = m.M
		H = Fn3192(m, l2, l2+i, l2+j, e)
		a = m.M
		f = F
		g = G
		h = H
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(b) < uint32(c) {
		r = b
	} else {
		r = c
	}
	s = m.Env.Memcmp(m, p, q, r)
	a = m.M
	if s != 0 {
		k = s
	} else {
		k = b - c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if k != 0 {
		l = base.B2i32(k < 0)
	} else {
		l = base.B2i32(uint32(t) < uint32(u))
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b) < uint32(d) {
		w = b
	} else {
		w = d
	}
	x = m.Env.Memcmp(m, p, v, w)
	a = m.M
	if x != 0 {
		n = x
	} else {
		n = b - d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if n != 0 {
		z = base.B2i32(n < 0)
	} else {
		z = base.B2i32(uint32(t) < uint32(y))
	}
	if l != z {
		E = f
	} else {
		if uint32(c) < uint32(d) {
			A = c
		} else {
			A = d
		}
		B = m.Env.Memcmp(m, q, v, A)
		a = m.M
		if B != 0 {
			o = B
		} else {
			o = c - d
		}
		if o != 0 {
			C = base.B2i32(o < 0)
		} else {
			C = base.B2i32(uint32(u) < uint32(y))
		}
		if l^C != 0 {
			D = h
		} else {
			D = g
		}
		E = D
	}
	return E
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, t, d, h, g, b, o, p, u, i, q, j, r, s, v, c int32
	var w, k, l, e, f int32
	n = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
	if h != 0 {
		goto d
	}
	e = -1
	f = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = d + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	e = -1
	f = l
	goto a
c:
	s = m.G1
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 208000
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + 530776
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		m.Env.Free(m, g)
		a = m.M
		k = l3
		l = n
		goto b
	}
	b = l4 * l2
	if uint32(l3) <= uint32(b) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	o = 4
	if uint32(o) < uint32(l3) {
		goto f
	}
	p = o
g:
	u = m.Env.Posix_memalign(m, d+12, p, b)
	a = m.M
	if u != 0 {
		e = l3
		f = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		e = l3
		f = b
		goto a
	}
	q = h * l4
	if uint32(q) < uint32(b) {
		goto h
	}
	j = b
i:
	if j == 0 {
		goto j
	}
	base.MemoryCopy(m, i, g, j)
j:
	m.Env.Free(m, g)
	a = m.M
	k = i
	l = b
	goto b
e:
	r = m.Env.Realloc(m, g, b)
	a = m.M
	if r != 0 {
		k = r
		l = b
		goto b
	}
	e = l3
	f = b
	goto a
f:
	p = l3
	goto g
h:
	j = q
	goto i
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, B, c, h, C, D, k, d, E, ab, ac, F, l, e, n, G int32
	var ad, ae, f, H, af, o, ag, I, p, J, ah, K, L, N, i, q int32
	var ai, aj, ak, r, s, O, al, P, t, Q, am, an, R, u, g, S int32
	var ao, v, ap, T, w, U, aq, V, W, X, j, x, ar, as, at, y int32
	var z, Y, au, Z, A, aa, av int32
	b = l0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 5 {
		goto j
	}
	if B != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = c * 28
	D = 0
	k = D
	d = D
k:
	E = *(*int32)(unsafe.Add(a, uint32(h+k+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ab != 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ac != 0 {
		goto d
	}
	F = k + 28
	if C != F {
		k = F
		d = d + 1
		goto k
	}
a:
	return 0
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b = av
	goto i
d:
	l = h + C
	e = c + -1
	n = c * -28
l:
	if n == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ad != 1 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ae == 0 {
		l = l + -28
		e = e + -1
		n = n + 28
		goto l
	}
n:
	if uint32(c) <= uint32(e) {
		goto o
	}
	f = h + e*28
p:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 5 {
		goto q
	}
	switch H + -2 {
	case 0:
		K = f
		goto e
	default:
	case 2:
		goto r
	}
f:
	Q = 0
s:
	if Q != 0 {
		return 1
	}
	if d == e {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(u) <= uint32(d) {
		goto t
	}
	g = R + d*28
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S == 5 {
		goto v
	}
	switch S + -2 {
	case 0:
		V = g
		goto g
	default:
	case 2:
		goto w
	}
h:
	aa = 0
x:
	return aa
m:
	am = m.G1
	an = m.G1
	Fn296(m, an+76355, 43, am+532288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = t
	goto s
e:
	L = 4
	N = K + L
	i = l1
	q = l2 << (uint(L) % 32)
y:
	if q == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ak = Fn3452(m, N, ai, aj)
	a = m.M
	if ak != 0 {
		i = i + 16
		q = q + -16
		goto y
	}
	goto f
o:
	ah = m.G1
	Fn234(m, e, c, ah+532304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	o = 0
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ag == o {
		t = o
		goto b
	}
	I = f + 12
A:
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == 5 {
		goto B
	}
	if J != 2 {
		t = o
		goto b
	}
	K = p
	goto e
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f = af
	goto p
B:
	I = p + 4
	goto A
z:
	r = h
	s = e
	O = c * 28
C:
	if s == 0 {
		goto D
	}
	al = Fn3453(m, r, N)
	a = m.M
	if al == 0 {
		goto f
	}
D:
	P = O + -28
	if P != 0 {
		r = r + 28
		s = s + -1
		O = P
		goto C
	}
	t = 1
	goto b
c:
	aa = A
	goto x
g:
	W = 4
	X = V + W
	j = l1
	x = l2 << (uint(W) % 32)
E:
	if x == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j+4)))
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = Fn3452(m, X, ar, as)
	a = m.M
	if at != 0 {
		j = j + 16
		x = x + -16
		goto E
	}
	goto h
t:
	aq = m.G1
	Fn234(m, d, u, aq+532304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = 0
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ap == v {
		A = v
		goto c
	}
	T = g + 12
G:
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U == 5 {
		goto H
	}
	if U != 2 {
		A = v
		goto c
	}
	V = w
	goto g
v:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g = ao
	goto u
H:
	T = w + 4
	goto G
F:
	y = R
	z = d
	Y = u * 28
I:
	if z == 0 {
		goto J
	}
	au = Fn3453(m, y, X)
	a = m.M
	if au == 0 {
		goto h
	}
J:
	Z = Y + -28
	if Z != 0 {
		y = y + 28
		z = z + -1
		Y = Z
		goto I
	}
	A = 1
	goto c
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, A, W, q, X, B, r, C, Y, Z, D, c, aa, ab, E, F int32
	var e, n, s, G, t, u, ac, f, H, ad, ae, af, v, I, ag, J int32
	var o, g, K, L, ah, ai, aj, N, O, ak, al, b, h, am, P, w int32
	var an, Q, ao, i, j, p, k, R, S, ap, aq, l, x, y, T, ar int32
	var U, z int32
	var V int64
	if uint32(l1) <= uint32(l2) {
		goto i
	}
	d = l0 + l2*28
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 5 {
		goto k
	}
	switch A + -2 {
	case 0:
		E = d
		goto d
	default:
	case 2:
		goto l
	}
e:
	return 0
b:
	return z
d:
	F = 4
	e = E + F
	n = l3
	s = l4 << (uint(F) % 32)
m:
	if s == 0 {
		goto n
	}
	G = 16
	t = *(*int32)(unsafe.Add(a, uint32(n+4)))
	u = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ac = m.G0
	f = ac - G
	m.G0 = f
	H = 1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad != H {
		goto o
	}
	if u == 0 {
		l = H
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = t
p:
	I = v + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	J = ag & 255
	o = ae << 1
	g = af
f:
	if o == 0 {
		goto q
	}
	K = o + -2
	L = g + 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(J) < uint32(ah) {
		o = K
		g = L
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ai&255) < uint32(J) {
		o = K
		g = L
		goto f
	}
g:
	l = 0
a:
	m.G0 = f + 16
	if l != 0 {
		n = n + G
		s = s + -16
		goto m
	}
	goto e
i:
	Y = m.G1
	Z = m.G0
	D = 32
	c = Z - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	aa = m.G2
	V = base.I64_extend_i32_u(aa+D) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+12)
	ab = m.G1
	Fn217(m, ab+1375, c+16, Y+532304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == q {
		z = q
		goto b
	}
	B = d + 12
r:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 5 {
		goto s
	}
	if C != 2 {
		z = q
		goto b
	}
	E = r
	goto d
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = W
	goto j
s:
	B = r + 4
	goto r
n:
	x = l0
	y = l2
	T = l1 * 28
t:
	if y == 0 {
		goto u
	}
	ar = Fn3453(m, x, e)
	a = m.M
	if ar == 0 {
		goto e
	}
u:
	U = T + -28
	if U != 0 {
		x = x + 28
		y = y + -1
		T = U
		goto t
	}
	z = 1
	goto b
o:
	Fn462(m, f+4, t, u)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N != 0 {
		goto v
	}
	l = 1
	goto a
q:
	if I == t+u {
		l = 1
		goto a
	}
	v = I
	goto p
v:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = O
w:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if h <= -1 {
		goto x
	}
	i = b + 1
	j = h & 255
c:
	p = al << 3
	k = ak
h:
	if p == 0 {
		goto y
	}
	R = p + -8
	S = k + 8
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(j) < uint32(ap) {
		p = R
		k = S
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(aq) < uint32(j) {
		p = R
		k = S
		goto h
	}
	goto g
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	P = am & 63
	w = h & 31
	if !(4294967263 < uint32(h)) {
		i = b + 2
		j = w<<6 | P
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Q = P<<6 | an&63
	if !(4294967280 <= uint32(h)) {
		i = b + 3
		j = Q | w<<12
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	i = b + 4
	j = Q<<6 | ao&63 | w<<18&1835008
	goto c
y:
	if i == O+N {
		l = 1
		goto a
	}
	b = i
	goto w
}
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, e, l, n, o, p, f, q, r, s, d, g, t, c, h int32
	var i, u, v int32
	var j, w int64
	k = m.G0
	b = k - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+354)))
	if l != 0 {
		goto c
	}
	Fn3145(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	if o&1 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn3144(m, b+4, l3, q, f, f, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 2 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	d = m.G1
	g = 16
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 529144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + g
	h = m.G2
	j = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	u = m.G1
	Fn217(m, u+3518, c+g, d+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+355)))
	Fn3145(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto d
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto a
}
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, e, a, c, d, f, h int32
	g = m.G0
	e = 64
	a = g - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 533316
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 533820
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 608
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 533804
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 352
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 533788
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 96
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 533300
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 644
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 533772
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 640
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 533756
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 648
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn947(m, l1, c+210058, 3, c+533836, f, a+4, f)
	b = m.M
	m.G0 = a + e
	return h
}
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+209164, 7)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = m.G2
	r = Fn302(m, b+8, e+209854, f, b+f, q+372)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, d, g, h, e, i, j, q, r, k, s int32
	var t, u, v, w, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto b
	}
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = f
c:
	g = 0
	h = base.I32_ctz(d)
	if 17 < uint32(h) {
		c = g
		goto a
	}
	e = m.G1
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(e+491796+h<<(uint(i)%32))))
	q = *(*int32)(unsafe.Add(a, uint32(e+491868+base.I32_ctz(j)<<(uint(i)%32))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+150)<<32 | base.I64_extend_i32_u(b+4)
	r = Fn306(m, o, p, e+3861, b+8)
	a = m.M
	if r == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+462293, 3)
	a = m.M
	c = w
	goto a
d:
	k = d & (j ^ -1)
	if k != 0 {
		d = k
		goto c
	}
	c = g
	goto a
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+209108, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+209119, 2, b+4, p+393)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 6
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+209152, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, e+209158, f, b+4, q+399)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+210119, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = m.G2
	r = Fn302(m, b+8, e+209280, f, b+f, q+401)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+209804, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+209819, 9, b+4, p+259)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+210708, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = m.G2
	r = Fn302(m, b+8, e+462150, f, b+f, q+402)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, q, r, b, d, k, e, l, f, n, g, o, p int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+j<<3+-4)))
	b = r
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn217(m, p+202154, 35, p+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, p, b, g, h, i, q, r, s, t, u, j, k, v, c, w int32
	var x, y, z, A, l, n, e, o, B, d, C int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(g) {
		e = f
		goto a
	}
	i = l1 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3459(m, b+4, i, r, s, g, h)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(u) <= uint32(j) {
		n = j
		goto b
	}
	k = m.G1
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 206688
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k + 527552
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = m.G1
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 206688
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = 1
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3458(m, b+4, i, x, y, g, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l) < uint32(A) {
		goto d
	}
	n = l
	goto b
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, g, h, l, n, o, p, q, r, s, t, u, i, v int32
	var c, w, x, y, e, j, z, d, A int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(f) {
		e = 0
		goto a
	}
	h = l0 + 4
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3459(m, b+4, h, n, o, f, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != 0 {
		goto d
	}
	e = 0
a:
	m.G0 = b + 16
	return e
e:
	j = m.G1
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 206688
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 1
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(y) < uint32(x) {
		goto e
	}
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(t) <= uint32(u) {
		goto b
	}
	i = m.G1
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 206688
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i + 527552
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3458(m, b+4, h, q, r, f, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto f
	}
	e = 0
	goto a
}
func Fn3618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, q, r, b, d, k, e, l, f, n, g, o, p int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+j<<3+-4)))
	b = r
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn217(m, p+202154, 35, p+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, c, f, n, u, v, w, i, x, y, o, z, j, A, b int32
	var B, C, D, E, F, G, H, p, q, I, e, J, l, r, g int32
	var k, s, t int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		g = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		goto b
	}
	if uint32(f) <= uint32(c) {
		g = h
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	if w == 0 {
		g = h
		goto a
	}
	l = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + r
	g = r
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
b:
	if uint32(f) < uint32(d) {
		goto d
	}
	if d == c {
		g = h
		goto a
	}
	i = 0
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+i))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if y != 0 {
		goto f
	}
	o = i + 1
	if d-c != o {
		i = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	p = i + c
	if p != -1 {
		l = p
		goto c
	}
	q = m.G1
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q + 206688
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = m.G1
	j = z + 533740
	A = m.G0
	b = A - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto g
	}
	if uint32(f) < uint32(d) {
		goto h
	}
	B = m.G2
	k = base.I64_extend_i32_u(B+32) << 32
	if uint32(c) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	C = m.G1
	Fn217(m, C+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	F = m.G2
	t = base.I64_extend_i32_u(F+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn217(m, G+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = m.G2
	s = base.I64_extend_i32_u(D+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	E = m.G1
	Fn217(m, E+1824, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, c, f, l, u, v, w, i, x, y, n, z, j, A, b int32
	var B, C, D, E, F, G, H, o, p, q, g, r, I, e, J int32
	var k, s, t int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		g = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		goto c
	}
	if uint32(f) <= uint32(c) {
		g = h
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	if w != 0 {
		p = c
		goto b
	}
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	r = m.G1
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + 206688
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + q
	g = q
	goto a
c:
	if uint32(f) < uint32(d) {
		goto e
	}
	if d == c {
		g = h
		goto a
	}
	i = 0
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l+c+i))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if y != 0 {
		goto g
	}
	n = i + 1
	if d-c != n {
		i = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
g:
	o = i + c
	if o == -1 {
		goto d
	}
	p = o
	goto b
e:
	z = m.G1
	j = z + 533740
	A = m.G0
	b = A - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto h
	}
	if uint32(f) < uint32(d) {
		goto i
	}
	B = m.G2
	k = base.I64_extend_i32_u(B+32) << 32
	if uint32(c) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	C = m.G1
	Fn217(m, C+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	F = m.G2
	t = base.I64_extend_i32_u(F+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn217(m, G+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = m.G2
	s = base.I64_extend_i32_u(D+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	E = m.G1
	Fn217(m, E+1824, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, c, g, n, u, v, w, h, x, y, o, z, i, A, b, B int32
	var C, D, E, F, G, H, p, k, l, q, e, r, I, f, J int32
	var j, s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		e = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		goto c
	}
	if uint32(g) <= uint32(c) {
		e = 0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	if w != 0 {
		k = c
		goto b
	}
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
d:
	r = m.G1
	I = m.G0
	f = I - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r + 206688
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r + 527552
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 1
	if l5 == 0 {
		e = l
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + q
	if l5 == q {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k + 2
	e = l
	goto a
c:
	if uint32(g) < uint32(d) {
		goto e
	}
	if d == c {
		e = 0
		goto a
	}
	h = 0
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if y != 0 {
		goto g
	}
	o = h + 1
	if d-c != o {
		h = o
		goto f
	}
	e = 0
	goto a
g:
	p = h + c
	if p == -1 {
		goto d
	}
	k = p
	goto b
e:
	z = m.G1
	i = z + 533740
	A = m.G0
	b = A - 32
	m.G0 = b
	if uint32(g) < uint32(c) {
		goto h
	}
	if uint32(g) < uint32(d) {
		goto i
	}
	B = m.G2
	j = base.I64_extend_i32_u(B+32) << 32
	if uint32(c) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	C = m.G1
	Fn217(m, C+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	F = m.G2
	t = base.I64_extend_i32_u(F+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn217(m, G+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	D = m.G2
	s = base.I64_extend_i32_u(D+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	E = m.G1
	Fn217(m, E+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, q, r, b, d, k, e, l, f, n, g, o, p int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+400))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+j<<3+-4)))
	b = r
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn217(m, p+202154, 35, p+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, x, c, g, f, y, j, z, k, A, b, B, n, C, D, o int32
	var p, q, E, l, F, G, r, s, H, d, I, J, K, L, N, t int32
	var u, h, v, O, e, P int32
	var w int64
	i = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(g) {
		h = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == 0 {
		goto d
	}
	j = c + 4
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(k) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(g) {
		goto b
	}
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2635(m, b+28, l1+48, b+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 2 {
		goto e
	}
	if n != 1 {
		o = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	o = 1
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	m.G0 = b + 48
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 0 {
		h = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(G) <= uint32(r) {
		u = r
		goto c
	}
	s = m.G1
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 206688
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = m.G1
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v + 206688
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = 1
	goto a
d:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3475(m, c+4, l1, J, K, g, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 0 {
		h = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) < uint32(N) {
		goto g
	}
	u = t
	goto c
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	l = m.G1
	Fn223(m, l+209927, 34, b+44, l+527436, l+533676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	p = m.G2
	w = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(p+32)<<(uint(w)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(p+358)<<(uint(w)%64) | base.I64_extend_i32_u(b+28)
	q = m.G1
	Fn217(m, q+1606, b+8, q+526812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, g, f, u, i, v, j, w, b, x, l, y, z, n, o int32
	var p, A, k, B, C, D, E, F, G, q, H, d, I, J, K, h int32
	var r, L, e, N int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(f) < uint32(g) {
		h = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto d
	}
	i = c + 4
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(j) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(g) {
		goto b
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2635(m, b+28, l0+48, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 2 {
		goto e
	}
	if l != 1 {
		n = 0
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	m.G0 = b + 48
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto g
	}
	h = 0
a:
	m.G0 = c + 16
	return h
h:
	r = m.G1
	L = m.G0
	e = L - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + 206688
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 1
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(K) < uint32(J) {
		goto h
	}
	goto c
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= uint32(G) {
		goto c
	}
	q = m.G1
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 206688
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3475(m, c+4, l0, C, D, g, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 0 {
		goto i
	}
	h = 0
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	k = m.G1
	Fn223(m, k+209927, 34, b+44, k+527436, k+533676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	o = m.G2
	s = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(o+32)<<(uint(s)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(o+358)<<(uint(s)%64) | base.I64_extend_i32_u(b+28)
	p = m.G1
	Fn217(m, p+1606, b+8, p+526812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, q, r, b, d, k, e, l, f, n, g, o, p int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+j<<3+-4)))
	b = r
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn217(m, p+202154, 35, p+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, n, c, d, h, o, p, q, r, g, s, t, i, u, v, w int32
	var x, j, k, y, b, z, l, e int32
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(d) {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(p) <= uint32(d) {
		e = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	if q == g {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&255 == g {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if t&255 != g {
		e = f
		goto a
	}
b:
	l = d + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 16
	return
c:
	i = 4
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3495(m, c+i, l1+i, u, v, d, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) <= uint32(j) {
		l = j
		goto d
	}
	k = m.G1
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 206688
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + 527552
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, e, b, c, ag, ah, ai, aj, v, ak, w, x, r, y, z, A int32
	var i, p, q, f, s, B, j, C, D, E, F, G, H, I, J, K int32
	var t, L, N, k, O, P, Q, R, S, u, al, l, n, T, U, V int32
	var o, W, X, g, Y, Z, h, aa, am, ab, ac, ad, ae, an, d, ao int32
	af = m.G0
	e = af - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ah) <= uint32(b) {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(aj+b))))
	if ai == v {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ak&255 != v {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + w
d:
	m.G0 = e + 16
	return
k:
	ae = m.G1
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae + 206688
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
i:
	x = 4
	r = e + x
	y = l1 + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(A) < uint32(c) {
		goto f
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	f = z + b
	s = c - b
	if 3 < uint32(s) {
		goto l
	}
	B = s
	j = f
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == C {
		g = j
		goto a
	}
	if p == C {
		g = j
		goto a
	}
	D = B + -1
	if D != 0 {
		B = D
		j = j + 1
		goto m
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	aa = 0
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am == aa {
		ad = aa
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ac) < uint32(ab) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	ad = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
a:
	Y = g - f + b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y + Z
	h = Z
	goto b
g:
	V = s
	o = f
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q == W {
		g = o
		goto a
	}
	if p == W {
		g = o
		goto a
	}
	X = V + -1
	if X != 0 {
		V = X
		o = o + 1
		goto o
	}
	h = i
	goto b
c:
	if uint32(t) <= uint32(l) {
		h = i
		goto b
	}
	n = l
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if q == T {
		g = n
		goto a
	}
	if p == T {
		g = n
		goto a
	}
	U = n + 1
	if U != t {
		n = U
		goto p
	}
	h = i
	goto b
f:
	al = m.G1
	Fn241(m, b, c, A, al+533476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = q * 16843009
	G = E ^ F
	H = -2139062144
	if (16843008-G|G)&H != H {
		goto g
	}
	I = p * 16843009
	J = E ^ I
	K = -2139062144
	if (16843008-J|J)&K != K {
		goto g
	}
	t = z + c
	L = 4 - f&3
	N = f + L
	if c+-4 < L+b {
		l = N
		goto c
	}
	k = N
q:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = O ^ F
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		l = k
		goto c
	}
	R = O ^ I
	S = -2139062144
	if (16843008-R|R)&S != S {
		l = k
		goto c
	}
	u = k + 4
	if uint32(u) <= uint32(t+-4) {
		k = u
		goto q
	}
	l = u
	goto c
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, f, b, c, ai, aj, ak, al, x, am, y, s, z, A, B, j int32
	var q, r, g, t, C, k, D, E, F, G, H, I, J, K, L, u int32
	var N, O, l, P, Q, R, S, T, v, an, n, o, U, V, W, p int32
	var X, Y, h, Z, aa, i, ao, ab, ac, ad, ap, d, aq, ae, af, w int32
	var ag, e int32
	ah = m.G0
	f = ah - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		e = 0
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(aj) <= uint32(b) {
		e = 0
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(al+b))))
	if ak == x {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if am&255 != x {
		e = 0
		goto a
	}
h:
	ae = b + 1
	af = b
i:
	if l5 != 0 {
		goto j
	}
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = f + 16
	return
g:
	y = 4
	s = f + y
	z = l1 + y
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(B) < uint32(c) {
		goto e
	}
	j = 0
	if uint32(c) <= uint32(b) {
		i = j
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	g = A + b
	t = c - b
	if 3 < uint32(t) {
		goto k
	}
	C = t
	k = g
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == D {
		h = k
		goto b
	}
	if q == D {
		h = k
		goto b
	}
	E = C + -1
	if E != 0 {
		C = E
		k = k + 1
		goto l
	}
	i = j
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ao != 0 {
		goto m
	}
	e = 0
	goto a
b:
	Z = h - g + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z + aa
	i = aa
	goto c
f:
	W = t
	p = g
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if r == X {
		h = p
		goto b
	}
	if q == X {
		h = p
		goto b
	}
	Y = W + -1
	if Y != 0 {
		W = Y
		p = p + 1
		goto n
	}
	i = j
	goto c
d:
	if uint32(u) <= uint32(n) {
		i = j
		goto c
	}
	o = n
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r == U {
		h = o
		goto b
	}
	if q == U {
		h = o
		goto b
	}
	V = o + 1
	if V != u {
		o = V
		goto o
	}
	i = j
	goto c
e:
	an = m.G1
	Fn241(m, b, c, B, an+533476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = r * 16843009
	H = F ^ G
	I = -2139062144
	if (16843008-H|H)&I != I {
		goto f
	}
	J = q * 16843009
	K = F ^ J
	L = -2139062144
	if (16843008-K|K)&L != L {
		goto f
	}
	u = A + c
	N = 4 - g&3
	O = g + N
	if c+-4 < N+b {
		n = O
		goto d
	}
	l = O
p:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = P ^ G
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		n = l
		goto d
	}
	S = P ^ J
	T = -2139062144
	if (16843008-S|S)&T != T {
		n = l
		goto d
	}
	v = l + 4
	if uint32(v) <= uint32(u+-4) {
		l = v
		goto p
	}
	n = v
	goto d
m:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ab) <= uint32(ac) {
		ae = ac
		af = ab
		goto i
	}
	ad = m.G1
	ap = m.G0
	d = ap - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad + 206688
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = af + w
	if l5 == w {
		e = w
		goto a
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ae + ag
	e = ag
	goto a
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, d, b, e, ai, aj, ak, al, x, am, y, s, z, A, B, j int32
	var q, r, g, t, C, k, D, E, F, G, H, I, J, K, L, u int32
	var N, O, l, P, Q, R, S, T, v, an, n, o, U, V, W, p int32
	var X, Y, h, Z, aa, i, ao, ap, aq, ar, ab, as, ac, at, ad, au int32
	var f, av, w, aw, c, ae, af, ax int32
	var ag int64
	ah = m.G0
	d = ah - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(e) < uint32(b) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(aj) <= uint32(b) {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(al+b))))
	if ak == x {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if am&255 == x {
		goto e
	}
b:
	m.G0 = d + 16
	return
i:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	w = m.G1
	aw = m.G0
	c = aw - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 208529
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 532184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	ae = m.G2
	ag = 32
	af = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ae+28)<<(uint(ag)%64) | base.I64_extend_i32_u(c+af)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ae+af)<<(uint(ag)%64) | base.I64_extend_i32_u(c)
	ax = m.G1
	Fn217(m, ax+3518, c+16, w+532200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G1
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad + 206688
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ad + 527552
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ar == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if as != 0 {
		goto b
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = at + ac
	goto b
h:
	y = 4
	s = d + y
	z = l0 + y
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(e) < uint32(b) {
		goto f
	}
	if uint32(B) < uint32(e) {
		goto f
	}
	j = 0
	if uint32(e) <= uint32(b) {
		i = j
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	g = A + b
	t = e - b
	if 3 < uint32(t) {
		goto k
	}
	C = t
	k = g
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == D {
		h = k
		goto a
	}
	if q == D {
		h = k
		goto a
	}
	E = C + -1
	if E != 0 {
		C = E
		k = k + 1
		goto l
	}
	i = j
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aq) < uint32(ap) {
		goto j
	}
	goto e
a:
	Z = h - g + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z + aa
	i = aa
	goto c
g:
	W = t
	p = g
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if r == X {
		h = p
		goto a
	}
	if q == X {
		h = p
		goto a
	}
	Y = W + -1
	if Y != 0 {
		W = Y
		p = p + 1
		goto m
	}
	i = j
	goto c
d:
	if uint32(u) <= uint32(n) {
		i = j
		goto c
	}
	o = n
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r == U {
		h = o
		goto a
	}
	if q == U {
		h = o
		goto a
	}
	V = o + 1
	if V != u {
		o = V
		goto n
	}
	i = j
	goto c
f:
	an = m.G1
	Fn241(m, b, e, B, an+533476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = r * 16843009
	H = F ^ G
	I = -2139062144
	if (16843008-H|H)&I != I {
		goto g
	}
	J = q * 16843009
	K = F ^ J
	L = -2139062144
	if (16843008-K|K)&L != L {
		goto g
	}
	u = A + e
	N = 4 - g&3
	O = g + N
	if e+-4 < N+b {
		n = O
		goto d
	}
	l = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = P ^ G
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		n = l
		goto d
	}
	S = P ^ J
	T = -2139062144
	if (16843008-S|S)&T != T {
		n = l
		goto d
	}
	v = l + 4
	if uint32(v) <= uint32(u+-4) {
		l = v
		goto o
	}
	n = v
	goto d
}
func Fn3667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, q, r, b, d, k, e, l, f, n, g, o, p int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+j<<3+-4)))
	b = r
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn217(m, p+202154, 35, p+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, g, b, c, Z, aa, ab, ac, ad, y, z, s, A, B, f, j int32
	var h, l, C, n, ae, D, af, t, E, F, G, o, ag, H, I, u int32
	var v, w, i, ah, J, K, ai, L, N, x, aj, O, p, ak, P, k int32
	var q, al, Q, r, R, S, d, T, am, U, V, W, X, an, e, ao int32
	Y = m.G0
	g = Y - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(aa) <= uint32(b) {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+b))))
	if ab != ad {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + y
d:
	m.G0 = g + 16
	return
i:
	X = m.G1
	an = m.G0
	e = an - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X + 206688
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	z = 4
	s = g + z
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(B) < uint32(c) {
		goto f
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	h = A + b
	l = c - b
	if 3 < uint32(l) {
		goto j
	}
	C = l
	n = h
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if j == ae {
		r = n
		goto b
	}
	D = C + -1
	if D != 0 {
		C = D
		n = n + 1
		goto k
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	T = 0
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am == T {
		W = T
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) < uint32(U) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	W = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	R = r - h + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = R
	S = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R + S
	d = S
	goto a
c:
	if uint32(w) <= uint32(k) {
		d = f
		goto a
	}
	q = k
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == al {
		r = q
		goto b
	}
	Q = q + 1
	if Q != w {
		q = Q
		goto m
	}
	d = f
	goto a
n:
	if uint32(c) <= uint32(u+b) {
		d = f
		goto a
	}
	O = c + I - b + -4
	p = v
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ak {
		r = p
		goto b
	}
	P = O + -1
	if P != 0 {
		O = P
		p = p + 1
		goto o
	}
	d = f
	goto a
f:
	aj = m.G1
	Fn241(m, b, c, B, aj+533692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	t = j * 16843009
	E = af ^ t
	F = -2139062144
	if (16843008-E|E)&F == F {
		goto p
	}
	G = l
	o = h
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if j == ag {
		r = o
		goto b
	}
	H = G + -1
	if H != 0 {
		G = H
		o = o + 1
		goto q
	}
	d = f
	goto a
p:
	I = h & 3
	u = 4 - I
	v = h + u
	if uint32(l) < 9 {
		goto n
	}
	w = A + c
	if c+-8 < u+b {
		k = v
		goto c
	}
	i = v
r:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ah ^ t
	K = -2139062144
	if (16843008-J|J)&K != K {
		k = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i+4)))
	L = ai ^ t
	N = -2139062144
	if (16843008-L|L)&N != N {
		k = i
		goto c
	}
	x = i + 8
	if uint32(x) <= uint32(w+-8) {
		i = x
		goto r
	}
	k = x
	goto c
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, h, b, c, ab, ac, ad, ae, af, A, t, B, C, f, k, i int32
	var n, D, o, ag, E, ah, u, F, G, H, p, ai, I, J, v, w int32
	var x, j, aj, K, L, ak, N, O, y, al, P, q, am, Q, l, r int32
	var an, R, s, S, T, d, ao, U, V, W, ap, e, aq, X, Y, z int32
	var Z, g int32
	aa = m.G0
	h = aa - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		g = 0
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ac) <= uint32(b) {
		g = 0
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+b))))
	if ad != af {
		g = 0
		goto b
	}
	X = b + 1
	Y = b
g:
	if l5 != 0 {
		goto h
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = h + 16
	return
f:
	A = 4
	t = h + A
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(C) < uint32(c) {
		goto e
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	i = B + b
	n = c - b
	if 3 < uint32(n) {
		goto i
	}
	D = n
	o = i
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k == ag {
		s = o
		goto c
	}
	E = D + -1
	if E != 0 {
		D = E
		o = o + 1
		goto j
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ao != 0 {
		goto k
	}
	g = 0
	goto b
c:
	S = s - i + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S + T
	d = T
	goto a
d:
	if uint32(x) <= uint32(l) {
		d = f
		goto a
	}
	r = l
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k == an {
		s = r
		goto c
	}
	R = r + 1
	if R != x {
		r = R
		goto l
	}
	d = f
	goto a
m:
	if uint32(c) <= uint32(v+b) {
		d = f
		goto a
	}
	P = c + J - b + -4
	q = w
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if k == am {
		s = q
		goto c
	}
	Q = P + -1
	if Q != 0 {
		P = Q
		q = q + 1
		goto n
	}
	d = f
	goto a
e:
	al = m.G1
	Fn241(m, b, c, C, al+533692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	u = k * 16843009
	F = ah ^ u
	G = -2139062144
	if (16843008-F|F)&G == G {
		goto o
	}
	H = n
	p = i
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == ai {
		s = p
		goto c
	}
	I = H + -1
	if I != 0 {
		H = I
		p = p + 1
		goto p
	}
	d = f
	goto a
o:
	J = i & 3
	v = 4 - J
	w = i + v
	if uint32(n) < 9 {
		goto m
	}
	x = B + c
	if c+-8 < v+b {
		l = w
		goto d
	}
	j = w
q:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	K = aj ^ u
	L = -2139062144
	if (16843008-K|K)&L != L {
		l = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = ak ^ u
	O = -2139062144
	if (16843008-N|N)&O != O {
		l = j
		goto d
	}
	y = j + 8
	if uint32(y) <= uint32(x+-8) {
		j = y
		goto q
	}
	l = y
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(U) <= uint32(V) {
		X = V
		Y = U
		goto g
	}
	W = m.G1
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W + 206688
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y + z
	if l5 == z {
		g = z
		goto b
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = X + Z
	g = Z
	goto b
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, e, b, c, ab, ac, ad, ae, af, A, t, B, C, h, k, i int32
	var n, D, o, ag, E, ah, u, F, G, H, p, ai, I, J, v, w int32
	var x, j, aj, K, L, ak, N, O, y, al, P, q, am, Q, l, r int32
	var an, R, s, S, T, f, ao, ap, aq, ar, U, as, V, at, W, au int32
	var g, av, z, aw, d, X, Y, ax int32
	var Z int64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(ac) <= uint32(b) {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+b))))
	if ad == af {
		goto e
	}
b:
	m.G0 = e + 16
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	z = m.G1
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 208529
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 532184
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + 4
	X = m.G2
	Z = 32
	Y = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(X+28)<<(uint(Z)%64) | base.I64_extend_i32_u(d+Y)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(X+Y)<<(uint(Z)%64) | base.I64_extend_i32_u(d)
	ax = m.G1
	Fn217(m, ax+3518, d+16, z+532200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = m.G1
	au = m.G0
	g = au - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W + 206688
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W + 527552
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ar == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if as != 0 {
		goto b
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = at + V
	goto b
g:
	A = 4
	t = e + A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(C) < uint32(c) {
		goto f
	}
	h = 0
	if uint32(c) <= uint32(b) {
		f = h
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	i = B + b
	n = c - b
	if 3 < uint32(n) {
		goto j
	}
	D = n
	o = i
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k == ag {
		s = o
		goto c
	}
	E = D + -1
	if E != 0 {
		D = E
		o = o + 1
		goto k
	}
	f = h
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aq) < uint32(ap) {
		goto i
	}
	goto e
c:
	S = s - i + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S + T
	f = T
	goto a
d:
	if uint32(x) <= uint32(l) {
		f = h
		goto a
	}
	r = l
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k == an {
		s = r
		goto c
	}
	R = r + 1
	if R != x {
		r = R
		goto l
	}
	f = h
	goto a
m:
	if uint32(c) <= uint32(v+b) {
		f = h
		goto a
	}
	P = c + J - b + -4
	q = w
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if k == am {
		s = q
		goto c
	}
	Q = P + -1
	if Q != 0 {
		P = Q
		q = q + 1
		goto n
	}
	f = h
	goto a
f:
	al = m.G1
	Fn241(m, b, c, C, al+533692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	u = k * 16843009
	F = ah ^ u
	G = -2139062144
	if (16843008-F|F)&G == G {
		goto o
	}
	H = n
	p = i
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == ai {
		s = p
		goto c
	}
	I = H + -1
	if I != 0 {
		H = I
		p = p + 1
		goto p
	}
	f = h
	goto a
o:
	J = i & 3
	v = 4 - J
	w = i + v
	if uint32(n) < 9 {
		goto m
	}
	x = B + c
	if c+-8 < v+b {
		l = w
		goto d
	}
	j = w
q:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	K = aj ^ u
	L = -2139062144
	if (16843008-K|K)&L != L {
		l = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = ak ^ u
	O = -2139062144
	if (16843008-N|N)&O != O {
		l = j
		goto d
	}
	y = j + 8
	if uint32(y) <= uint32(x+-8) {
		j = y
		goto q
	}
	l = y
	goto d
}
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn3691(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+462070, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+459993, 3, b+4, p+416)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e+459983, 10)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = m.G2
	q = Fn302(m, b+8, e+459993, 3, b+4, p+417)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+208778, 1)
				a = m.M
				d = B
			} else {
				s = m.G1
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+75474, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, f, g, h, b, e, c, d int32
	var k, l, n, o, p int64
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i != -1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	switch j {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	if l2 != 0 {
		goto f
	}
	c = 1
	d = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n
	return
g:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	return
b:
	if l2 == 0 {
		c = b
		d = e
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
	d = e
	goto a
e:
	if l2 != 0 {
		goto h
	}
	c = 1
	d = 5
	goto a
d:
	if l2 != 0 {
		goto i
	}
	c = 1
	d = 4
	goto a
f:
	f = m.Env.Malloc(m, l2)
	a = m.M
	if f != 0 {
		b = f
		e = 3
		goto b
	}
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = m.Env.Malloc(m, l2)
	a = m.M
	if g != 0 {
		b = g
		e = 4
		goto b
	}
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = m.Env.Malloc(m, l2)
	a = m.M
	if h == 0 {
		goto g
	}
	b = h
	e = 5
	goto b
}
func Fn3766(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, i, c, j, s, k, t, l, n, o, p, d int32
	var q, u, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = g
	b = f
d:
	Fn3206(m, b)
	a = m.M
	i = h + -1
	if i != 0 {
		h = i
		b = b + 8
		goto d
	}
c:
	if e == 0 {
		goto e
	}
	m.Env.Free(m, f)
	a = m.M
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c < 0 {
		goto f
	}
	j = 1
g:
	switch j {
	case 0:
		goto a
	case 1:
		goto h
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s == 0 {
		goto a
	}
	k = 44
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	m.Env.Free(m, t)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3206(m, l)
	a = m.M
	r = l
j:
	m.Env.Free(m, r)
	a = m.M
k:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = o
	d = n
m:
	Fn3206(m, d)
	a = m.M
	q = p + -1
	if q != 0 {
		p = q
		d = d + 8
		goto m
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto k
	}
	r = n
	goto j
h:
	if c == 0 {
		goto a
	}
	k = 40
	goto i
f:
	j = c ^ -2147483648
	goto g
}
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+462137, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = m.G2
	r = Fn302(m, b+8, e+462150, f, b+f, q+428)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208778, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75474, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, g, h, i, j, k, l, w, d, o, p, f, b, q, r int32
	var x, s, t, e, u, v int32
	var y, z, A, B, C int64
	n = 24
	g = l0
	i = l0 + n
	k = 0
	c = g
	h = i
	j = k
a:
	l = *(*int32)(unsafe.Add(a, uint32(c+36)))
	w = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == o {
		goto b
	}
	p = base.B2i32(uint32(d) < uint32(o))
c:
	if p != 1 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	z = *(*int64)(unsafe.Add(a, uint32(c)+28))
	f = j
e:
	b = l0 + f
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = C
	if f != 0 {
		goto f
	}
	e = l0
g:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = d
d:
	u = 24
	v = h + u
	if v != l0+l1*n {
		g = h
		i = v
		k = j + u
		c = g
		h = i
		j = k
		goto a
	}
	return
b:
	p = base.B2i32(uint32(l) < uint32(w))
	goto c
h:
	e = l0 + r + 24
	goto g
f:
	q = -24
	r = f + q
	x = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	s = *(*int32)(unsafe.Add(a, uint32(b+q)))
	if d == s {
		goto i
	}
	t = base.B2i32(uint32(d) < uint32(s))
j:
	if t != 0 {
		f = r
		goto e
	}
	goto h
i:
	t = base.B2i32(uint32(l) < uint32(x))
	goto j
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, d, g, h, e, i, j, q, r, k, s int32
	var t, u, v, w, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto b
	}
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = f
c:
	g = 0
	h = base.I32_ctz(d)
	if 17 < uint32(h) {
		c = g
		goto a
	}
	e = m.G1
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(e+492280+h<<(uint(i)%32))))
	q = *(*int32)(unsafe.Add(a, uint32(e+492352+base.I32_ctz(j)<<(uint(i)%32))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+150)<<32 | base.I64_extend_i32_u(b+4)
	r = Fn306(m, o, p, e+3861, b+8)
	a = m.M
	if r == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, s+462293, 3)
	a = m.M
	c = w
	goto a
d:
	k = d & (j ^ -1)
	if k != 0 {
		d = k
		goto c
	}
	c = g
	goto a
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, c, h, s, d, G, e, f, i, t, H, I, u, j, v int32
	var w, J, K, x, k, y, z, L, g, N, A, O int32
	var l, n, o, p, P, Q, B, q, C, R, S, D, r, E int64
	_, _ = I, K
	F = m.G0
	b = F - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l == n {
		goto a
	}
	s = base.B2i32(n <= l)
b:
	if s != 0 {
		goto c
	}
	d = b + 8
	G = m.G0
	e = G - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	if o == p {
		goto d
	}
	t = base.B2i32(p <= o)
e:
	if t != 0 {
		goto f
	}
	Fn3831(m, e+8, l1, l2)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	P = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = Q ^ 1
g:
	m.G0 = e + 32
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S ^ 1
h:
	m.G0 = b + 32
	return
i:
	z = m.G1
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 474592
	N = m.G2
	A = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(N+A)<<32 | base.I64_extend_i32_u(g)
	O = m.G1
	Fn217(m, O+3861, g+A, z+595492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = base.B2i32(uint32(c) < uint32(h))
	if uint32(c) < uint32(h) {
		goto j
	}
	D = 0
k:
	r = D - n + l
	if uint32(c) < uint32(h) {
		goto l
	}
	x = c
m:
	k = x - h
	if uint32(k) < 1000000000 {
		y = k
		E = r
		goto n
	}
	if r == -1 {
		goto i
	}
	y = k + -1000000000
	E = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
a:
	s = base.B2i32(uint32(h) <= uint32(c))
	goto b
o:
	w = m.G1
	Fn191(m, w+474592, 25, w+595492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = base.B2i32(uint32(f) < uint32(i))
	if uint32(f) < uint32(i) {
		goto p
	}
	B = 0
q:
	q = B - p + o
	if uint32(f) < uint32(i) {
		goto r
	}
	u = f
s:
	j = u - i
	if uint32(j) < 1000000000 {
		v = j
		C = q
		goto t
	}
	if q == -1 {
		goto o
	}
	v = j + -1000000000
	C = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto g
d:
	t = base.B2i32(uint32(i) <= uint32(f))
	goto e
p:
	B = -1
	goto q
r:
	u = f + 1000000000
	goto s
j:
	D = -1
	goto k
l:
	x = c + 1000000000
	goto m
}
func Fn3839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, f, g, h, l, n, o, p, q, r, i, j, s, t int32
	var u, e, k int32
	a = l1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l0 + d + 4
	if 127 < uint32(a) {
		goto b
	}
	if d != 6 {
		goto c
	}
b:
	f = 6 - d
	if 2047 < uint32(a) {
		goto d
	}
	if 1 < uint32(f) {
		goto e
	}
d:
	if 65535 < uint32(a) {
		goto f
	}
	if 2 < uint32(f) {
		goto g
	}
f:
	if uint32(f) <= 3 {
		k = 1
		goto h
	}
	g = 63
	h = 128
	l = a&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+3)) = uint8(l)
	n = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
	o = int32(uint32(a)>>6)&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(o)
	p = int32(uint32(a)>>12)&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(p)
	e = 4
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e + d
	k = 0
h:
	return k
g:
	i = 63
	j = 128
	s = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(s)
	t = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(t)
	u = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(u)
	e = 3
	goto a
e:
	q = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	e = 2
	goto a
c:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(a)
	e = 1
	goto a
}
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, j, d, e, s, t, u, k, v, w, x, i int32
	var b, l, n, o, p, q, r int64
	if l2&1 == 0 {
		goto b
	}
	f = 0
	g = int32(uint32(l2) >> 1)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = 4294967295
	if uint64(b) < uint64(l) {
		goto c
	}
	n = l
d:
	j = h - base.I32_wrap_i64(n)
	if uint32(h) < uint32(j) {
		goto e
	}
	d = j
f:
	if uint32(g) < uint32(d) {
		goto g
	}
	e = d
h:
	if e == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.I64_extend_i32_u(h)
	if uint64(b) < uint64(o) {
		goto j
	}
	p = o
k:
	base.MemoryCopy(m, s+base.I32_wrap_i64(p), l1, e)
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b + base.I64_extend_i32_u(e)
	if uint32(g) <= uint32(d) {
		i = f
		goto a
	}
	t = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	r = 255
	if q&r == r {
		i = f
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 3 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[v].(func(*base.Module, int32))(m, k)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	return 1
a:
	return i
b:
	w = m.G1
	x = Fn306(m, l0, w+595288, l1, l2)
	a = m.M
	i = x
	goto a
c:
	n = b
	goto d
e:
	d = f
	goto f
g:
	e = g
	goto h
j:
	p = b
	goto k
}
func Fn3874(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, f, p, q, r, s, d, g, t, e, h, b, i, u int32
	var j, v, w, k, x, y, z, c, A, B int32
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	if n != 0 {
		goto a
	}
d:
	o = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	if f != 0 {
		goto e
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	if q == 0 {
		goto f
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	m.Env.Free(m, s)
	a = m.M
f:
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if uint32(g) < 3 {
		goto b
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84]))) = 2
	e = g + -8
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h + -1
	if h != 1 {
		goto b
	}
	Fn3019(m, e)
	a = m.M
b:
	return
a:
	y = m.G1
	z = m.G0
	c = z - 16
	m.G0 = c
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(A+69)<<32 | base.I64_extend_i32_u(c+15)
	B = m.G1
	Fn217(m, B+3861, c, y+595872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto a
e:
	b = m.G1
	i = f + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = i
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	j = u + i<<3
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = k
	m.T0[v].(func(*base.Module, int32))(m, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if x == k {
		goto d
	}
	goto c
	goto c
}
func Fn3892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, f, n, o, g, d, e, y, c, h, p, q, z int32
	var r, i, s, j, A, B, C, D, k, E, l, F, G, t, H int32
	var u int64
	_ = G
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g&1 == f {
		goto d
	}
	d = int32(uint32(g) >> 1)
	if d == 0 {
		l = f
		goto a
	}
	e = b + 20
	y = m.G0
	c = y - 16
	m.G0 = c
	h = d + 0
	if uint32(d) <= uint32(h) {
		goto e
	}
	p = 0
	Fn257(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H + 595960
	m.G0 = b + 32
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	goto b
d:
	F = m.G1
	G = Fn306(m, b+20, F+595600, o, g)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + d
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		l = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, E+k, o, d)
	l = k
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = q << 1
	if uint32(h) < uint32(r) {
		goto g
	}
	i = h
h:
	s = 8
	if uint32(s) < uint32(i) {
		goto i
	}
	j = s
j:
	Fn3856(m, c+4, q, z, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, B, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = r
	goto h
i:
	j = i
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	m.G0 = c + 16
	goto f
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn3856(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn3939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn3910(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
