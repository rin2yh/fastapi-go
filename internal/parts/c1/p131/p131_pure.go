//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130"
	"unsafe"
)

func Fn239(m *base.Module) int32 {
	a := m.M
	var J, b, p, K, q, L, r, N, O, P, Q, R, S, e, T, s int32
	var U, t, V, W, X, Y, Z, aa, f, ab, u, ac, v, ad, ae, af int32
	var ag, ah, ai, g, aj, w, ak, x, al, am, an, ao, ap, aq, h, ar int32
	var y, as, z, at, au, av, aw, ax, ay, i, az, A, aA, B, aB, aC int32
	var aD, aE, aF, aG, j, aH, C, aI, D, aJ, aK, aL, aM, aN, aO, k int32
	var aP, E, aQ, F, aR, aS, aT, aU, aV, aW, l, aX, G, aY, H, aZ int32
	var a0, a1, a2, a3, a4, n, a5, I, d, o, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF, aI, aN, aQ, aV
	_, _ = aY, a3
	J = m.G0
	b = J - 144
	m.G0 = b
	p = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, q, b+140)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = r
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, s, b+140)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if t != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = t
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, u, b+140)
			a = m.M
			v = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if v != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = v
				aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
				ak = m.Env.PyObject_GetOptionalAttr(m, aj, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = x
					ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
					as = m.Env.PyObject_GetOptionalAttr(m, ar, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = z
						az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
						aA = m.Env.PyObject_GetOptionalAttr(m, az, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = B
							aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
							aI = m.Env.PyObject_GetOptionalAttr(m, aH, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = D
								aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
								aQ = m.Env.PyObject_GetOptionalAttr(m, aP, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = F
									aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
									aY = m.Env.PyObject_GetOptionalAttr(m, aX, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										n = m.G1
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = H
										a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
										I = Fn278(m, a5)
										a = m.M
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = I
										if I != 0 {
											d = m.G1
											o = m.G9
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = d + 907748
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = d + 907532
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = d + 907296
											c = 0
										} else {
											c = -1
										}
									} else {
										aZ = m.Env.PyErr_Occurred(m)
										a = m.M
										if aZ != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											a0 = m.G1
											a1 = m.G17
											a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
											a3 = m.Env.PyErr_Format(m, a2, a0+77451, b+128)
											a = m.M
										}
										a4 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[18]))) = 0
										c = -1
									}
								} else {
									aR = m.Env.PyErr_Occurred(m)
									a = m.M
									if aR != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aS = m.G1
										aT = m.G17
										aU = *(*int32)(unsafe.Add(a, uint32(aT)))
										aV = m.Env.PyErr_Format(m, aU, aS+77451, b+112)
										a = m.M
									}
									aW = m.G1
									*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16]))) = 0
									c = -1
								}
							} else {
								aJ = m.Env.PyErr_Occurred(m)
								a = m.M
								if aJ != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
									aK = m.G1
									aL = m.G17
									aM = *(*int32)(unsafe.Add(a, uint32(aL)))
									aN = m.Env.PyErr_Format(m, aM, aK+77451, b+96)
									a = m.M
								}
								aO = m.G1
								*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14]))) = 0
								c = -1
							}
						} else {
							aB = m.Env.PyErr_Occurred(m)
							a = m.M
							if aB != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
								aC = m.G1
								aD = m.G17
								aE = *(*int32)(unsafe.Add(a, uint32(aD)))
								aF = m.Env.PyErr_Format(m, aE, aC+77451, b+80)
								a = m.M
							}
							aG = m.G1
							*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12]))) = 0
							c = -1
						}
					} else {
						at = m.Env.PyErr_Occurred(m)
						a = m.M
						if at != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
							au = m.G1
							av = m.G17
							aw = *(*int32)(unsafe.Add(a, uint32(av)))
							ax = m.Env.PyErr_Format(m, aw, au+77451, b+64)
							a = m.M
						}
						ay = m.G1
						*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10]))) = 0
						c = -1
					}
				} else {
					al = m.Env.PyErr_Occurred(m)
					a = m.M
					if al != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
						am = m.G1
						an = m.G17
						ao = *(*int32)(unsafe.Add(a, uint32(an)))
						ap = m.Env.PyErr_Format(m, ao, am+77451, b+48)
						a = m.M
					}
					aq = m.G1
					*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8]))) = 0
					c = -1
				}
			} else {
				ad = m.Env.PyErr_Occurred(m)
				a = m.M
				if ad != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
					ae = m.G1
					af = m.G17
					ag = *(*int32)(unsafe.Add(a, uint32(af)))
					ah = m.Env.PyErr_Format(m, ag, ae+77451, b+32)
					a = m.M
				}
				ai = m.G1
				*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = 0
				c = -1
			}
		} else {
			V = m.Env.PyErr_Occurred(m)
			a = m.M
			if V != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
				W = m.G1
				X = m.G17
				Y = *(*int32)(unsafe.Add(a, uint32(X)))
				Z = m.Env.PyErr_Format(m, Y, W+77451, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = 0
			c = -1
		}
	} else {
		N = m.Env.PyErr_Occurred(m)
		a = m.M
		if N != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			O = m.G1
			P = m.G17
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			R = m.Env.PyErr_Format(m, Q, O+77451, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn603(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, l, U, V, W, X int32
	var Y, v, n, Z, aa, ab, ac, ad, w, o, ae, af, ag, ah, ai, x int32
	var h, aj, ak, al, am, an, ao, y, i, ap, z, aq, ar, as, at, A int32
	var j, au, B, av, aw, ax, ay, C, f, az, aA, aB, aC, aD, aE, aF int32
	var D, p, aG, aH, aI, aJ, aK, E, g, aL, aM, aN, aO, aP, aQ, aR int32
	var F, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, e, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, H, I, J, r, K int32
	var s, L, N, q int32
	var bf int64
	O = m.G0
	b = O - 96
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	u = Fn620(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	v = Fn620(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	w = Fn620(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	x = Fn620(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	y = Fn620(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	A = Fn620(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	C = Fn620(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	D = Fn620(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	E = Fn620(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	F = Fn620(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bf
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	G = Fn620(m, b+4, b+48, a1, a0, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	H = Fn620(m, b, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	q = r
b:
	m.G0 = b + 96
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = s
		goto b
	}
	N = s
	goto c
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+57949)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn652(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn636(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+67755)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	if a2 != a3 {
		goto E
	}
	ag = Fn649(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn641(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[96])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn611(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn635(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn637(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61306)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+47936)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96620, b)
	a = m.M
	v = l
	goto ab
D:
	Fn637(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ai, b, aj, w, x, F, y, ak, al, j, t, am, an, ao, u int32
	var G, f, z, A, g, v, ap, aq, ar, H, I, as, J, at, K, au int32
	var av, d, L, N, aw, p, ax, ay, B, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, C, O, P, Q, aH, q, R, S, o, c, T, aI, U, aJ int32
	var V, aK, aL, r, W, X, Y, aM, Z, aN, aa, aO, aP, D, ab, ac int32
	var ad, ae, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, ar
	E = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == E {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+106450, b)
	a = m.M
b:
	ad = m.G1
	Fn780(m, ad+60899, 632, ad+2244)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if h == 0 {
		s = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		s = i
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	af = m.G1
	Fn780(m, af+60899, n, af+2244)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aQ
	i = z
	goto c
j:
	k = ae
	l = 0
	n = A
	goto a
r:
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[98])))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	d = au
t:
	if d != 0 {
		goto u
	}
	k = 0
	l = g
	n = A
	goto a
v:
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	A = 634
	g = Fn948(m, f, z, z)
	a = m.M
	if g != 0 {
		goto r
	}
	ae = 0
	goto j
h:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	f = u
	goto g
i:
	y = 0
	ak = m.G1
	al = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ak+61349, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < y {
		goto v
	}
	if l2 != 0 {
		f = j
		goto g
	}
	if j != 0 {
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+106450, b+32)
	a = m.M
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
s:
	av = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	d = av
	goto t
u:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	ax = m.G5
	if p != ax {
		goto y
	}
	ay = m.G5
	if d != ay {
		goto e
	}
	q = 1
f:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	o = 0
	c = Fn948(m, f, o, o)
	a = m.M
	if q == o {
		goto z
	}
	T = 635
	if c != 0 {
		goto A
	}
	k = 0
	l = o
	n = T
	goto a
B:
	aH = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(aH != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if e == 0 {
		ae = d
		goto j
	}
	aC = m.G26
	if e == aC {
		goto m
	}
	aD = m.G14
	if e == aD {
		goto m
	}
	aE = m.G5
	if e != aE {
		goto C
	}
m:
	aF = m.G26
	C = base.B2i32(e == aF)
D:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Q = 0
	if C < Q {
		k = d
		l = Q
		n = A
		goto a
	}
	q = C
	goto f
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = m.G25
	if B == az {
		goto e
	}
	aA = m.G27
	if B != aA {
		goto E
	}
	if d != p {
		goto e
	}
	q = 1
	goto f
E:
	aB = m.G33
	if B != aB {
		goto e
	}
	if d != p {
		goto B
	}
	q = 1
	goto f
C:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aG
	goto D
z:
	Y = 637
	if c != 0 {
		goto F
	}
	k = 0
	l = o
	n = Y
	goto a
A:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[100])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto G
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	r = aK
H:
	if r != 0 {
		goto I
	}
	k = c
	l = o
	n = T
	goto a
G:
	aL = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	r = aL
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(W <= 1073741823) {
		h = f
		i = r
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		h = f
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = f
	i = r
	goto c
F:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[101])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if aa == 0 {
		goto J
	}
	aO = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	D = aO
K:
	if D != 0 {
		goto L
	}
	k = 0
	l = c
	n = Y
	goto a
J:
	aP = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	D = aP
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	h = f
	i = D
	goto c
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn1659(m, al+42378, 14, al+2352)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+106450, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn1705(m, l3, G, b+64, z, b+80, l2, l, as+42414, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn1705(m, l3, G, b+64, v, b+80, l2, l, an+42414, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn1644(m, c)
	a = m.M
	Y = m.G1
	Fn1659(m, Y+42378, 15, Y+2352)
	a = m.M
	g = 0
	goto n
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn1659(m, al+42326, 28, al+2352)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+106450, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[107])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn1705(m, l3, G, b+64, z, b+80, l2, l, as+42362, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn1705(m, l3, G, b+64, v, b+80, l2, l, an+42362, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn1644(m, c)
	a = m.M
	Y = m.G1
	Fn1659(m, Y+42326, 29, Y+2352)
	a = m.M
	g = 0
	goto n
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, u, v, z, aj, ak, h, n, al, am, an, o, A int32
	var c, B, C, ao, ap, e, D, E, p, aq, ar, as, F, G, at, H int32
	var I, au, av, aw, ax, J, q, K, L, ay, w, N, az, aA, i, aB int32
	var aC, aD, O, P, Q, r, x, aE, aF, aG, R, S, aH, aI, d, T int32
	var U, aJ, aK, V, aL, W, aM, aN, aO, aP, j, s, t, X, Y, k int32
	var Z, aa, ab, ac, ad, f, g, ae, af, ag, l int32
	var aQ int64
	var aR float64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 46072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+106450, b)
	a = m.M
a:
	ag = m.G1
	Fn2071(m, ag+46046, 559, ag+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto d
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		f = j
		g = c
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		f = j
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	g = c
	goto b
c:
	Z = m.G1
	Fn2071(m, Z+46046, k, Z+2406)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		f = aa
		g = ab
		goto b
	}
	l = aa
	goto d
r:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[110])))
	if e != H {
		goto s
	}
	q = 1
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if q == 0 {
		goto t
	}
	ay = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[113])))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		f = w
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[113])))
	f = aA
	g = c
	goto b
u:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e != 0 {
		goto r
	}
	k = 560
	goto c
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	aj = m.G1
	ak = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, u, aj+46072)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+106450, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
k:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		k = t
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = m.G27
	if I == au {
		av = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = av & 1
		goto e
	}
	aw = m.G25
	if I == aw {
		aR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(aR, float64(0))
		goto e
	}
	ax = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn2173(m, ax)
	a = m.M
	if 0 <= J {
		q = J
		goto e
	}
	s = e
	t = 560
	goto k
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		aB = m.G1
		aC = m.G6
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		m.Env.PyErr_SetString(m, aD, aB+52889)
		a = m.M
		k = 562
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	if x != aE {
		goto z
	}
	R = 24
A:
	S = *(*int32)(unsafe.Add(a, uint32(r+R)))
	if S == 0 {
		goto l
	}
	aH = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, P, -2147483646, 0)
	a = m.M
	d = aH
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d != 0 {
		goto C
	}
	k = 562
	goto c
l:
	aI = m.Env.PyObject_VectorcallDict(m, r, P, int32(-2147483646), int32(0))
	a = m.M
	d = aI
	goto B
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aF&8 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+28))
	R = aG
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G11
	if aJ != aK {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V <= aL>>1 {
		goto E
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+W<<2)))
	j = aN
n:
	if j != 0 {
		goto q
	}
	s = d
	t = 562
	goto k
D:
	aP = Fn2215(m, d)
	a = m.M
	j = aP
	goto n
E:
	aO = Fn2214(m, d)
	a = m.M
	j = aO
	goto n
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, at, b, c, x, y, g, z, A, au, u, v, B, C, D, av int32
	var aw, e, E, F, G, H, I, J, K, L, N, O, n, P, o, ax int32
	var ay, az, d, aA, Q, aB, R, aC, aD, f, p, w, aE, aF, h, j int32
	var aG, S, aH, aI, T, aJ, aK, aL, aM, U, q, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, r, s, ag, l, ah, ai, aj, ak, al, am int32
	var an, t, aN, aO, aP, ao, ap, aq, ar, as, k int32
	var aQ int64
	_, _ = az, aP
	i = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		k = i
		goto b
	}
	x = 1
	if x < l2 {
		goto s
	}
	y = x
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		an = i
		goto f
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	as = m.G1
	Fn2591(m, as+59801, 1196, as+2886)
	a = m.M
	k = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106450, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 == 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
v:
	C = 1
	if l2 < C {
		goto x
	}
	D = C
y:
	av = m.G1
	aw = Fn2694(m, l3, l1+l2<<2, b+64, c, b+76, D, u, av+59824, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto z
	}
	if 0 < l2 {
		d = e
		goto c
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto A
	}
	F = l2
	G = E
B:
	if e == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto B
	}
	J = H
A:
	if uint32(l2+6) < 7 {
		d = e
		goto c
	}
	K = J + -1
C:
	if e == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto C
	}
	d = e
c:
	aA = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if R == 0 {
		goto D
	}
	aC = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aC
E:
	p = 0
	if f == p {
		r = p
		s = p
		goto d
	}
	w = 0
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[116])))
	h = m.Env.PyNumber_Add(m, aF, g)
	a = m.M
	if h == w {
		r = w
		s = w
		goto d
	}
	j = m.Env.PyDict_Copy(m, c)
	a = m.M
	if j != 0 {
		goto F
	}
	r = 0
	s = h
d:
	Fn2567(m, f)
	a = m.M
	Fn2567(m, s)
	a = m.M
	Fn2567(m, r)
	a = m.M
	ag = m.G1
	Fn2591(m, ag+59801, 1197, ag+2886)
	a = m.M
	l = p
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		k = l
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		k = l
		goto b
	}
	an = l
	goto f
s:
	y = l2
	goto t
j:
	if l2 < 1 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	d = n
	goto c
x:
	D = l2
	goto y
z:
	if e == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107070
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106450, b)
	a = m.M
	goto a
D:
	aD = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aD
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	if S == 0 {
		goto H
	}
	aH = m.G1
	aI = m.Env.Py_EnterRecursiveCall(m, aH+14230)
	a = m.M
	if aI != 0 {
		goto e
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, f, h, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		q = T
		goto n
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ != 0 {
		goto e
	}
	aK = m.G1
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+53042)
	a = m.M
e:
	r = j
	s = h
	goto d
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		l = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	l = af
	goto k
H:
	U = m.Env.PyObject_Call(m, f, h, j)
	a = m.M
	if U == 0 {
		goto e
	}
	q = U
	goto n
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, H, ar, k, I, u, J, v, K, w, as, at, x, L, y int32
	var N, l, au, av, aw, z, ax, ay, O, A, B, P, az, Q, R, C int32
	var f, g, aA, aB, aC, aD, S, aE, T, D, n, aF, U, aG, aH, c int32
	var h, V, W, X, Y, aI, aJ, aK, aL, d, Z, aa, aM, ab, aN, ac int32
	var aO, aP, E, F, G, ad, ae, af, ag, o, p, ah, ai, e, q, aj int32
	var ak, i, r, aQ, aR, aS, s, al, am, t, an, ao, ap, j int32
	var aT int64
	_, _ = aw, aS
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ap = m.G1
	Fn2925(m, ap+9156, 106, ap+873)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+106450, b+32)
	a = m.M
	goto b
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
e:
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[119])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, n, T)
	a = m.M
	c = aG
w:
	h = 0
	if c == h {
		F = h
		G = h
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	X = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if X == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto k
	}
	aI = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aI
l:
	if d != 0 {
		goto x
	}
	F = 0
	G = c
j:
	Fn2905(m, G)
	a = m.M
	Fn2905(m, F)
	a = m.M
	ad = m.G1
	Fn2925(m, ad+9156, 112, ad+873)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		o = h
		p = ae
		goto m
	}
	e = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		j = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	P = O
z:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		i = A
		goto a
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto z
	}
	C = Q
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		i = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto B
	}
	i = f + 1
	goto a
q:
	z = 0
	ax = m.G1
	ay = Fn3010(m, l3, I, b+56, z, b+72, l2, k, ax+9223, z)
	a = m.M
	if ay < z {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	as = m.G1
	at = Fn3010(m, l3, I, b+56, w, b+72, l2, k, as+9223, w)
	a = m.M
	if at < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto u
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto A
	}
	goto e
v:
	aH = m.Env.PyObject_GetAttr(m, n, T)
	a = m.M
	c = aH
	goto w
m:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		e = o
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	o = E
	p = n
	goto m
k:
	if W == 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aJ != 0 {
		aK = Fn3017(m, c, D)
		a = m.M
		d = aK
		goto l
	}
H:
	aL = Fn3018(m, c, D)
	a = m.M
	d = aL
	goto l
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[120])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto I
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	E = aO
J:
	if E != 0 {
		goto G
	}
	F = d
	G = 0
	goto j
I:
	aP = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	E = aP
	goto J
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ao, b, ap, y, z, J, aq, ar, f, q, as, at, au, r, K int32
	var c, av, L, N, O, s, aw, ax, ay, P, Q, t, az, aA, aB, d int32
	var aC, aD, A, aE, R, S, e, aF, aG, aH, aI, aJ, u, T, U, aK int32
	var h, B, V, C, W, X, Y, Z, i, aa, D, E, F, aL, aM, G int32
	var ab, aN, aO, j, aP, aQ, k, ac, v, ad, ae, af, ag, ah, aR, aS int32
	var w, aT, aU, l, H, ai, aj, n, ak, x, o, al, am, an, p int32
	var aV int64
	var g float64
	_, _ = au, ay
	I = 0
	ao = m.G0
	b = ao - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	ap = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == I {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+106450, b)
	a = m.M
b:
	an = m.G1
	Fn3230(m, an+59306, 21, an+1058)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		p = o
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = m.G58
	if t == az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if aA&1 == 0 {
		goto c
	}
	aB = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[122])))
	aC = m.G5
	if d == aC {
		goto m
	}
	if c == d {
		goto a
	}
	aD = m.G25
	if t != aD {
		goto u
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(A) {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aE*(1-A&3))) == 0 {
		goto a
	}
c:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	w = 29
	aT = m.G34
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = Fn3260(m, aU, b+60, -2147483647)
	a = m.M
	if l == ah {
		n = w
		goto e
	}
	H = 0
	Fn3266(m, l, H, H, H)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		n = w
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		n = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = w
e:
	ak = m.G1
	Fn3230(m, ak+59306, n, ak+1058)
	a = m.M
	x = 0
n:
	if c == 0 {
		p = x
		goto d
	}
	o = x
	goto i
w:
	if f == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	av = m.G5
	if c != av {
		goto t
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		o = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	o = O
	goto i
k:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		c = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	c = r
	goto f
l:
	aq = m.G1
	ar = Fn3343(m, l3, l1+l2<<2, b+56, b+52, l2, y, aq+59326)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+106450, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto l
a:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		x = ae
		goto n
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	x = ag
	goto n
o:
	if ad != 0 {
		goto c
	}
	goto a
g:
	ad = int32(uint32(v) >> 31)
	goto o
j:
	if k == 0 {
		goto a
	}
	if h&2 != 0 {
		goto y
	}
	ac = k
z:
	v = ac
	goto g
A:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = aP - aQ
	goto j
p:
	n = 27
	goto e
h:
	if 0 <= j {
		ad = j
		goto o
	}
	goto p
m:
	aN = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	aO = Fn3344(m, aN)
	a = m.M
	j = aO
	goto h
u:
	aK = m.G27
	if t != aK {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != B {
		goto B
	}
	i = int32(uint32(h) >> 3)
C:
	if i == 0 {
		goto a
	}
	if i == 1 {
		goto A
	}
	aa = i<<2 + 8
	D = c + aa
	E = i
	F = d + aa
D:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aL - aM
	if uint32(E) < 2 {
		k = G
		goto j
	}
	ab = -4
	if G == 0 {
		D = D + ab
		E = E + -1
		F = F + ab
		goto D
	}
	k = G
	goto j
v:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto E
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto c
	}
	goto a
E:
	R = A & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto F
	}
	if 1 < uint32(R) {
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto c
	}
G:
	S = 0
	e = m.Env.PyObject_RichCompare(m, c, d, S)
	a = m.M
	if e == S {
		goto p
	}
	aF = m.G26
	if e == aF {
		goto q
	}
	aG = m.G14
	if e == aG {
		goto q
	}
	aH = m.G5
	if e != aH {
		goto H
	}
q:
	aI = m.G26
	u = base.B2i32(e == aI)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		j = u
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		j = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = u
	goto h
F:
	if R == 0 {
		goto c
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto G
H:
	aJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	u = aJ
	goto I
B:
	V = 3
	C = h & V
	W = B & V
	if !(uint32(C) <= uint32(W)) {
		v = -1
		goto g
	}
	if !(uint32(W) <= uint32(C)) {
		v = 1
		goto g
	}
	X = 3
	Y = int32(uint32(h) >> (uint(X) % 32))
	Z = (Y - int32(uint32(B)>>(uint(X)%32))) * (1 - C)
	if Z != 0 {
		v = Z
		goto g
	}
	i = Y
	goto C
y:
	ac = 0 - k
	goto z
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+57949)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn3430(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn3414(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+67755)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
	if a2 != a3 {
		goto E
	}
	ag = Fn3427(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn3419(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn3393(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn3413(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn3415(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61306)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+47936)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96620, b)
	a = m.M
	v = l
	goto ab
D:
	Fn3415(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	b = 0
a:
	return b
}
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, j, F, u, G, v, H, au, av, w, I, x, J int32
	var k, aw, ax, ay, az, aA, K, y, z, L, aB, N, O, A, e, f int32
	var aC, aD, aE, aF, P, Q, l, B, C, R, aG, S, T, n, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, D, aK, aa, aL, o, ab, ac, g int32
	var ad, ae, af, ag, ah, ai, d, p, aj, ak, q, al, am, h, r, aM int32
	var aN, aO, s, an, ao, t, ap, aq, ar, i int32
	var aP int64
	_, _, _ = ay, aH, aO
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 12196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, k+106450, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ar = m.G1
	Fn4167(m, ar+12176, 102, ar+843)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 12196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29262
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+106450, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[128])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 68 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+940036+T<<2)+644))
	base.MemoryFill(m, n, int32(0), int32(68))
	aH = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
v:
	aJ = m.G2
	D = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	o = Fn4298(m, aJ+2229, aK, c, aa, aa, aL)
	a = m.M
	if o == 0 {
		g = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = o
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = o
		ai = c
		goto m
	}
	d = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		i = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB == 0 {
		h = y
		goto a
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto x
	}
	A = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		h = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4296(m, l3, F, b+56, b+72, l2, j, az+12196)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	au = m.G1
	av = Fn4296(m, l3, F, b+56, b+72, l2, j, au+12196)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn4167(m, ad+12176, 102, ad+843)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = g
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto h
}
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ak, b, al, r, y, am, an, e, z, ao, ap, aq, ar, as, s int32
	var at, au, av, aw, A, B, C, ax, t, ay, j, D, E, az, aA, aB int32
	var F, c, aC, G, aD, H, aE, aF, h, aG, aH, u, v, I, J, K int32
	var L, N, k, i, O, d, P, Q, R, S, T, U, aI, aJ, aK, aL int32
	var g, V, n, W, aM, aN, X, Y, Z, aa, ab, ac, ad, ae, o, aO int32
	var aP, aQ, af, aR, w, p, ag, f, q, ah, ai, aj, l int32
	var aS int64
	_, _, _ = as, aw, aQ
	x = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	al = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	y = 0
	am = m.G1
	an = Fn4584(m, l3, l1+l2<<2, b+72, b+68, y, r, am+68766)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an < y {
		goto r
	}
	if e != 0 {
		goto s
	}
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 68766
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, z+96562, b+48)
	a = m.M
a:
	aj = m.G1
	Fn4497(m, aj+68738, 135, aj+1938)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto d
i:
	if 1073741823 < w {
		f = p
		goto b
	}
	ag = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto b
c:
	af = m.G1
	Fn4497(m, af+68738, 138, af+1938)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aR
	p = 0
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 68766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+106450, b+16)
	a = m.M
	goto a
s:
	C = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ax, t, ay)
	a = m.M
	if j == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	c = j
j:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[137])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if H == 0 {
		goto u
	}
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	h = aE
v:
	if h == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto x
	}
	N = b + 76
	k = c
	i = 0
	O = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = Fn4495(m, k, N, O)
	a = m.M
	if i == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if d == 0 {
		goto f
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[138])))
	if aJ == 0 {
		goto m
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[139])))
	g = Fn4490(m, aL)
	a = m.M
	if g == 0 {
		goto c
	}
	V = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == -1 {
		goto z
	}
	if 1073741823 < n {
		goto n
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if V != 0 {
		goto m
	}
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	X = 0
	Fn4532(m, aN, X, X)
	a = m.M
	goto c
r:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	if l2 != 0 {
		goto h
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68766
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, s+96562, b)
	a = m.M
	goto a
o:
	f = 0
	goto b
f:
	ae = m.G1
	Fn4497(m, ae+68738, 137, ae+1938)
	a = m.M
	goto o
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto A
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, E, aA)
	a = m.M
	if aB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	F = Fn4500(m, t)
	a = m.M
	if F == 0 {
		goto f
	}
	c = F
	goto j
u:
	aF = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	h = aF
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G1
	Fn4497(m, ad+68738, 137, ad+1938)
	a = m.M
	goto o
x:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	N = b + 72
	k = u
	i = v
	O = 2
	goto y
z:
	if 1073741823 < n {
		goto c
	}
	aa = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(Y <= 1073741823) {
		f = d
		goto b
	}
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	w = Z
	p = d
	goto i
}
func Fn4848(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+2534 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[140])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 104 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+943364+y<<2)+uint32(_consts[141]))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42500, 11, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106450, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+949428+T<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	p = Fn5275(m, aL, aK+2840, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42527)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42527)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42500, 11, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42804, 20, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106450, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+949428+T<<2)+444))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	p = Fn5275(m, aL, aK+2841, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42831)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42831)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42804, 20, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42645, 29, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106450, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+949428+T<<2)+480))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	p = Fn5275(m, aL, aK+2842, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42672)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42672)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42645, 29, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, c, L, aN, d, aO, aP, aQ, aR, N int32
	var aS, O, x, P, y, z, Q, R, A, S, aT, h, T, B, C, U int32
	var aU, V, D, f, aV, aW, aX, p, E, W, F, X, aY, Y, G, Z int32
	var aZ, aa, i, H, a0, I, a1, ab, ac, ad, q, ae, af, a2, a3, a4 int32
	var ag, a5, a6, a7, j, ah, ai, a8, aj, ak, al, r, am, an, k, ao int32
	var ap, a9, aq, ar, as, ba, at, bb, bc, bd, be, bf, s, bg, J, au int32
	var av, bh, bi, bj, bk, t, aw, ax, bl, bm, bn, bo, ay, az, bp, K int32
	var g, l, aA, aB, aC, bq, br, bs, bt, bu, bv, bw, bx, n, o, u int32
	var by, v, aD, aE, w, aF, aG, e int32
	_, _, _ = a7, bu, by
	aH = m.G0
	b = aH - 64
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aJ)
	if aI == 0 {
		goto w
	}
	aK = m.G1
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+57949)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aN = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if l1 == d {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if -1 < aP {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aQ&64 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if -1 < N {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aS&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a1 = Fn5641(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a1 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aF = Fn5626(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 1 {
		goto D
	}
	e = aG
	goto b
f:
	ba = m.G5
	if l3 == ba {
		s = 0
		goto i
	}
	at = 0
	if l3 == at {
		s = at
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = m.G28
	if bb == bc {
		s = l3
		goto i
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+67755)
	a = m.M
	goto a
C:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
	if a3 != a4 {
		goto E
	}
	ag = Fn5638(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	e = k
	goto b
g:
	a0 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = a0
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aT = m.G23
	h = base.B2i32(d == aT)
	goto c
G:
	C = d + 16
	U = B
K:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aU {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < aW {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aX&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aZ = m.G23
	if f == aZ {
		i = p
		goto e
	}
	goto d
S:
	Fn5631(m, l0)
	a = m.M
	goto f
E:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[161])))
	a7 = m.Env.PyObject_GetOptionalAttr(m, c, a6, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	al = 0
	r = Fn5607(m, j, b+32|4, ak+base.B2i32(l3 != al)|-2147483648, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		k = r
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	aq = 0
	ar = Fn5625(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 1 {
		e = as
		goto b
	}
	Fn5627(m, ar, as, 0)
	a = m.M
	e = aq
	goto b
i:
	bg = m.G5
	if l2 == bg {
		goto W
	}
	J = l2
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = au
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	by = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < av {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bk&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if aw&1073741824 == 0 {
		ay = aw
		goto t
	}
	ax = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = ax
	u = l1
	goto k
Z:
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+61306)
	a = m.M
	goto a
s:
	bv = m.G1
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+47936)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bq&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ay&67108864 == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	g = l2
	goto l
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	ay = bo
	goto t
ac:
	bm = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bm
	goto v
ad:
	bl = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bl + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = ax
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bp = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bp
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	br = m.G1
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+96620, b)
	a = m.M
	v = l
	goto ab
D:
	Fn5627(m, aF, aG, 0)
	a = m.M
	e = w
	goto b
}
func Fn6576(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+3478 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 96 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[162]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+958836+y<<2)+uint32(_consts[163]))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, v, I, w, J, x, aw, ax, y, K, z int32
	var L, n, ay, az, aA, A, aB, aC, N, B, C, O, aD, P, Q, D int32
	var e, f, aE, aF, aG, aH, R, S, o, E, F, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn6255(m, as+67273, 2313, as+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[166])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[167])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[167]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+958836+V<<2)+uint32(_consts[168])))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	p = Fn6695(m, aM, aL+3535, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, H, b+56, A, b+72, l2, l, aB+67310, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6687(m, l3, H, b+56, x, b+72, l2, l, aw+67310, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn6255(m, ae+67273, 2313, ae+2714)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, an, b, f, ao, ap, v, aq, ar, as, at, w, q, au, x, av int32
	var aw, d, l, ax, ay, az, aA, y, z, A, B, g, C, D, aB, aC int32
	var i, E, F, G, H, I, J, r, K, L, n, N, O, P, Q, R int32
	var aD, S, s, aE, T, aF, aG, aH, aI, U, e, V, o, W, h, aJ int32
	var aK, aL, j, X, Y, aM, aN, aO, k, Z, aa, ab, ac, ad, ae, af int32
	var ag, p, ah, ai, t, aj, ak, c, aP, al, aQ, am int32
	u = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
		am = u
	}
u:
	m.G0 = b + 16
	return am
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aQ
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto c
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	al = m.G1
	Fn6255(m, al+67310, c, al+2714)
	a = m.M
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		h = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	h = o
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	j = m.Env.PyObject_VectorcallMethod(m, aL, b, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = m.Env.PyObject_VectorcallMethod(m, aO, b, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ad = 2317
	if k == 0 {
		c = ad
		goto a
	}
	ae = Fn6701(m, l0, k, b+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if ae == 1 {
		goto w
	}
	if ae != 0 {
		c = ad
		goto a
	}
	goto b
l:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[174])))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if T == 0 {
		goto x
	}
	aF = m.G26
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, s, S, aF)
	a = m.M
	U = aG
y:
	if 0 <= U {
		goto f
	}
	c = 2316
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		c = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
t:
	if l2 != 0 {
		goto A
	}
	c = 2317
	goto a
s:
	if l2 != 0 {
		goto l
	}
	c = 2315
	goto a
r:
	ap = m.G5
	if l2 == ap {
		goto B
	}
	v = 2313
	if l2 == 0 {
		c = v
		goto a
	}
	aq = m.G1
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+68036)
	a = m.M
	c = v
	goto a
B:
	at = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if x == 0 {
		goto C
	}
	av = m.T0[x].(func(*base.Module, int32, int32) int32)(m, q, w)
	a = m.M
	d = av
D:
	l = 2314
	if d == 0 {
		c = l
		goto a
	}
	ax = m.G26
	if d == ax {
		goto m
	}
	ay = m.G14
	if d == ay {
		goto m
	}
	az = m.G5
	if d != az {
		goto E
	}
m:
	aA = m.G26
	z = base.B2i32(d == aA)
F:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto n
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if z != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	i = m.Env.PyObject_VectorcallMethod(m, aC, b, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	G = 2315
	if i == 0 {
		c = G
		goto a
	}
	H = Fn6701(m, l0, i, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto p
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if H == 1 {
		goto H
	}
	if H != 0 {
		c = G
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto l
C:
	aw = m.Env.PyObject_GetAttr(m, q, w)
	a = m.M
	d = aw
	goto D
E:
	y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if y < 0 {
		goto z
	}
	z = y
	goto F
H:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aH = m.G26
	aI = m.Env.PyObject_SetAttr(m, s, S, aH)
	a = m.M
	U = aI
	goto y
v:
	t = 2317
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		c = t
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = t
	goto a
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+93608, 142, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[181]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+968484+T<<2)+592))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	p = Fn7119(m, aK, aJ+4001, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+93608, 142, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94004, 230, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[188]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+968484+T<<2)+628))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	p = Fn7119(m, aK, aJ+4002, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94004, 230, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94401, 318, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[192])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+968484+T<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	p = Fn7119(m, aK, aJ+4003, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94401, 318, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+93962, 305, ar+2472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[197])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[198])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[198]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+969396+U<<2)+832))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	p = Fn7270(m, aK, aJ+4092, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+93962, 305, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+93654, 408, ar+2472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[205])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[205]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+969396+U<<2)+868))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	p = Fn7270(m, aK, aJ+4093, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+93654, 408, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7295(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, O, P, s, h, Q, R int32
	var S, T, U, V, W, X, Y, t, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, u, f, ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar int32
	var as, at, au, av, aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, x, l, aJ, aK, aL, aM, aN, y, e, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, d, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, A, n, bd, be, bf, bg, B, C, D int32
	var p, E, q, F, G, o int32
	var bh, bi, bj int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	s = Fn7313(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	t = Fn7313(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	u = Fn7313(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	v = Fn7313(m, b+32, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bi = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	w = Fn7313(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	x = Fn7313(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	y = Fn7313(m, b+20, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	z = Fn7313(m, b+16, b+48, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	A = Fn7313(m, b+12, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	bj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bj, int64(32))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	B = Fn7313(m, b+8, b+48, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7312(m, aq+94527, 423, aq+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[261]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+970356+T<<2)+780))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	p = Fn7428(m, aK, aJ+4184, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, F, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, F, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7312(m, ac+94527, 423, ac+3488)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7312(m, ar+93908, 536, ar+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+970356+U<<2)+816))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	p = Fn7428(m, aK, aJ+4185, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, G, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, G, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7312(m, ad+93908, 536, ad+3488)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7312(m, ar+93845, 642, ar+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+970356+U<<2)+852))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	p = Fn7428(m, aK, aJ+4186, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, G, b+56, b+72, l2, l, az+94558)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, G, b+56, b+72, l2, l, au+94558)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7312(m, ad+93845, 642, ad+3488)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, an, b, ao, t, u, z, ap, aq, f, o, ar, as, at, p, A int32
	var e, B, au, v, av, j, C, q, aw, ax, ay, D, E, F, az, aA int32
	var aB, G, d, aC, H, aD, I, aE, aF, c, J, K, aG, L, aH, N int32
	var aI, aJ, g, aK, O, aL, P, aM, aN, h, aO, aP, w, x, Q, R int32
	var S, T, k, i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, r int32
	var af, ag, ah, ai, aj, l, s, ak, al, am, n int32
	var aQ int64
	_, _ = at, ay
	y = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ao = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 88194
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+106450, b)
	a = m.M
b:
	am = m.G1
	Fn8579(m, am+88175, 935, am+1614)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		n = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
a:
	aj = m.G1
	Fn8579(m, aj+88175, 937, aj+1614)
	a = m.M
	l = 0
	goto i
d:
	aC = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if I == 0 {
		goto t
	}
	aE = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aE
u:
	if c == 0 {
		r = d
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[275])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto v
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	g = aI
w:
	if g == 0 {
		goto l
	}
	aK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[276])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if P == 0 {
		goto x
	}
	aM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	h = aM
y:
	if h == 0 {
		r = g
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G32
	if aO == aP {
		goto z
	}
	k = c
	i = 0
	U = b + 68
	V = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	W = Fn8565(m, k, U, V)
	a = m.M
	if i == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if W == 0 {
		goto a
	}
	l = W
	goto i
B:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto C
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, F, aA)
	a = m.M
	if aB == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	G = Fn8575(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
D:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	B = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, v, av)
	a = m.M
	if j == 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	d = j
	goto d
g:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	e = p
	goto f
h:
	ap = m.G1
	aq = Fn8680(m, l3, l1+l2<<2, b+64, b+60, l2, t, ap+88194)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq < 0 {
		goto D
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 88194
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106450, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto h
t:
	aF = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aF
	goto u
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	goto l
v:
	aJ = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	g = aJ
	goto w
x:
	aN = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	h = aN
	goto y
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
H:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	k = w
	i = x
	U = b + 64
	V = 3
	goto A
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn8855(m, ak+11417, 103, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 11427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8855(m, T+11417, 105, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9016(m, l3, F, b+64, y, b+56, l2, n, as+11427, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9016(m, l3, F, b+64, v, b+56, l2, n, an+11427, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[280])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8855(m, aa+11417, 108, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn8855(m, ak+71583, 124, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 71593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8855(m, T+71583, 126, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9016(m, l3, F, b+64, y, b+56, l2, n, as+71593, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9016(m, l3, F, b+64, v, b+56, l2, n, an+71593, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[280])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8855(m, aa+71583, 129, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 12489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn8855(m, ak+12479, 145, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8855(m, T+12479, 147, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9016(m, l3, F, b+64, y, b+56, l2, n, as+12489, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9016(m, l3, F, b+64, v, b+56, l2, n, an+12489, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[280])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8855(m, aa+12479, 150, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, E, am, n, F, t, G, u, H, v, an, ao, w, I, x int32
	var J, o, ap, aq, ar, y, as, at, K, z, A, L, au, N, O, B int32
	var e, f, av, aw, ax, ay, P, h, i, g, Q, az, aA, c, R, S int32
	var T, aB, aC, U, V, aD, aE, aF, aG, W, X, Y, aH, aI, j, Z int32
	var aa, C, aJ, p, D, ab, d, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29262
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn8855(m, ak+72412, 166, ak+1770)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 72422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106450, b+32)
	a = m.M
	goto b
s:
	k = e + 2
	goto a
t:
	k = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	T = m.G1
	Fn8855(m, T+72412, 168, T+1770)
	a = m.M
	d = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		l = d
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
l:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
x:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
y:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto z
	}
	k = e + 1
	goto a
p:
	y = 0
	as = m.G1
	at = Fn9016(m, l3, F, b+64, y, b+56, l2, n, as+72422, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	an = m.G1
	ao = Fn9016(m, l3, F, b+64, v, b+56, l2, n, an+72422, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
v:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[280])))
	if c != aC {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto F
	}
	d = c
	goto f
m:
	if 1073741823 < D {
		d = p
		goto f
	}
	ab = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		d = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	goto f
E:
	aD = m.G26
	if c == aD {
		goto n
	}
	aE = m.G14
	if c == aE {
		goto n
	}
	aF = m.G5
	if c != aF {
		goto G
	}
n:
	aG = m.G26
	Y = base.B2i32(c == aG)
H:
	aH = m.G26
	aI = m.G14
	if Y != 0 {
		goto I
	}
	j = aH
J:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		C = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	C = j
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C
	D = aJ
	goto m
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	p = c
	D = V
	goto m
K:
	aa = m.G1
	Fn8855(m, aa+72412, 171, aa+1770)
	a = m.M
	C = W
	goto o
G:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if X < W {
		goto K
	}
	Y = X
	goto H
I:
	j = aI
	goto J
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, u, v, D, w, E, au, av, F, aw, G, ax, H int32
	var x, ay, l, az, aA, aB, n, I, J, o, K, y, z, L, aC, N int32
	var aD, O, g, P, p, A, Q, aE, R, S, c, aF, h, aG, T, U int32
	var V, aH, aI, aJ, q, W, X, Y, aK, Z, aa, ab, ac, d, B, ad int32
	var ae, af, aL, i, aM, aN, aO, aP, aQ, r, ag, ah, j, ai, aj, ak int32
	var al, am, an, e, s, ao, ap, t, aq, ar, k int32
	var aR, f int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74509
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = h + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = h + 29262
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, h+106450, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn9199(m, Y+74473, 443, Y+3054)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		k = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = e
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = an
	goto a
h:
	ai = m.G1
	Fn9199(m, ai+74473, 443, ai+3054)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		e = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	al = 0
	if ak != 0 {
		e = al
		goto a
	}
	am = j
	an = al
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
z:
	aL = m.G2
	i = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	r = Fn9362(m, aM, aL+5273, aN, d, aO, aP, aQ)
	a = m.M
	if r == 0 {
		j = d
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		e = r
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		am = d
		an = r
		goto l
	}
	e = r
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		j = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	j = ac
	goto h
d:
	P = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[286])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[287])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aE != 60 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+985924+S<<2)+1808))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aF = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto A
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	au = m.G1
	av = Fn9350(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+74509)
	a = m.M
	if av < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto B
	}
	aw = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto C
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
C:
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
B:
	if l2 != 0 {
		g = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		g = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, l+106450, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		g = y
		goto d
	}
	aC = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto G
	}
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
G:
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	g = O
	goto d
A:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = o
	goto o
r:
	T = h + 8549
	goto s
t:
	U = 1
	goto u
v:
	V = h + 107070
	goto w
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, r, B, s, C, al, am, t, D, u, E int32
	var l, an, ao, ap, aq, ar, F, v, w, G, as, H, I, x, e, f int32
	var at, au, av, aw, J, g, c, K, ax, ay, h, L, N, O, az, P int32
	var Q, R, S, T, U, aA, aB, V, W, X, Y, aC, n, y, Z, d int32
	var aa, ab, ac, ad, i, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var j int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 73370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = m.G1
	Fn10613(m, ai+73303, 119, ai+3015)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106450, b+32)
	a = m.M
	goto b
q:
	i = e + 2
	goto a
r:
	i = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto t
	}
	O = m.G1
	Fn10613(m, O+73303, 127, O+3015)
	a = m.M
	d = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		j = d
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		j = d
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = d
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
v:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto v
	}
	x = H
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 56 + x<<2
w:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto x
	}
	i = e + 1
	goto a
n:
	aq = m.G1
	ar = Fn10669(m, l3, A, b+64, b+56, l2, k, aq+73370)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn10669(m, l3, A, b+64, b+56, l2, k, al+73370)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
x:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto w
	}
	goto e
t:
	az = m.G5
	if h != az {
		goto C
	}
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto f
	}
	R = m.G5
	S = Q + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	n = R
	y = S
D:
	if 1073741823 < y {
		d = n
		goto f
	}
	Z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		d = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = n
	goto f
C:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	U = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483644), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if V != 0 {
		goto F
	}
	Y = m.G1
	Fn10613(m, Y+73303, 130, Y+3015)
	a = m.M
F:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	n = V
	y = aC
	goto D
}
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, s, t, A, u, an, ao, e, n, ap, aq, ar, o int32
	var B, v, as, C, g, at, d, D, au, w, av, i, E, p, aw, ax int32
	var ay, F, G, H, az, aA, aB, I, c, aC, J, aD, aE, aF, K, aG int32
	var aH, j, L, N, aI, aJ, x, y, O, P, Q, R, S, k, h, T int32
	var aK, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah int32
	var f, r, ai, aj, ak, l int32
	var aL int64
	_, _, _ = ar, ay, aF
	z = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	am = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == z {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 26515
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107070
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+106450, b+16)
	a = m.M
a:
	ak = m.G1
	Fn10735(m, ak+26477, 606, ak+3421)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = f
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = f
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		f = q
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto d
b:
	af = m.G1
	Fn10735(m, af+26477, 612, af+3421)
	a = m.M
	q = 0
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	ac = m.G1
	Fn10735(m, ac+26477, 610, ac+3421)
	a = m.M
	f = g
	goto d
e:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aC != 0 {
		goto s
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 70457
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, J+67446, b)
	a = m.M
	goto k
t:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto u
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, H, aA)
	a = m.M
	if aB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	I = Fn10742(m, w)
	a = m.M
	if I == 0 {
		goto b
	}
	c = I
	goto e
v:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = 0
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[299])))
	d = Fn10720(m, at, g, g, g, g)
	a = m.M
	if d == g {
		goto r
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[300])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[301])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, au, w, av)
	a = m.M
	if i == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	v = o
	goto f
i:
	u = 0
	an = m.G1
	ao = Fn10924(m, l3, l1+l2<<2, b+80, u, b+76, l2, s, an+26515, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < u {
		goto v
	}
	if l2 != 0 {
		v = e
		goto f
	}
	if e != 0 {
		v = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 26515
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106450, b+48)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if j == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G32
	if aI == aJ {
		goto z
	}
	S = b + 84
	k = c
	h = 0
	T = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	U = 0
	V = Fn10727(m, k, S, T, U)
	a = m.M
	if h == U {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if V != 0 {
		q = V
		goto j
	}
	goto b
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
B:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	S = b + 80
	k = x
	h = y
	T = 3
	goto A
}
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ae, b, af, u, v, A, w, ag, ah, i, p, ai, aj, ak, q int32
	var B, e, C, D, al, am, d, E, F, an, ao, ap, aq, r, ar, as int32
	var at, G, H, I, J, j, K, L, N, au, av, g, O, P, l, x int32
	var c, aw, ax, ay, az, Q, R, S, T, U, f, V, n, W, X, Y int32
	var Z, k, aA, s, y, aa, h, t, ab, ac, ad, o int32
	var aB int64
	_, _ = ak, at
	z = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	af = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == z {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 25769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, r+106450, b)
	a = m.M
a:
	ad = m.G1
	Fn10735(m, ad+25709, 676, ad+3421)
	a = m.M
	o = 0
f:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = h
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		o = h
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		o = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto f
j:
	if 1073741823 < y {
		h = s
		goto d
	}
	aa = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	goto d
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	s = k
	y = aA
	goto j
t:
	Z = m.G1
	Fn10735(m, Z+25709, 680, Z+3421)
	a = m.M
	k = Q
	goto b
e:
	Y = m.G1
	Fn10735(m, Y+25709, 679, Y+3421)
	a = m.M
	h = 0
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 0 {
		goto v
	}
	if 1073741823 < j {
		goto l
	}
	K = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
w:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l == 0 {
		x = g
		goto n
	}
	c = g
c:
	aw = m.G26
	if c == aw {
		goto o
	}
	ax = m.G14
	if c == ax {
		goto o
	}
	ay = m.G5
	if c != ay {
		goto x
	}
o:
	az = m.G26
	S = base.B2i32(c == az)
y:
	if S != 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto A
	}
	h = c
	goto d
B:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto u
	}
	J = I
	goto k
C:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
D:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto p
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	an = m.G26
	if d == an {
		goto q
	}
	ao = m.G14
	if d == ao {
		goto q
	}
	ap = m.G5
	if d != ap {
		goto B
	}
q:
	aq = m.G26
	J = base.B2i32(d == aq)
	goto k
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto g
i:
	w = 0
	ag = m.G1
	ah = Fn10924(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ag+25769, w)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < w {
		goto C
	}
	if l2 != 0 {
		e = i
		goto g
	}
	if i != 0 {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 25769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, p+106450, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
n:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = x
	goto c
v:
	if 1073741823 < j {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = d
		goto c
	}
	x = d
	goto n
x:
	Q = 0
	R = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if R < Q {
		goto t
	}
	S = R
	goto y
z:
	f = m.Env.PySequence_List(m, c)
	a = m.M
	if f != 0 {
		goto G
	}
	V = m.G1
	Fn10735(m, V+25709, 680, V+3421)
	a = m.M
	k = 0
	goto b
A:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	s = c
	y = U
	goto j
G:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n == 1073741823 {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = f
	goto b
}
func Fn11046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, F, as, l, G, t, H, u, I, v, at, au, w, J, x int32
	var K, n, av, aw, ax, y, ay, az, L, z, A, N, aA, O, P, B int32
	var d, e, aB, aC, aD, aE, Q, R, aF, aG, C, aH, g, S, T, aI int32
	var aJ, aK, U, c, aL, aM, D, E, V, W, X, Y, f, Z, h, aa int32
	var ab, ac, ad, ae, af, ag, ah, i, o, ai, aj, p, ak, al, j, q int32
	var aN, aO, aP, r, am, an, s, ao, ap, aq, k int32
	var aQ int64
	_, _ = ax, aP
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106450, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aq = m.G1
	Fn10735(m, aq+45150, 871, aq+3421)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 45178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29262
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106450, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[300])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[308])))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aG, C, aH)
	a = m.M
	if g == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G32
	if aL == aM {
		goto v
	}
	f = 0
	Z = b + 60
	h = c
	aa = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ab = 0
	ac = Fn10727(m, h, Z, aa, ab)
	a = m.M
	if f == ab {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if ac != 0 {
		i = ac
		goto x
	}
m:
	ah = m.G1
	Fn10735(m, ah+45150, 873, ah+3421)
	a = m.M
	i = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = i
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		k = i
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = i
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
z:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if aA == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto z
	}
	B = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = B
	e = b + 72 + B<<2
A:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB == 0 {
		j = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aC != 0 {
		goto B
	}
	j = d + 1
	goto a
p:
	y = 0
	ay = m.G1
	az = Fn10924(m, l3, G, b+56, y, b+72, l2, l, ay+45178, y)
	a = m.M
	if az < y {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	at = m.G1
	au = Fn10924(m, l3, G, b+56, v, b+72, l2, l, at+45178, v)
	a = m.M
	if au < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
B:
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aD == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aE == 0 {
		goto t
	}
	Q = d + 4
	if Q != 2 {
		d = Q
		e = e + 16
		goto A
	}
	goto e
u:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto G
	}
	aI = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, T, aJ)
	a = m.M
	if aK == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	U = Fn10742(m, C)
	a = m.M
	if U == 0 {
		goto m
	}
	c = U
	goto k
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
H:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = E
	Z = b + 56
	h = D
	aa = 2
	goto w
}
func Fn11429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, au, b, d, y, z, h, A, B, av, v, w, C, D, E, aw int32
	var ax, g, F, G, H, I, J, K, L, N, O, P, r, Q, s, ay int32
	var az, aA, c, aB, R, aC, S, aD, aE, aF, j, T, U, e, V, W int32
	var f, x, aG, X, aH, aI, Y, aJ, aK, aL, aM, Z, t, aa, ab, ac int32
	var ad, ae, af, ag, k, l, ah, p, q, ai, aj, o, ak, al, am, an int32
	var ao, u, aN, aO, aP, ap, aq, ar, as, at, n int32
	var aQ int64
	_, _, _ = aA, aF, aP
	i = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	y = 1
	if y < l2 {
		goto q
	}
	z = y
r:
	h = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if h != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		n = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ao = i
		goto g
	}
	n = i
b:
	m.G0 = b + 96
	return n
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	at = m.G1
	Fn11359(m, at+41839, 101, at+1730)
	a = m.M
	n = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 107070
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+106450, b+48)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = ao
	goto b
s:
	av = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
t:
	D = 1
	if l2 < D {
		goto v
	}
	E = D
w:
	aw = m.G1
	ax = Fn11420(m, l3, l1+l2<<2, b+80, d, b+92, E, v, aw+41930, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax < 0 {
		goto x
	}
	if 0 < l2 {
		c = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto y
	}
	G = l2
	H = F
z:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto z
	}
	K = I
y:
	if uint32(l2+6) < 7 {
		c = g
		goto d
	}
	L = K + -1
A:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto A
	}
	c = g
d:
	aB = m.G5
	if c == aB {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aC != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 79454
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, S+67446, b+32)
	a = m.M
D:
	T = 0
	k = T
	l = T
c:
	Fn11346(m, k)
	a = m.M
	Fn11346(m, l)
	a = m.M
	ah = m.G1
	Fn11359(m, ah+41839, 104, ah+1730)
	a = m.M
	p = 0
e:
	if c == 0 {
		o = p
		goto f
	}
	q = p
l:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		o = q
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		o = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = q
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		n = o
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		n = o
		goto b
	}
	ao = o
	goto g
q:
	z = l2
	goto r
k:
	if l2 < 1 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	c = r
	goto d
v:
	E = l2
	goto w
x:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 41930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+106450, b)
	a = m.M
	goto a
B:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		q = ae
		goto l
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	q = ag
	goto l
F:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e != 0 {
		goto H
	}
	k = j
	l = 0
	goto c
C:
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j != 0 {
		goto F
	}
	goto D
H:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		k = 0
		l = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	if X == 0 {
		goto I
	}
	aH = m.G1
	aI = m.Env.Py_EnterRecursiveCall(m, aH+14230)
	a = m.M
	if aI != 0 {
		k = f
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, x, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		t = Y
		goto o
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ != 0 {
		k = f
		l = e
		goto c
	}
	aK = m.G1
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+53042)
	a = m.M
	k = f
	l = e
	goto c
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		p = t
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = t
	goto e
I:
	Z = m.Env.PyObject_Call(m, x, e, f)
	a = m.M
	if Z == 0 {
		k = f
		l = e
		goto c
	}
	t = Z
	goto o
}
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 24140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11450(m, ar+24103, 133, ar+1690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[312])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[313])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[313]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1022756+U<<2)+536))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	p = Fn11548(m, aK, aJ+6538, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11546(m, l3, G, b+56, b+72, l2, l, az+24140)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11546(m, l3, G, b+56, b+72, l2, l, au+24140)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn11450(m, ad+24103, 133, ad+1690)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn12125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106450, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11792(m, ar+72571, 788, ar+1278)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29262
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106450, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[322]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1024580+U<<2)+4000))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	p = Fn11997(m, aK, aJ+6747, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11978(m, l3, G, b+56, b+72, l2, l, az+72594)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11978(m, l3, G, b+56, b+72, l2, l, au+72594)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn11792(m, ad+72571, 788, ad+1278)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
