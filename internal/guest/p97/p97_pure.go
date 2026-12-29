//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96"
	"unsafe"
)

func Fn46(m *base.Module) int32 {
	a := m.M
	var aM, b, aN, c, aO, O, x, D, E, aP, aQ, P, F, Q, R, S int32
	var T, y, aR, aS, aT, u, aU, aV, U, aW, aX, d, aY, V, z, G int32
	var H, aZ, a0, W, I, X, Y, Z, aa, A, a1, a2, a3, v, a4, a5 int32
	var ab, a6, J, w, B, C, a7, a8, e, ac, ad, a9, l, ba, ae, bb int32
	var f, af, ag, bc, n, bd, ah, be, g, ai, aj, bf, o, bg, ak, bh int32
	var h, al, am, bi, p, bj, an, bk, i, ao, ap, bl, q, bm, aq, bn int32
	var j, ar, as, bo, r, bp, at, bq, k, au, av, br, s, bs, aw, bt int32
	var ax, bu, ay, az, bv, bw, aA, K, bx, aB, L, N int32
	var aC, aD, aE, t, by, bz, aF, bA, bB, aG, bC, bD, aH, bE, bF, aI int64
	var bG, bH, aJ, bI, bJ, aK, bK, bL, aL, bM, bN int64
	_, _, _, _, _ = aU, aW, a4, a6, bx
	aM = m.G0
	b = aM - 352
	m.G0 = b
	aN = m.G0
	c = aN - 16
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aO != 0 {
		Fn4734(m, 16961863, 17039593)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = aC
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = 16876263
		O = 2
		x = 0
		for {
			D = O + -1
			E = x + 8
			aP = *(*int32)(unsafe.Add(a, uint32(c+x)))
			if aP != 0 {
				O = D
				x = E
				continue
			}
			break
			break
		}
		if D == 1 {
		} else {
			L = 0
			aQ = *(*int32)(unsafe.Add(a, _consts[1]))
			P = L - D
			F = L
			Q = x + L
			for {
				R = P + 1
				S = 8
				T = Q + S
				y = F + S
				aR = *(*int32)(unsafe.Add(a, uint32(aQ+F)))
				if aR != 0 {
					P = R
					F = y
					Q = T
					continue
				}
				break
				break
			}
			if 536870910 < uint32(R) {
			} else {
				aS = 0
				aT = *(*int32)(unsafe.Add(a, _consts[2]))
				u = Fn2339(m, aT, T)
				a = m.M
				if u == aS {
				} else {
					aU = 0
					aV = *(*int32)(unsafe.Add(a, _consts[2]))
					U = *(*int32)(unsafe.Add(a, _consts[1]))
					if aV == U {
					} else {
						if y == 0 {
						} else {
							base.MemoryCopy(m, u, U, y)
						}
					}
					if E == 0 {
					} else {
						base.MemoryCopy(m, u+y+-8, c, E)
					}
					aW = 0
					*(*int32)(unsafe.Add(a, _consts[1])) = u
					*(*int32)(unsafe.Add(a, _consts[2])) = u
				}
			}
		}
		m.G0 = c + 16
		aX = m.G0
		d = aX - 16
		m.G0 = d
		aY = *(*int32)(unsafe.Add(a, _consts[0]))
		if aY != 0 {
			Fn4734(m, 16961863, 17039593)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			aD = 0
			*(*int64)(unsafe.Add(a, uint32(d))) = aD
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
			*(*int32)(unsafe.Add(a, uint32(d))) = 16916279
			V = 2
			z = 0
			for {
				G = V + -1
				H = z + 8
				aZ = *(*int32)(unsafe.Add(a, uint32(d+z)))
				if aZ != 0 {
					V = G
					z = H
					continue
				}
				break
				break
			}
			if G == 1 {
			} else {
				N = 0
				a0 = *(*int32)(unsafe.Add(a, _consts[1]))
				W = N - G
				I = N
				X = z + N
				for {
					Y = W + 1
					Z = 8
					aa = X + Z
					A = I + Z
					a1 = *(*int32)(unsafe.Add(a, uint32(a0+I)))
					if a1 != 0 {
						W = Y
						I = A
						X = aa
						continue
					}
					break
					break
				}
				if 536870910 < uint32(Y) {
				} else {
					a2 = 0
					a3 = *(*int32)(unsafe.Add(a, _consts[2]))
					v = Fn2339(m, a3, aa)
					a = m.M
					if v == a2 {
					} else {
						a4 = 0
						a5 = *(*int32)(unsafe.Add(a, _consts[2]))
						ab = *(*int32)(unsafe.Add(a, _consts[1]))
						if a5 == ab {
						} else {
							if A == 0 {
							} else {
								base.MemoryCopy(m, v, ab, A)
							}
						}
						if H == 0 {
						} else {
							base.MemoryCopy(m, v+A+-8, d, H)
						}
						a6 = 0
						*(*int32)(unsafe.Add(a, _consts[1])) = v
						*(*int32)(unsafe.Add(a, _consts[2])) = v
					}
				}
			}
			m.G0 = d + 16
			J = 0
			base.MemoryFill(m, b+72, J, int32(268))
			aE = -1
			*(*int64)(unsafe.Add(a, uint32(b+76))) = aE
			*(*int64)(unsafe.Add(a, uint32(b+84))) = aE
			*(*int64)(unsafe.Add(a, uint32(b+92))) = 8589934591
			*(*int64)(unsafe.Add(a, uint32(b+340))) = 4294967297
			*(*int32)(unsafe.Add(a, uint32(b+348))) = J
			w = 1
			*(*int32)(unsafe.Add(a, uint32(b+232))) = w
			*(*int32)(unsafe.Add(a, uint32(b+256))) = -1
			t = 0
			*(*int64)(unsafe.Add(a, uint32(b+180))) = t
			*(*int32)(unsafe.Add(a, uint32(b+168))) = w
			*(*int64)(unsafe.Add(a, uint32(b+188))) = t
			*(*int64)(unsafe.Add(a, uint32(b+248))) = -4294967296
			*(*int32)(unsafe.Add(a, uint32(b+216))) = w
			*(*int32)(unsafe.Add(a, uint32(b+196))) = w
			*(*int64)(unsafe.Add(a, uint32(b+204))) = t
			*(*int64)(unsafe.Add(a, uint32(b+48))) = 4294967299
			*(*int64)(unsafe.Add(a, uint32(b+56))) = t
			*(*int64)(unsafe.Add(a, uint32(b+64))) = t
			*(*int64)(unsafe.Add(a, uint32(b+80))) = t
			*(*int32)(unsafe.Add(a, uint32(b+240))) = 4300
			*(*int32)(unsafe.Add(a, uint32(b+260))) = J
			*(*int32)(unsafe.Add(a, uint32(b+236))) = w
			B = 0
			*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
			*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
			*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
			C = b + 284
			a7 = *(*int32)(unsafe.Add(a, uint32(C)))
			Fn4463(m, b+32, C, a7, 17063716)
			a = m.M
			a8 = *(*int32)(unsafe.Add(a, uint32(C)))
			Fn4463(m, b+32, C, a8, 17063780)
			a = m.M
			e = b + 32
			ac = b + 264
			ad = 0
			a9 = m.G0
			l = a9 - 16
			m.G0 = l
			Fn4718(m, l, b+48, ad)
			a = m.M
			ba = *(*int32)(unsafe.Add(a, uint32(l)))
			if ba == ad {
				ae = Fn2366(m, 17063800)
				a = m.M
				if ae != 0 {
					bb = *(*int32)(unsafe.Add(a, uint32(ac)))
					Fn2361(m, bb)
					a = m.M
					aF = 0
					*(*int64)(unsafe.Add(a, uint32(e))) = aF
					*(*int32)(unsafe.Add(a, uint32(ac))) = ae
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
				} else {
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(e))) = 1
				}
			} else {
				by = *(*int64)(unsafe.Add(a, uint32(l)+8))
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = by
				bz = *(*int64)(unsafe.Add(a, uint32(l)))
				*(*int64)(unsafe.Add(a, uint32(e))) = bz
			}
			m.G0 = l + 16
			f = b + 32
			af = b + 304
			ag = 0
			bc = m.G0
			n = bc - 16
			m.G0 = n
			Fn4718(m, n, b+48, ag)
			a = m.M
			bd = *(*int32)(unsafe.Add(a, uint32(n)))
			if bd == ag {
				ah = Fn2366(m, 17063828)
				a = m.M
				if ah != 0 {
					be = *(*int32)(unsafe.Add(a, uint32(af)))
					Fn2361(m, be)
					a = m.M
					aG = 0
					*(*int64)(unsafe.Add(a, uint32(f))) = aG
					*(*int32)(unsafe.Add(a, uint32(af))) = ah
					*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
				} else {
					*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(f))) = 1
				}
			} else {
				bA = *(*int64)(unsafe.Add(a, uint32(n)+8))
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = bA
				bB = *(*int64)(unsafe.Add(a, uint32(n)))
				*(*int64)(unsafe.Add(a, uint32(f))) = bB
			}
			m.G0 = n + 16
			g = b + 32
			ai = b + 312
			aj = 0
			bf = m.G0
			o = bf - 16
			m.G0 = o
			Fn4718(m, o, b+48, aj)
			a = m.M
			bg = *(*int32)(unsafe.Add(a, uint32(o)))
			if bg == aj {
				ak = Fn2366(m, 17063828)
				a = m.M
				if ak != 0 {
					bh = *(*int32)(unsafe.Add(a, uint32(ai)))
					Fn2361(m, bh)
					a = m.M
					aH = 0
					*(*int64)(unsafe.Add(a, uint32(g))) = aH
					*(*int32)(unsafe.Add(a, uint32(ai))) = ak
					*(*int64)(unsafe.Add(a, uint32(g)+8)) = aH
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(g))) = 1
				}
			} else {
				bC = *(*int64)(unsafe.Add(a, uint32(o)+8))
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = bC
				bD = *(*int64)(unsafe.Add(a, uint32(o)))
				*(*int64)(unsafe.Add(a, uint32(g))) = bD
			}
			m.G0 = o + 16
			h = b + 32
			al = b + 308
			am = 0
			bi = m.G0
			p = bi - 16
			m.G0 = p
			Fn4718(m, p, b+48, am)
			a = m.M
			bj = *(*int32)(unsafe.Add(a, uint32(p)))
			if bj == am {
				an = Fn2366(m, 17063828)
				a = m.M
				if an != 0 {
					bk = *(*int32)(unsafe.Add(a, uint32(al)))
					Fn2361(m, bk)
					a = m.M
					aI = 0
					*(*int64)(unsafe.Add(a, uint32(h))) = aI
					*(*int32)(unsafe.Add(a, uint32(al))) = an
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = aI
				} else {
					*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(h))) = 1
				}
			} else {
				bE = *(*int64)(unsafe.Add(a, uint32(p)+8))
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = bE
				bF = *(*int64)(unsafe.Add(a, uint32(p)))
				*(*int64)(unsafe.Add(a, uint32(h))) = bF
			}
			m.G0 = p + 16
			i = b + 32
			ao = b + 316
			ap = 0
			bl = m.G0
			q = bl - 16
			m.G0 = q
			Fn4718(m, q, b+48, ap)
			a = m.M
			bm = *(*int32)(unsafe.Add(a, uint32(q)))
			if bm == ap {
				aq = Fn2366(m, 17063828)
				a = m.M
				if aq != 0 {
					bn = *(*int32)(unsafe.Add(a, uint32(ao)))
					Fn2361(m, bn)
					a = m.M
					aJ = 0
					*(*int64)(unsafe.Add(a, uint32(i))) = aJ
					*(*int32)(unsafe.Add(a, uint32(ao))) = aq
					*(*int64)(unsafe.Add(a, uint32(i)+8)) = aJ
				} else {
					*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(i))) = 1
				}
			} else {
				bG = *(*int64)(unsafe.Add(a, uint32(q)+8))
				*(*int64)(unsafe.Add(a, uint32(i)+8)) = bG
				bH = *(*int64)(unsafe.Add(a, uint32(q)))
				*(*int64)(unsafe.Add(a, uint32(i))) = bH
			}
			m.G0 = q + 16
			j = b + 32
			ar = b + 292
			as = 0
			bo = m.G0
			r = bo - 16
			m.G0 = r
			Fn4718(m, r, b+48, as)
			a = m.M
			bp = *(*int32)(unsafe.Add(a, uint32(r)))
			if bp == as {
				at = Fn2366(m, 17063836)
				a = m.M
				if at != 0 {
					bq = *(*int32)(unsafe.Add(a, uint32(ar)))
					Fn2361(m, bq)
					a = m.M
					aK = 0
					*(*int64)(unsafe.Add(a, uint32(j))) = aK
					*(*int32)(unsafe.Add(a, uint32(ar))) = at
					*(*int64)(unsafe.Add(a, uint32(j)+8)) = aK
				} else {
					*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(j))) = 1
				}
			} else {
				bI = *(*int64)(unsafe.Add(a, uint32(r)+8))
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = bI
				bJ = *(*int64)(unsafe.Add(a, uint32(r)))
				*(*int64)(unsafe.Add(a, uint32(j))) = bJ
			}
			m.G0 = r + 16
			k = b + 32
			au = b + 296
			av = 0
			br = m.G0
			s = br - 16
			m.G0 = s
			Fn4718(m, s, b+48, av)
			a = m.M
			bs = *(*int32)(unsafe.Add(a, uint32(s)))
			if bs == av {
				aw = Fn2366(m, 17063856)
				a = m.M
				if aw != 0 {
					bt = *(*int32)(unsafe.Add(a, uint32(au)))
					Fn2361(m, bt)
					a = m.M
					aL = 0
					*(*int64)(unsafe.Add(a, uint32(k))) = aL
					*(*int32)(unsafe.Add(a, uint32(au))) = aw
					*(*int64)(unsafe.Add(a, uint32(k)+8)) = aL
				} else {
					*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16952822
					*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16902907
					*(*int32)(unsafe.Add(a, uint32(k))) = 1
				}
			} else {
				bK = *(*int64)(unsafe.Add(a, uint32(s)+8))
				*(*int64)(unsafe.Add(a, uint32(k)+8)) = bK
				bL = *(*int64)(unsafe.Add(a, uint32(s)))
				*(*int64)(unsafe.Add(a, uint32(k))) = bL
			}
			m.G0 = s + 16
			ax = b + 48
			Fn4719(m, b+32, ax)
			a = m.M
			Fn4467(m, ax)
			a = m.M
			bM = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
			bN = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
			bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
			if base.B2i32(bu != 0) == 0 {
				aB = B
			} else {
				ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
				if ay != 0 {
					az = ay
				} else {
					az = 16997009
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = az
				bv = *(*int32)(unsafe.Add(a, _consts[3]))
				bw = m.G0
				aA = 16
				K = bw - aA
				m.G0 = K
				*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
				bx = Fn12717(m, bv, 17054439, b)
				a = m.M
				m.G0 = K + aA
				aB = -1
			}
			m.G0 = b + 352
			return aB
		}
	}
}
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, y, l, z, A, B, Z, C, D, aa, ab, n, E, F, d, ac int32
	var ad, o, ae, p, e, af, f, G, H, q, k, r, ag, I, J, ah int32
	var ai, K, L, h, aj, ak, al, am, c, N, an, s, t, ao, u, O int32
	var P, i, Q, R, ap, aq, b, S, v, w, T, U, V, W, X, ar int32
	var as, Y, j, x int32
	_, _, _ = ad, ae, af
	if l2 == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1 <= g {
		goto g
	}
	d = 0
h:
	if d == g {
		h = l2
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto i
	}
	ad = Fn4137(m)
	a = m.M
	f = 0
a:
	if f != 0 {
		goto j
	}
	return 0
g:
	y = 0
	l = l2 + 8
	z = g
k:
	A = 1
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z != 22 {
		n = A
		goto c
	}
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(B+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(D+C)))
	if aa != 20225472 {
		n = A
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+8)))
	n = base.B2i32(ab != 0)
c:
	E = n + y
	F = z + -1
	if F != 0 {
		y = E
		l = l + 4
		z = F
		goto k
	}
	d = E
	goto h
b:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aj {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
m:
	an = Fn140(m, l0, h, l3, l4, l5, l6, l7)
	a = m.M
	s = an
n:
	t = 0
	if s == t {
		x = t
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = 8
	P = 4
	i = *(*int32)(unsafe.Add(a, uint32(u+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i+P)))
	R = Q + O
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ap) < uint32(R) {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = i
	U = Q
	V = R
	W = aq
p:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = V
	X = W + U
	if X != 0 {
		goto q
	}
r:
	ar = Fn4137(m)
	a = m.M
	j = ar
s:
	if j == 0 {
		x = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ao
	x = j
e:
	return x
j:
	if g < 1 {
		goto t
	}
	G = 8
	H = g
	q = l2 + G
	k = 0
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag != 22 {
		goto f
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(r+I)))
	ah = *(*int32)(unsafe.Add(a, uint32(J+I)))
	if ah != 20225472 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if ai == 0 {
		K = k
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f+G+k<<2))) = r
	K = k + 1
v:
	L = H + -1
	if L != 0 {
		H = L
		q = q + 4
		k = K
		goto u
	}
t:
	h = f
	goto b
i:
	if d != 0 {
		goto w
	}
	o = 0
x:
	if !(uint32(o) < 4294967284) {
		ae = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	p = o + 12
	e = Fn4698(m, ac, p)
	a = m.M
	if e != 0 {
		goto y
	}
	af = Fn4137(m)
	a = m.M
	f = 0
	goto a
w:
	o = d<<2 + -4
	goto x
y:
	if p == 0 {
		goto z
	}
	base.MemoryFill(m, e, int32(0), p)
z:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = e
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn4698(m, am, 36)
	a = m.M
	if c == 0 {
		goto A
	}
	N = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+N))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
A:
	s = c
	goto n
l:
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 22 {
		goto m
	}
	goto d
q:
	as = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if Y == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = Y
B:
	j = X
	goto s
o:
	b = Fn2362(m, 8208)
	a = m.M
	if b == 0 {
		goto r
	}
	S = 8
	*(*int32)(unsafe.Add(a, uint32(b+S))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	v = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(i+S))) = b
	w = (b+23)&-8 - v
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	T = b
	U = w
	V = w + O
	W = v
	goto p
}
func Fn216(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, ah, y, z, e, i, A, B, ai, C, D, E, F, aj, ak, f int32
	var al, am, an, ao, G, ap, aq, j, H, ar, as, at, k, au, I, av int32
	var J, K, l, L, aw, ax, ay, n, az, N, aA, O, P, o, Q, p int32
	var aB, q, R, r, S, T, g, U, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, b, c, aL, V, aM, W, aN, X, aO, Y, aP, Z, aa, aQ, aR int32
	var s, aS, t, aT, aU, aV, aW, ab, aX, aY, aZ, ac, a0, a1, ad, u int32
	var a2, a3, ae, v, a4, w, a5, a6, d, af, a7, h, ag, a8 int32
	x = l0 + 92
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != al {
		goto i
	}
	am = Fn64(m, l0)
	a = m.M
	if -1 < am {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = ah
	ag = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aj, 16915269)
	a = m.M
	goto h
n:
	i = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = 8192
	if uint32(A+B) < uint32(i) {
		F = 0
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ai != 0 {
		D = 1
		E = A
		goto q
	}
	Fn3722(m, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e+788)))
	D = base.B2i32(uint32(i) <= uint32(C+B))
	E = C
q:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(i))
p:
	m.G0 = i
	if F == 0 {
		goto h
	}
	goto g
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ao+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(G+12)))
	j = Fn213(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != ar {
		k = H
		goto r
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = at
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(au+k<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 700 {
		J = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	J = I
t:
	K = J
u:
	if K == 0 {
		goto b
	}
	l = Fn213(m, l0)
	a = m.M
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != aw {
		n = L
		goto v
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = ay
v:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(az+n<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 704 {
		O = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	O = N
x:
	P = O
y:
	if P == 0 {
		goto b
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto b
	}
	Q = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < Q {
		g = Q
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aB + -4
	R = p
z:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(S+-4) < 3 {
		goto A
	}
	if S != 0 {
		g = r
		goto j
	}
A:
	T = R + -1
	if 0 < T {
		q = q + -4
		R = T
		goto z
	}
	g = r
j:
	if g == 0 {
		goto a
	}
	U = 20
	aC = *(*int32)(unsafe.Add(a, uint32(g+U)))
	aD = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if l != 0 {
		goto B
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aG, 16873292)
	a = m.M
	c = aF
e:
	if c == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL == 0 {
		h = c
		goto d
	}
C:
	V = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if W == V {
		X = V
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aN
D:
	if X == 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto a
	}
	Y = Fn213(m, l0)
	a = m.M
	if Y != 0 {
		h = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto a
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto E
	}
	aQ = Fn4805(m)
	a = m.M
	aR = Fn3721(m, aQ, 1)
	a = m.M
	if aR == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	s = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		d = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != aT {
		goto k
	}
	aU = Fn64(m, l0)
	a = m.M
	if -1 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	d = 0
c:
	af = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + -1
	if d != 0 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto y
B:
	if j == 0 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aI, 16873257)
		a = m.M
		c = aH
		goto e
	}
	if o == 0 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aK, 16873327)
		a = m.M
		c = aJ
		goto e
	}
	b = Fn4698(m, aE, 36)
	a = m.M
	if b == 0 {
		c = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	c = b
	goto e
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aW+t<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	aZ = Fn70(m, l0, 622)
	a = m.M
	if aZ == 0 {
		goto f
	}
	ac = Fn219(m, l0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto f
	}
	a1 = Fn70(m, l0, 11)
	a = m.M
	if a1 == 0 {
		goto f
	}
	ad = Fn165(m, l0)
	a = m.M
	if ad == 0 {
		goto f
	}
	u = Fn76(m, l0)
	a = m.M
	if u == 0 {
		d = s
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if ac != 0 {
		v = ac
		goto m
	}
	ae = Fn123(m, l0)
	a = m.M
	if ae != 0 {
		v = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn3489(m, v, ad, aY, aX, a3, a2, a4)
	a = m.M
	if w == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		d = w
		goto c
	}
H:
	a6 = Fn4117(m)
	a = m.M
	if a6 == 0 {
		d = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		d = s
		goto c
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto l
}
func Fn234(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, d, r, s, aj, t, u, v, w, ak, al, am, x, y int32
	var an, c, e, z, A, ao, B, C, D, E, ap, aq, F, f, ar, as int32
	var at, i, au, G, av, H, I, aw, J, ax, ay, az, j, aA, K, aB int32
	var L, N, aC, O, aD, aE, aF, k, aG, P, aH, Q, R, S, aI, T int32
	var aJ, U, aK, aL, aM, l, aN, V, aO, W, g, n, X, aP, aQ, Y int32
	var Z, aR, aa, aS, o, ab, ac, ad, ae, aT, af, aU, ag, aV, ah, ai int32
	var aW, h int32
	_ = aT
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = am
a:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = h + -1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ak, 16915269)
	a = m.M
	goto e
i:
	d = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(b+788)))
	s = 8192
	if uint32(r+s) < uint32(d) {
		w = 0
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if aj != 0 {
		u = 1
		v = r
		goto l
	}
	Fn3722(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b+788)))
	u = base.B2i32(uint32(d) <= uint32(t+s))
	v = t
l:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(d))
k:
	m.G0 = d
	if w == 0 {
		goto e
	}
	goto d
j:
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y == 4000 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq != 0 {
		goto b
	}
	F = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != ar {
		i = f
		goto n
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = at
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(au+i<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if av != 14 {
		H = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	H = G
p:
	I = H
q:
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != ax {
		j = J
		goto r
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = az
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aA+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if aB != 15 {
		L = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	L = K
t:
	N = L
u:
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aD {
		k = O
		goto v
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aF
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+k<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if aH != 31 {
		Q = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	Q = P
x:
	R = Q
y:
	if R != 0 {
		goto c
	}
b:
	S = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aI + -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an
	aW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = aW
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ap, 16915269)
	a = m.M
	goto g
m:
	e = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(e) {
		E = 0
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if ao != 0 {
		C = 1
		D = z
		goto A
	}
	Fn3722(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(e) <= uint32(B+A))
	D = B
A:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(e))
z:
	m.G0 = e
	if E == 0 {
		goto g
	}
	goto f
c:
	T = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != aK {
		l = U
		goto B
	}
	aL = Fn64(m, l0)
	a = m.M
	if aL < 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aM
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if aO != 721 {
		W = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	W = V
D:
	g = W
E:
	if g == 0 {
		goto h
	}
	n = Fn233(m, l0)
	a = m.M
	if n == 0 {
		goto h
	}
	X = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Y = 16
	Z = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	aR = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+32)))
	aS = m.G0
	o = aS - Y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	ab = -5
	if Z == ab {
		goto F
	}
	ac = Z + 1
G:
	ad = -5
	if aa == ad {
		goto H
	}
	ae = aa + 1
I:
	aT = Fn89(m, l0, aP, aQ, ac, aR, ae, 16946720, X)
	a = m.M
	m.G0 = o + 16
	af = 0
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if ag == af {
		ah = af
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aV
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ah == 0 {
		h = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = ai
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto E
F:
	ac = ab
	goto G
H:
	ae = ad
	goto I
}
func Fn290(m *base.Module, l0 int32) {
	a := m.M
	var k, l, c, e, n, o, ab, p, q, r, s, ac, t, ad, u, g int32
	var ae, af, v, w, ag, ah, ai, h, aj, x, ak, y, z, A, B, d int32
	var f, C, D, al, E, F, G, H, am, an, I, ao, J, ap, aq, ar int32
	var K, as, at, au, L, av, aw, ax, i, ay, N, az, O, b, aA, P int32
	var aB, aC, Q, R, aD, S, aE, j, T, U, V, W, aF, X, aG, Y int32
	var aH, Z, aa, aI int32
	_ = aF
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = l0 + 60
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad != 0 {
		goto a
	}
	u = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn308(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != 0 {
		goto a
	}
	af = Fn289(m, l0)
	a = m.M
	if af == 0 {
		goto c
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if w != ag {
		h = w
		goto j
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ai
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aj+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if ak != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	y = x
l:
	z = y
m:
	if z == 0 {
		goto c
	}
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ac, 16915269)
	a = m.M
	goto f
i:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if ab != 0 {
		q = 1
		r = n
		goto p
	}
	Fn3722(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
p:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
o:
	m.G0 = e
	if s == 0 {
		goto f
	}
	goto e
a:
	aa = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		goto a
	}
	au = Fn165(m, l0)
	a = m.M
	if au == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != av {
		i = L
		goto q
	}
	aw = Fn64(m, l0)
	a = m.M
	if aw < 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ax
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if az != 11 {
		O = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
s:
	b = O
t:
	if b == 0 {
		goto d
	}
	aA = Fn66(m, 1, 24, l0)
	a = m.M
	if aA == 0 {
		goto d
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = 16
	R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aE = m.G0
	j = aE - Q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	T = -5
	if R == T {
		goto u
	}
	U = R + 1
v:
	V = -5
	if S == V {
		goto w
	}
	W = S + 1
x:
	aF = Fn89(m, l0, aB, aC, U, aD, W, 17050782, P)
	a = m.M
	m.G0 = j + 16
	X = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if Y == X {
		Z = X
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aH
y:
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto m
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto b
	}
	I = l0 + 92
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao == 0 {
		goto b
	}
	J = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn309(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto b
	}
	Fn308(m, l0)
	a = m.M
b:
	K = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, am, 16915269)
	a = m.M
	goto h
n:
	f = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(d+788)))
	D = 8192
	if uint32(C+D) < uint32(f) {
		H = 0
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if al != 0 {
		F = 1
		G = C
		goto A
	}
	Fn3722(m, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d+788)))
	F = base.B2i32(uint32(f) <= uint32(E+D))
	G = E
A:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(f))
z:
	m.G0 = f
	if H == 0 {
		goto h
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto t
u:
	U = T
	goto v
w:
	W = V
	goto x
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, ac, c, b, ad, h, ae, q, v, w, af, ag, ah, x, y, ai int32
	var aj, r, z, k, A, B, i, C, D, E, F, s, G, H, l, I int32
	var n, o, ak, al, J, f, K, L, N, O, t, P, am, Q, an, d int32
	var R, ao, j, S, T, u, U, V, W, X, e, Y, Z, aa, ab, g int32
	p = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b = Fn873(m, l1, c+12, -2147483647, p)
	a = m.M
	if b == p {
		g = p
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ad != 20187664 {
		goto h
	}
	g = b
a:
	m.G0 = c + 16
	return g
h:
	h = Fn571(m, b)
	a = m.M
	if h != 0 {
		goto i
	}
	ae = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w != 0 {
		goto j
	}
	af = Fn4118(m, 0, v)
	a = m.M
	x = af
k:
	if x == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	y = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = m.G0
	r = aj - 16
	m.G0 = r
	z = q + 88
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	if k == y {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	i = Fn3064(m, 16976348, c)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4107(m, q, ai, i)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	m.G0 = r + 16
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		g = ae
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = 0
	if F == s {
		aa = s
		ab = b
		goto e
	}
	g = s
	goto a
e:
	Fn2144(m, ab)
	a = m.M
	g = aa
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	l = 0
	I = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if o == I {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = al + -1
	Fn2197(m, o)
	a = m.M
	f = o
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	P = f + -4
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | am&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l
	Q = K + 3824
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	d = f
o:
	if d == 0 {
		e = l
		goto b
	}
	R = 0
	ao = Fn1576(m, d, h)
	a = m.M
	if ao < R {
		goto p
	}
	j = 20198636
q:
	if j != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = l
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	u = 0
	if T == u {
		W = d
		X = u
		goto g
	}
	e = u
b:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		g = e
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		g = e
		goto a
	}
	aa = e
	ab = h
	goto e
j:
	ag = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ah = Fn4118(m, ag, v)
	a = m.M
	x = ah
	goto k
s:
	d = I
	goto o
m:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		goto s
	}
	f = J
	goto n
g:
	Fn2144(m, W)
	a = m.M
	e = X
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U <= 1073741823 {
		goto t
	}
	e = d
	goto b
p:
	j = R
	goto q
t:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		e = d
		goto b
	}
	W = j
	X = d
	goto g
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, z, j, J, A, B, p, av, aw, ax, f, ay, az, aA int32
	var K, aB, b, aC, s, aD, t, aE, L, u, aF, C, k, N, O, P int32
	var Q, D, R, S, T, E, U, V, aG, q, W, aH, aI, F, X, v int32
	var aJ, aK, aL, g, aM, aN, aO, Y, aP, c, aQ, w, aR, x, aS, Z int32
	var y, aT, G, l, aa, ab, ac, ad, H, ae, af, ag, I, ah, ai, aU int32
	var r, aj, aV, aW, aX, ak, n, o, aY, d, aZ, al, am, an, a0, ao int32
	var a1, a2, a3, ap, a4, a5, a6, a7, a8, aq, ar, a9, as, ba, bb, h int32
	var i int32
	_, _, _ = aB, aP, a8
	at = m.G0
	e = at - 16
	m.G0 = e
	if l3 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = au + l2
g:
	j = 0
	J = Fn4244(m, l1, l2, j, l3, 20152660, j, 2, j, j, e+8)
	a = m.M
	if J == j {
		i = j
		goto a
	}
	A = J
	B = z
j:
	if B != 0 {
		goto k
	}
	ak = 0
l:
	n = 16999566
	o = ak
h:
	aY = m.G0
	d = aY - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	Fn4147(m, 16960939, 3475)
	a = m.M
	h = 0
b:
	m.G0 = d + 48
	i = h
a:
	m.G0 = e + 16
	return i
i:
	if l1 == 0 {
		z = l2
		goto g
	}
	if 3 <= uint32(l2) {
		z = l2
		goto g
	}
	A = l1
	B = l2
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 0 {
		goto n
	}
	F = 0
o:
	X = 4
	v = *(*int32)(unsafe.Add(a, uint32(A+X)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+X)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&16 != 0 {
		goto p
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 20198636 {
		goto q
	}
	Y = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(g))) = 16934465
	aP = Fn4103(m, aM, 16847981, g)
	a = m.M
	m.G0 = g + 16
	i = 0
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&16 != 0 {
		goto s
	}
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if p != 20198636 {
		goto t
	}
	K = 16920033
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934465
	aB = Fn4103(m, ay, 16847981, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
s:
	b = Fn3114(m, p, e+4)
	a = m.M
	if b == 0 {
		goto v
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto w
	}
	W = b - b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aI, 16867040)
	a = m.M
v:
	i = 0
	goto a
t:
	az = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	K = aA
	goto u
y:
	if B == 1 {
		n = b
		o = 0
		goto h
	}
	F = b
	goto o
d:
	W = q - b
	goto x
c:
	N = k + -5
	O = k + -4
z:
	P = 4
	Q = N + P
	D = O + P
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = D
		goto z
	}
	T = Q
	E = D
A:
	U = 1
	V = T + U
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aG != 0 {
		T = V
		E = E + U
		goto A
	}
	q = V
	goto d
w:
	s = b + 1
	if s&3 == 0 {
		k = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		q = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		k = t
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		q = t
		goto d
	}
	L = 3
	u = b + L
	if u&L == 0 {
		k = u
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF == 0 {
		q = u
		goto d
	}
	C = b + 4
	if C&3 != 0 {
		q = C
		goto d
	}
	k = C
	goto c
p:
	c = Fn3114(m, v, e)
	a = m.M
	if c != 0 {
		goto B
	}
	i = 0
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	Y = aO
	goto r
B:
	if c&3 == 0 {
		l = c
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ != 0 {
		goto C
	}
	aj = c - c
D:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj != aV {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aX, 16867040)
		a = m.M
		i = aW
		goto a
	}
	if F != 0 {
		n = F
		o = c
		goto h
	}
	ak = c
	goto l
f:
	aj = r - c
	goto D
e:
	aa = l + -5
	ab = l + -4
E:
	ac = 4
	ad = aa + ac
	H = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = H
		goto E
	}
	ag = ad
	I = H
F:
	ah = 1
	ai = ag + ah
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aU != 0 {
		ag = ai
		I = I + ah
		goto F
	}
	r = ai
	goto f
C:
	w = c + 1
	if w&3 == 0 {
		l = w
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		r = w
		goto f
	}
	x = c + 2
	if x&3 == 0 {
		l = x
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		r = x
		goto f
	}
	Z = 3
	y = c + Z
	if y&Z == 0 {
		l = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		r = y
		goto f
	}
	G = c + 4
	if G&3 != 0 {
		r = G
		goto f
	}
	l = G
	goto e
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if al&134217728 == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am != 0 {
		goto H
	}
	an = 0
	a0 = Fn3078(m, n, o)
	a = m.M
	if a0 < an {
		goto I
	}
	ao = 20275416
J:
	h = ao
	goto b
G:
	if al&268435456 == 0 {
		goto K
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a3, 16948094)
	a = m.M
	h = a2
	goto b
H:
	a1 = Fn3079(m, l0+16, am, n, o)
	a = m.M
	h = a1
	goto b
I:
	ao = an
	goto J
K:
	ap = 0
	a4 = Fn516(m, l0, d+4, ap)
	a = m.M
	if !(-1 < a4) {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = a6
		a7 = *(*int32)(unsafe.Add(a, _consts[11]))
		a8 = Fn4103(m, a7, 16944078, d)
		a = m.M
		h = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != 0 {
		goto L
	}
	Fn515(m, d+4)
	a = m.M
	ar = 0
	a9 = Fn3078(m, n, o)
	a = m.M
	if a9 < ar {
		goto M
	}
	as = 20275416
N:
	h = as
	goto b
L:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = Fn3079(m, ba, aq, n, o)
	a = m.M
	Fn515(m, d+4)
	a = m.M
	h = bb
	goto b
M:
	as = ar
	goto N
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var i, E, F, c, j, a, k, g, G, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, H, h, A, B, e, C, D, f int32
	_ = G
	i = 20199428
	E = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if E != 20155656 {
		f = i
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1+4)))
	if F != 20155656 {
		f = i
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j + 1
d:
	a = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if a != 0 {
		goto e
	}
	g = base.B2i32(c != 0)
f:
	G = base.B2i32(a != 0)
	switch l2 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	}
	o = 20150632
	if a != 0 {
		goto l
	}
	p = o
m:
	if c != 0 {
		goto n
	}
	q = p
o:
	d = q
b:
	if c == 0 {
		e = d
		goto c
	}
	h = d
p:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1073741823 < A {
		e = h
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	if B != 0 {
		e = h
		goto c
	}
	Fn2144(m, c)
	b = m.M
	e = h
c:
	if a == 0 {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < C {
		f = e
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	if D != 0 {
		f = e
		goto a
	}
	Fn2144(m, a)
	b = m.M
	f = e
a:
	return f
q:
	H = Fn2159(m, c, a, l2)
	b = m.M
	h = H
	goto p
e:
	k = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < k {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = k + 1
r:
	if c != 0 {
		goto q
	}
	g = 0
	goto f
k:
	x = 20150616
	if a != 0 {
		goto s
	}
	y = x
t:
	if c != 0 {
		goto u
	}
	z = y
v:
	d = z
	goto b
g:
	u = 20150616
	if g != 0 {
		goto w
	}
	v = u
x:
	if a != 0 {
		goto y
	}
	w = v
z:
	d = w
	goto b
j:
	r = 20150632
	if g != 0 {
		goto A
	}
	s = r
B:
	if a != 0 {
		goto C
	}
	t = s
D:
	d = t
	goto b
i:
	if base.B2i32(a == 0)^g != 0 {
		goto E
	}
	n = 20150616
F:
	d = n
	goto b
h:
	if base.B2i32(a == 0)^g != 0 {
		goto G
	}
	l = 20150632
H:
	d = l
	goto b
G:
	l = 20150616
	goto H
E:
	n = 20150632
	goto F
l:
	p = 20150616
	goto m
n:
	q = o
	goto o
A:
	s = 20150616
	goto B
C:
	t = r
	goto D
w:
	v = 20150632
	goto x
y:
	w = u
	goto z
s:
	y = 20150632
	goto t
u:
	z = x
	goto v
}
func Fn974(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, e, b, ah, h, B, ai, aj, C, q, ak, k, i, al, d, n int32
	var am, r, D, an, ao, ap, E, F, s, G, aq, ar, g, c, H, I int32
	var J, t, K, u, v, L, N, O, w, P, as, Q, x, y, R, at int32
	var au, S, T, U, V, W, X, av, z, l, A, aw, Y, Z, o, aa int32
	var ab, j, ac, ad, p, ae, af, f int32
	_, _, _, _, _ = an, ao, aq, ar, au
	ag = m.G0
	e = ag - 32
	m.G0 = e
	b = Fn2628(m, l0, 20277616)
	a = m.M
	if b == 0 {
		goto f
	}
	ah = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ai&8 == ah {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = *(*int32)(unsafe.Add(a, uint32(b+aj)))
	if C != 0 {
		goto k
	}
j:
	q = 0
	ak = Fn850(m, h, b, q, q, q)
	a = m.M
	c = ak
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	J = 0
	if c == J {
		f = J
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t != 20158236 {
		goto m
	}
	f = c
a:
	m.G0 = e + 32
	return f
f:
	f = 0
	goto a
k:
	k = 0
	i = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, k, k, k)
	a = m.M
	al = m.G0
	d = al - 64
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto n
	}
	if n == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if am != 0 {
		g = 0
		goto b
	}
o:
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	an = Fn4108(m, h, D, 16878702, d+16)
	a = m.M
	g = r
b:
	m.G0 = d + 64
	c = g
	goto l
n:
	if n == 0 {
		g = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ap == 0 {
		g = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	s = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	aq = Fn4133(m, h, G, 16797469, d+48)
	a = m.M
	g = s
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ao = Fn4108(m, h, D, 16878656, d)
	a = m.M
	g = r
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	ar = Fn4133(m, h, G, 16797426, d+32)
	a = m.M
	g = s
	goto b
m:
	K = 20158236
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto r
	}
	v = t
s:
	if v != K {
		goto t
	}
	y = 1
i:
	if y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	R = 0
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = Fn4103(m, at, 16972808, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = R
		goto a
	}
v:
	Fn2144(m, c)
	a = m.M
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = 16
	X = e + W
	av = m.G0
	z = av - W
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	l = Fn3064(m, 17010138, X)
	a = m.M
	if l != 0 {
		goto w
	}
	p = -1
c:
	m.G0 = z + 16
	if p != 0 {
		goto x
	}
	f = c
	goto a
d:
	y = x
	goto i
r:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if O < 1 {
		x = N
		goto d
	}
	w = u + 16
	P = O
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == K {
		goto z
	}
	Q = P + -1
	if Q == 0 {
		x = N
		goto d
	}
	w = w + 4
	P = Q
	goto y
A:
	x = 0
	goto d
t:
	L = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if L != 0 {
		v = L
		goto s
	}
	goto A
z:
	y = 1
	goto i
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = U
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		f = U
		goto a
	}
	goto v
w:
	A = 0
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	if V != 0 {
		goto B
	}
	Y = aw
C:
	Z = 0
	o = Fn3416(m, l, Y, 1, Z, Z)
	a = m.M
	if o != 0 {
		goto D
	}
	j = -1
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		p = j
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		p = j
		goto c
	}
	Fn2144(m, l)
	a = m.M
	p = j
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		j = A
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		j = A
		goto e
	}
	Fn2144(m, o)
	a = m.M
	j = A
	goto e
B:
	Y = V
	goto C
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, q, e, d, f, g, r, s, t, h, u, C, v, i, j int32
	var k, D, l, E, F, w, G, x, H, I, J, K, n, L, y, N int32
	var O, P, o, Q, p, R, S, z, T, U, A, V, c int32
	_, _ = K, U
	B = m.G0
	b = B - 32
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 1073741823 {
		goto f
	}
	c = l0
a:
	m.G0 = b + 32
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != d {
		goto i
	}
	j = 1
d:
	if j != 0 {
		goto c
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == k {
		w = k
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	w = F << 3 >> 31 & l
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	H = *(*int32)(unsafe.Add(a, uint32(G+x)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	K = Fn4103(m, D, 16801503, b+16)
	a = m.M
	c = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	c = l0
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if L&2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if -1 < N {
		goto m
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = Fn2068(m, n, l1, 0, O)
	a = m.M
	c = P
	goto a
b:
	j = i
	goto d
g:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t < 1 {
		i = s
		goto b
	}
	h = f + 16
	u = t
n:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == d {
		goto o
	}
	v = u + -1
	if v == 0 {
		i = s
		goto b
	}
	h = h + 4
	u = v
	goto n
p:
	i = base.B2i32(d == 20217688)
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if r != 0 {
		g = r
		goto h
	}
	goto p
o:
	j = 1
	goto d
k:
	A = 0
	V = Fn2068(m, n, l1, A, A)
	a = m.M
	c = V
	goto a
m:
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == o {
		z = o
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	z = S << 3 >> 31 & p
q:
	T = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	U = Fn4103(m, Q, 17001906, b)
	a = m.M
	c = o
	goto a
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, q, f, e, g, h, r, s, t, i, u, P, v, j, k int32
	var l, Q, n, R, S, w, T, x, U, V, W, X, y, z, o, A int32
	var B, Y, Z, C, D, b, E, aa, F, G, H, I, J, K, p, L int32
	var ab, N, ac, d int32
	_ = X
	O = m.G0
	c = O - 16
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 1073741823 {
		goto g
	}
	d = l0
a:
	m.G0 = c + 16
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto h
	}
	h = f
i:
	if h != e {
		goto j
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == l {
		w = l
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	w = S << 3 >> 31 & n
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	U = *(*int32)(unsafe.Add(a, uint32(T+x)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	X = Fn4103(m, Q, 16801503, c)
	a = m.M
	d = l
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = l0
	goto a
c:
	y = 20160200
	z = 0
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	if o&4 == z {
		D = A
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	Y = *(*int32)(unsafe.Add(a, uint32(B+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = Y + Z
	D = A + C<<2 + (C+3)&-4 + 4
l:
	b = Fn4221(m, D, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != z))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < E {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = E + 1
m:
	Fn2197(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if aa&4 == 0 {
		goto e
	}
	Fn1893(m, b, y)
	a = m.M
e:
	if b != 0 {
		goto n
	}
	d = 0
	goto a
b:
	k = j
	goto d
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
o:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == e {
		goto p
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto o
q:
	j = base.B2i32(e == 20217688)
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto i
	}
	goto q
p:
	k = 1
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
s:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	L = b + -4
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ab&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	N = H + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	d = b
	goto a
}
func Fn1216(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, D, E, F, f, d, G, H, I, J, K, L, N, O, k int32
	var c, o, P, Q, R, S, T, n, p, U, l, V, W, X, e, q int32
	var r, s, Y, g, t, Z, aa, u, v, w, x, ab, h, y, ac, ad int32
	var z, i, A, B, j int32
	_, _, _ = I, O, R
	C = m.G0
	b = C - 64
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if D != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	j = E
b:
	m.G0 = b + 64
	return j
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	f = Fn2152(m, F)
	a = m.M
	if f == 0 {
		j = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16801820
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = Fn4103(m, H, 16797031, b)
	a = m.M
	i = G
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		j = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		j = i
		goto b
	}
	Fn2144(m, f)
	a = m.M
	j = i
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16902900
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = Fn4103(m, N, 16859100, b+16)
		a = m.M
		i = L
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if c < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if o <= c {
		goto a
	}
	if k < 0 {
		goto a
	}
	if o < k {
		goto a
	}
	if k != c+1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = Fn4136(m)
	a = m.M
	e = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if uint32(e) < 65536 {
		goto h
	}
	q = 16970664
i:
	if uint32(e) < 256 {
		goto j
	}
	r = q
k:
	s = b + 32
	Y = m.G0
	g = Y - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	t = g + 12
	Fn2994(m, t)
	a = m.M
	Z = Fn3065(m, t, r, s)
	a = m.M
	if -1 < Z {
		goto l
	}
	Fn2998(m, g+12)
	a = m.M
	u = 0
m:
	m.G0 = g + 48
	i = u
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	v = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + v
	w = 48
	x = b + w
	ab = m.G0
	h = ab - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	y = h + 12
	Fn2994(m, y)
	a = m.M
	ac = Fn3065(m, y, 16970444, x)
	a = m.M
	if v < ac {
		goto n
	}
	Fn2998(m, h+12)
	a = m.M
	z = 0
o:
	m.G0 = h + 48
	i = z
	goto d
g:
	if c < 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c < S {
		goto q
	}
p:
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, T, 16929449)
	a = m.M
	e = -1
	goto c
q:
	n = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if n&32 == 0 {
		goto r
	}
	if n&64 != 0 {
		goto s
	}
	p = 28
t:
	l = d + p
u:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l+c<<2)))
	e = X
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = U
	goto u
s:
	p = 20
	goto t
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l+c<<1))))
	e = W
	goto c
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	e = V
	goto c
h:
	q = 16970782
	goto i
j:
	r = 16970900
	goto k
l:
	aa = Fn3011(m, g+12)
	a = m.M
	u = aa
	goto m
n:
	ad = Fn3011(m, h+12)
	a = m.M
	z = ad
	goto o
}
func Fn1337(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ae, b, o, I, af, ag, ah, J, v, i, K, L, ai, w, x int32
	var N, aj, p, O, j, y, z, ak, al, am, e, an, P, A, Q, ao int32
	var R, k, ap, aq, S, T, B, C, U, V, W, D, X, ar, Y, E int32
	var F, Z, as, G, at, c, q, au, av, aw, ax, ay, f, aa, az, ab int32
	var l, H, d, aA, aB, aC, aD, r, s, g, t, ac, ad, h int32
	var n int64
	_ = aD
	u = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if I&268435456 == u {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&16 != 0 {
		goto m
	}
	Fn4147(m, 16960939, 9518)
	a = m.M
	k = 0
c:
	if k == 0 {
		h = u
		goto a
	}
	ap = Fn3114(m, k, b+60)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = ap
	s = aq
	g = k
d:
	t = Fn5196(m, r, s, 16802750, l0, l0, 549)
	a = m.M
	Fn515(m, b+16)
	a = m.M
	if g == 0 {
		h = t
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		h = t
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		h = t
		goto a
	}
	Fn2144(m, g)
	a = m.M
	h = t
a:
	m.G0 = b + 64
	return h
l:
	if I&134217728 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	r = l0 + 16
	s = S
	g = 0
	goto d
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ah&64 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J {
		R = l0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	k = l0
	goto c
g:
	k = R
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Fn3042(m, v, 127)
	a = m.M
	if i == 0 {
		k = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if K&32 == 0 {
		goto p
	}
	if K&64 != 0 {
		goto q
	}
	L = 28
r:
	w = i + L
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x&32 == 0 {
		goto t
	}
	if x&64 != 0 {
		goto u
	}
	N = 28
v:
	p = l0 + N
w:
	if v < 1 {
		goto h
	}
	O = 0
	j = O
	y = O
	z = p
x:
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(p+y)))
	e = am
i:
	if 126 < uint32(e) {
		goto A
	}
	A = e
j:
	*(*uint8)(unsafe.Add(a, uint32(w+j))) = uint8(A)
	Q = j + 1
	if v != Q {
		j = Q
		y = y + 4
		z = z + 2
		goto x
	}
h:
	R = i
	goto g
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i+28)))
	w = ai
	goto s
q:
	L = 20
	goto r
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = aj
	goto w
u:
	N = 20
	goto v
B:
	ao = 63
	*(*uint16)(unsafe.Add(a, uint32(w+j))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(i+8))) = j + 1
	goto h
z:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	e = al
	goto i
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p+j))))
	e = ak
	goto i
A:
	if e == 127 {
		goto C
	}
	an = Fn3014(m, e)
	a = m.M
	if an != 0 {
		A = 32
		goto j
	}
C:
	P = Fn3019(m, e)
	a = m.M
	if P < 0 {
		goto B
	}
	A = P + 48
	goto j
n:
	if o == 20152128 {
		goto D
	}
	T = 20152128
	B = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if B != 0 {
		goto E
	}
	C = o
F:
	if C != T {
		goto G
	}
	F = 1
k:
	if F == 0 {
		goto H
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = as
	s = Z
	g = 0
	goto d
H:
	G = 0
	at = Fn516(m, l0, b+16, G)
	a = m.M
	if at != 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if -1 < c {
		goto J
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, av, 16907759)
	a = m.M
	d = au
b:
	if d != 0 {
		goto K
	}
	Fn515(m, b+16)
	a = m.M
	h = G
	goto a
e:
	F = E
	goto k
E:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if W < 1 {
		E = V
		goto e
	}
	D = B + 16
	X = W
L:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == T {
		goto M
	}
	Y = X + -1
	if Y == 0 {
		E = V
		goto e
	}
	D = D + 4
	X = Y
	goto L
N:
	E = 0
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if U != 0 {
		C = U
		goto F
	}
	goto N
M:
	F = 1
	goto k
K:
	r = d + 16
	s = c
	g = d
	goto d
I:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = Fn4103(m, aC, 17044058, b)
	a = m.M
	h = G
	goto a
J:
	if q == 0 {
		goto O
	}
	if c == 1 {
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		d = aw*24 + 20268852
		goto b
	}
O:
	if c == 0 {
		d = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, ay, 16928966)
		a = m.M
		d = ax
		goto b
	}
	f = Fn2372(m, c+17)
	a = m.M
	if f == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aa + 1
Q:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(az)
	l = f
R:
	if q == 0 {
		H = l
		goto f
	}
	if c == 0 {
		H = l
		goto f
	}
	base.MemoryCopy(m, l+16, q, c)
	d = l
	goto b
f:
	d = H
	goto b
P:
	ab = Fn4137(m)
	a = m.M
	if ab != 0 {
		l = ab
		goto R
	}
	H = 0
	goto f
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, h, i, u, E, F, v, b, w, e, G, H, x, o, p int32
	var q, I, c, J, y, K, r, L, N, O, P, Q, R, S, T, U int32
	var z, V, A, W, B, X, j, s, Y, Z, k, aa, ab, C, f, ac int32
	var ad, ae, g int32
	var af, ag, t, l, n float64
	_, _, _, _, _ = K, O, Q, U, ae
	D = m.G0
	d = D - 32
	m.G0 = d
	h = l0 + l1
	if uint32(h) <= uint32(l0) {
		b = l0
		goto c
	}
	i = l0
	u = l1
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[23]))))
	if F&8 == 0 {
		b = i
		goto c
	}
	v = u + -1
	if v != 0 {
		i = i + 1
		u = v
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, 16983277, d)
	a = m.M
	g = ac
a:
	m.G0 = d + 32
	return g
c:
	if b == h {
		goto i
	}
	w = h + -1
	if uint32(w) <= uint32(b) {
		o = h
		goto b
	}
	e = w
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[23]))))
	if H&8 == 0 {
		goto k
	}
	x = e + -1
	if uint32(x) <= uint32(b) {
		goto l
	}
	e = x
	goto j
b:
	p = 0
	q = d + 28
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[24])) = p
	af = Fn5202(m, b, c+44)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if J != b {
		t = af
		goto m
	}
	ag = Fn5194(m, b, c+44)
	a = m.M
	t = ag
m:
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	if y != 48 {
		goto n
	}
	K = Fn4137(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b
o:
	l = float64(-1)
d:
	if q == 0 {
		n = l
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	n = l
e:
	m.G0 = c + 48
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S == o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4103(m, T, 16983277, d+16)
	a = m.M
	g = p
	goto a
l:
	o = e + 0
	goto b
k:
	o = e + 1
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != 0 {
		goto f
	}
	if r == b {
		goto q
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L == 0 {
		goto f
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4103(m, N, 17045176, c)
	a = m.M
	n = float64(-1)
	goto e
f:
	if r == b {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Q = Fn4103(m, P, 17045176, c+16)
		a = m.M
		goto o
	}
	if y != 68 {
		l = t
		goto d
	}
	l = t
	goto d
p:
	if base.F64_ne(n, float64(-1)) != 0 {
		goto r
	}
	z = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if A == z {
		B = z
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = W
s:
	if B != 0 {
		g = p
		goto a
	}
r:
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	if s == X {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = Z + -1
	f = s
g:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = n
	g = f
	goto a
t:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[4]))
		ab = Fn1132(m, aa)
		a = m.M
		g = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < C {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = C + 1
	f = k
	goto g
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, I, s, h, i, t, u, c, j, v, J, w, k, l int32
	var x, y, d, z, K, A, n, o, B, C, e, D, L, E, p, q int32
	var F, G, f, g int32
	H = m.G0
	b = H - 16
	m.G0 = b
	r = 20279936
	I = Fn2158(m, l1, r, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		c = I
	} else {
		h = Fn2171(m, l0, r, s)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		t = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < t {
			c = h
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = u
			if u != 0 {
				c = h
			} else {
				Fn2144(m, i)
				a = m.M
				c = h
			}
		}
	}
	j = -1
	if c < 0 {
		g = j
	} else {
		v = 20280032
		J = Fn2158(m, l1, v, b+12)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if w == 0 {
			d = J
		} else {
			k = Fn2171(m, l0, v, w)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			x = *(*int32)(unsafe.Add(a, uint32(l)))
			if 1073741823 < x {
				d = k
			} else {
				y = x + -1
				*(*int32)(unsafe.Add(a, uint32(l))) = y
				if y != 0 {
					d = k
				} else {
					Fn2144(m, l)
					a = m.M
					d = k
				}
			}
		}
		if d < 0 {
			g = j
		} else {
			z = 20280564
			K = Fn2158(m, l1, z, b+12)
			a = m.M
			A = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if A == 0 {
				e = K
			} else {
				n = Fn2171(m, l0, z, A)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				B = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < B {
					e = n
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = C
					if C != 0 {
						e = n
					} else {
						Fn2144(m, o)
						a = m.M
						e = n
					}
				}
			}
			if e < 0 {
				g = j
			} else {
				D = 20278032
				L = Fn2158(m, l1, D, b+12)
				a = m.M
				E = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if E == 0 {
					f = L
				} else {
					p = Fn2171(m, l0, D, E)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(b)+12))
					F = *(*int32)(unsafe.Add(a, uint32(q)))
					if 1073741823 < F {
						f = p
					} else {
						G = F + -1
						*(*int32)(unsafe.Add(a, uint32(q))) = G
						if G != 0 {
							f = p
						} else {
							Fn2144(m, q)
							a = m.M
							f = p
						}
					}
				}
				g = f >> 31
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, O, P, x, f, b, n, y, o, Q, R, z, A, p, g int32
	var q, B, C, h, c, r, D, s, S, T, E, F, t, i, u, G int32
	var H, I, d, e, v, U, V, w, J, K, L, N, j int32
	k = -1
	l = l2 + l4<<2
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	x = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, O, l1, l0)
	a = m.M
	if x < 0 {
		j = k
		goto a
	}
	if x == 0 {
		goto d
	}
	f = l3 - l4
	if 2 <= f {
		goto e
	}
	g = 1
	q = 0
b:
	if g < f {
		goto f
	}
	B = f
g:
	H = q + l4
	I = B + l4
h:
	d = I
	e = H + 1
i:
	if e < d {
		goto j
	}
	return d
a:
	return j
d:
	C = 1
	h = l4 + C
	if h < 2 {
		i = C
		u = 0
		goto c
	}
	r = 1
	s = 0
	c = r
	D = s
k:
	S = *(*int32)(unsafe.Add(a, uint32(l-c<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	E = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, l1, l0)
	a = m.M
	if E < 0 {
		j = k
		goto a
	}
	if E == 0 {
		goto l
	}
	i = c
	u = D
c:
	if i < h {
		goto m
	}
	G = h
n:
	H = l4 - G
	I = l4 - u
	goto h
e:
	n = 1
	o = 0
	b = n
	y = o
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l+b<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	z = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, l1, l0)
	a = m.M
	if z < 0 {
		j = k
		goto a
	}
	if z != 0 {
		goto p
	}
	g = b
	q = y
	goto b
q:
	g = p
	q = b
	goto b
p:
	A = 1
	p = b<<(uint(A)%32) | A
	if p < f {
		n = p
		o = b
		b = n
		y = o
		goto o
	}
	goto q
f:
	B = g
	goto g
r:
	i = t
	u = c
	goto c
l:
	F = 1
	t = c<<(uint(F)%32) | F
	if t < h {
		r = t
		s = c
		c = r
		D = s
		goto k
	}
	goto r
m:
	G = i
	goto n
s:
	j = N
	goto a
j:
	v = (d-e)>>1 + e
	U = *(*int32)(unsafe.Add(a, uint32(l2+v<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+1564)))
	w = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, U, l1, l0)
	a = m.M
	if w != 0 {
		goto t
	}
	J = v
u:
	K = 1
	if w < K {
		goto v
	}
	L = v + K
w:
	N = -1
	if N < w {
		d = J
		e = L
		goto i
	}
	goto s
t:
	J = d
	goto u
v:
	L = e
	goto w
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, am, c, r, an, ao, z, k, A, B, C, D, ap, E, F, aq int32
	var G, H, ar, I, as, at, s, J, l, K, L, N, O, au, P, Q int32
	var av, R, S, aw, T, ax, ay, t, az, g, u, aA, U, V, W, n int32
	var aB, X, Y, Z, v, w, b, aC, aD, d, aa, ab, ac, ad, aE, o int32
	var p, aF, aG, h, aH, ae, q, af, ag, e, aI, ah, ai, x, y, aj int32
	var i, ak, al, aJ, aK, f int32
	_, _ = aH, aI
	j = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	r = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if uint32(l2+-1) < 3 {
		goto n
	}
	an = Fn4245(m, 16785308, l2, 1, 3)
	a = m.M
	if an == 0 {
		f = j
		goto a
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		g = r
		goto d
	}
	z = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(k+z)))
	if C != 20189268 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(D) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap * (E - D&3)
	s = E
f:
	if s == 0 {
		f = j
		goto a
	}
	if l2 == 2 {
		g = r
		goto d
	}
	J = 8
	l = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = c + J
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if N != 20189268 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(O) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l+12)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = au * (P - O&3)
	t = P
h:
	if t == 0 {
		f = j
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = az
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < u {
		n = u
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = aA + u
	V = 0
	if V < U {
		goto p
	}
	W = V
q:
	n = W
o:
	if -1 < g {
		v = g
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = aB + g
	Y = 0
	if Y < X {
		goto s
	}
	Z = Y
t:
	v = Z
r:
	if uint32(v) <= uint32(n) {
		goto c
	}
	w = n << 2
	b = n
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aC) <= uint32(b) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aD+w)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
v:
	ab = Fn2162(m, d, ao, 2)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if ab < 1 {
		goto w
	}
	if 1029 < uint32(b+5) {
		goto x
	}
	i = b<<4 + 20252432
b:
	f = i
a:
	m.G0 = c + 16
	return f
e:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if aq == 0 {
		goto j
	}
	G = Fn505(m, k, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ar != 0 {
		I = 0
		goto y
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	I = 1
y:
	s = I
	goto f
j:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, B, at, 16943332)
	a = m.M
	s = as
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, uint32(N+48)))
	if Q == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q+132)))
	if av == 0 {
		goto l
	}
	R = Fn505(m, l, 0)
	a = m.M
	if R != -1 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if S == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if aw != 0 {
		T = 0
		goto z
	}
m:
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	T = 1
z:
	t = T
	goto h
l:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, L, ay, 16943332)
	a = m.M
	t = ax
	goto h
p:
	W = U
	goto q
s:
	Z = X
	goto t
c:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aK, 16788207)
	a = m.M
	f = aJ
	goto a
w:
	ak = 0
	if ab < ak {
		f = ak
		goto a
	}
	al = b + 1
	if v != al {
		w = w + 4
		b = al
		goto u
	}
	goto c
x:
	if 2147483646 < uint32(b+1073741823) {
		goto A
	}
	aE = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if p == aE {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))) = aG + -1
	Fn2197(m, p)
	a = m.M
	q = p
C:
	af = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b ^ af - af
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(q+ag))) = int32(uint32(b)>>30)&2 | ag
	i = q
	goto b
A:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto D
	}
	aI = Fn4137(m)
	a = m.M
	i = 0
	goto b
B:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		aH = Fn4137(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ae + 1
E:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	q = h
	goto C
D:
	ah = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ai + 1
F:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	x = e + 12
	y = b ^ ah - ah
G:
	*(*int32)(unsafe.Add(a, uint32(x))) = y & 1073741823
	aj = int32(uint32(y) >> 30)
	if aj != 0 {
		x = x + 4
		y = aj
		goto G
	}
	i = e
	goto b
}
func Fn1777(m *base.Module, l0 int32) {
	a := m.M
	var j, z, k, b, A, c, l, d, n, o, e, p, q, r, f, s int32
	var g, t, u, h, v, w, x, B, C, i, y, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + -1
	if j != 1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	k = int32(1) << (uint(z) % 32)
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if A == 0 {
		goto h
	}
	if b < 1 {
		goto b
	}
	c = int32(int64(k)+int64(l0)) + 24
	l = b
i:
	d = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	r = l + -1
	if r != 0 {
		c = c + 8
		l = r
		goto i
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if B != 3 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if C != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if 79 < uint32(y) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = l0
	return
a:
	return
h:
	if b < 1 {
		goto b
	}
	f = int32(int64(k)+int64(l0)) + 28
	s = b
j:
	g = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	x = s + -1
	if x != 0 {
		f = f + 12
		s = x
		goto j
	}
	goto b
e:
	Fn2365(m, l0)
	a = m.M
	goto a
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, f, ab, w, j, k, x, y, z, l, A, ac, B, n, o int32
	var ad, ae, C, d, af, ag, ah, ai, D, E, aj, ak, F, c, al, G int32
	var am, an, H, g, I, J, p, K, q, r, L, N, O, s, P, ao int32
	var Q, t, u, R, ap, S, T, aq, U, V, W, ar, e, X, Y, Z int32
	var h, i, v int32
	_, _, _ = ad, ah, aq
	aa = m.G0
	b = aa - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20193232 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if ab&536870912 != 0 {
		goto b
	}
	w = 20193232
	j = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if j != 0 {
		goto j
	}
	k = f
k:
	if k != w {
		goto l
	}
	o = 1
f:
	if o != 0 {
		goto b
	}
	ad = 0
	ae = m.G0
	C = 16
	d = ae - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2568
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = Fn4108(m, af, ag, 16879944, d)
	a = m.M
	m.G0 = d + C
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = -1
g:
	m.G0 = b + 16
	return v
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ai != 20225472 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if D != -1 {
		W = D
		goto h
	}
m:
	E = Fn2165(m, l1)
	a = m.M
	if E != -1 {
		W = E
		goto h
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	F = ak + 88
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if al == G {
		goto n
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	H = an + 88
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if g == am {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = -1
	goto g
c:
	o = n
	goto f
j:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if z < 1 {
		n = y
		goto c
	}
	l = j + 16
	A = z
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac == w {
		goto p
	}
	B = A + -1
	if B == 0 {
		n = y
		goto c
	}
	l = l + 4
	A = B
	goto o
q:
	n = 0
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if x != 0 {
		k = x
		goto k
	}
	goto q
p:
	o = 1
	goto f
h:
	ar = Fn1781(m, l0, l1, W, b+12)
	a = m.M
	if ar != -3 {
		goto r
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	v = i
	goto g
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 20193232 {
		goto s
	}
	S = 17036955
	T = G
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	aq = Fn4103(m, T, S, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
s:
	K = 20193232
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto u
	}
	r = p
v:
	if r != K {
		goto w
	}
	u = 1
i:
	if u != 0 {
		goto x
	}
	R = 17036996
y:
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	S = R
	T = ap
	goto t
e:
	u = t
	goto i
u:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto e
	}
	s = q + 16
	P = O
z:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao == K {
		goto A
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto e
	}
	s = s + 4
	P = Q
	goto z
B:
	t = 0
	goto e
w:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto v
	}
	goto B
A:
	u = 1
	goto i
x:
	R = 17036955
	goto y
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		X = 0
		h = X
		i = X
		goto d
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		h = e
		i = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	h = e
	i = Y
	goto d
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, f, h, aj, C, k, l, D, E, F, n, G, ak, H, o, p int32
	var al, am, an, I, g, ao, ap, aq, ar, q, as, J, K, at, au, L int32
	var e, av, N, aw, ax, O, i, P, Q, r, R, s, t, S, T, U int32
	var u, V, ay, W, v, w, X, az, Y, Z, aA, aa, ab, ac, x, aB int32
	var j, aC, y, z, ad, c, A, ae, af, B, ag, ah, b, d int32
	_, _, _ = am, aq, aA
	ai = m.G0
	f = ai - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if aj&32 != 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
j:
	if h == 20193232 {
		goto k
	}
	C = 20193232
	k = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if k != 0 {
		goto l
	}
	l = h
m:
	if l != C {
		goto n
	}
	p = 1
f:
	if p == 0 {
		goto o
	}
k:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, al, 16879578)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	return d
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar != 0 {
		goto p
	}
	q = 0
	if l2 == q {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = q
	goto b
o:
	am = 0
	an = m.G0
	I = 16
	g = an - I
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3288
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = Fn4108(m, ao, ap, 16879944, g)
	a = m.M
	m.G0 = g + I
	d = -1
	goto b
d:
	p = o
	goto f
l:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto d
	}
	n = k + 16
	G = F
q:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == C {
		goto r
	}
	H = G + -1
	if H == 0 {
		o = E
		goto d
	}
	n = n + 4
	G = H
	goto q
s:
	o = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto m
	}
	goto s
r:
	p = 1
	goto f
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if as != 20225472 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if J != -1 {
		x = J
		goto g
	}
t:
	K = Fn2165(m, l1)
	a = m.M
	if K != -1 {
		x = K
		goto g
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	L = au + 88
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if av == N {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	O = ax + 88
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	if i == aw {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	ac = -1
	if l2 == 0 {
		d = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = ac
	goto b
g:
	aB = m.G0
	j = aB - 16
	m.G0 = j
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC != 0 {
		goto v
	}
	y = 0
	if l2 == y {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = y
a:
	m.G0 = j + 16
	d = b
	goto b
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20193232 {
		goto w
	}
	Y = 17036955
	Z = N
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	aA = Fn4103(m, Z, Y, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
w:
	R = 20193232
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto y
	}
	t = r
z:
	if t != R {
		goto A
	}
	w = 1
h:
	if w != 0 {
		goto B
	}
	X = 17036996
C:
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = X
	Z = az
	goto x
e:
	w = v
	goto h
y:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if U < 1 {
		v = T
		goto e
	}
	u = s + 16
	V = U
D:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay == R {
		goto E
	}
	W = V + -1
	if W == 0 {
		v = T
		goto e
	}
	u = u + 4
	V = W
	goto D
F:
	v = 0
	goto e
A:
	S = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if S != 0 {
		t = S
		goto z
	}
	goto F
E:
	w = 1
	goto h
B:
	X = 17036955
	goto C
v:
	z = Fn1781(m, l0, l1, x, j+12)
	a = m.M
	if z != -3 {
		goto G
	}
	ad = -1
	if l2 == 0 {
		b = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = ad
	goto a
G:
	if z == -1 {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if c != 0 {
		goto I
	}
H:
	A = 0
	if l2 == A {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = A
	goto a
I:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ae == 0 {
		goto J
	}
	Fn1789(m, ae, 2, l0, l1, 0)
	a = m.M
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
K:
	Fn1815(m, l0, x, z, c)
	a = m.M
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 1
		goto a
	}
	B = 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		b = B
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		b = B
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = B
	goto a
}
func Fn1875(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, q, C, D, E, b, h, r, F, s, G, H, d, f, I int32
	var J, i, j, t, u, K, k, l, v, w, n, e, x, y, L, o int32
	var z, A, B, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		return 0
	}
	p = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if q != C {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4116(m, E, 16881432)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = -1
		return D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if h == 0 {
		goto d
	}
	if q <= b {
		goto a
	}
	r = h + 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r+F<<(uint(s)%32)+b))))
	H = *(*int32)(unsafe.Add(a, uint32(r+G<<(uint(s)%32))))
	n = b
	e = H
c:
	x = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, L, 16885478)
	a = m.M
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = o
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = o
		goto b
	}
	Fn2144(m, c)
	a = m.M
	return 0
b:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	g = e
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(c+24)))
	f = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if I == 0 {
		goto f
	}
	if f <= b {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	i = b
	j = int32(int64(int32(1)<<(uint(J)%32))+int64(b<<3)) + d + 24
g:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 0 {
		n = i
		e = t
		goto c
	}
	u = i + 1
	if f != u {
		i = u
		j = j + 8
		goto g
	}
	goto a
f:
	if f <= b {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	k = b
	l = int32(int64(int32(1)<<(uint(K)%32))+int64(b*12)) + d + 28
h:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != 0 {
		n = k
		e = v
		goto c
	}
	w = k + 1
	if f == w {
		goto a
	}
	k = w
	l = l + 12
	goto h
}
func Fn1895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, ao, ap, e, A, B, C, D, E, c, F, aq, f, ar, as int32
	var at, r, s, G, H, I, t, J, au, K, L, u, av, g, h, aw int32
	var ax, N, O, v, P, Q, ay, az, R, S, d, T, aA, w, aB, U int32
	var i, aC, j, V, k, W, X, l, Y, Z, aa, n, ab, o, ac, ad int32
	var p, ae, af, ag, aD, aE, q, ah, aF, b, ai, aj, ak, al, x, am int32
	var aG, an, aH int32
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = ao + ap
	if e == 0 {
		u = y
		goto h
	}
	A = 3
	B = e & A
	C = 0
	if uint32(e+-1) < uint32(A) {
		G = C
		H = C
		goto k
	}
	D = 0
	E = D
	c = l1 + 16
	F = D
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	f = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	as = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	r = E + base.B2i32(aq != f) + base.B2i32(ar != f) + base.B2i32(as != f) + base.B2i32(at != f)
	s = F + 4
	if e&-4 != s {
		E = r
		c = c + 16
		F = s
		goto l
	}
	if B == 0 {
		u = r
		goto h
	}
	G = r
	H = s
k:
	I = G
	t = H<<2 + l1 + 4
	J = B
m:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	K = I + base.B2i32(au != 0)
	L = J + -1
	if L != 0 {
		I = K
		t = t + 4
		J = L
		goto m
	}
	u = K
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if h == av {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = ax + -1
	Fn2197(m, h)
	a = m.M
	b = h
o:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	x = b + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	am = b + -4
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | aG&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	an = ai + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = x
	return b
n:
	N = 20190240
	O = 0
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	if v&4 == O {
		S = P
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	ay = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	R = ay + az
	S = P + R<<2 + (R+3)&-4 + 4
p:
	d = Fn4221(m, S, (int32(uint32(v)>>14)&1+base.B2i32(v&24 != O))<<3)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = N
	T = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = T + 1
q:
	Fn2197(m, d)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if aA&4 == 0 {
		goto i
	}
	Fn1893(m, d, N)
	a = m.M
i:
	if d != 0 {
		b = d
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + -1
	if w != 1 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	U = int32(1) << (uint(aB) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aC == 0 {
		goto r
	}
	if i < 1 {
		goto b
	}
	j = int32(int64(U)+int64(l0)) + 24
	V = i
s:
	k = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	aa = V + -1
	if aa != 0 {
		j = j + 8
		V = aa
		goto s
	}
b:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if aD != 3 {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aE != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	if 79 < uint32(ah) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32]))) = l0
t:
	return 0
a:
	goto t
r:
	if i < 1 {
		goto b
	}
	n = int32(int64(U)+int64(l0)) + 28
	ab = i
u:
	o = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	ag = ab + -1
	if ag != 0 {
		n = n + 12
		ab = ag
		goto u
	}
	goto b
e:
	Fn2365(m, l0)
	a = m.M
	goto a
}
func Fn2027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, r, s, t, f, u, d, j, v, w, x, y, z int32
	var A, B, C, D, g, E, k, h, F, G, H, I, J, i, l, n int32
	var K, e, L, N, O, b int32
	_, _ = A, G
	o = m.G0
	c = o - 32
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if p&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if r&1 == 0 {
		goto f
	}
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, t, 16798968)
	a = m.M
	b = s
a:
	m.G0 = c + 32
	return b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = f + base.B2i32(u == 64)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto b
	}
	if j != 90 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if v == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if w != 0 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch B {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, O, 16948908)
	a = m.M
	b = N
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	A = Fn4103(m, z, 16858485, c+16)
	a = m.M
	b = y
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if x == 0 {
		goto c
	}
	goto b
i:
	g = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	h = l1>>31&k + l1
	if h < g {
		goto j
	}
	if h < k {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	G = Fn4103(m, F, 16957047, c)
	a = m.M
	b = g
	goto a
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, D, 16782586)
	a = m.M
	b = C
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = H + J*h
	l = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if l == 0 {
		e = i
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 0 {
		e = i
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	e = K + n
d:
	if e == 0 {
		b = g
		goto a
	}
	L = Fn2009(m, l0, e, d)
	a = m.M
	b = L
	goto a
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, h, b, V, W, X, Y, Z, u, i, v, aa, ab, w, ac, x int32
	var j, y, ad, k, ae, af, ag, z, A, ah, l, n, ai, e, o, aj int32
	var ak, al, am, an, B, C, d, ao, D, E, ap, F, aq, G, H, ar int32
	var I, J, K, as, f, L, p, N, at, au, q, av, aw, ax, O, P int32
	var ay, r, s, Q, R, S, t, T, g, c int32
	_, _ = Z, ar
	if l1 == 0 {
		U = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, U, 16913030)
		a = m.M
		return -1
	}
	h = -1
	b = Fn2167(m, l0, 20277904)
	a = m.M
	if b == 0 {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&32 != 0 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn4103(m, Y, 16782876, X)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = h
		goto a
	}
	i = -1
	v = u + i
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		g = i
		goto b
	}
	c = i
a:
	return c
b:
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
j:
	if l1 == 20198636 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	w = 0
m:
	if w != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ac, 16919525)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = h
		goto a
	}
	j = -1
	y = x + j
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y == 0 {
		g = j
		goto b
	}
	c = j
	goto a
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = h
		goto a
	}
	t = -1
	T = S + t
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = t
		goto a
	}
	g = t
	goto b
f:
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = s
		goto a
	}
	g = s
	goto b
k:
	at = 20276912
	au = 20198636
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if av&32 != 0 {
		goto o
	}
	if q == 20193232 {
		goto p
	}
	aw = Fn2627(m, q, 20193232)
	a = m.M
	if aw == 0 {
		goto q
	}
p:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ax, 16792923)
	a = m.M
	r = -1
g:
	if r == -1 {
		goto e
	}
	goto f
n:
	ad = 20276912
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if ae&32 != 0 {
		goto r
	}
	if k == 20193232 {
		goto s
	}
	af = Fn2627(m, k, 20193232)
	a = m.M
	if af == 0 {
		goto t
	}
s:
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ag, 16792923)
	a = m.M
	l = -1
h:
	if l == -1 {
		goto e
	}
	n = 20276988
	ai = m.G0
	e = ai - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if aj&32 != 0 {
		goto u
	}
	if o == 20193232 {
		goto v
	}
	ak = Fn2627(m, o, 20193232)
	a = m.M
	if ak == 0 {
		goto w
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, al, 16879578)
	a = m.M
	f = -1
c:
	m.G0 = e + 16
	if f != -1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = -1
		goto a
	}
	p = -1
	N = L + p
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		g = p
		goto b
	}
	c = p
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+64)))
	w = base.B2i32(ab != 0)
	goto m
r:
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = z + 1
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
y:
	ah = Fn1792(m, b, ad, l1)
	a = m.M
	l = ah
	goto h
t:
	Fn4147(m, 16960634, 2799)
	a = m.M
	l = -1
	goto h
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if am != 0 {
		goto z
	}
	f = 0
	goto c
w:
	Fn4147(m, 16960634, 3288)
	a = m.M
	f = -1
	goto c
z:
	an = *(*int32)(unsafe.Add(a, _consts[43]))
	if an != 20225472 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if B != -1 {
		K = B
		goto i
	}
A:
	C = Fn2165(m, n)
	a = m.M
	if C != -1 {
		K = C
		goto i
	}
	d = Fn4125(m)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if ao == D {
		goto B
	}
	Fn4105(m, d)
	a = m.M
d:
	f = -1
	goto c
i:
	as = Fn1821(m, b, n, K, 0)
	a = m.M
	f = as
	goto c
B:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 20193232 {
		goto C
	}
	G = 17036955
	H = D
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	ar = Fn4103(m, H, G, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
C:
	ap = Fn2627(m, E, 20193232)
	a = m.M
	if ap != 0 {
		goto E
	}
	F = 17036996
F:
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	G = F
	H = aq
	goto D
E:
	F = 17036955
	goto F
o:
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = P + 1
H:
	ay = Fn1792(m, b, at, au)
	a = m.M
	r = ay
	goto g
q:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto g
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, c, b, u, K, v, i, L, w, N, x, j, O, P, y, Q int32
	var z, k, R, S, T, l, A, U, n, V, o, W, p, X, Y, Z int32
	var f, aa, B, q, ab, C, ac, ad, ae, D, h, E, af, d, g, F int32
	var ag, ah, e, ai, aj, ak, al, r, am, an, G, ao, ap, aq, ar, as int32
	var at, au, av, H, aw, s, ax, t, ay, az, aA, I, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, P, R, S, T, V, Y, Z, ab, ag, ai, ak, al, am, ao
	_, _, _, _, _, _, _, _ = ap, aq, at, au, av, aw, az, aA
	J = m.G0
	c = J - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	u = c + 64
	K = m.G0
	v = 16
	i = K - v
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	L = Fn12717(m, b, 17053007, u)
	a = m.M
	m.G0 = i + v
	if l5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = l5
		w = c + 48
		N = m.G0
		x = 16
		j = N - x
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
		O = Fn12717(m, b, 17052843, w)
		a = m.M
		m.G0 = j + x
	}
	P = Fn12620(m, b)
	a = m.M
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	y = c + 32
	Q = m.G0
	z = 16
	k = Q - z
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	R = Fn12717(m, b, 16953510, y)
	a = m.M
	m.G0 = k + z
g:
	T = Fn12620(m, b)
	a = m.M
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
		l = 16
		A = c + l
		U = m.G0
		n = U - l
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
		V = Fn12717(m, b, 16859375, A)
		a = m.M
		m.G0 = n + l
	}
	o = 10
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == W {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == X {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
h:
	Z = Fn12620(m, b)
	a = m.M
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(f) < 256 {
		goto a
	}
	if f == -842150451 {
		goto a
	}
	if f == -572662307 {
		goto a
	}
	if f == -33686019 {
		goto a
	}
	if uint32(f) < 4294967040 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aa = m.G0
	B = 16
	q = aa - B
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	ab = Fn12717(m, b, 17056440, c)
	a = m.M
	m.G0 = q + B
j:
	aA = Fn12620(m, b)
	a = m.M
	I = 16953532
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn12625(m, aB)
	a = m.M
	Fn4723(m, aC, 1, I, I, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = Fn12646(m, 16952736, 16, 1, b)
	a = m.M
	goto g
c:
	Y = Fn12636(m, b, o)
	a = m.M
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < ac {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = ad
d:
	if -1 < h {
		E = h
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8
	E = -1
l:
	Fn5174(m, E, l0+(C<<17>>31-base.B2i32(C&24 != 0))<<3)
	a = m.M
	af = m.G0
	d = af - 80
	m.G0 = d
	if uint32(l0) < 256 {
		goto b
	}
	if l0 == -842150451 {
		goto b
	}
	if l0 == -572662307 {
		goto b
	}
	if l0 == -33686019 {
		goto b
	}
	if 4294967039 < uint32(l0) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(g) < 256 {
		goto b
	}
	if g == -842150451 {
		goto b
	}
	if g == -572662307 {
		goto b
	}
	if g == -33686019 {
		goto b
	}
	if uint32(g) < 4294967040 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn12634(m, F, 17056440, d)
	a = m.M
	H = F
n:
	aw = Fn12620(m, H)
	a = m.M
	m.G0 = d + 80
	s = 10
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == ax {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == ay {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
o:
	goto j
k:
	ae = Fn12614(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		h = D
		goto d
	}
	Fn12615(m, b)
	a = m.M
	h = D
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l0
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn12634(m, e, 17054771, d+64)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	ak = Fn12634(m, e, 17055587, d+48)
	a = m.M
	al = Fn12620(m, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	am = Fn12634(m, e, 17054793, d+32)
	a = m.M
	if r == ah {
		G = 16986575
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(r+12)))
	G = an
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	ao = Fn12634(m, e, 17054577, d+16)
	a = m.M
	ap = Fn12646(m, 17053026, 18, 1, e)
	a = m.M
	aq = Fn12620(m, e)
	a = m.M
	ar = Fn4819(m)
	a = m.M
	as = Fn4125(m)
	a = m.M
	at = Fn2151(m, l0, e, 0)
	a = m.M
	au = Fn12620(m, e)
	a = m.M
	Fn4105(m, as)
	a = m.M
	Fn4821(m, ar)
	a = m.M
	av = Fn12637(m, 10, e)
	a = m.M
	H = e
	goto n
e:
	az = Fn12636(m, b, s)
	a = m.M
	goto o
}
func Fn2220(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, an, F, ao, ap, h, s, G, H, I, J, K, i, e int32
	var p, aq, ar, as, L, at, N, au, O, av, t, q, P, aw, Q, ax int32
	var R, f, ay, g, u, S, az, aA, aB, j, T, aC, b, d, U, V int32
	var W, X, r, aD, k, l, Y, Z, aa, ab, ac, v, w, n, ad, x int32
	var ae, y, af, z, ag, c, ah, ai, aE, A, aj, aF, ak, aG, aH, aI int32
	var aJ, al, aK, B, aL, o, am, aM int32
	_ = aL
	C = l0 + 14
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = D & 253
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(E)
	an = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if D&1 != 0 {
		i = 74
		goto b
	}
	F = 73
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if ao&4 != 0 {
		i = F
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = ap + 3
	s = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto f
	}
	G = 1
	if 7 < uint32(h) {
		goto g
	}
	H = G
h:
	i = H
b:
	e = an + i*12
	p = e + 712
	aq = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 32768 < uint32(aq) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+716)))
	if ar != l0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if as != l0 {
		goto c
	}
	L = l0 + 15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 32
	au = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if uint32(au) < 4097 {
		goto i
	}
	O = 8
j:
	av = at&1 | O
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(av)
	t = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	q = base.I32_div_s(p-t+-712, int32(12))
	P = t + 168
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aw) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = q
k:
	Q = t + 172
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(q) <= uint32(ax) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	return
f:
	if 32771 < uint32(h) {
		i = F
		goto b
	}
	if uint32(h) < 68 {
		goto l
	}
	I = s
m:
	J = I + -1
	K = base.I32_clz(J)
	i = int32(uint32(J)>>(uint(29-K)%32))&3 - K<<2 + 121
	goto b
g:
	H = (s + G) & 14
	goto h
l:
	I = (s + 3) & 60
	goto m
d:
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+14))) = uint8(E)
	R = l0 + 44
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u+48))) = g
n:
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g+52))) = u
o:
	S = e + 716
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if l0 != az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
p:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 != aB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	j = *(*int32)(unsafe.Add(a, uint32(e+720)))
	if 512 < uint32(j) {
		goto a
	}
	T = j + 3
	aC = *(*int32)(unsafe.Add(a, uint32(f+T&-4+196)))
	if g != 0 {
		goto q
	}
	b = 17113920
r:
	if aC == b {
		goto a
	}
	d = int32(uint32(T) >> 2)
	if uint32(j) < 5 {
		n = 0
		goto s
	}
	if 16 < uint32(j) {
		goto t
	}
	X = (d + 1) & 14
u:
	r = e + 700
v:
	aD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	k = aD + 3
	l = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto w
	}
	Y = 1
	if 7 < uint32(k) {
		goto x
	}
	Z = Y
y:
	v = Z
e:
	if uint32(r) <= uint32(f+712) {
		goto z
	}
	if X == v {
		r = r + -12
		goto v
	}
z:
	if uint32(l) < uint32(d) {
		goto A
	}
	w = d
B:
	if uint32(d) < uint32(w) {
		goto a
	}
	n = w
s:
	ad = d - n
	x = (ad + 1) & 7
	if x == 0 {
		z = n
		goto C
	}
	ae = x
	y = n<<2 + f + 196
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	af = ae + -1
	if af != 0 {
		ae = af
		y = y + 4
		goto D
	}
	z = n + x
C:
	if uint32(ad) < 7 {
		goto a
	}
	ag = d - z + 1
	c = f + z<<2
E:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	ah = ag + -8
	if ah != 0 {
		ag = ah
		c = c + 32
		goto E
	}
a:
	ai = f + 164
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + -1
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	A = l0 + 14
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aj&1 == 0 {
		al = aj
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ak = aF + 176
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG - aH*aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = aJ
F:
	aK = al & 254
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	B = ay + 20
	aL = Fn2274(m, l0, B)
	a = m.M
	o = (l0 + -1) & -4194304
	am = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if am != 0 {
		goto G
	}
	Fn2275(m, o, B)
	a = m.M
	return
i:
	O = N
	goto j
q:
	b = g
	goto r
t:
	if uint32(j) < 65 {
		goto H
	}
	U = d
I:
	V = U + -1
	W = base.I32_clz(V)
	X = int32(uint32(V)>>(uint(29-W)%32))&3 - W<<2 + 121
	goto u
H:
	U = (d + 3) & 60
	goto I
w:
	if uint32(k) <= 32771 {
		goto J
	}
	v = 73
	goto e
x:
	Z = (l + Y) & 14
	goto y
J:
	if uint32(k) < 68 {
		goto K
	}
	aa = l
L:
	ab = aa + -1
	ac = base.I32_clz(ab)
	v = int32(uint32(ab)>>(uint(29-ac)%32))&3 - ac<<2 + 121
	goto e
K:
	aa = (l + 3) & 60
	goto L
A:
	w = l + 1
	goto B
G:
	aM = *(*int32)(unsafe.Add(a, uint32(o+80)))
	if am == aM {
		Fn2276(m, o, B)
		a = m.M
		return
	}
	Fn2277(m, o, 0)
	a = m.M
	goto d
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, C, l, d, n, D, o, e, p, E, q, f, r, F int32
	var s, g, h, G, i, t, N, H, u, v, O, I, w, x, P, J int32
	var y, z, Q, K, A, B, L, b int32
	j = l0 + 40
b:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	k = c & 3
	if k != 1 {
		goto c
	}
	C = Fn12373(m)
	a = m.M
	if C != 0 {
		goto d
	}
e:
	l = l0 + 40
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = d & 3
	if n != 1 {
		goto g
	}
	D = Fn12373(m)
	a = m.M
	if D != 0 {
		goto h
	}
i:
	o = l0 + 40
j:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = e & 3
	if p != 1 {
		goto k
	}
	E = Fn12373(m)
	a = m.M
	if E != 0 {
		goto l
	}
m:
	q = l0 + 40
n:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = f & 3
	if r != 1 {
		goto o
	}
	F = Fn12373(m)
	a = m.M
	if F != 0 {
		goto p
	}
q:
	s = l0 + 40
r:
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g & 3
	G = 1
	i = base.B2i32(h != G)
	if h == G {
		b = i
		goto a
	}
	if l1 == h {
		b = i
		goto a
	}
	if l2|base.B2i32(h != 3) == 0 {
		b = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(t == g)
	if t == g {
		goto s
	}
	H = t
t:
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if N == 0 {
		goto r
	}
	b = i
a:
	return b
u:
	b = A
	goto a
c:
	A = 1
	if l1 == k {
		b = A
		goto a
	}
	if l2|base.B2i32(k != 3) == 0 {
		b = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B == c {
		goto v
	}
	L = B
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if B != c {
		goto b
	}
	goto u
d:
	*(*int32)(unsafe.Add(a, _consts[24])) = C
	goto e
g:
	y = 1
	if l1 == n {
		b = y
		goto a
	}
	if l2|base.B2i32(n != 3) == 0 {
		b = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = base.B2i32(z == d)
	if z == d {
		goto x
	}
	K = z
y:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if Q == 0 {
		goto f
	}
	b = y
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[24])) = D
	goto i
k:
	w = 1
	if l1 == p {
		b = w
		goto a
	}
	if l2|base.B2i32(p != 3) == 0 {
		b = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	P = base.B2i32(x == e)
	if x == e {
		goto z
	}
	J = x
A:
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if P == 0 {
		goto j
	}
	b = w
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	goto m
o:
	u = 1
	if l1 == r {
		b = u
		goto a
	}
	if l2|base.B2i32(r != 3) == 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(v == f)
	if v == f {
		goto B
	}
	I = v
C:
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if O == 0 {
		goto n
	}
	b = u
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[24])) = F
	goto q
s:
	H = g&-4 | l1
	goto t
B:
	I = f&-4 | l1
	goto C
z:
	J = e&-4 | l1
	goto A
x:
	K = d&-4 | l1
	goto y
v:
	L = c&-4 | l1
	goto w
}
func Fn2319(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var I, J, a, K, d, o, p, q, L, r, h, N, O, i, s, P int32
	var j, Q, t, R, u, S, v, w, T, x, k, U, V, y, z, A int32
	var W, B, l, X, C int32
	var D, c, f, e, n, g, E, F, G, H int64
	_, _, _, _, _, _, _ = K, N, Q, R, S, U, X
	I = 0
	J = m.G0
	a = J - 128
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+96)) = uint8(I)
	K = base.B2i32(l1 == 0)
	if l1 == 0 {
		d = 17053428
	} else {
		d = 16993976
	}
	D = l0 >> 63
	c = l0 ^ D - D
	if l1 == 0 {
		f = 1000
	} else {
		f = 1024
	}
	if f <= c {
		*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
		if l1 == 0 {
			t = 17063712
		} else {
			t = 16898522
		}
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = t
		if l1 == 0 {
			e = 1000000
		} else {
			e = 1048576
		}
		R = base.B2i32(uint64(c) < uint64(e))
		if uint64(c) < uint64(e) {
			u = 16987488
		} else {
			u = 16986138
		}
		if uint64(c) < uint64(e) {
			n = f
		} else {
			n = e
		}
		g = n * f
		S = base.B2i32(uint64(c) < uint64(g))
		if uint64(c) < uint64(g) {
			v = u
		} else {
			v = 16988972
		}
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = v
		w = a + 64
		T = m.G0
		x = 16
		k = T - x
		m.G0 = k
		*(*int32)(unsafe.Add(b, uint32(k)+12)) = w
		U = Fn2264(m, a+88, 8, 16856597, w)
		b = m.M
		m.G0 = k + x
		if uint64(c) < uint64(g) {
			E = n
		} else {
			E = g
		}
		V = base.I32_div_u_s(base.I32_wrap_i64(E), int32(10))
		F = base.I64_div_s(l0, base.I64_extend_i32_u(V))
		G = 10
		H = base.I64_div_s(F, G)
		*(*uint32)(unsafe.Add(b, uint32(a)+48)) = uint32(H)
		y = base.I32_wrap_i64(F - H*G)
		z = y >> 31
		*(*int32)(unsafe.Add(b, uint32(a)+52)) = y ^ z - z
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = a + 88
		A = a + 48
		W = m.G0
		B = 16
		l = W - B
		m.G0 = l
		*(*int32)(unsafe.Add(b, uint32(l)+12)) = A
		X = Fn2264(m, a+96, 32, 16847830, A)
		b = m.M
		m.G0 = l + B
	} else {
		if l0 == 1 {
			O = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if O == 66 {
			} else {
				*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = 1
				i = 16
				s = a + i
				P = m.G0
				j = P - i
				m.G0 = j
				*(*int32)(unsafe.Add(b, uint32(j)+12)) = s
				Q = Fn2264(m, a+96, 32, 16847843, s)
				b = m.M
				m.G0 = j + i
			}
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = l0
			if l0 == 0 {
				o = 17063712
			} else {
				o = d
			}
			*(*int32)(unsafe.Add(b, uint32(a)+40)) = o
			p = 32
			q = a + p
			L = m.G0
			r = 16
			h = L - r
			m.G0 = h
			*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
			N = Fn2264(m, a+96, p, 16847843, q)
			b = m.M
			m.G0 = h + r
		}
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 96
	if l3 != 0 {
		C = 16847871
	} else {
		C = 16859377
	}
	Fn2297(m, 992, l2, C, a)
	b = m.M
	m.G0 = a + 128
	return
}
func Fn2464(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, j, t, k, l, u, v, w, n, x, I, y, o, p, J int32
	var K, z, g, L, N, O, A, B, C, b, d, P, D, q, r, i int32
	var h, s, E, F, f, G int32
	var Q, R, S, T, U, V, W, X, e int64
	_, _ = J, O
	H = m.G0
	c = H - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20213584 {
		goto c
	}
	t = 20213584
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto e
	}
	l = j
f:
	if l != t {
		goto g
	}
	p = 1
d:
	if p != 0 {
		goto c
	}
	J = 0
	K = m.G0
	z = 16
	g = K - z
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16960608
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3052
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn4108(m, L, N, 16879944, g)
	a = m.M
	m.G0 = g + z
	G = -1
h:
	m.G0 = c + 64
	return G
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = l0 + 8
	C = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	d = l0 + 32
	if b != d {
		D = b
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P < 1 {
		q = b
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	D = c
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	q = D
j:
	if A < 1 {
		goto k
	}
	r = q
	i = A
l:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		f = i
		goto a
	}
	if h == 20214372 {
		f = i
		goto a
	}
	s = i + -1
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		f = s
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		f = s
		goto a
	}
	Fn2144(m, h)
	a = m.M
	f = s
a:
	if 0 < f {
		r = r + 8
		i = f
		goto l
	}
k:
	if b == d {
		goto m
	}
	Fn2365(m, q)
	a = m.M
m:
	G = 0
	goto h
b:
	p = o
	goto d
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if w < 1 {
		o = v
		goto b
	}
	n = k + 16
	x = w
n:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I == t {
		goto o
	}
	y = x + -1
	if y == 0 {
		o = v
		goto b
	}
	n = n + 4
	x = y
	goto n
p:
	o = 0
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if u != 0 {
		l = u
		goto f
	}
	goto p
o:
	p = 1
	goto d
}
func Fn2505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, B, f, au, d, av, C, D, e, aw, E, ax, F, i, G, H int32
	var I, J, j, K, k, L, ay, l, N, O, b, n, P, o, p, Q int32
	var R, S, q, T, az, U, r, s, t, aA, aB, V, aC, W, aD, X int32
	var aE, Y, g, Z, aa, ab, u, ac, ad, v, ae, af, ag, ah, w, ai int32
	var x, aj, ak, al, y, am, an, ao, h, z, ap, A, aq, aF, ar, as int32
	var c int32
	_ = ax
	at = m.G0
	B = 16
	f = at - B
	m.G0 = f
	au = m.G0
	d = au - B
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av != 20225472 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if C != -1 {
		H = C
		goto e
	}
h:
	D = Fn2165(m, l1)
	a = m.M
	if D != -1 {
		H = D
		goto e
	}
	e = Fn4125(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	if aw == E {
		goto i
	}
	Fn4105(m, e)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	if b <= -1 {
		goto j
	}
	c = 20198636
b:
	m.G0 = f + 16
	return c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20213584 {
		goto f
	}
	P = 20213584
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto k
	}
	p = n
l:
	if p != P {
		goto m
	}
	s = 1
g:
	if s != 0 {
		goto f
	}
	c = 0
	goto b
e:
	I = 0
	J = Fn2442(m, l0, l1, H, d+12)
	a = m.M
	if I <= J {
		goto n
	}
	b = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ax = Fn4103(m, E, 17037031, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		b = -1
		goto a
	}
	i = -1
	G = F + i
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		b = i
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = i
	goto a
n:
	if J == 0 {
		b = I
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = -1
	*(*int32)(unsafe.Add(a, uint32(j+4))) = K
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 20214372
	L = l0 + 12
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + K
	l = 1
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		b = l
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		b = l
		goto a
	}
	Fn2144(m, k)
	a = m.M
	b = l
	goto a
f:
	t = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if V == t {
		W = t
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aC
o:
	aD = Fn4118(m, W, aA)
	a = m.M
	if aD == 0 {
		c = t
		goto b
	}
	X = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = aE + 88
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if g == X {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	ab = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ad = u + ac<<3
	if uint32(ad) < uint32(u) {
		w = ab
		goto p
	}
	v = u
	ae = 0
q:
	af = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ag = (af^af<<16^89869747)*-650169129 ^ ae
	ah = v + 8
	if uint32(ah) <= uint32(ad) {
		v = ah
		ae = ag
		goto q
	}
	w = ag
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (ai+ac)&1 != 0 {
		goto r
	}
	x = w ^ -444359339
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (ai-aj)&1 != 0 {
		goto t
	}
	ak = x
u:
	al = 1927868237
	y = ak ^ (aj*al + al)
	am = (int32(uint32(y)>>25)^int32(uint32(y)>>11)^y)*69069 + 907133923
	if am == -1 {
		goto v
	}
	an = am
w:
	ao = Fn2442(m, l0, l1, an, f+12)
	a = m.M
	if ao < 0 {
		c = ab
		goto b
	}
	h = 20198636
	if ao == 0 {
		c = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(z+4))) = ap
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 20214372
	aq = l0 + 12
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + ap
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		c = h
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		c = h
		goto b
	}
	Fn2144(m, A)
	a = m.M
	c = h
	goto b
d:
	s = r
	goto g
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if S < 1 {
		r = R
		goto d
	}
	q = o + 16
	T = S
x:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == P {
		goto y
	}
	U = T + -1
	if U == 0 {
		r = R
		goto d
	}
	q = q + 4
	T = U
	goto x
z:
	r = 0
	goto d
m:
	Q = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if Q != 0 {
		p = Q
		goto l
	}
	goto z
y:
	s = 1
	goto g
r:
	x = w
	goto s
t:
	ak = x ^ 1827548628
	goto u
v:
	an = 590923713
	goto w
}
func Fn2572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, J, K, q, d, L, N, O, P, Q, f, g, R, S, T int32
	var j, U, V, r, s, e, t, u, k, W, v, l, b, w, n, x int32
	var y, z, h, X, Y, o, A, B, C, D, E, F, p, G, Z, H int32
	var aa, i int32
	_, _ = J, O
	I = m.G0
	c = I - 16
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	i = 20309452
a:
	m.G0 = c + 16
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	if -1 < l0 {
		goto g
	}
	J = 0
	K = m.G0
	q = 16
	d = K - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn4108(m, L, N, 16879944, d)
	a = m.M
	m.G0 = d + q
b:
	i = 0
	goto a
c:
	w = l0
	n = b + 16
	x = 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 4
	z = 1
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if x&z != 0 {
		o = z
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	o = int32(uint32(Y&64) >> 6)
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	B = w + -1
	if B != 0 {
		w = B
		n = n + 4
		x = o
		goto h
	}
	if o == 0 {
		i = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	G = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | Z&3
	H = C + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	i = b
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	b = l
	goto c
g:
	if 20 < uint32(l0) {
		goto k
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	f = Q + l0<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == P {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = S + -1
	Fn2197(m, g)
	a = m.M
	l = g
	goto d
l:
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Fn1132(m, W)
	a = m.M
	if v != 0 {
		b = v
		goto c
	}
	goto b
e:
	T = 20216096
	if -1 < l0 {
		goto m
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	k = 0
n:
	if k != 0 {
		l = k
		goto d
	}
	goto b
k:
	if 536870907 < uint32(l0) {
		goto l
	}
	goto e
m:
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	r = 3
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	e = Fn4221(m, (U+V*l0+r)&-4, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != j))<<(uint(r)%32))
	a = m.M
	if e == j {
		u = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = T
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = t + 1
p:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	u = e
o:
	k = u
	goto n
}
func Fn2779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, H, e, I, J, K, j, o, t, u, L, N, v, w, b, O int32
	var g, x, P, Q, y, p, R, k, h, S, c, l, T, q, z, U int32
	var V, W, A, B, r, C, X, Y, f, n, s, D, E, F, G, Z int32
	var d int32
	_, _, _, _ = U, V, X, Y
	i = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2158(m, l0, 20280696, e+12)
	a = m.M
	if I < i {
		d = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = Fn2167(m, K, 20280696)
	a = m.M
	if j != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		d = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	if u != 0 {
		d = i
		goto a
	}
	Fn2144(m, o)
	a = m.M
	d = i
a:
	m.G0 = e + 16
	return d
c:
	Z = Fn2786(m, l0, l1)
	a = m.M
	d = Z
	goto a
f:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == N {
		goto g
	}
	O = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if P&8 == O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x+28)))
	y = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	if y != 0 {
		goto i
	}
h:
	p = 0
	R = Fn850(m, g, b, p, p, p)
	a = m.M
	n = R
j:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		d = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	if E != 0 {
		d = n
		goto a
	}
	Fn2144(m, s)
	a = m.M
	d = n
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
i:
	k = 0
	h = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, k, k, k)
	a = m.M
	S = m.G0
	c = S - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto k
	}
	if l == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if T != 0 {
		f = 0
		goto b
	}
l:
	q = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	U = Fn4108(m, g, z, 16878702, c+16)
	a = m.M
	f = q
b:
	m.G0 = c + 64
	n = f
	goto j
k:
	if l == 0 {
		f = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if W == 0 {
		f = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	r = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	X = Fn4133(m, g, C, 16797469, c+48)
	a = m.M
	f = r
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = Fn4108(m, g, z, 16878656, c)
	a = m.M
	f = q
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	Y = Fn4133(m, g, C, 16797426, c+32)
	a = m.M
	f = r
	goto b
}
func Fn2785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, ao, b, ap, c, aq, ar, E, F, as, at, s, k, G, H, I int32
	var J, t, K, au, L, av, N, u, v, O, P, aw, ax, l, n, ay int32
	var az, Q, d, R, S, T, U, V, w, W, aA, X, aB, x, y, Y int32
	var aC, Z, aa, aD, aE, h, aF, e, z, aG, aH, A, B, ab, ac, g int32
	var ad, aI, ae, af, ag, ah, o, aJ, C, D, ai, aK, aj, aL, p, f int32
	var q, ak, al, r, am, an, i int32
	j = 0
	ao = m.G0
	b = ao - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	ap = Fn2158(m, l0, 20277904, b+12)
	a = m.M
	if ap < j {
		i = j
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&32 != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if n == ax {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))) = az + -1
	Fn2197(m, n)
	a = m.M
	d = n
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = d + -4
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aA&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = R
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = R
	X = S + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	x = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = x
g:
	if y != 0 {
		goto m
	}
	f = 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		i = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		i = f
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		i = f
		goto a
	}
	Fn2144(m, r)
	a = m.M
	i = f
a:
	m.G0 = b + 16
	return i
i:
	if c == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&32 != 0 {
		goto o
	}
n:
	Fn4147(m, 16960634, 4552)
	a = m.M
	u = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		y = u
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P != 0 {
		goto q
	}
	Fn2144(m, v)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = aw
	goto g
o:
	s = 0
	k = Fn1844(m, c, s)
	a = m.M
	if k == s {
		N = s
		goto r
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = k + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = k + -4
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | au&3
	L = G + 3824
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	N = k
r:
	u = N
	goto p
j:
	Q = Fn4220(m, 20190240)
	a = m.M
	if Q != 0 {
		d = Q
		goto k
	}
	Fn1777(m, 20193444)
	a = m.M
	x = 0
	goto l
m:
	Y = 0
	aC = Fn2158(m, l0, 20277432, b+8)
	a = m.M
	if aC < Y {
		f = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto s
	}
	aa = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn2752(m, aD, Z)
	a = m.M
	if aE < aa {
		f = aa
		goto c
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = m.G0
	e = aF - 16
	m.G0 = e
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if z == 20193232 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aG&536870912 != 0 {
		goto e
	}
	aH = Fn2627(m, z, 20193232)
	a = m.M
	if aH != 0 {
		goto e
	}
t:
	Fn4147(m, 16960634, 3817)
	a = m.M
	p = 0
f:
	m.G0 = e + 16
	f = p
	goto c
e:
	A = 0
	B = h + 8
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = Fn1558(m, ab)
	a = m.M
	if ac == A {
		p = A
		goto f
	}
	g = ac
	ad = ab
u:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == aI {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = Fn1558(m, ag)
	a = m.M
	if ah != 0 {
		g = ah
		ad = ag
		goto u
	}
	p = A
	goto f
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	aJ = Fn1785(m, h, e+12, e+8, o, o)
	a = m.M
	if aJ == o {
		goto w
	}
	C = 0
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
y:
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(aK+C))) = D
	aj = 0
	aL = Fn1785(m, h, e+12, e+8, aj, aj)
	a = m.M
	if aL != 0 {
		C = C + 4
		goto x
	}
w:
	p = g
	goto f
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, v, w, k, x, y, z, A, c, B, e, f, g, l int32
	var n, o, C, p, h, i, q, r, j, D, s, E, F, G, H, d int32
	_, _ = z, H
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20216096 {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, w, 16924280)
	a = m.M
	d = v
b:
	m.G0 = b + 32
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[11]))
		z = Fn4103(m, y, 16937850, b+16)
		a = m.M
		d = x
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if -1 < B {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if f+-1 < 0 {
		h = c
		goto c
	}
	g = f<<2 + e + 12
	l = f
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n+76)))
	if o == 1180 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if o == C {
		h = n
		goto c
	}
f:
	p = l + -1
	if 0 < p {
		g = g + -4
		l = p
		goto e
	}
	if c == 0 {
		goto a
	}
	h = c
c:
	i = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if q == l2 {
		goto a
	}
	if q != 1180 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if r != 0 {
		i = r
		goto g
	}
a:
	j = 0
	D = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, j)
	a = m.M
	if D < j {
		goto i
	}
	s = 20198636
j:
	d = s
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16965225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4103(m, G, 16799407, b)
	a = m.M
	d = F
	goto b
i:
	s = j
	goto j
}
func Fn2901(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, c, k, l, d, n, o, e, p, q, f, r, s, g int32
	var t, u, h, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			if q != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			if s != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = u
			if u != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = w
			if w != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	return
}
func Fn2923(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, r, s, e, t, u int32
	var v, f, w, x, y, g, z, A, B, h, C, D int32
	i = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	l = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	s = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	v = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	y = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	B = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = D
			if D != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	Fn1907(m, l0)
	a = m.M
	return 0
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, f, ai, k, I, aj, ak, al, am, an, l, B, ao, n, J, ap int32
	var aq, ar, as, at, au, K, d, av, aw, o, C, ax, ay, L, az, c int32
	var aA, p, N, O, q, aB, aC, aD, b, P, aE, aF, i, aG, aH, Q int32
	var aI, aJ, g, D, aK, aL, E, R, aM, S, aN, aO, T, aP, r, U int32
	var V, s, aQ, aR, F, W, aS, aT, aU, X, aV, t, Y, Z, u, aW int32
	var aX, j, aY, aZ, aa, a0, a1, h, G, a2, a3, H, ab, a4, v, ac int32
	var ad, w, a5, a6, ae, a7, x, a8, a9, y, af, ag, z, ba, bb, e int32
	var A int64
	_ = an
	ah = m.G0
	f = ah - 16
	m.G0 = f
	if l2 == 0 {
		goto j
	}
	ai = m.G0
	k = ai - 16
	m.G0 = k
	I = 1
	if l2 == 0 {
		l = I
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aj == 20190240 {
		goto v
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	l = 0
b:
	m.G0 = k + 16
	if l != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = f + 16
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	B = 0
	ao = m.G0
	n = ao - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	J = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&J != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, as, 16924329)
	a = m.M
	K = ar
x:
	m.G0 = n + 16
	if K == 0 {
		e = B
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av != 4 {
		goto y
	}
	aw = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if C == aw {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = ay + -1
	c = C
A:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	aA = Fn2996(m, c, 5, 127)
	a = m.M
	if -1 < aA {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	if aB != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))) = c
	b = 0
d:
	if b == 0 {
		e = B
		goto a
	}
	P = 4
	aE = *(*int32)(unsafe.Add(a, uint32(d+P)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&P == 0 {
		goto D
	}
	i = 40
	aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aG) < uint32(i) {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aH-Q {
		g = Q
		goto k
	}
E:
	aI = Fn2996(m, b, 1, i)
	a = m.M
	if 0 <= aI {
		goto F
	}
	R = -1
G:
	if R < 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aM < 1 {
		goto e
	}
	S = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aO = Fn2885(m, b, aN)
	a = m.M
	if aO < S {
		goto l
	}
	T = d + 8
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP < 2 {
		goto e
	}
	F = d + 20
	W = 1
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = Fn3006(m, b, 17053331, 2)
	a = m.M
	if aT <= -1 {
		goto m
	}
	aU = Fn2885(m, b, aS)
	a = m.M
	if aU <= -1 {
		goto l
	}
	X = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if aV <= X {
		goto e
	}
	F = F + 4
	W = X
	goto I
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ak == 0 {
		l = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16965877
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = Fn4103(m, am, 16806929, k)
	a = m.M
	l = al
	goto b
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	au = Fn4230(m, l1, l1+16, at, 16965875, n+12, 0)
	a = m.M
	K = au
	goto x
m:
	if b == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	if ba != 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57]))) = b
K:
	e = 0
	goto a
o:
	a7 = Fn3011(m, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	if a8 != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57]))) = b
M:
	e = a7
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
N:
	e = d
	goto a
z:
	L = Fn2362(m, 36)
	a = m.M
	if L != 0 {
		c = L
		goto A
	}
	az = Fn4137(m)
	a = m.M
	b = az
	goto d
B:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(aD)
	b = c
	goto d
C:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto d
D:
	a4 = Fn2885(m, b, d)
	a = m.M
	if -1 < a4 {
		goto o
	}
	if b == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	if a5 != 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = b
P:
	e = B
	goto a
e:
	j = 41
	aY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(aY) < uint32(j) {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < aZ-aa {
		h = aa
		goto q
	}
Q:
	a0 = Fn2996(m, b, 1, j)
	a = m.M
	if 0 <= a0 {
		goto R
	}
	ab = -1
S:
	if ab <= -1 {
		goto m
	}
	goto o
l:
	if b == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	if aW != 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57]))) = b
U:
	e = S
	goto a
H:
	if b == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	if aQ != 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = b
W:
	e = 0
	goto a
k:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aK + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+g<<2))) = i
	E = g
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E + 1
	R = 0
	goto G
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = aJ
	goto k
Y:
	*(*uint16)(unsafe.Add(a, uint32(D+g<<1))) = uint16(i)
	E = g
	goto t
X:
	*(*uint8)(unsafe.Add(a, uint32(D+g))) = uint8(i)
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	E = aL
	goto t
s:
	goto W
V:
	Fn2365(m, b)
	a = m.M
	goto s
r:
	goto U
T:
	Fn2365(m, b)
	a = m.M
	goto r
q:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch a2 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G+h<<2))) = j
	H = h
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = H + 1
	ab = 0
	goto S
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = a1
	goto q
aa:
	*(*uint16)(unsafe.Add(a, uint32(G+h<<1))) = uint16(j)
	H = h
	goto u
Z:
	*(*uint8)(unsafe.Add(a, uint32(G+h))) = uint8(j)
	a3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = a3
	goto u
p:
	goto P
O:
	Fn2365(m, b)
	a = m.M
	goto p
L:
	Fn2365(m, b)
	a = m.M
	goto M
n:
	goto K
J:
	Fn2365(m, b)
	a = m.M
	goto n
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, eH, t, bz, bA, bB, bC, bD, aC, eI, eJ, bE, eK, eL, eM, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, eN, bP, bQ, eO, eP, bR, bS int32
	var bT, eQ, bU, eR, eS, bV, bW, eT, bX, eU, bY, aD, bZ, b, b0, b1 int32
	var b2, b3, b4, b5, W, aE, b6, eV, b7, b8, b9, ca, cb, aF, cc, aG int32
	var eW, aH, aI, l, aJ, u, X, Y, cd, eX, aK, eY, ce, cf, C, Z int32
	var eZ, e0, e1, e2, aL, cg, an, ao, aM, aN, aO, ch, ci, aP, ap, cj int32
	var aQ, ck, aq, aR, cl, cm, ar, cn, d, aa, e3, e4, e5, e6, co, aS int32
	var aT, cp, cq, aU, e7, e8, e9, fa, as, aV, at, aW, ab, ac, au, cr int32
	var aX, av, cs, aY, ct, aw, aZ, cu, cv, f, e, cw, fb, fc, cx, cy int32
	var fd, ad, ax, fe, v, cz, ff, w, a0, ae, ay, cA, fg, fh, fi, af int32
	var fj, fk, cB, cC, cD, cE, cF, cG, fl, fm, cH, p, cI, fn, az, cJ int32
	var a1, cK, a2, cL, cM, a3, cN, a4, cO, x, fo, cP, q, r, c, n int32
	var y, cQ, fp, cR, cS, g, o, D, z, cT, fq, cU, cV, fr, cW, fs int32
	var cX, cY, ft, a5, cZ, ag, c0, c1, E, F, fu, c2, fv, c3, fw, fx int32
	var c4, a6, a7, G, c5, c6, a8, a9, c7, fy, c8, c9, da, db, dc, h int32
	var i, fz, dd, fA, de, fB, df, fC, dg, fD, fE, fF, fG, dh, di, fH int32
	var dj, dk, fI, ba, dl, ah, dm, dn, H, I, fJ, do, fK, fL, fM, dp int32
	var bb, bc, J, dq, dr, bd, be, ds, fN, dt, du, dv, dw, dx, j, k int32
	var fO, dy, fP, dz, fQ, fR, fS, fT, fU, fV, dA, dB, fW, dC, dD, fX int32
	var dE, dF, dG, ai, dH, dI, K, L, fY, dJ, fZ, dK, f0, f1, dL, bf int32
	var dM, bg, bh, bi, f2, dN, dO, f3, dP, dQ, f4, dR, dS, dT, aj, dU int32
	var dV, N, O, f5, dW, f6, dX, f7, f8, dY, bj, dZ, bk, bl, bm, f9 int32
	var d0, d1, ga, d2, d3, gb, d4, d5, d6, ak, d7, d8, P, Q, gc, d9 int32
	var gd, ge, gf, ea, bn, eb, bo, bp, bq, gg, ec, ed, gh, ee, ef, gi int32
	var eg, eh, ei, al, ej, ek, R, S, gj, el, gk, em, gl, gm, en, br int32
	var eo, bs, bt, bu, gn, ep, eq, gp, T, A, aA, er, gq, gr, gs, am int32
	var gt, gu, es, et, eu, ev, ew, ex, gv, gw, ey, s, ez, gx, aB, eA int32
	var bv, eB, bw, eC, eD, bx, eE, by, eF, B, eG, gy, U int32
	_, _ = fe, fr
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eH = base.B2i32(l3 < V)
	if base.B2i32(l3 != -1)&eH != 0 {
		goto n
	}
	if V < l2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t != 0 {
		goto C
	}
	aD = 0
o:
	return aD
n:
	if l3 < V {
		goto D
	}
	bZ = V
E:
	if l3 == -1 {
		goto F
	}
	b = bZ
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b0&64 != 0 {
		b5 = 127
		goto H
	}
	b1 = 2
	b2 = int32(uint32(b0)>>(uint(b1)%32)) & 7
	if b2 == b1 {
		goto I
	}
	b3 = 1114111
J:
	if b2 == 1 {
		goto K
	}
	b4 = b3
L:
	b5 = b4
H:
	if l2 < b {
		goto M
	}
	W = l2
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aE) < uint32(b5) {
		goto O
	}
	cw = aE
P:
	if W == 0 {
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fb-fc < W {
		cx = cw
		goto p
	}
i:
	ad = l2 - b
	ax = 0
	fe = base.B2i32(ax < ad)
	if ax < ad {
		goto Q
	}
	v = ax
R:
	cz = l4 & 1
	if cz != 0 {
		goto S
	}
	if ax < ad {
		goto T
	}
S:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = ff
U:
	r = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == r {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	y = n & 32
	if y == 0 {
		goto V
	}
	if n&64 != 0 {
		goto W
	}
	cQ = 28
X:
	cR = l1 + cQ
Y:
	cS = 7
	g = int32(uint32(n)>>2) & cS
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = int32(uint32(o)>>2) & cS
	z = o & 32
	if z == 0 {
		goto Z
	}
	if o&64 != 0 {
		goto aa
	}
	cT = 28
ab:
	cU = c + cT
ac:
	if g != D {
		goto ad
	}
	cV = g * b
	if cV == 0 {
		goto q
	}
	base.MemoryCopy(m, cU+g*q, cR+g*r, cV)
q:
	eq = l0 + 20
	gp = *(*int32)(unsafe.Add(a, uint32(eq)))
	T = gp + b
	*(*int32)(unsafe.Add(a, uint32(eq))) = T
	if cz == 0 {
		U = r
		goto g
	}
	if ad < 1 {
		U = r
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 32
	er = *(*int32)(unsafe.Add(a, uint32(A+4)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if gq&16 != 0 {
		goto ae
	}
	Fn4147(m, 16960939, 10231)
	a = m.M
	B = -1
d:
	if B == -1 {
		U = -1
		goto g
	}
	eG = l0 + 20
	gy = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = gy + v
	U = 0
g:
	return U
C:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bz&64 != 0 {
		aC = 127
		goto af
	}
	bA = 2
	bB = int32(uint32(bz)>>(uint(bA)%32)) & 7
	if bB == bA {
		goto ag
	}
	bC = 1114111
ah:
	if bB == 1 {
		goto ai
	}
	bD = bC
aj:
	aC = bD
af:
	eI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(eI) < uint32(aC) {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t <= eJ-bE {
		bV = bE
		goto r
	}
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eK != 0 {
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if eL != 0 {
		goto s
	}
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(eM)
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bG = l1 + 16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&64 != 0 {
		bM = 127
		goto am
	}
	bI = 2
	bJ = int32(uint32(bH)>>(uint(bI)%32)) & 7
	if bJ == bI {
		goto an
	}
	bK = 1114111
ao:
	if bJ == 1 {
		goto ap
	}
	bL = bK
aq:
	bM = bL
am:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bN&32 == 0 {
		goto ar
	}
	if bN&64 != 0 {
		goto as
	}
	bO = 28
at:
	bP = l1 + bO
au:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bP
	bQ = 0
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if eO != 0 {
		bR = bQ
		bS = bQ
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bR = int32(uint32(eP)>>2) & 7
	bS = t
av:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bS
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bR
	bT = l0 + 20
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = eQ + t
	aD = 0
	goto o
ag:
	bC = 65535
	goto ah
ai:
	bD = 255
	goto aj
t:
	aD = bY
	goto o
r:
	bW = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3044(m, eT, bV, l1, bW, t)
	a = m.M
	bX = l0 + 20
	eU = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eU + t
	bY = bW
	goto t
s:
	bU = -1
	eR = Fn2996(m, l0, t, aC)
	a = m.M
	if eR == bU {
		bY = bU
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bV = eS
	goto r
an:
	bK = 65535
	goto ao
ap:
	bL = 255
	goto aq
ar:
	eN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bP = eN
	goto au
as:
	bO = 20
	goto at
D:
	bZ = l3
	goto E
F:
	b = V
	goto G
I:
	b3 = 65535
	goto J
K:
	b4 = 255
	goto L
M:
	W = b
	goto N
p:
	cy = -1
	fd = Fn2996(m, l0, W, cx)
	a = m.M
	if fd == cy {
		U = cy
		goto g
	}
	goto i
aw:
	if W == 0 {
		goto i
	}
	cx = e
	goto p
O:
	b6 = 0
	eV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b != eV {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b7&64 == 0 {
		goto ay
	}
	e = 127
c:
	if uint32(aE) < uint32(e) {
		goto aw
	}
	cw = e
	goto P
ax:
	if b6 != b {
		goto az
	}
	e = 127
	goto c
ay:
	b8 = 2
	b9 = int32(uint32(b7)>>(uint(b8)%32)) & 7
	if b9 == b8 {
		goto aA
	}
	ca = 1114111
aB:
	if b9 == 1 {
		goto aC
	}
	cb = ca
aD:
	e = cb
	goto c
aA:
	ca = 65535
	goto aB
aC:
	cb = 255
	goto aD
az:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aF&64 != 0 {
		e = 127
		goto c
	}
	cc = l1 + 28
	aG = int32(uint32(aF)>>2) & 7
	if aF&32 != 0 {
		aH = cc
		goto aE
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cc)))
	aH = eW
aE:
	aI = aG * b6
	l = aH + aI
	aJ = aG * b
	u = aH + aJ
	switch aG + -1 {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	}
	X = l
aI:
	if uint32(X) < uint32(u) {
		goto aJ
	}
	e = 127
	goto c
b:
	e = f
	goto c
aF:
	ar = l + (aJ-aI)&-8
	if uint32(l) < uint32(ar) {
		goto aK
	}
	ab = 127
	ac = l
	au = -128
j:
	if uint32(u) <= uint32(ac) {
		f = ab
		goto b
	}
	cr = ab
	aX = ac
	av = au
aL:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if av&cs == 0 {
		aZ = cr
		cu = av
		goto u
	}
	aY = av
aM:
	if aY != -128 {
		goto aN
	}
	ct = 255
	aw = -256
aO:
	if aw&cs == 0 {
		aZ = ct
		cu = aw
		goto u
	}
	aY = aw
	goto aM
aH:
	ce = l + (aJ-aI)&-16
	if uint32(l) < uint32(ce) {
		goto aP
	}
	aN = 127
	aO = l
	ch = -128
aQ:
	if uint32(u) <= uint32(aO) {
		f = aN
		goto b
	}
	ci = aN
	aP = aO
	ap = ch
aR:
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cj&ap == 0 {
		aR = ci
		cl = ap
		goto v
	}
	aQ = ap
aS:
	if aQ != -128 {
		goto aT
	}
	ck = 255
	aq = -256
aU:
	if aq&cj == 0 {
		aR = ck
		cl = aq
		goto v
	}
	aQ = aq
	goto aS
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if X&3 == 0 {
		goto aV
	}
	aK = X
aW:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if -1 < eY {
		X = aK + 1
		goto aI
	}
	f = 255
	goto b
aV:
	Y = X
aX:
	cd = Y + 4
	if uint32(u) < uint32(cd) {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eX&-2139062144 == 0 {
		Y = cd
		goto aX
	}
	e = 255
	goto c
aY:
	if Y != u {
		aK = Y
		goto aW
	}
	e = 127
	goto c
aP:
	cf = 127
	C = l
	Z = -128
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(C+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)))
	e1 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	e2 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aL = eZ | e0 | e1 | e2
	if aL&Z == 0 {
		an = cf
		ao = Z
		goto w
	}
	cg = 1114111
	if Z == -128 {
		goto a0
	}
	if Z == -65536 {
		f = cg
		goto b
	}
a1:
	if 65536 <= uint32(aL) {
		f = cg
		goto b
	}
	an = 65535
	ao = -65536
w:
	aM = C + 16
	if uint32(aM) < uint32(ce) {
		cf = an
		C = aM
		Z = ao
		goto aZ
	}
	aN = an
	aO = aM
	ch = ao
	goto aQ
a0:
	if 256 <= uint32(aL) {
		goto a1
	}
	an = 255
	ao = -256
	goto w
v:
	cm = aP + 4
	if uint32(u) <= uint32(cm) {
		f = aR
		goto b
	}
	ci = aR
	aP = cm
	ap = cl
	goto aR
a2:
	f = 1114111
	goto b
aT:
	if aQ == -65536 {
		goto a2
	}
	ck = 65535
	aq = -65536
	goto aU
aK:
	cn = 127
	d = l
	aa = -128
a3:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	co = e3 | e4 | e5 | e6
	if co&aa&65535 == 0 {
		as = cn
		aV = d
		at = aa
		goto k
	}
	if aa == -128 {
		goto a4
	}
	if aa != -256 {
		goto a5
	}
	e = 65535
	goto c
a6:
	ab = as
	ac = aW
	au = at
	goto j
k:
	aW = aV + 8
	if uint32(aW) < uint32(ar) {
		cn = as
		d = aW
		aa = at
		goto a3
	}
	goto a6
a7:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(d+14))))
	if 256 <= uint32(e7|e8|e9|fa) {
		f = aS
		goto b
	}
	as = 255
	aV = aT
	at = -256
	goto k
a5:
	cp = 65535
	cq = -65536
	aU = d + 8
	if uint32(ar) <= uint32(aU) {
		ab = cp
		ac = aU
		au = cq
		goto j
	}
	as = cp
	aV = aU
	at = cq
	goto k
a4:
	aS = 65535
	if 256 <= uint32(co&aS) {
		f = aS
		goto b
	}
	aT = d + 8
	if uint32(aT) < uint32(ar) {
		goto a7
	}
	ab = 255
	ac = aT
	au = -256
	goto j
a8:
	f = aZ
	goto b
u:
	cv = aX + 2
	if uint32(cv) < uint32(u) {
		cr = aZ
		aX = cv
		av = cu
		goto aL
	}
	goto a8
a9:
	e = 65535
	goto c
aN:
	if aY == -256 {
		goto a9
	}
	ct = 65535
	aw = -65536
	goto aO
Q:
	v = ad
	goto R
T:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = l0 + 20
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	ay = 32
	cA = *(*int32)(unsafe.Add(a, uint32(w+4)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if fg&16 != 0 {
		goto ba
	}
	Fn4147(m, 16960939, 10231)
	a = m.M
	x = -1
e:
	if x == -1 {
		U = -1
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	cP = fo + v
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP
	q = cP
	goto U
ba:
	if cA != 20225472 {
		goto l
	}
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if fh != 1 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if fi != -1 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if af&3 == 0 {
		goto bb
	}
l:
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, fj, 16950517)
	a = m.M
	x = -1
	goto e
bb:
	if !(-1 < ae) {
		fk = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, fk, 16929449)
		a = m.M
		x = -1
		goto e
	}
	cB = af & 64
	if cB != 0 {
		cG = 127
		goto bc
	}
	cC = 2
	cD = int32(uint32(af)>>(uint(cC)%32)) & 7
	if cD == cC {
		goto bd
	}
	cE = 1114111
be:
	if cD == 1 {
		goto bf
	}
	cF = cE
bg:
	cG = cF
bc:
	if uint32(ay) <= uint32(cG) {
		goto bh
	}
	fl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, fl, 16866981)
	a = m.M
	x = -1
	goto e
bd:
	cE = 65535
	goto be
bf:
	cF = 255
	goto bg
bh:
	fm = *(*int32)(unsafe.Add(a, uint32(w+8)))
	cH = fm - ae
	if cH < v {
		goto bi
	}
	p = v
bj:
	if !(1 <= p) {
		x = 0
		goto e
	}
	if af&32 == 0 {
		goto bk
	}
	if cB != 0 {
		goto bl
	}
	cI = 28
bm:
	az = w + cI
bn:
	switch int32(uint32(af)>>2)&7 + -1 {
	default:
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	}
	if p == 0 {
		goto h
	}
	base.MemoryFill(m, az+ae, ay, p)
	x = p
	goto e
bi:
	p = cH
	goto bj
bk:
	fn = *(*int32)(unsafe.Add(a, uint32(w+28)))
	az = fn
	goto bn
bl:
	cI = 20
	goto bm
bp:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = p
	goto e
bq:
	cM = 2
	a3 = az + ae<<(uint(cM)%32)
	cN = a3 + p<<(uint(cM)%32)
	if uint32(cN) <= uint32(a3) {
		goto h
	}
	a4 = a3
br:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ay
	cO = a4 + 4
	if uint32(cO) < uint32(cN) {
		a4 = cO
		goto br
	}
	goto h
bo:
	cJ = 1
	a1 = az + ae<<(uint(cJ)%32)
	cK = a1 + p<<(uint(cJ)%32)
	if uint32(cK) <= uint32(a1) {
		goto h
	}
	a2 = a1
bs:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(ay)
	cL = a2 + 2
	if uint32(cL) < uint32(cK) {
		a2 = cL
		goto bs
	}
	goto h
a:
	goto q
V:
	fp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cR = fp
	goto Y
W:
	cQ = 20
	goto X
Z:
	fq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cU = fq
	goto ac
aa:
	cT = 20
	goto ab
ad:
	fr = base.B2i32(g != 1)
	if g != 1 {
		goto x
	}
	if D != 2 {
		goto x
	}
	if z == 0 {
		goto bt
	}
	if o&64 != 0 {
		goto bu
	}
	cW = 28
bv:
	cX = c + cW
bw:
	if y == 0 {
		goto bx
	}
	if n&64 != 0 {
		goto by
	}
	cY = 28
bz:
	a5 = l1 + cY
bA:
	cZ = cX + q<<1
	ag = a5 + r
	c0 = ag + b
	c1 = ag + b&-4
	if uint32(c1) <= uint32(ag) {
		a7 = cZ
		G = ag
		goto bB
	}
	E = cZ
	F = ag
bC:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(fu)
	c2 = 2
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	*(*uint16)(unsafe.Add(a, uint32(E+c2))) = uint16(fv)
	c3 = 4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(F+c2))))
	*(*uint16)(unsafe.Add(a, uint32(E+c3))) = uint16(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	*(*uint16)(unsafe.Add(a, uint32(E+6))) = uint16(fx)
	c4 = E + 8
	a6 = F + c3
	if uint32(a6) < uint32(c1) {
		E = c4
		F = a6
		goto bC
	}
	a7 = c4
	G = a6
bB:
	if uint32(c0) <= uint32(G) {
		goto a
	}
	c5 = b + r + a5
	c6 = (c5 - G) & 7
	if c6 != 0 {
		goto bD
	}
	db = G
	dc = a7
bE:
	if 4294967288 < uint32(G-c5) {
		goto a
	}
	h = db
	i = dc
bF:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fz)
	dd = 2
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+dd))) = uint16(fA)
	de = 4
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h+dd))))
	*(*uint16)(unsafe.Add(a, uint32(i+de))) = uint16(fB)
	df = 6
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+df))) = uint16(fC)
	dg = 8
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h+de))))
	*(*uint16)(unsafe.Add(a, uint32(i+dg))) = uint16(fD)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(fE)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h+df))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(fF)
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(fG)
	dh = h + dg
	if uint32(dh) < uint32(c0) {
		h = dh
		i = i + 16
		goto bF
	}
	goto a
x:
	if g != 1 {
		goto y
	}
	if D != 4 {
		goto y
	}
	if z == 0 {
		goto bG
	}
	if o&64 != 0 {
		goto bH
	}
	di = 28
bI:
	dj = c + di
bJ:
	if y == 0 {
		goto bK
	}
	if n&64 != 0 {
		goto bL
	}
	dk = 28
bM:
	ba = l1 + dk
bN:
	dl = dj + q<<2
	ah = ba + r
	dm = ah + b
	dn = ah + b&-4
	if uint32(dn) <= uint32(ah) {
		bc = dl
		J = ah
		goto bO
	}
	H = dl
	I = ah
bP:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(H))) = fJ
	do = 4
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*int32)(unsafe.Add(a, uint32(H+do))) = fK
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = fM
	dp = H + 16
	bb = I + do
	if uint32(bb) < uint32(dn) {
		H = dp
		I = bb
		goto bP
	}
	bc = dp
	J = bb
bO:
	if uint32(dm) <= uint32(J) {
		goto a
	}
	dq = b + r + ba
	dr = (dq - J) & 7
	if dr != 0 {
		goto bQ
	}
	dw = J
	dx = bc
bR:
	if 4294967288 < uint32(J-dq) {
		goto a
	}
	j = dw
	k = dx
bS:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(k))) = fO
	dy = 4
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*int32)(unsafe.Add(a, uint32(k+dy))) = fP
	dz = 8
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(k+dz))) = fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fR
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(j+dy))))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = fU
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = fV
	dA = j + dz
	if uint32(dA) < uint32(dm) {
		j = dA
		k = k + 32
		goto bS
	}
	goto a
bt:
	fs = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cX = fs
	goto bw
bu:
	cW = 20
	goto bv
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a5 = ft
	goto bA
by:
	cY = 20
	goto bz
bD:
	a8 = G
	a9 = a7
	c7 = c6
bT:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(fy)
	c8 = a9 + 2
	c9 = a8 + 1
	da = c7 + -1
	if da != 0 {
		a8 = c9
		a9 = c8
		c7 = da
		goto bT
	}
	db = c9
	dc = c8
	goto bE
y:
	if g != 2 {
		goto z
	}
	if D != 4 {
		goto z
	}
	if z == 0 {
		goto bU
	}
	if o&64 != 0 {
		goto bV
	}
	dB = 28
bW:
	dC = c + dB
bX:
	if y == 0 {
		goto bY
	}
	if n&64 != 0 {
		goto bZ
	}
	dD = 28
b0:
	dE = l1 + dD
b1:
	dF = dC + q<<2
	dG = 1
	ai = dE + 0
	dH = ai + b<<(uint(dG)%32)
	dI = ai + b&2147483644<<(uint(dG)%32)
	if uint32(dI) <= uint32(ai) {
		dM = dF
		bg = ai
		goto b2
	}
	K = dF
	L = ai
b3:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(K))) = fY
	dJ = 4
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(L+2))))
	*(*int32)(unsafe.Add(a, uint32(K+dJ))) = fZ
	dK = 8
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(L+dJ))))
	*(*int32)(unsafe.Add(a, uint32(K+dK))) = f0
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(L+6))))
	*(*int32)(unsafe.Add(a, uint32(K+12))) = f1
	dL = K + 16
	bf = L + dK
	if uint32(bf) < uint32(dI) {
		K = dL
		L = bf
		goto b3
	}
	dM = dL
	bg = bf
b2:
	if uint32(dH) <= uint32(bg) {
		goto a
	}
	bh = dM
	bi = bg
b4:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	dN = bi + 2
	if uint32(dN) < uint32(dH) {
		bh = bh + 4
		bi = dN
		goto b4
	}
	goto a
bG:
	fH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dj = fH
	goto bJ
bH:
	di = 20
	goto bI
bK:
	fI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = fI
	goto bN
bL:
	dk = 20
	goto bM
bQ:
	bd = J
	be = bc
	ds = dr
b5:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*int32)(unsafe.Add(a, uint32(be))) = fN
	dt = be + 4
	du = bd + 1
	dv = ds + -1
	if dv != 0 {
		bd = du
		be = dt
		ds = dv
		goto b5
	}
	dw = du
	dx = dt
	goto bR
z:
	if g != 2 {
		goto A
	}
	if D != 1 {
		goto A
	}
	if z == 0 {
		goto b6
	}
	if o&64 != 0 {
		goto b7
	}
	dO = 28
b8:
	dP = c + dO
b9:
	if y == 0 {
		goto ca
	}
	if n&64 != 0 {
		goto cb
	}
	dQ = 28
cc:
	dR = l1 + dQ
cd:
	dS = dP + q
	dT = 1
	aj = dR + 0
	dU = aj + b<<(uint(dT)%32)
	dV = aj + b&2147483644<<(uint(dT)%32)
	if uint32(dV) <= uint32(aj) {
		dZ = dS
		bk = aj
		goto ce
	}
	N = dS
	O = aj
cf:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(f5)
	dW = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dW))))
	*(*uint8)(unsafe.Add(a, uint32(N+1))) = uint8(f6)
	dX = 4
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dX))))
	*(*uint8)(unsafe.Add(a, uint32(N+dW))) = uint8(f7)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+6))))
	*(*uint8)(unsafe.Add(a, uint32(N+3))) = uint8(f8)
	dY = N + dX
	bj = O + 8
	if uint32(bj) < uint32(dV) {
		N = dY
		O = bj
		goto cf
	}
	dZ = dY
	bk = bj
ce:
	if uint32(dU) <= uint32(bk) {
		goto a
	}
	bl = dZ
	bm = bk
cg:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(f9)
	d0 = bm + 2
	if uint32(d0) < uint32(dU) {
		bl = bl + 1
		bm = d0
		goto cg
	}
	goto a
bU:
	fW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dC = fW
	goto bX
bV:
	dB = 20
	goto bW
bY:
	fX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dE = fX
	goto b1
bZ:
	dD = 20
	goto b0
A:
	if g != 4 {
		goto B
	}
	if D != 1 {
		goto B
	}
	if z == 0 {
		goto ch
	}
	if o&64 != 0 {
		goto ci
	}
	d1 = 28
cj:
	d2 = c + d1
ck:
	if y == 0 {
		goto cl
	}
	if n&64 != 0 {
		goto cm
	}
	d3 = 28
cn:
	d4 = l1 + d3
co:
	d5 = d2 + q
	d6 = 2
	ak = d4 + 0
	d7 = ak + b<<(uint(d6)%32)
	d8 = ak + b&1073741820<<(uint(d6)%32)
	if uint32(d8) <= uint32(ak) {
		eb = d5
		bo = ak
		goto cp
	}
	P = d5
	Q = ak
cq:
	gc = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(gc)
	d9 = 4
	gd = *(*int32)(unsafe.Add(a, uint32(Q+d9)))
	*(*uint8)(unsafe.Add(a, uint32(P+1))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	*(*uint8)(unsafe.Add(a, uint32(P+2))) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*uint8)(unsafe.Add(a, uint32(P+3))) = uint8(gf)
	ea = P + d9
	bn = Q + 16
	if uint32(bn) < uint32(d8) {
		P = ea
		Q = bn
		goto cq
	}
	eb = ea
	bo = bn
cp:
	if uint32(d7) <= uint32(bo) {
		goto a
	}
	bp = eb
	bq = bo
cr:
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gg)
	ec = bq + 4
	if uint32(ec) < uint32(d7) {
		bp = bp + 1
		bq = ec
		goto cr
	}
	goto a
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dP = f3
	goto b9
b7:
	dO = 20
	goto b8
ca:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dR = f4
	goto cd
cb:
	dQ = 20
	goto cc
B:
	if z == 0 {
		goto cs
	}
	if o&64 != 0 {
		goto ct
	}
	ed = 28
cu:
	ee = c + ed
cv:
	if y == 0 {
		goto cw
	}
	if n&64 != 0 {
		goto cx
	}
	ef = 28
cy:
	eg = l1 + ef
cz:
	eh = ee + q<<1
	ei = 2
	al = eg + 0
	ej = al + b<<(uint(ei)%32)
	ek = al + b&1073741820<<(uint(ei)%32)
	if uint32(ek) <= uint32(al) {
		eo = eh
		bs = al
		goto cA
	}
	R = eh
	S = al
cB:
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(gj)
	el = 4
	gk = *(*int32)(unsafe.Add(a, uint32(S+el)))
	*(*uint16)(unsafe.Add(a, uint32(R+2))) = uint16(gk)
	em = 8
	gl = *(*int32)(unsafe.Add(a, uint32(S+em)))
	*(*uint16)(unsafe.Add(a, uint32(R+el))) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*uint16)(unsafe.Add(a, uint32(R+6))) = uint16(gm)
	en = R + em
	br = S + 16
	if uint32(br) < uint32(ek) {
		R = en
		S = br
		goto cB
	}
	eo = en
	bs = br
cA:
	if uint32(ej) <= uint32(bs) {
		goto a
	}
	bt = eo
	bu = bs
cC:
	gn = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(gn)
	ep = bu + 4
	if uint32(ep) < uint32(ej) {
		bt = bt + 2
		bu = ep
		goto cC
	}
	goto a
ch:
	ga = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d2 = ga
	goto ck
ci:
	d1 = 20
	goto cj
cl:
	gb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d4 = gb
	goto co
cm:
	d3 = 20
	goto cn
cs:
	gh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ee = gh
	goto cv
ct:
	ed = 20
	goto cu
cw:
	gi = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eg = gi
	goto cz
cx:
	ef = 20
	goto cy
ae:
	if er != 20225472 {
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if gr != 1 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if gs != -1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if am&3 == 0 {
		goto cD
	}
m:
	gt = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gt, 16950517)
	a = m.M
	B = -1
	goto d
cD:
	if !(-1 < T) {
		gu = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, gu, 16929449)
		a = m.M
		B = -1
		goto d
	}
	es = am & 64
	if es != 0 {
		ex = 127
		goto cE
	}
	et = 2
	eu = int32(uint32(am)>>(uint(et)%32)) & 7
	if eu == et {
		goto cF
	}
	ev = 1114111
cG:
	if eu == 1 {
		goto cH
	}
	ew = ev
cI:
	ex = ew
cE:
	if uint32(aA) <= uint32(ex) {
		goto cJ
	}
	gv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, gv, 16866981)
	a = m.M
	B = -1
	goto d
cF:
	ev = 65535
	goto cG
cH:
	ew = 255
	goto cI
cJ:
	gw = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ey = gw - T
	if ey < v {
		goto cK
	}
	s = v
cL:
	if !(1 <= s) {
		B = 0
		goto d
	}
	if am&32 == 0 {
		goto cM
	}
	if es != 0 {
		goto cN
	}
	ez = 28
cO:
	aB = A + ez
cP:
	switch int32(uint32(am)>>2)&7 + -1 {
	default:
	case 1:
		goto cQ
	case 2:
		goto cR
	case 3:
		goto cS
	}
	if s == 0 {
		goto f
	}
	base.MemoryFill(m, aB+T, aA, s)
	B = s
	goto d
cK:
	s = ey
	goto cL
cM:
	gx = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aB = gx
	goto cP
cN:
	ez = 20
	goto cO
cR:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = s
	goto d
cS:
	eD = 2
	bx = aB + T<<(uint(eD)%32)
	eE = bx + s<<(uint(eD)%32)
	if uint32(eE) <= uint32(bx) {
		goto f
	}
	by = bx
cT:
	*(*int32)(unsafe.Add(a, uint32(by))) = aA
	eF = by + 4
	if uint32(eF) < uint32(eE) {
		by = eF
		goto cT
	}
	goto f
cQ:
	eA = 1
	bv = aB + T<<(uint(eA)%32)
	eB = bv + s<<(uint(eA)%32)
	if uint32(eB) <= uint32(bv) {
		goto f
	}
	bw = bv
cU:
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(aA)
	eC = bw + 2
	if uint32(eC) < uint32(eB) {
		bw = eC
		goto cU
	}
	goto f
	goto f
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, B, C, D, l, c, E, F, G, H, I, d, J, K, n int32
	var o, p, q, r, s, L, N, t, b, u, O, f, v, g, w, h int32
	var x, y, i, z, j, A int32
	_, _ = C, G
	e = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if B&16 == 0 {
		C = 0
		D = m.G0
		l = 16
		c = D - l
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10231
		E = *(*int32)(unsafe.Add(a, _consts[4]))
		F = *(*int32)(unsafe.Add(a, _consts[12]))
		G = Fn4108(m, E, F, 16879944, c)
		a = m.M
		m.G0 = c + l
		return -1
	}
	if k != 20225472 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d&3 == 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, J, 16950517)
	a = m.M
	return -1
c:
	if !(-1 < l1) {
		K = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, K, 16929449)
		a = m.M
		return -1
	}
	n = d & 64
	if n != 0 {
		s = 127
		goto d
	}
	o = 2
	p = int32(uint32(d)>>(uint(o)%32)) & 7
	if p == o {
		goto e
	}
	q = 1114111
f:
	if p == 1 {
		goto g
	}
	r = q
h:
	s = r
d:
	if uint32(e) <= uint32(s) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, L, 16866981)
	a = m.M
	return -1
e:
	q = 65535
	goto f
g:
	r = 255
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = N - l1
	if t < l2 {
		goto j
	}
	b = l2
k:
	if !(1 <= b) {
		return 0
	}
	if d&32 == 0 {
		goto l
	}
	if n != 0 {
		goto m
	}
	u = 28
n:
	f = l0 + u
o:
	switch int32(uint32(d)>>2)&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, f+l1, e, b)
	return b
j:
	b = t
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = O
	goto o
m:
	u = 20
	goto n
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
r:
	y = 2
	i = f + l1<<(uint(y)%32)
	z = i + b<<(uint(y)%32)
	if uint32(z) <= uint32(i) {
		goto a
	}
	j = i
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	A = j + 4
	if uint32(A) < uint32(z) {
		j = A
		goto s
	}
	goto a
p:
	v = 1
	g = f + l1<<(uint(v)%32)
	w = g + b<<(uint(v)%32)
	if uint32(w) <= uint32(g) {
		goto a
	}
	h = g
t:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(e)
	x = h + 2
	if uint32(x) < uint32(w) {
		h = x
		goto t
	}
	goto a
	goto a
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, r, s, t, u, i, c, v, j, g, w, x, y, z, k int32
	var l, J, A, B, C, h, n, o, K, D, E, p, b, q, L, F int32
	var N, G, O, H, P, I, d int32
	if (l2|l0)&3 != 0 {
		goto f
	}
	if uint32(l0+4) <= uint32(l1) {
		goto g
	}
	i = l2
	c = l0
c:
	if uint32(l1) <= uint32(c) {
		k = c
		goto d
	}
	v = l1 - c
	j = i
	g = c
	w = v
h:
	x = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if x < 0 {
		k = g
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = 1
	z = w + -1
	if z != 0 {
		j = j + y
		g = g + y
		w = z
		goto h
	}
	k = c + v
d:
	return k - l0
f:
	l = l1 - l0
	if l < 4 {
		b = l0
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = J & -2139062144
	if A == 0 {
		goto i
	}
	d = int32(uint32(base.I32_ctz(A)+-7) >> 3)
a:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, l2, l0, d)
j:
	return d
g:
	f = l2
	e = l0
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r&-2139062144 == 0 {
		goto l
	}
	i = f
	c = e
	goto c
m:
	i = t
	c = u
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	s = 4
	t = f + s
	u = e + s
	if uint32(e+8) <= uint32(l1) {
		f = t
		e = u
		goto k
	}
	goto m
b:
	q = 0
	switch l1 - b {
	case 0:
		d = l
		goto a
	case 1:
		H = q
		goto n
	case 2:
		G = q
		goto o
	case 3:
		F = q
		goto p
	default:
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	F = L << 24
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	G = N<<16 | F
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	H = O<<8 | G
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = (H | P) & -2139062144
	if I == 0 {
		d = l
		goto a
	}
	d = b - l0 + int32(uint32(base.I32_ctz(I)+-7)>>3)
	goto a
i:
	B = -4
	C = l1 + B
	h = (l0 + 4) & B
	if uint32(C) < uint32(h) {
		b = h
		goto b
	}
	n = h
	o = h - l0
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	D = K & -2139062144
	if D == 0 {
		goto r
	}
	d = int32(uint32(base.I32_ctz(D)+-7)>>3) + o
	goto a
e:
	b = p
	goto b
r:
	E = 4
	p = n + E
	if uint32(p) <= uint32(C) {
		n = p
		o = o + E
		goto q
	}
	goto e
	goto e
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, c, f, d, o, p, J, q, K, L, g, r, s, t, e, u int32
	var N, O, v, P, w, Q, x, R, y, h, z, A, B, S, C, T int32
	var i, D, U, V, W, X, j, E, k, F, Y, Z, l, G, n, H int32
	var b int32
	_ = X
	I = m.G0
	c = I - 16
	m.G0 = c
	f = -1
	d = Fn1648(m, l0)
	a = m.M
	if d == 0 {
		b = f
		goto a
	}
	o = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20190240 {
		goto e
	}
	if p != 20193232 {
		goto f
	}
e:
	J = Fn1799(m, l1, d, o)
	a = m.M
	g = J
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if g != 0 {
		goto g
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = t
a:
	m.G0 = c + 16
	return b
f:
	q = Fn504(m, l1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if q != 0 {
		g = 1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[59]))
	L = Fn4122(m, K)
	a = m.M
	if L == 0 {
		g = -1
		goto b
	}
	Fn4127(m)
	a = m.M
	g = 0
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto h
	}
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if v == u {
		w = u
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = P
i:
	Q = Fn4118(m, w, N)
	a = m.M
	if Q == 0 {
		b = f
		goto a
	}
	x = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	y = R + 88
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if h == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	b = B
	goto a
h:
	if e == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 20198636
		b = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if C&16777216 == 0 {
		goto j
	}
	T = m.G0
	i = T - 16
	m.G0 = i
	D = Fn1653(m, e, i+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, V, 16900847)
	a = m.M
k:
	m.G0 = i + 16
	if uint32(D) < 1114112 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1114112
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	X = Fn4103(m, W, 17023541, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		b = f
		goto a
	}
	k = -1
	F = E + k
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		b = k
		goto a
	}
	Fn2144(m, j)
	a = m.M
	b = k
	goto a
j:
	if C&268435456 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	b = 0
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	b = 0
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Z, 16859560)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = f
		goto a
	}
	n = -1
	H = G + n
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		b = n
		goto a
	}
	Fn2144(m, l)
	a = m.M
	b = n
	goto a
}
func Fn3175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fF, B, fG, fH, fI, fJ, fK, bF, fL, fM, fN, fO, fP, bG, fQ, aB int32
	var aH, bH, fR, bI, bJ, bK, bL, bM, bN, bO, C, bP, bQ, fS, bR, aI int32
	var bS, fT, bT, bU, fU, fV, fW, fX, D, fY, aC, aJ, bV, fZ, bW, bX int32
	var bY, bZ, b0, b1, b2, E, b3, b4, f0, b5, aK, b6, f1, b7, b8, f2 int32
	var f3, f4, f5, F, b9, c, d, f6, f7, ca, cb, cc, cd, ce, aD, p int32
	var cf, cg, ch, ci, aL, cj, G, ck, aM, cl, cm, cn, aN, ao, aE, aF int32
	var aG, H, f8, f9, ga, e, gb, co, cp, gc, gd, aO, ge, gf, gg, gh int32
	var b, v, q, w, cq, gi, cr, cs, r, s, I, x, ct, gj, cu, cv int32
	var cw, gk, cx, gl, cy, cz, cA, gm, aP, cB, ap, cC, cD, J, K, gn int32
	var cE, gp, cF, gq, gr, cG, aQ, aR, L, cH, cI, aS, aT, cJ, gs, cK int32
	var cL, cM, cN, cO, f, g, gt, cP, gu, cQ, gv, cR, gw, cS, gx, gy int32
	var gz, gA, cT, cU, gB, cV, cW, cX, gC, aU, cY, aq, cZ, c0, N, O int32
	var gD, c1, gE, gF, gG, c2, aV, aW, P, c3, c4, aX, aY, c5, gH, c6 int32
	var c7, c8, c9, da, h, i, gI, db, gJ, dc, gK, gL, gM, gN, gO, gP int32
	var dd, de, gQ, df, dg, dh, gR, di, dj, dk, ar, dl, dm, Q, R, gS int32
	var dn, gT, do, gU, gV, dp, aZ, dq, a0, a1, a2, gW, dr, ds, gX, dt int32
	var du, gY, dv, dw, dx, as, dy, dz, S, T, gZ, dA, g0, dB, g1, g2 int32
	var dC, a3, dD, a4, a5, a6, g3, dE, dF, g4, dG, dH, g5, dI, dJ, dK int32
	var at, dL, dM, U, V, g6, dN, g7, g8, g9, dO, a7, dP, a8, a9, ba int32
	var ha, dQ, dR, hb, dS, dT, dU, hc, dV, dW, dX, au, dY, dZ, W, X int32
	var hd, d0, he, d1, hf, hg, d2, bb, d3, bc, bd, be, hh, d4, Y, t int32
	var y, d5, hi, d6, d7, j, u, Z, z, d8, hj, d9, ea, hk, eb, hl int32
	var ec, ed, hm, bf, ee, av, ef, eg, aa, ab, hn, eh, ho, ei, hp, hq int32
	var ej, bg, bh, ac, ek, el, bi, bj, em, hr, en, eo, ep, eq, er, k int32
	var l, hs, es, ht, et, hu, eu, hv, ev, hw, hx, hy, hz, ew, ex, hA int32
	var ey, ez, hB, bk, eA, aw, eB, eC, ad, ae, hC, eD, hD, hE, hF, eE int32
	var bl, bm, af, eF, eG, bn, bo, eH, hG, eI, eJ, eK, eL, eM, n, o int32
	var hH, eN, hI, eO, hJ, hK, hL, hM, hN, hO, eP, eQ, hP, eR, eS, hQ int32
	var eT, eU, eV, ax, eW, eX, ag, ah, hR, eY, hS, eZ, hT, hU, e0, bp int32
	var e1, bq, br, bs, hV, e2, e3, hW, e4, e5, hX, e6, e7, e8, ay, e9 int32
	var fa, ai, aj, hY, fb, hZ, fc, h0, h1, fd, bt, fe, bu, bv, bw, h2 int32
	var ff, fg, h3, fh, fi, h4, fj, fk, fl, az, fm, fn, ak, al, h5, fo int32
	var h6, h7, h8, fp, bx, fq, by, bz, bA, h9, fr, fs, ia, ft, fu, ib int32
	var fv, fw, fx, aA, fy, fz, am, an, ic, fA, id, fB, ie, ig, fC, bB int32
	var fD, bC, bD, bE, ih, fE, A int32
	_, _, _, _, _, _ = fK, fP, fX, f5, gk, hk
	fF = m.G0
	B = fF - 32
	m.G0 = B
	fG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if fH&16 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[11]))
	fK = Fn4103(m, fJ, 16974082, B)
	a = m.M
	A = fI
d:
	m.G0 = B + 32
	return A
t:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if fL&16 == 0 {
		fM = *(*int32)(unsafe.Add(a, uint32(bF+12)))
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = fM
		fN = 0
		fO = *(*int32)(unsafe.Add(a, _consts[11]))
		fP = Fn4103(m, fO, 16859611, B+16)
		a = m.M
		A = fN
		goto d
	}
	bG = 20275416
	if l0 != bG {
		goto u
	}
	fQ = m.G0
	aB = fQ - 16
	m.G0 = aB
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aH != 20225472 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bH {
		D = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 1
	D = l1
e:
	m.G0 = aB + 16
	A = D
	goto d
u:
	if l1 != bG {
		goto w
	}
	fY = m.G0
	aC = fY - 16
	m.G0 = aC
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aJ != 20225472 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		F = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
	F = l0
f:
	m.G0 = aC + 16
	A = F
	goto d
v:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if fR&16 == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bJ&64 != 0 {
		bO = 127
		goto z
	}
	bK = 2
	bL = int32(uint32(bJ)>>(uint(bK)%32)) & 7
	if bL == bK {
		goto A
	}
	bM = 1114111
B:
	if bL == 1 {
		goto C
	}
	bN = bM
D:
	bO = bN
z:
	C = Fn3042(m, bI, bO)
	a = m.M
	if C != 0 {
		goto E
	}
	D = 0
	goto e
y:
	fU = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[11]))
	fX = Fn4103(m, fW, 16783295, aB)
	a = m.M
	D = fV
	goto e
A:
	bM = 65535
	goto B
C:
	bN = 255
	goto D
E:
	bP = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if bP&32 == 0 {
		goto F
	}
	if bP&64 != 0 {
		goto G
	}
	bQ = 28
H:
	bR = C + bQ
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aI&32 == 0 {
		goto J
	}
	if aI&64 != 0 {
		goto K
	}
	bS = 28
L:
	bT = l1 + bS
M:
	bU = int32(uint32(aI)>>2) & 7 * bI
	if bU != 0 {
		goto N
	}
	D = C
	goto e
F:
	fS = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bR = fS
	goto I
G:
	bQ = 20
	goto H
J:
	fT = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bT = fT
	goto M
K:
	bS = 20
	goto L
N:
	base.MemoryCopy(m, bR, bT, bU)
	D = C
	goto e
w:
	b9 = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+b9)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	if c <= d^2147483647 {
		goto O
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, f7, 16803190)
	a = m.M
	A = f6
	goto d
x:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if fZ&16 == 0 {
		goto P
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bX&64 != 0 {
		b2 = 127
		goto Q
	}
	bY = 2
	bZ = int32(uint32(bX)>>(uint(bY)%32)) & 7
	if bZ == bY {
		goto R
	}
	b0 = 1114111
S:
	if bZ == 1 {
		goto T
	}
	b1 = b0
U:
	b2 = b1
Q:
	E = Fn3042(m, bW, b2)
	a = m.M
	if E != 0 {
		goto V
	}
	F = 0
	goto f
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f2
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[11]))
	f5 = Fn4103(m, f4, 16783295, aC)
	a = m.M
	F = f3
	goto f
R:
	b0 = 65535
	goto S
T:
	b1 = 255
	goto U
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if b3&32 == 0 {
		goto W
	}
	if b3&64 != 0 {
		goto X
	}
	b4 = 28
Y:
	b5 = E + b4
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aK&32 == 0 {
		goto aa
	}
	if aK&64 != 0 {
		goto ab
	}
	b6 = 28
ac:
	b7 = l0 + b6
ad:
	b8 = int32(uint32(aK)>>2) & 7 * bW
	if b8 != 0 {
		goto ae
	}
	F = E
	goto f
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	b5 = f0
	goto Z
X:
	b4 = 20
	goto Y
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b7 = f1
	goto ad
ab:
	b6 = 20
	goto ac
ae:
	base.MemoryCopy(m, b5, b7, b8)
	F = E
	goto f
O:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ca&64 != 0 {
		aD = 127
		goto af
	}
	cb = 2
	cc = int32(uint32(ca)>>(uint(cb)%32)) & 7
	if cc == cb {
		goto ag
	}
	cd = 1114111
ah:
	if cc == 1 {
		goto ai
	}
	ce = cd
aj:
	aD = ce
af:
	p = d + c
	cf = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cf&64 != 0 {
		G = aD
		goto ak
	}
	cg = 2
	ch = int32(uint32(cf)>>(uint(cg)%32)) & 7
	if ch == cg {
		goto al
	}
	ci = 1114111
am:
	if ch == 1 {
		goto an
	}
	aL = ci
ao:
	if uint32(aL) < uint32(aD) {
		goto ap
	}
	cj = aL
aq:
	G = cj
ak:
	if p != 0 {
		goto ar
	}
	b = 20275416
c:
	if b != 0 {
		goto as
	}
	A = 0
	goto d
ag:
	cd = 65535
	goto ah
ai:
	ce = 255
	goto aj
al:
	ci = 65535
	goto am
an:
	aL = 255
	goto ao
ap:
	cj = aD
	goto aq
as:
	v = 0
	if c == v {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	w = q & 32
	if w == 0 {
		goto at
	}
	if q&64 != 0 {
		goto au
	}
	cq = 28
av:
	cr = l0 + cq
aw:
	cs = 7
	r = int32(uint32(q)>>2) & cs
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = int32(uint32(s)>>2) & cs
	x = s & 32
	if x == 0 {
		goto ax
	}
	if s&64 != 0 {
		goto ay
	}
	ct = 28
az:
	cu = b + ct
aA:
	if r != I {
		goto aB
	}
	cv = r * c
	if cv == 0 {
		goto h
	}
	cw = r * v
	base.MemoryCopy(m, cu+cw, cr+cw, cv)
h:
	Y = 0
	if d == Y {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	y = t & 32
	if y == 0 {
		goto aC
	}
	if t&64 != 0 {
		goto aD
	}
	d5 = 28
aE:
	d6 = l1 + d5
aF:
	d7 = 7
	j = int32(uint32(t)>>2) & d7
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Z = int32(uint32(u)>>2) & d7
	z = u & 32
	if z == 0 {
		goto aG
	}
	if u&64 != 0 {
		goto aH
	}
	d8 = 28
aI:
	d9 = b + d8
aJ:
	if j != Z {
		goto aK
	}
	ea = j * d
	if ea == 0 {
		goto i
	}
	base.MemoryCopy(m, d9+j*c, d6+j*Y, ea)
i:
	A = b
	goto d
ar:
	if 128 <= uint32(G) {
		goto aL
	}
	ck = 1
	ao = 20
	aE = ck
	aF = 0
	aG = 64
	H = ck
g:
	if -1 < p {
		goto aM
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, f9, 16786371)
	a = m.M
	b = f8
	goto c
aN:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gh, 16786321)
	a = m.M
	b = gg
	goto c
aL:
	aM = 28
	if !(256 <= uint32(G)) {
		cl = 1
		cm = 0
		ao = aM
		aE = cl
		aF = cm
		aG = cm
		H = cl
		goto g
	}
	if !(65536 <= uint32(G)) {
		cn = 0
		ao = aM
		aE = cn
		aF = 1
		aG = cn
		H = 2
		goto g
	}
	if 1114112 <= uint32(G) {
		goto aN
	}
	aN = 0
	ao = aM
	aE = aN
	aF = aN
	aG = aN
	H = 4
	goto g
aM:
	if !(uint32(p) < uint32(int32(uint32(ao^2147483647)>>(uint(base.I32_ctz(H))%32)))) {
		ga = Fn4137(m)
		a = m.M
		b = ga
		goto c
	}
	e = Fn2372(m, ao+H*(p+1))
	a = m.M
	if e == 0 {
		gb = Fn4137(m)
		a = m.M
		b = gb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	co = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < co {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = co + 1
aO:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	cp = e + 16
	gc = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = gc&-256 | H<<2 | aG | 32
	if !(127 < uint32(G)) {
		gd = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+p))) = uint8(gd)
		b = e
		goto c
	}
	aO = e + 28
	if aE != 0 {
		ge = 0
		*(*uint8)(unsafe.Add(a, uint32(aO+p))) = uint8(ge)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if aF != 0 {
		gf = 0
		*(*uint16)(unsafe.Add(a, uint32(aO+p<<1))) = uint16(gf)
		b = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO+p<<2))) = 0
	b = e
	goto c
a:
	goto h
at:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cr = gi
	goto aw
au:
	cq = 20
	goto av
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cu = gj
	goto aA
ay:
	ct = 20
	goto az
aB:
	gk = base.B2i32(r != 1)
	if r != 1 {
		goto j
	}
	if I != 2 {
		goto j
	}
	if x == 0 {
		goto aP
	}
	if s&64 != 0 {
		goto aQ
	}
	cx = 28
aR:
	cy = b + cx
aS:
	cz = 0
	if w == cz {
		goto aT
	}
	if q&64 != 0 {
		goto aU
	}
	cA = 28
aV:
	aP = l0 + cA
aW:
	cB = cy + cz
	ap = aP + v
	cC = ap + c
	cD = ap + c&-4
	if uint32(cD) <= uint32(ap) {
		aR = cB
		L = ap
		goto aX
	}
	J = cB
	K = ap
aY:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(gn)
	cE = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	*(*uint16)(unsafe.Add(a, uint32(J+cE))) = uint16(gp)
	cF = 4
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(K+cE))))
	*(*uint16)(unsafe.Add(a, uint32(J+cF))) = uint16(gq)
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	*(*uint16)(unsafe.Add(a, uint32(J+6))) = uint16(gr)
	cG = J + 8
	aQ = K + cF
	if uint32(aQ) < uint32(cD) {
		J = cG
		K = aQ
		goto aY
	}
	aR = cG
	L = aQ
aX:
	if uint32(cC) <= uint32(L) {
		goto a
	}
	cH = c + v + aP
	cI = (cH - L) & 7
	if cI != 0 {
		goto aZ
	}
	cN = L
	cO = aR
a0:
	if 4294967288 < uint32(L-cH) {
		goto a
	}
	f = cN
	g = cO
a1:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gt)
	cP = 2
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+cP))) = uint16(gu)
	cQ = 4
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(f+cP))))
	*(*uint16)(unsafe.Add(a, uint32(g+cQ))) = uint16(gv)
	cR = 6
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+cR))) = uint16(gw)
	cS = 8
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(f+cQ))))
	*(*uint16)(unsafe.Add(a, uint32(g+cS))) = uint16(gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(f+cR))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(gz)
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(gA)
	cT = f + cS
	if uint32(cT) < uint32(cC) {
		f = cT
		g = g + 16
		goto a1
	}
	goto a
j:
	if r != 1 {
		goto k
	}
	if I != 4 {
		goto k
	}
	if x == 0 {
		goto a2
	}
	if s&64 != 0 {
		goto a3
	}
	cU = 28
a4:
	cV = b + cU
a5:
	cW = 0
	if w == cW {
		goto a6
	}
	if q&64 != 0 {
		goto a7
	}
	cX = 28
a8:
	aU = l0 + cX
a9:
	cY = cV + cW
	aq = aU + v
	cZ = aq + c
	c0 = aq + c&-4
	if uint32(c0) <= uint32(aq) {
		aW = cY
		P = aq
		goto ba
	}
	N = cY
	O = aq
bb:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	c1 = 4
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	*(*int32)(unsafe.Add(a, uint32(N+c1))) = gE
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = gF
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gG
	c2 = N + 16
	aV = O + c1
	if uint32(aV) < uint32(c0) {
		N = c2
		O = aV
		goto bb
	}
	aW = c2
	P = aV
ba:
	if uint32(cZ) <= uint32(P) {
		goto a
	}
	c3 = c + v + aU
	c4 = (c3 - P) & 7
	if c4 != 0 {
		goto bc
	}
	c9 = P
	da = aW
bd:
	if 4294967288 < uint32(P-c3) {
		goto a
	}
	h = c9
	i = da
be:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(i))) = gI
	db = 4
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(i+db))) = gJ
	dc = 8
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(i+dc))) = gK
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = gL
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(h+db))))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = gM
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = gN
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = gO
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = gP
	dd = h + dc
	if uint32(dd) < uint32(cZ) {
		h = dd
		i = i + 32
		goto be
	}
	goto a
aP:
	gl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cy = gl
	goto aS
aQ:
	cx = 20
	goto aR
aT:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aP = gm
	goto aW
aU:
	cA = 20
	goto aV
aZ:
	aS = L
	aT = aR
	cJ = cI
bf:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(gs)
	cK = aT + 2
	cL = aS + 1
	cM = cJ + -1
	if cM != 0 {
		aS = cL
		aT = cK
		cJ = cM
		goto bf
	}
	cN = cL
	cO = cK
	goto a0
k:
	if r != 2 {
		goto l
	}
	if I != 4 {
		goto l
	}
	if x == 0 {
		goto bg
	}
	if s&64 != 0 {
		goto bh
	}
	de = 28
bi:
	df = b + de
bj:
	dg = 0
	if w == dg {
		goto bk
	}
	if q&64 != 0 {
		goto bl
	}
	dh = 28
bm:
	di = l0 + dh
bn:
	dj = df + dg
	dk = 1
	ar = di + 0
	dl = ar + c<<(uint(dk)%32)
	dm = ar + c&2147483644<<(uint(dk)%32)
	if uint32(dm) <= uint32(ar) {
		dq = dj
		a0 = ar
		goto bo
	}
	Q = dj
	R = ar
bp:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(Q))) = gS
	dn = 4
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(R+2))))
	*(*int32)(unsafe.Add(a, uint32(Q+dn))) = gT
	do = 8
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(R+dn))))
	*(*int32)(unsafe.Add(a, uint32(Q+do))) = gU
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(R+6))))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = gV
	dp = Q + 16
	aZ = R + do
	if uint32(aZ) < uint32(dm) {
		Q = dp
		R = aZ
		goto bp
	}
	dq = dp
	a0 = aZ
bo:
	if uint32(dl) <= uint32(a0) {
		goto a
	}
	a1 = dq
	a2 = a0
bq:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = gW
	dr = a2 + 2
	if uint32(dr) < uint32(dl) {
		a1 = a1 + 4
		a2 = dr
		goto bq
	}
	goto a
a2:
	gB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cV = gB
	goto a5
a3:
	cU = 20
	goto a4
a6:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aU = gC
	goto a9
a7:
	cX = 20
	goto a8
bc:
	aX = P
	aY = aW
	c5 = c4
br:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*int32)(unsafe.Add(a, uint32(aY))) = gH
	c6 = aY + 4
	c7 = aX + 1
	c8 = c5 + -1
	if c8 != 0 {
		aX = c7
		aY = c6
		c5 = c8
		goto br
	}
	c9 = c7
	da = c6
	goto bd
l:
	if r != 2 {
		goto m
	}
	if I != 1 {
		goto m
	}
	if x == 0 {
		goto bs
	}
	if s&64 != 0 {
		goto bt
	}
	ds = 28
bu:
	dt = b + ds
bv:
	if w == 0 {
		goto bw
	}
	if q&64 != 0 {
		goto bx
	}
	du = 28
by:
	dv = l0 + du
bz:
	dw = dt + v
	dx = 1
	as = dv + 0
	dy = as + c<<(uint(dx)%32)
	dz = as + c&2147483644<<(uint(dx)%32)
	if uint32(dz) <= uint32(as) {
		dD = dw
		a4 = as
		goto bA
	}
	S = dw
	T = as
bB:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(gZ)
	dA = 2
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+dA))))
	*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(g0)
	dB = 4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+dB))))
	*(*uint8)(unsafe.Add(a, uint32(S+dA))) = uint8(g1)
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(g2)
	dC = S + dB
	a3 = T + 8
	if uint32(a3) < uint32(dz) {
		S = dC
		T = a3
		goto bB
	}
	dD = dC
	a4 = a3
bA:
	if uint32(dy) <= uint32(a4) {
		goto a
	}
	a5 = dD
	a6 = a4
bC:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(g3)
	dE = a6 + 2
	if uint32(dE) < uint32(dy) {
		a5 = a5 + 1
		a6 = dE
		goto bC
	}
	goto a
bg:
	gQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	df = gQ
	goto bj
bh:
	de = 20
	goto bi
bk:
	gR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	di = gR
	goto bn
bl:
	dh = 20
	goto bm
m:
	if r != 4 {
		goto n
	}
	if I != 1 {
		goto n
	}
	if x == 0 {
		goto bD
	}
	if s&64 != 0 {
		goto bE
	}
	dF = 28
bF:
	dG = b + dF
bG:
	if w == 0 {
		goto bH
	}
	if q&64 != 0 {
		goto bI
	}
	dH = 28
bJ:
	dI = l0 + dH
bK:
	dJ = dG + v
	dK = 2
	at = dI + 0
	dL = at + c<<(uint(dK)%32)
	dM = at + c&1073741820<<(uint(dK)%32)
	if uint32(dM) <= uint32(at) {
		dP = dJ
		a8 = at
		goto bL
	}
	U = dJ
	V = at
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(g6)
	dN = 4
	g7 = *(*int32)(unsafe.Add(a, uint32(V+dN)))
	*(*uint8)(unsafe.Add(a, uint32(U+1))) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	*(*uint8)(unsafe.Add(a, uint32(U+2))) = uint8(g8)
	g9 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*uint8)(unsafe.Add(a, uint32(U+3))) = uint8(g9)
	dO = U + dN
	a7 = V + 16
	if uint32(a7) < uint32(dM) {
		U = dO
		V = a7
		goto bM
	}
	dP = dO
	a8 = a7
bL:
	if uint32(dL) <= uint32(a8) {
		goto a
	}
	a9 = dP
	ba = a8
bN:
	ha = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ha)
	dQ = ba + 4
	if uint32(dQ) < uint32(dL) {
		a9 = a9 + 1
		ba = dQ
		goto bN
	}
	goto a
bs:
	gX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dt = gX
	goto bv
bt:
	ds = 20
	goto bu
bw:
	gY = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dv = gY
	goto bz
bx:
	du = 20
	goto by
n:
	if x == 0 {
		goto bO
	}
	if s&64 != 0 {
		goto bP
	}
	dR = 28
bQ:
	dS = b + dR
bR:
	dT = 0
	if w == dT {
		goto bS
	}
	if q&64 != 0 {
		goto bT
	}
	dU = 28
bU:
	dV = l0 + dU
bV:
	dW = dS + dT
	dX = 2
	au = dV + 0
	dY = au + c<<(uint(dX)%32)
	dZ = au + c&1073741820<<(uint(dX)%32)
	if uint32(dZ) <= uint32(au) {
		d3 = dW
		bc = au
		goto bW
	}
	W = dW
	X = au
bX:
	hd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(hd)
	d0 = 4
	he = *(*int32)(unsafe.Add(a, uint32(X+d0)))
	*(*uint16)(unsafe.Add(a, uint32(W+2))) = uint16(he)
	d1 = 8
	hf = *(*int32)(unsafe.Add(a, uint32(X+d1)))
	*(*uint16)(unsafe.Add(a, uint32(W+d0))) = uint16(hf)
	hg = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*uint16)(unsafe.Add(a, uint32(W+6))) = uint16(hg)
	d2 = W + d1
	bb = X + 16
	if uint32(bb) < uint32(dZ) {
		W = d2
		X = bb
		goto bX
	}
	d3 = d2
	bc = bb
bW:
	if uint32(dY) <= uint32(bc) {
		goto a
	}
	bd = d3
	be = bc
bY:
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(hh)
	d4 = be + 4
	if uint32(d4) < uint32(dY) {
		bd = bd + 2
		be = d4
		goto bY
	}
	goto a
bD:
	g4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dG = g4
	goto bG
bE:
	dF = 20
	goto bF
bH:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dI = g5
	goto bK
bI:
	dH = 20
	goto bJ
bO:
	hb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dS = hb
	goto bR
bP:
	dR = 20
	goto bQ
bS:
	hc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dV = hc
	goto bV
bT:
	dU = 20
	goto bU
b:
	goto i
aC:
	hi = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d6 = hi
	goto aF
aD:
	d5 = 20
	goto aE
aG:
	hj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d9 = hj
	goto aJ
aH:
	d8 = 20
	goto aI
aK:
	hk = base.B2i32(j != 1)
	if j != 1 {
		goto o
	}
	if Z != 2 {
		goto o
	}
	if z == 0 {
		goto bZ
	}
	if u&64 != 0 {
		goto b0
	}
	eb = 28
b1:
	ec = b + eb
b2:
	if y == 0 {
		goto b3
	}
	if t&64 != 0 {
		goto b4
	}
	ed = 28
b5:
	bf = l1 + ed
b6:
	ee = ec + c<<1
	av = bf + Y
	ef = av + d
	eg = av + d&-4
	if uint32(eg) <= uint32(av) {
		bh = ee
		ac = av
		goto b7
	}
	aa = ee
	ab = av
b8:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(hn)
	eh = 2
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	*(*uint16)(unsafe.Add(a, uint32(aa+eh))) = uint16(ho)
	ei = 4
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ab+eh))))
	*(*uint16)(unsafe.Add(a, uint32(aa+ei))) = uint16(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	*(*uint16)(unsafe.Add(a, uint32(aa+6))) = uint16(hq)
	ej = aa + 8
	bg = ab + ei
	if uint32(bg) < uint32(eg) {
		aa = ej
		ab = bg
		goto b8
	}
	bh = ej
	ac = bg
b7:
	if uint32(ef) <= uint32(ac) {
		goto b
	}
	ek = d + Y + bf
	el = (ek - ac) & 7
	if el != 0 {
		goto b9
	}
	eq = ac
	er = bh
ca:
	if 4294967288 < uint32(ac-ek) {
		goto b
	}
	k = eq
	l = er
cb:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(hs)
	es = 2
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	*(*uint16)(unsafe.Add(a, uint32(l+es))) = uint16(ht)
	et = 4
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(k+es))))
	*(*uint16)(unsafe.Add(a, uint32(l+et))) = uint16(hu)
	eu = 6
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	*(*uint16)(unsafe.Add(a, uint32(l+eu))) = uint16(hv)
	ev = 8
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(k+et))))
	*(*uint16)(unsafe.Add(a, uint32(l+ev))) = uint16(hw)
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(hx)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(k+eu))))
	*(*uint16)(unsafe.Add(a, uint32(l+12))) = uint16(hy)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+14))) = uint16(hz)
	ew = k + ev
	if uint32(ew) < uint32(ef) {
		k = ew
		l = l + 16
		goto cb
	}
	goto b
o:
	if j != 1 {
		goto p
	}
	if Z != 4 {
		goto p
	}
	if z == 0 {
		goto cc
	}
	if u&64 != 0 {
		goto cd
	}
	ex = 28
ce:
	ey = b + ex
cf:
	if y == 0 {
		goto cg
	}
	if t&64 != 0 {
		goto ch
	}
	ez = 28
ci:
	bk = l1 + ez
cj:
	eA = ey + c<<2
	aw = bk + Y
	eB = aw + d
	eC = aw + d&-4
	if uint32(eC) <= uint32(aw) {
		bm = eA
		af = aw
		goto ck
	}
	ad = eA
	ae = aw
cl:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC
	eD = 4
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+1))))
	*(*int32)(unsafe.Add(a, uint32(ad+eD))) = hD
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ae+2))))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+3))))
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = hF
	eE = ad + 16
	bl = ae + eD
	if uint32(bl) < uint32(eC) {
		ad = eE
		ae = bl
		goto cl
	}
	bm = eE
	af = bl
ck:
	if uint32(eB) <= uint32(af) {
		goto b
	}
	eF = d + Y + bk
	eG = (eF - af) & 7
	if eG != 0 {
		goto cm
	}
	eL = af
	eM = bm
cn:
	if 4294967288 < uint32(af-eF) {
		goto b
	}
	n = eL
	o = eM
co:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(o))) = hH
	eN = 4
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	*(*int32)(unsafe.Add(a, uint32(o+eN))) = hI
	eO = 8
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	*(*int32)(unsafe.Add(a, uint32(o+eO))) = hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(n+eN))))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = hL
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	*(*int32)(unsafe.Add(a, uint32(o+24))) = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	*(*int32)(unsafe.Add(a, uint32(o+28))) = hO
	eP = n + eO
	if uint32(eP) < uint32(eB) {
		n = eP
		o = o + 32
		goto co
	}
	goto b
bZ:
	hl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ec = hl
	goto b2
b0:
	eb = 20
	goto b1
b3:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bf = hm
	goto b6
b4:
	ed = 20
	goto b5
b9:
	bi = ac
	bj = bh
	em = el
cp:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hr)
	en = bj + 2
	eo = bi + 1
	ep = em + -1
	if ep != 0 {
		bi = eo
		bj = en
		em = ep
		goto cp
	}
	eq = eo
	er = en
	goto ca
p:
	if j != 2 {
		goto q
	}
	if Z != 4 {
		goto q
	}
	if z == 0 {
		goto cq
	}
	if u&64 != 0 {
		goto cr
	}
	eQ = 28
cs:
	eR = b + eQ
ct:
	if y == 0 {
		goto cu
	}
	if t&64 != 0 {
		goto cv
	}
	eS = 28
cw:
	eT = l1 + eS
cx:
	eU = eR + c<<2
	eV = 1
	ax = eT + 0
	eW = ax + d<<(uint(eV)%32)
	eX = ax + d&2147483644<<(uint(eV)%32)
	if uint32(eX) <= uint32(ax) {
		e1 = eU
		bq = ax
		goto cy
	}
	ag = eU
	ah = ax
cz:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*int32)(unsafe.Add(a, uint32(ag))) = hR
	eY = 4
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(ah+2))))
	*(*int32)(unsafe.Add(a, uint32(ag+eY))) = hS
	eZ = 8
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(ah+eY))))
	*(*int32)(unsafe.Add(a, uint32(ag+eZ))) = hT
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(ah+6))))
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = hU
	e0 = ag + 16
	bp = ah + eZ
	if uint32(bp) < uint32(eX) {
		ag = e0
		ah = bp
		goto cz
	}
	e1 = e0
	bq = bp
cy:
	if uint32(eW) <= uint32(bq) {
		goto b
	}
	br = e1
	bs = bq
cA:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	*(*int32)(unsafe.Add(a, uint32(br))) = hV
	e2 = bs + 2
	if uint32(e2) < uint32(eW) {
		br = br + 4
		bs = e2
		goto cA
	}
	goto b
cc:
	hA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ey = hA
	goto cf
cd:
	ex = 20
	goto ce
cg:
	hB = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bk = hB
	goto cj
ch:
	ez = 20
	goto ci
cm:
	bn = af
	bo = bm
	eH = eG
cB:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(bo))) = hG
	eI = bo + 4
	eJ = bn + 1
	eK = eH + -1
	if eK != 0 {
		bn = eJ
		bo = eI
		eH = eK
		goto cB
	}
	eL = eJ
	eM = eI
	goto cn
q:
	if j != 2 {
		goto r
	}
	if Z != 1 {
		goto r
	}
	if z == 0 {
		goto cC
	}
	if u&64 != 0 {
		goto cD
	}
	e3 = 28
cE:
	e4 = b + e3
cF:
	if y == 0 {
		goto cG
	}
	if t&64 != 0 {
		goto cH
	}
	e5 = 28
cI:
	e6 = l1 + e5
cJ:
	e7 = e4 + c
	e8 = 1
	ay = e6 + 0
	e9 = ay + d<<(uint(e8)%32)
	fa = ay + d&2147483644<<(uint(e8)%32)
	if uint32(fa) <= uint32(ay) {
		fe = e7
		bu = ay
		goto cK
	}
	ai = e7
	aj = ay
cL:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hY)
	fb = 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+fb))))
	*(*uint8)(unsafe.Add(a, uint32(ai+1))) = uint8(hZ)
	fc = 4
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+fc))))
	*(*uint8)(unsafe.Add(a, uint32(ai+fb))) = uint8(h0)
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+6))))
	*(*uint8)(unsafe.Add(a, uint32(ai+3))) = uint8(h1)
	fd = ai + fc
	bt = aj + 8
	if uint32(bt) < uint32(fa) {
		ai = fd
		aj = bt
		goto cL
	}
	fe = fd
	bu = bt
cK:
	if uint32(e9) <= uint32(bu) {
		goto b
	}
	bv = fe
	bw = bu
cM:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(h2)
	ff = bw + 2
	if uint32(ff) < uint32(e9) {
		bv = bv + 1
		bw = ff
		goto cM
	}
	goto b
cq:
	hP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eR = hP
	goto ct
cr:
	eQ = 20
	goto cs
cu:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eT = hQ
	goto cx
cv:
	eS = 20
	goto cw
r:
	if j != 4 {
		goto s
	}
	if Z != 1 {
		goto s
	}
	if z == 0 {
		goto cN
	}
	if u&64 != 0 {
		goto cO
	}
	fg = 28
cP:
	fh = b + fg
cQ:
	if y == 0 {
		goto cR
	}
	if t&64 != 0 {
		goto cS
	}
	fi = 28
cT:
	fj = l1 + fi
cU:
	fk = fh + c
	fl = 2
	az = fj + 0
	fm = az + d<<(uint(fl)%32)
	fn = az + d&1073741820<<(uint(fl)%32)
	if uint32(fn) <= uint32(az) {
		fq = fk
		by = az
		goto cV
	}
	ak = fk
	al = az
cW:
	h5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(h5)
	fo = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(al+fo)))
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(h6)
	h7 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*uint8)(unsafe.Add(a, uint32(ak+3))) = uint8(h8)
	fp = ak + fo
	bx = al + 16
	if uint32(bx) < uint32(fn) {
		ak = fp
		al = bx
		goto cW
	}
	fq = fp
	by = bx
cV:
	if uint32(fm) <= uint32(by) {
		goto b
	}
	bz = fq
	bA = by
cX:
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(h9)
	fr = bA + 4
	if uint32(fr) < uint32(fm) {
		bz = bz + 1
		bA = fr
		goto cX
	}
	goto b
cC:
	hW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e4 = hW
	goto cF
cD:
	e3 = 20
	goto cE
cG:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	e6 = hX
	goto cJ
cH:
	e5 = 20
	goto cI
s:
	if z == 0 {
		goto cY
	}
	if u&64 != 0 {
		goto cZ
	}
	fs = 28
c0:
	ft = b + fs
c1:
	if y == 0 {
		goto c2
	}
	if t&64 != 0 {
		goto c3
	}
	fu = 28
c4:
	fv = l1 + fu
c5:
	fw = ft + c<<1
	fx = 2
	aA = fv + 0
	fy = aA + d<<(uint(fx)%32)
	fz = aA + d&1073741820<<(uint(fx)%32)
	if uint32(fz) <= uint32(aA) {
		fD = fw
		bC = aA
		goto c6
	}
	am = fw
	an = aA
c7:
	ic = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(ic)
	fA = 4
	id = *(*int32)(unsafe.Add(a, uint32(an+fA)))
	*(*uint16)(unsafe.Add(a, uint32(am+2))) = uint16(id)
	fB = 8
	ie = *(*int32)(unsafe.Add(a, uint32(an+fB)))
	*(*uint16)(unsafe.Add(a, uint32(am+fA))) = uint16(ie)
	ig = *(*int32)(unsafe.Add(a, uint32(an+12)))
	*(*uint16)(unsafe.Add(a, uint32(am+6))) = uint16(ig)
	fC = am + fB
	bB = an + 16
	if uint32(bB) < uint32(fz) {
		am = fC
		an = bB
		goto c7
	}
	fD = fC
	bC = bB
c6:
	if uint32(fy) <= uint32(bC) {
		goto b
	}
	bD = fD
	bE = bC
c8:
	ih = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(ih)
	fE = bE + 4
	if uint32(fE) < uint32(fy) {
		bD = bD + 2
		bE = fE
		goto c8
	}
	goto b
cN:
	h3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fh = h3
	goto cQ
cO:
	fg = 20
	goto cP
cR:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fj = h4
	goto cU
cS:
	fi = 20
	goto cT
cY:
	ia = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ft = ia
	goto c1
cZ:
	fs = 20
	goto c0
c2:
	ib = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fv = ib
	goto c5
c3:
	fu = 20
	goto c4
}
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aJ, d, L, f, c, aK, aL, aM, b, aN, aO, N, aP, O, P, t int32
	var u, Q, aQ, R, v, S, T, aR, U, w, V, W, aS, X, i, aT int32
	var g, j, Y, aU, Z, x, y, aa, aV, ab, z, A, ac, aW, ad, k int32
	var l, ae, aX, e, aY, af, aZ, a0, ag, a1, B, a2, a3, ah, ai, C int32
	var a4, h, aj, ak, al, n, am, an, ao, ap, D, aq, ar, E, F, as int32
	var a5, at, au, av, G, o, aw, p, q, ax, ay, H, az, aA, I, aB int32
	var aC, r, aD, J, aE, aF, K, aG, s, aH, aI int32
	var a6, a7 int64
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	if 1 <= l2 {
		goto k
	}
	aI = 0
l:
	m.G0 = d + 16
	return aI
k:
	L = 0
	f = L
	c = L
m:
	switch l0 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
	b = aM
f:
	if 1114111 < uint32(b) {
		N = 0
		goto p
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[62]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<8|b&127<<1)+uint32(_consts[63]))))
	N = aO
p:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[64]))))
	if int32(uint32(aP)>>7)&1 == 0 {
		goto q
	}
	O = d + 4
	if b != 931 {
		goto r
	}
	P = -1
	t = c + P
	switch l0 + P {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if t < 0 {
		goto a
	}
	w = c<<2 + l1 + -4
	V = c
u:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = Fn3034(m, W)
	a = m.M
	if aS == 0 {
		i = W
		goto d
	}
	X = V + -1
	if X < 1 {
		goto a
	}
	w = w + -4
	V = X
	goto u
v:
	aI = s
	goto l
o:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	b = aL
	goto f
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	b = aK
	goto f
e:
	aH = c + 1
	if aH != l2 {
		f = s
		c = aH
		goto m
	}
	goto v
g:
	if o == 1 {
		J = f
		aE = 0
		goto w
	}
	aw = 0
	p = l3 + f<<2
	q = d + 4
	ax = aw
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(H) < uint32(ay) {
		goto y
	}
	az = H
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(I) < uint32(aA) {
		goto A
	}
	aB = I
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aB
	*(*int32)(unsafe.Add(a, uint32(p+4))) = I
	aC = 8
	r = ax + -2
	if aw-o&-2 != r {
		p = p + aC
		q = q + aC
		ax = r
		goto x
	}
	aD = f - r
	if o&1 == 0 {
		s = aD
		goto e
	}
	J = aD
	aE = 0 - r
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = *(*int32)(unsafe.Add(a, uint32(d+4+aE<<2)))
	if uint32(K) < uint32(aF) {
		goto C
	}
	aG = K
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aG
	*(*int32)(unsafe.Add(a, uint32(l3+J<<2))) = K
	s = J + 1
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	o = 1
	goto g
h:
	if 1 <= G {
		o = G
		goto g
	}
	s = f
	goto e
q:
	if 1114111 < uint32(b) {
		ag = 0
		goto F
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[62]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<8|b&127<<1)+uint32(_consts[63]))))
	ag = a0
F:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[64]))))
	if int32(uint32(a1)>>3)&1 == 0 {
		goto E
	}
	B = d + 4
	if 1114111 < uint32(b) {
		ah = 0
		goto G
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[62]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<8|b&127<<1)+uint32(_consts[63]))))
	ah = a3
G:
	ai = ah << 4
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[66]))))
	if a4&64 == 0 {
		goto H
	}
	h = C >> 24
	if h < 1 {
		goto i
	}
	aj = h & 3
	ak = C & 65535 << 2
	if uint32(h) < 4 {
		aq = 0
		goto I
	}
	al = 0
	n = al
	am = al
J:
	an = B + n
	ao = ak + 17144256 + n
	a6 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = a6
	ap = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(ao+ap)))
	*(*int64)(unsafe.Add(a, uint32(an+ap))) = a7
	D = am + 4
	if h&2147483644 != D {
		n = n + 16
		am = D
		goto J
	}
	if aj == 0 {
		goto i
	}
	aq = D
I:
	ar = aq << 2
	E = ar + ak + 17144256
	F = B + ar
	as = aj
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	at = 4
	au = as + -1
	if au != 0 {
		E = E + at
		F = F + at
		as = au
		goto K
	}
i:
	av = h
L:
	G = av
	goto h
j:
	G = af
	goto h
r:
	aY = Fn3029(m, b, O)
	a = m.M
	af = aY
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	af = 1
	goto j
a:
	e = 963
	goto b
d:
	aT = Fn3033(m, i)
	a = m.M
	if aT == 0 {
		goto a
	}
	g = c + 1
	if l2 <= g {
		k = i
		l = g
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	z = c<<2 + l1 + 4
	A = g
O:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = Fn3034(m, ac)
	a = m.M
	if aW == 0 {
		k = ac
		l = A
		goto c
	}
	ad = A + 1
	if l2 == ad {
		e = 962
		goto b
	}
	z = z + 4
	A = ad
	goto O
P:
	v = c<<1 + l1 + -2
	S = c
Q:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	aR = Fn3034(m, T)
	a = m.M
	if aR == 0 {
		i = T
		goto d
	}
	U = S + -1
	if U < 1 {
		goto a
	}
	v = v + -2
	S = U
	goto Q
R:
	u = c
S:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+u))))
	aQ = Fn3034(m, Q)
	a = m.M
	if aQ == 0 {
		i = Q
		goto d
	}
	R = u + -1
	if R < 1 {
		goto a
	}
	u = R
	goto S
s:
	if t < 0 {
		goto a
	}
	goto R
t:
	if t < 0 {
		goto a
	}
	goto P
c:
	ae = 962
	if l == l2 {
		e = ae
		goto b
	}
	aX = Fn3033(m, k)
	a = m.M
	if aX == 0 {
		e = ae
		goto b
	}
	goto a
N:
	x = c<<1 + l1 + 2
	y = g
T:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aV = Fn3034(m, aa)
	a = m.M
	if aV == 0 {
		k = aa
		l = y
		goto c
	}
	ab = y + 1
	if l2 != ab {
		x = x + 2
		y = ab
		goto T
	}
	e = 962
	goto b
M:
	j = g
U:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	aU = Fn3034(m, Y)
	a = m.M
	if aU == 0 {
		k = Y
		l = j
		goto c
	}
	Z = j + 1
	if l2 != Z {
		j = Z
		goto U
	}
	e = 962
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(B))) = C + b
	av = 1
	goto L
y:
	az = ay
	goto z
A:
	aB = aA
	goto B
C:
	aG = aF
	goto D
}
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, Q, b, i, R, g, d, p, q, r, s, S, t, u, T, v int32
	var w, U, j, V, W, k, e, x, y, z, A, X, B, C, Y, D int32
	var E, Z, l, aa, ab, n, ac, h, F, G, H, I, J, K, o, L int32
	var N, ad, ae, af, ag, ah, ai, O, aj, ak, al, am, an, P, c int32
	_, _ = ah, am
	f = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if uint32(l2+-1) < 3 {
		goto m
	}
	R = Fn4245(m, 16898715, l2, 1, 3)
	a = m.M
	if R == 0 {
		c = f
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		h = i
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = b + 28
	if d == 20198636 {
		j = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if r != 20189268 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(s) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = S * (t - s&3)
	k = t
f:
	if k == 0 {
		c = f
		goto a
	}
	if l2 == 2 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = b + 24
	if e == 20198636 {
		l = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if z != 20189268 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(A) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X * (B - A&3)
	n = B
h:
	if n == 0 {
		c = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = ac
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&67108864 == 0 {
		goto n
	}
	I = 20150632
	J = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if J < 1 {
		c = I
		goto a
	}
	K = J
	o = g + 16
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if ad&16 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4103(m, ag, 16855182, b+16)
	a = m.M
	c = af
a:
	m.G0 = b + 32
	return c
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, q, W, 16943332)
	a = m.M
	k = V
	goto f
b:
	k = j
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if u == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if T == 0 {
		goto i
	}
	v = Fn505(m, d, 0)
	a = m.M
	if v != -1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if U != 0 {
		j = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	j = 1
	goto b
k:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, y, ab, 16943332)
	a = m.M
	n = aa
	goto h
c:
	n = l
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if Y == 0 {
		goto k
	}
	D = Fn505(m, e, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Z != 0 {
		l = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	l = 1
	goto c
n:
	if H&268435456 != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = Fn4103(m, al, 16855290, b)
	a = m.M
	c = ak
	goto a
r:
	c = 20150616
	goto a
p:
	ai = Fn3161(m, l0, L, F, h, -1)
	a = m.M
	if ai != 0 {
		goto r
	}
	O = K + -1
	if O == 0 {
		c = I
		goto a
	}
	K = O
	o = o + 4
	goto o
q:
	an = Fn3161(m, l0, g, F, h, -1)
	a = m.M
	if an != 0 {
		goto s
	}
	P = 20150632
t:
	c = P
	goto a
s:
	P = 20150616
	goto t
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, Q, b, i, R, g, d, p, q, r, s, S, t, u, T, v int32
	var w, U, j, V, W, k, e, x, y, z, A, X, B, C, Y, D int32
	var E, Z, l, aa, ab, n, ac, h, F, G, H, I, J, K, o, L int32
	var N, ad, ae, af, ag, ah, ai, O, aj, ak, al, am, an, P, c int32
	_, _ = ah, am
	f = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if uint32(l2+-1) < 3 {
		goto m
	}
	R = Fn4245(m, 16898726, l2, 1, 3)
	a = m.M
	if R == 0 {
		c = f
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		h = i
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = b + 28
	if d == 20198636 {
		j = 1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if r != 20189268 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(s) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = S * (t - s&3)
	k = t
f:
	if k == 0 {
		c = f
		goto a
	}
	if l2 == 2 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = b + 24
	if e == 20198636 {
		l = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if z != 20189268 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(A) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X * (B - A&3)
	n = B
h:
	if n == 0 {
		c = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = ac
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&67108864 == 0 {
		goto n
	}
	I = 20150632
	J = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if J < 1 {
		c = I
		goto a
	}
	K = J
	o = g + 16
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if ad&16 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn4103(m, ag, 16855237, b+16)
	a = m.M
	c = af
a:
	m.G0 = b + 32
	return c
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, q, W, 16943332)
	a = m.M
	k = V
	goto f
b:
	k = j
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if u == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if T == 0 {
		goto i
	}
	v = Fn505(m, d, 0)
	a = m.M
	if v != -1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if w == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if U != 0 {
		j = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	j = 1
	goto b
k:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, y, ab, 16943332)
	a = m.M
	n = aa
	goto h
c:
	n = l
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if Y == 0 {
		goto k
	}
	D = Fn505(m, e, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Z != 0 {
		l = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	l = 1
	goto c
n:
	if H&268435456 != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = Fn4103(m, al, 16855353, b)
	a = m.M
	c = ak
	goto a
r:
	c = 20150616
	goto a
p:
	ai = Fn3161(m, l0, L, F, h, 1)
	a = m.M
	if ai != 0 {
		goto r
	}
	O = K + -1
	if O == 0 {
		c = I
		goto a
	}
	K = O
	o = o + 4
	goto o
q:
	an = Fn3161(m, l0, g, F, h, 1)
	a = m.M
	if an != 0 {
		goto s
	}
	P = 20150632
t:
	c = P
	goto a
s:
	P = 20150616
	goto t
}
func Fn3291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, p, u, K, f, v, r, w, x, e, k, y, g, L, z, s int32
	var A, c, N, l, B, h, C, D, O, P, Q, b, R, E, n, F int32
	var i, G, t, H, d, o, I, j, S, J int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q&32 == 0 {
		goto q
	}
	if q&64 != 0 {
		goto r
	}
	u = 28
s:
	f = l0 + u
t:
	v = int32(uint32(q)>>2) & 7
	switch p {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if 1 <= p {
		goto v
	}
	return 20150616
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = K
	goto t
r:
	u = 20
	goto s
a:
	return 20150632
w:
	t = f
	H = p
x:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(d) < 128 {
		goto y
	}
	o = 1
	if 5759 < d {
		goto z
	}
	I = d + -9
	if 23 < uint32(I) {
		goto j
	}
	if int32(1)<<(uint(I)%32)&16252959 == 0 {
		goto j
	}
	j = o
b:
	if j != 0 {
		goto k
	}
	goto a
u:
	switch v + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	b = Q
l:
	if 127 < uint32(b) {
		goto C
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))))
	if R != 0 {
		goto D
	}
	E = 20150632
E:
	return E
v:
	switch v + -1 {
	case 0:
		goto F
	case 1:
		goto w
	default:
	}
	s = f
	A = p
G:
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if 127 < uint32(c) {
		goto H
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	C = N
I:
	if C == 0 {
		goto a
	}
	D = A + -1
	if D != 0 {
		s = s + 4
		A = D
		goto G
	}
	return 20150616
F:
	r = f
	w = p
J:
	x = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	e = x & 255
	if -1 < x {
		goto K
	}
	k = 1
	if 5759 < e {
		goto L
	}
	y = e + -9
	if 23 < uint32(y) {
		goto m
	}
	if int32(1)<<(uint(y)%32)&16252959 == 0 {
		goto m
	}
	g = k
c:
	if g != 0 {
		goto n
	}
	goto a
M:
	return 20150616
n:
	z = w + -1
	if z != 0 {
		r = r + 1
		w = z
		goto J
	}
	goto M
K:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))))
	if L == 0 {
		goto a
	}
	goto n
g:
	g = 0
	goto c
m:
	if e == 133 {
		g = k
		goto c
	}
	if e == 160 {
		g = k
		goto c
	}
	goto g
L:
	switch e + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		g = k
		goto c
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto g
	default:
	}
	if e == 5760 {
		g = k
		goto c
	}
	if e == 12288 {
		g = k
		goto c
	}
	goto g
H:
	l = 1
	if 5759 < c {
		goto N
	}
	B = c + -9
	if 23 < uint32(B) {
		goto o
	}
	if int32(1)<<(uint(B)%32)&16252959 == 0 {
		goto o
	}
	h = l
d:
	C = h
	goto I
h:
	h = 0
	goto d
o:
	if c == 133 {
		h = l
		goto d
	}
	if c == 160 {
		h = l
		goto d
	}
	goto h
N:
	switch c + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		h = l
		goto d
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if c == 5760 {
		h = l
		goto d
	}
	if c == 12288 {
		h = l
		goto d
	}
	goto h
B:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b = P
	goto l
A:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = O
	goto l
C:
	n = 1
	if 5759 < b {
		goto O
	}
	F = b + -9
	if 23 < uint32(F) {
		goto p
	}
	if int32(1)<<(uint(F)%32)&16252959 == 0 {
		goto p
	}
	i = n
e:
	if i != 0 {
		goto P
	}
	G = 20150632
Q:
	return G
D:
	E = 20150616
	goto E
i:
	i = 0
	goto e
p:
	if b == 133 {
		i = n
		goto e
	}
	if b == 160 {
		i = n
		goto e
	}
	goto i
O:
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		i = n
		goto e
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto i
	default:
	}
	if b == 5760 {
		i = n
		goto e
	}
	if b == 12288 {
		i = n
		goto e
	}
	goto i
P:
	G = 20150616
	goto Q
R:
	return 20150616
k:
	J = H + -1
	if J != 0 {
		t = t + 2
		H = J
		goto x
	}
	goto R
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	if S == 0 {
		goto a
	}
	goto k
f:
	j = 0
	goto b
j:
	if d == 133 {
		j = o
		goto b
	}
	if d == 160 {
		j = o
		goto b
	}
	goto f
z:
	switch d + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		j = o
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto f
	default:
	}
	if d == 5760 {
		j = o
		goto b
	}
	if d == 12288 {
		j = o
		goto b
	}
	goto f
	goto f
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, o, p, J, K, q, c, r, s, t, d, u, e, f, L int32
	var g, l, N, v, O, w, P, n, x, h, y, Q, z, i, A, B int32
	var C, D, j, k, E, R, F, G, H int32
	_ = K
	I = m.G0
	b = I - 48
	m.G0 = b
	if l1 < 11 {
		goto c
	}
	o = Fn2362(m, l1<<2+4)
	a = m.M
	if o == 0 {
		goto d
	}
	p = o + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	c = p
e:
	r = 3
	s = l1 & r
	if uint32(l1+-1) < uint32(r) {
		x = 0
		goto f
	}
	t = 0
	d = t
	u = t
g:
	e = c + d
	f = l0 + d
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = L & g
	l = 4
	N = *(*int32)(unsafe.Add(a, uint32(f+l)))
	*(*int32)(unsafe.Add(a, uint32(e+l))) = N & g
	v = 8
	O = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = O & g
	w = 12
	P = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = P & g
	n = u + l
	if l1&-4 != n {
		d = d + 16
		u = n
		goto g
	}
	if s == 0 {
		i = c
		goto a
	}
	x = n
f:
	h = x << 2
	y = s
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = Q & -2
	z = y + -1
	if z != 0 {
		h = h + 4
		y = z
		goto h
	}
	i = c
a:
	A = Fn3163(m, 20275416, i, l1)
	a = m.M
	B = i + -4
	if B == b {
		goto i
	}
	Fn2365(m, B)
	a = m.M
i:
	if l1+-1 < 0 {
		H = A
		goto j
	}
	C = A
k:
	D = l1
	j = l1<<2 + l0 + -4
l:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if k&E != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	F = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	G = D + -1
	if 0 < G {
		D = G
		j = j + -4
		goto l
	}
	H = C
j:
	m.G0 = b + 48
	return H
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	q = b | 4
	if l1 < 1 {
		i = q
		goto a
	}
	c = q
	goto e
d:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = Fn1132(m, J)
	a = m.M
	C = 0
	goto k
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, b, z, A, ag, ah, B, f, C, D, E, g, h, i, ai int32
	var j, q, aj, F, ak, G, al, r, H, I, k, am, J, c, K, L int32
	var s, an, N, O, P, Q, t, l, d, R, u, v, S, w, x, T int32
	var U, ao, V, W, X, n, y, Y, Z, aa, o, p, ab, ap, ac, ad int32
	var ae int32
	_ = ah
	af = m.G0
	e = af - 48
	m.G0 = e
	b = l1 << 1
	if b < 11 {
		goto f
	}
	z = Fn2362(m, l1<<3|4)
	a = m.M
	if z == 0 {
		goto g
	}
	A = z + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	f = A
h:
	C = 0
	if uint32(b+-1) < 3 {
		H = C
		goto i
	}
	D = 0
	E = D
	g = D
j:
	h = f + g
	i = l0 + g
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	j = -2
	*(*int32)(unsafe.Add(a, uint32(h))) = ai & j
	q = 4
	aj = *(*int32)(unsafe.Add(a, uint32(i+q)))
	*(*int32)(unsafe.Add(a, uint32(h+q))) = aj & j
	F = 8
	ak = *(*int32)(unsafe.Add(a, uint32(i+F)))
	*(*int32)(unsafe.Add(a, uint32(h+F))) = ak & j
	G = 12
	al = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = al & j
	r = E + q
	if b&-4 != r {
		E = r
		g = g + 16
		goto j
	}
	if b&2 == 0 {
		c = f
		goto c
	}
	H = r
i:
	I = H << 2
	k = C
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0+I+k)))
	*(*int32)(unsafe.Add(a, uint32(f+I+k))) = am & -2
	J = k + 4
	if J != 8 {
		k = J
		goto k
	}
	c = f
c:
	K = 1
	if l1 < K {
		t = K
		goto d
	}
	L = l1
	s = c
l:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(an+4)))
	O = 20225472
	P = base.B2i32(N == O)
	if N != O {
		t = P
		goto d
	}
	Q = L + -1
	if Q != 0 {
		L = Q
		s = s + 8
		goto l
	}
	t = P
d:
	l = 0
	d = Fn1790(m, l1, t)
	a = m.M
	if d == l {
		n = l
		goto a
	}
	if l1 < 1 {
		goto b
	}
	R = 8
	u = c
	v = c + 4
	S = l1
m:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
n:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
o:
	ao = Fn1792(m, d, x, w)
	a = m.M
	if -1 < ao {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		n = l
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		n = l
		goto a
	}
	Fn2144(m, d)
	a = m.M
	y = 0
q:
	Y = c + -4
	if Y == e {
		goto r
	}
	Fn2365(m, Y)
	a = m.M
r:
	if b+-1 < 0 {
		ae = y
		goto s
	}
	Z = y
t:
	aa = b
	o = l1<<3 + l0 + -4
u:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if p&ab != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	ad = aa + -1
	if 0 < ad {
		aa = ad
		o = o + -4
		goto u
	}
	ae = Z
s:
	m.G0 = e + 48
	return ae
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	B = e | 4
	if b < 1 {
		c = B
		goto c
	}
	f = B
	goto h
g:
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = Fn1132(m, ag)
	a = m.M
	Z = 0
	goto t
a:
	y = n
	goto q
b:
	n = d
	goto a
p:
	X = S + -1
	if X != 0 {
		u = u + R
		v = v + R
		S = X
		goto m
	}
	goto b
	goto b
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, c, F, r, j, G, H, s, t, f, af, I, ag, k, u int32
	var ah, v, g, ai, aj, ak, J, al, am, K, L, N, l, w, an, x int32
	var h, ao, ap, aq, O, ar, as, P, Q, at, y, n, R, au, S, d int32
	var T, z, av, aw, U, ax, V, W, o, A, X, Y, B, ay, C, p int32
	var az, Z, e, aa, D, aA, aB, ab, aC, ac, ad, q, E, i int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	ae = m.G0
	b = ae - 64
	m.G0 = b
	if l2 != 0 {
		goto h
	}
	B = 0
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	C = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	p = -1
	az = m.G0
	Z = 16
	e = az - Z
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	aa = C + 8
	aO = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aO
	D = C + Z
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = Fn3828(m, e, aA+1)
	a = m.M
	if aB == p {
		E = p
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aC
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad == 0 {
		E = p
		goto e
	}
	q = ab + ac*44
	*(*int32)(unsafe.Add(a, uint32(q))) = 118
	*(*int32)(unsafe.Add(a, uint32(q+4))) = B
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q+8))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = aQ
	E = 0
e:
	m.G0 = e + 16
	if E == -1 {
		i = p
		goto a
	}
f:
	i = 0
a:
	m.G0 = b + 64
	return i
h:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < 1 {
		B = c
		goto d
	}
	F = 8
	r = 0
	j = r
	G = r
	H = 1
i:
	s = l2 + F + j<<2
	t = c<<(uint(F)%32) + -256 - j*255
	f = j + 1
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = base.B2i32(I != 25)
	if (ag|G)&1 != 0 {
		goto k
	}
	if 255 < uint32(f+-1) {
		goto l
	}
	if c-f < 8388607 {
		goto m
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	k = b + 32
	u = 0
	ah = m.G0
	v = ah - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	g = Fn3064(m, 16793023, u)
	a = m.M
	if g == u {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = 1
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn4161(m, g, ai, aj, ak+J, al, am+J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	m.G0 = v + 16
	i = -1
	goto a
n:
	if H&1 == 0 {
		goto f
	}
	B = c
	goto d
o:
	X = 1
	Y = f + X
	if r-c+Y != X {
		s = s + 4
		t = t + -255
		f = Y
		goto j
	}
	goto n
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(at+28)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	n = -1
	R = b + 48
	au = m.G0
	S = 16
	d = au - S
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	T = y + 8
	aJ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	z = y + S
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	aw = Fn3828(m, d, av+1)
	a = m.M
	if aw == n {
		A = n
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ax
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W == 0 {
		A = n
		goto g
	}
	o = U + V*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 117
	*(*int32)(unsafe.Add(a, uint32(o+4))) = t
	aK = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = aL
	A = 0
g:
	m.G0 = d + 16
	if A == -1 {
		i = n
		goto a
	}
	if c != f {
		j = f
		G = 1
		H = 0
		goto i
	}
	goto f
k:
	if I != 25 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	N = 16
	l = b + N
	w = 0
	an = m.G0
	x = an - N
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	h = Fn3064(m, 16792880, w)
	a = m.M
	if h == w {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn4161(m, h, ao, ap, aq+O, ar, as+O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	m.G0 = x + 16
	i = -1
	goto a
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, al, b, A, B, l, d, e, r, am, f, g, s, C, D, c int32
	var E, an, ao, h, ap, j, t, F, G, H, I, J, u, K, L, aq int32
	var N, n, O, o, i, P, v, ar, Q, R, S, as, p, T, U, V int32
	var W, X, w, Y, Z, aa, ab, ac, ad, at, x, ae, af, ag, ah, y int32
	var z, ai, aj, ak, q int32
	_ = ao
	k = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if A == k {
		D = k
		goto o
	}
	B = 0
	l = l2 + 1
	d = B
	e = B
	r = A
e:
	switch r & 255 {
	case 0:
		goto p
	default:
	case 9, 32, 35, 38, 44, 58:
		f = d
		g = e
		goto a
	case 40, 91, 123:
		goto q
	case 41, 93, 125:
		goto r
	}
	f = d
	g = e + base.B2i32(d == 0)
a:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = l + 1
	if 0 < f {
		l = C
		d = f
		e = g
		r = s
		goto e
	}
	if s&255 != k {
		l = C
		d = f
		e = g
		r = s
		goto e
	}
	D = g
o:
	c = D
s:
	if -1 < c {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	q = k
b:
	m.G0 = b + 16
	return q
t:
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	q = l0
	goto b
r:
	f = d + -1
	g = e
	goto a
q:
	f = d + 1
	g = e + base.B2i32(d == 0)
	goto a
p:
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, am, 16802932)
	a = m.M
	c = -1
	goto s
u:
	if c <= l1 {
		h = l0
		goto f
	}
	E = Fn2362(m, c<<2)
	a = m.M
	if E != 0 {
		h = E
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = Fn1132(m, an)
	a = m.M
g:
	q = 0
	goto b
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	j = 0
	t = h
v:
	F = Fn4649(m, b+8, b+4)
	a = m.M
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	G = j + 1
	if c != G {
		j = G
		t = t + 4
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == 0 {
		goto h
	}
	J = I
	u = H + 1
x:
	K = J & 255
	L = K + -32
	if 26 < uint32(L) {
		goto y
	}
	if int32(1)<<(uint(L)%32)&67112961 != 0 {
		goto i
	}
y:
	if K == 9 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aq, 16802958)
	a = m.M
	ag = c
z:
	ah = ag
	y = h
A:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	ak = ah + -1
	if ak != 0 {
		ah = ak
		y = y + 4
		goto A
	}
B:
	if h == l0 {
		goto g
	}
	Fn2365(m, h)
	a = m.M
	goto g
w:
	n = b + 8
	O = b + 4
	o = j ^ -1 + c
	i = Fn2567(m, o)
	a = m.M
	if o < 1 {
		goto k
	}
	if i == 0 {
		goto C
	}
	P = o
	v = i + 16
D:
	ar = Fn4125(m)
	a = m.M
	Q = Fn4649(m, n, O)
	a = m.M
	Fn4105(m, ar)
	a = m.M
	if Q == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
E:
	R = P + -1
	if R != 0 {
		P = R
		v = v + 4
		goto D
	}
k:
	if i == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = 0
	if Y == Z {
		af = w
		goto l
	}
	aa = w
	ab = Y
F:
	ac = ab & 255
	ad = ac + -32
	if 26 < uint32(ad) {
		goto G
	}
	if int32(1)<<(uint(ad)%32)&67112961 != 0 {
		goto m
	}
G:
	if ac == 9 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, at, 16802958)
	a = m.M
H:
	if j == 0 {
		goto B
	}
	ag = j
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	q = h
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N != 0 {
		J = N
		u = u + 1
		goto x
	}
	goto h
C:
	S = o
I:
	as = Fn4125(m)
	a = m.M
	p = Fn4649(m, n, O)
	a = m.M
	Fn4105(m, as)
	a = m.M
	if p == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	V = S + -1
	if V != 0 {
		S = V
		goto I
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 0
	goto H
n:
	af = x
	goto l
m:
	x = aa + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ae != Z {
		aa = x
		ab = ae
		goto F
	}
	goto n
	goto n
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, u, av, y, d, K, aw, ax, ay, l, az, L, N, O, v int32
	var aA, z, e, P, aB, aC, aD, n, aE, Q, R, A, S, B, T, U int32
	var aF, C, f, V, aG, aH, aI, o, aJ, W, X, c, D, Y, Z, aK int32
	var E, g, aa, aL, aM, aN, p, aO, ab, ac, ad, ae, af, aP, F, h int32
	var ag, aQ, aR, aS, q, aT, ah, ai, w, aU, G, i, aj, aV, aW, aX int32
	var r, aY, ak, al, am, an, aZ, H, j, ao, a0, a1, a2, s, a3, ap int32
	var aq, x, a4, I, k, ar, a5, a6, a7, t, a8, as, at, J int32
	au = m.G0
	b = au - 64
	m.G0 = b
	if l0 != 0 {
		goto v
	}
	u = 0
	av = m.G0
	y = av - 16
	m.G0 = y
	d = Fn2995(m, u)
	a = m.M
	if d == u {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	K = -1
	aw = Fn3010(m, d, l1, K)
	a = m.M
	if K < aw {
		goto w
	}
	Fn2997(m, d)
	a = m.M
a:
	m.G0 = y + 16
b:
	J = -1
m:
	m.G0 = b + 64
	return J
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch O {
	case 0:
		J = O
		goto m
	case 1:
		goto x
	default:
	}
	v = 0
	aA = m.G0
	z = aA - 16
	m.G0 = z
	e = Fn2995(m, v)
	a = m.M
	if e == v {
		goto c
	}
	if l1 == 0 {
		goto n
	}
	P = -1
	aB = Fn3010(m, e, l1, P)
	a = m.M
	if P < aB {
		goto y
	}
	Fn2997(m, e)
	a = m.M
c:
	m.G0 = z + 16
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	ay = Fn3072(m, d, 16876472, u)
	a = m.M
	if -1 < ay {
		goto z
	}
	Fn2997(m, d)
	a = m.M
	goto a
w:
	ax = Fn3009(m, d, 17053073, 2)
	a = m.M
	if -1 < ax {
		goto l
	}
	Fn2997(m, d)
	a = m.M
	goto a
z:
	l = Fn3012(m, d)
	a = m.M
	if l == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, az, l)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2))))
	S = A & 8
	if S == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B == 0 {
		goto j
	}
	if B == 51315440 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 51315440
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	T = b + 48
	U = 0
	aF = m.G0
	C = aF - 16
	m.G0 = C
	f = Fn2995(m, U)
	a = m.M
	if f == U {
		goto d
	}
	if l1 == 0 {
		goto o
	}
	V = -1
	aG = Fn3010(m, f, l1, V)
	a = m.M
	if V < aG {
		goto A
	}
	Fn2997(m, f)
	a = m.M
d:
	m.G0 = C + 16
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	aD = Fn3072(m, e, 16899483, v)
	a = m.M
	if -1 < aD {
		goto B
	}
	Fn2997(m, e)
	a = m.M
	goto c
y:
	aC = Fn3009(m, e, 17053073, 2)
	a = m.M
	if -1 < aC {
		goto n
	}
	Fn2997(m, e)
	a = m.M
	goto c
B:
	n = Fn3012(m, e)
	a = m.M
	if n == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, aE, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A&1 == 0 {
		goto C
	}
	if c == 0 {
		goto p
	}
	if uint32(c&-65536) < 51314689 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c) >> 24)
	D = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(c)>>(uint(D)%32)) & 255
	Y = b + D
	Z = 0
	aK = m.G0
	E = aK - D
	m.G0 = E
	g = Fn2995(m, Z)
	a = m.M
	if g == Z {
		goto e
	}
	if l1 == 0 {
		goto q
	}
	aa = -1
	aL = Fn3010(m, g, l1, aa)
	a = m.M
	if aa < aL {
		goto E
	}
	Fn2997(m, g)
	a = m.M
e:
	m.G0 = E + 16
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = T
	aI = Fn3072(m, f, 17023583, T)
	a = m.M
	if -1 < aI {
		goto F
	}
	Fn2997(m, f)
	a = m.M
	goto d
A:
	aH = Fn3009(m, f, 17053073, 2)
	a = m.M
	if -1 < aH {
		goto o
	}
	Fn2997(m, f)
	a = m.M
	goto d
F:
	o = Fn3012(m, f)
	a = m.M
	if o == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, aJ, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
	goto d
k:
	if A&6 != 4 {
		J = 0
		goto m
	}
	x = 0
	a4 = m.G0
	I = a4 - 16
	m.G0 = I
	k = Fn2995(m, x)
	a = m.M
	if k == x {
		goto f
	}
	if l1 == 0 {
		goto r
	}
	ar = -1
	a5 = Fn3010(m, k, l1, ar)
	a = m.M
	if ar < a5 {
		goto G
	}
	Fn2997(m, k)
	a = m.M
f:
	m.G0 = I + 16
	goto b
C:
	if c == 0 {
		goto k
	}
	if c&-65536 == 51314688 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c) >> 24)
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(c)>>(uint(am)%32)) & 255
	an = 0
	aZ = m.G0
	H = aZ - am
	m.G0 = H
	j = Fn2995(m, an)
	a = m.M
	if j == an {
		goto g
	}
	if l1 == 0 {
		goto s
	}
	ao = -1
	a0 = Fn3010(m, j, l1, ao)
	a = m.M
	if ao < a0 {
		goto H
	}
	Fn2997(m, j)
	a = m.M
g:
	m.G0 = H + 16
	goto b
p:
	if S == 0 {
		goto k
	}
	w = 0
	aU = m.G0
	G = aU - 16
	m.G0 = G
	i = Fn2995(m, w)
	a = m.M
	if i == w {
		goto h
	}
	if l1 == 0 {
		goto t
	}
	aj = -1
	aV = Fn3010(m, i, l1, aj)
	a = m.M
	if aj < aV {
		goto I
	}
	Fn2997(m, i)
	a = m.M
h:
	m.G0 = G + 16
	goto b
D:
	if 50462719 < uint32(c) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(c) >> 24)
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(c)>>(uint(ad)%32)) & 255
	ae = b + 32
	af = 0
	aP = m.G0
	F = aP - ad
	m.G0 = F
	h = Fn2995(m, af)
	a = m.M
	if h == af {
		goto i
	}
	if l1 == 0 {
		goto u
	}
	ag = -1
	aQ = Fn3010(m, h, l1, ag)
	a = m.M
	if ag < aQ {
		goto J
	}
	Fn2997(m, h)
	a = m.M
i:
	m.G0 = F + 16
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	aN = Fn3072(m, g, 17035377, Y)
	a = m.M
	if -1 < aN {
		goto K
	}
	Fn2997(m, g)
	a = m.M
	goto e
E:
	aM = Fn3009(m, g, 17053073, 2)
	a = m.M
	if -1 < aM {
		goto q
	}
	Fn2997(m, g)
	a = m.M
	goto e
K:
	p = Fn3012(m, g)
	a = m.M
	if p == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, aO, p)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ae
	aS = Fn3072(m, h, 17035424, ae)
	a = m.M
	if -1 < aS {
		goto L
	}
	Fn2997(m, h)
	a = m.M
	goto i
J:
	aR = Fn3009(m, h, 17053073, 2)
	a = m.M
	if -1 < aR {
		goto u
	}
	Fn2997(m, h)
	a = m.M
	goto i
L:
	q = Fn3012(m, h)
	a = m.M
	if q == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, aT, q)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, q)
	a = m.M
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = w
	aX = Fn3072(m, i, 16987772, w)
	a = m.M
	if -1 < aX {
		goto M
	}
	Fn2997(m, i)
	a = m.M
	goto h
I:
	aW = Fn3009(m, i, 17053073, 2)
	a = m.M
	if -1 < aW {
		goto t
	}
	Fn2997(m, i)
	a = m.M
	goto h
M:
	r = Fn3012(m, i)
	a = m.M
	if r == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, aY, r)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	a2 = Fn3072(m, j, 17035344, b)
	a = m.M
	if -1 < a2 {
		goto N
	}
	Fn2997(m, j)
	a = m.M
	goto g
H:
	a1 = Fn3009(m, j, 17053073, 2)
	a = m.M
	if -1 < a1 {
		goto s
	}
	Fn2997(m, j)
	a = m.M
	goto g
N:
	s = Fn3012(m, j)
	a = m.M
	if s == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, a3, s)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	Fn2144(m, s)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = x
	a7 = Fn3072(m, k, 16888281, x)
	a = m.M
	if -1 < a7 {
		goto O
	}
	Fn2997(m, k)
	a = m.M
	goto f
G:
	a6 = Fn3009(m, k, 17053073, 2)
	a = m.M
	if -1 < a6 {
		goto r
	}
	Fn2997(m, k)
	a = m.M
	goto f
O:
	t = Fn3012(m, k)
	a = m.M
	if t == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4111(m, a8, t)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
	goto f
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, ah, b, k, F, ai, G, aj, H, I, u, v, J, K, L, w int32
	var N, ak, O, x, y, P, al, z, am, l, d, an, ao, ap, aq, ar int32
	var f, Q, as, R, i, A, g, B, S, n, c, at, o, au, p, av int32
	var T, q, aw, C, h, U, V, W, X, D, Y, Z, aa, E, ab, ac int32
	var ax, j, ad, ae, ay, r, s, af, ag, az, aA, e int32
	_ = aA
	t = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if F&268435456 == t {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai | 2048
	G = Fn3114(m, l0, b+60)
	a = m.M
	if G == 0 {
		e = t
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = aj
	c = G
e:
	if c&3 == 0 {
		h = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto j
	}
	ad = c - c
k:
	if ad == n {
		e = c
		goto a
	}
	ae = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ay, 16841304)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r == ae {
		e = ae
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		e = s
		goto a
	}
	Fn2144(m, r)
	a = m.M
	e = s
a:
	m.G0 = b + 64
	return e
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = Fn4103(m, az, 16799440, b)
	a = m.M
	e = z
	goto a
i:
	if F&134217728 != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
		n = H
		c = l0 + 16
		goto e
	}
	if k == 20152128 {
		goto m
	}
	I = 20152128
	u = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if u != 0 {
		goto n
	}
	v = k
o:
	if v != I {
		goto p
	}
	y = 1
h:
	if y == 0 {
		goto q
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = P
	c = al
	goto e
q:
	z = 0
	am = Fn516(m, l0, b+16, z)
	a = m.M
	if am != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < d {
		goto r
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ao, 16907759)
	a = m.M
	g = an
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	Fn515(m, b+16)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B == 0 {
		e = z
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(B+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	n = S
	c = B + 16
	goto e
f:
	y = x
	goto h
n:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if L < 1 {
		x = K
		goto f
	}
	w = u + 16
	N = L
s:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == I {
		goto t
	}
	O = N + -1
	if O == 0 {
		x = K
		goto f
	}
	w = w + 4
	N = O
	goto s
u:
	x = 0
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if J != 0 {
		v = J
		goto o
	}
	goto u
t:
	y = 1
	goto h
r:
	if l == 0 {
		goto v
	}
	if d == 1 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		g = ap*24 + 20268852
		goto c
	}
v:
	if d == 0 {
		g = 20268832
		goto c
	}
	if !(uint32(d) < 2147483631) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, ar, 16928966)
		a = m.M
		g = aq
		goto c
	}
	f = Fn2372(m, d+17)
	a = m.M
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = Q + 1
x:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(as)
	i = f
y:
	if l == 0 {
		A = i
		goto g
	}
	if d == 0 {
		A = i
		goto g
	}
	base.MemoryCopy(m, i+16, l, d)
	g = i
	goto c
g:
	g = A
	goto c
w:
	R = Fn4137(m)
	a = m.M
	if R != 0 {
		i = R
		goto y
	}
	A = 0
	goto g
d:
	ad = j - c
	goto k
b:
	U = h + -5
	V = h + -4
z:
	W = 4
	X = U + W
	D = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = D
		goto z
	}
	aa = X
	E = D
A:
	ab = 1
	ac = aa + ab
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ax != 0 {
		aa = ac
		E = E + ab
		goto A
	}
	j = ac
	goto d
j:
	o = c + 1
	if o&3 == 0 {
		h = o
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		j = o
		goto d
	}
	p = c + 2
	if p&3 == 0 {
		h = p
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		j = p
		goto d
	}
	T = 3
	q = c + T
	if q&T == 0 {
		h = q
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		j = q
		goto d
	}
	C = c + 4
	if C&3 != 0 {
		j = C
		goto d
	}
	h = C
	goto b
}
func Fn5076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, f, ag, c, b, A, ah, B, ai, aj, C, ak, r, h, al, d int32
	var l, am, s, D, an, ao, ap, E, F, t, G, aq, ar, g, n, k int32
	var as, i, at, au, j, av, H, aw, I, ax, J, o, K, L, ay, az int32
	var N, aA, aB, u, O, aC, aD, P, Q, aE, R, S, aF, T, U, V int32
	var W, p, X, v, Y, Z, q, w, aa, ab, x, aG, ac, ad, ae, y int32
	var z, e int32
	_, _, _, _, _ = an, ao, aq, ar, aF
	af = m.G0
	f = af - 16
	m.G0 = f
	if l2 == 0 {
		c = l0
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = ag
g:
	if c != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = f + 16
	return e
h:
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if l3 != 0 {
		goto i
	}
	A = 20198636
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ai&8 == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	if C != 0 {
		goto l
	}
k:
	ak = Fn850(m, b, c, f+4, 3, 0)
	a = m.M
	n = ak
m:
	if n != 0 {
		goto n
	}
	k = 0
	as = m.G0
	i = as - 16
	m.G0 = i
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn5017(m, at, 16936596, k, k)
	a = m.M
	if au < k {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	if av == 4 {
		goto o
	}
	H = 0
	aw = Fn4604(m, j+114053, 1894, H)
	a = m.M
	if aw < H {
		goto d
	}
o:
	Fn4803(m, j)
	a = m.M
	I = b + 76
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	J = b + 84
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	L = 0
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71]))) = 0 - base.B2i32(ax != L) + ay
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if az != 0 {
		goto p
	}
	N = L
q:
	aA = Fn4511(m, 7, N)
	a = m.M
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if aB != 0 {
		goto r
	}
b:
	Fn4804(m, j)
	a = m.M
	if o == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	m.G0 = i + 16
	V = -1
	W = l1 + 16
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 0 {
		e = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		e = V
		goto a
	}
	v = -1
	Y = X + v
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y == 0 {
		y = v
		z = p
		goto e
	}
	e = v
	goto a
i:
	A = l3
	goto j
l:
	r = 0
	h = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, f+4, 3, r)
	a = m.M
	al = m.G0
	d = al - 64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if h != 0 {
		goto s
	}
	if l == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if am != 0 {
		g = 0
		goto c
	}
t:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	an = Fn4108(m, b, D, 16878702, d+16)
	a = m.M
	g = s
c:
	m.G0 = d + 64
	n = g
	goto m
s:
	if l == 0 {
		g = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ap == 0 {
		g = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	t = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if c == t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	aq = Fn4133(m, b, G, 16797469, d+48)
	a = m.M
	g = t
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	ao = Fn4108(m, b, D, 16878656, d)
	a = m.M
	g = s
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	ar = Fn4133(m, b, G, 16797426, d+32)
	a = m.M
	g = t
	goto c
e:
	Fn2144(m, z)
	a = m.M
	e = y
	goto a
n:
	if n == 20198636 {
		goto w
	}
	Z = l1 + 16
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	w = 0
	if q == w {
		e = w
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		e = w
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	x = 0
	if ab == x {
		y = x
		z = q
		goto e
	}
	e = x
	goto a
p:
	N = 27823
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if u == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if O == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O+25))))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	Q = aD & -2
	aE = Fn4513(m, Q, 7, i+12)
	a = m.M
	if !(P <= aE) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R&64 != 0 {
		goto b
	}
	S = R | 64
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	aF = Fn4512(m, Q, 7, S)
	a = m.M
	goto b
w:
	aG = 0
	ac = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < ac {
		e = aG
		goto a
	}
	ad = 0
	ae = ac + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = ae
	if ae != 0 {
		e = ad
		goto a
	}
	y = ad
	z = 20198636
	goto e
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, b, t, e, l, u, v, w, x, y, z, n, f, A, B int32
	var o, C, D, E, F, G, H, g, I, J, p, K, L, N, O, P int32
	var Q, R, S, h, q, T, j, U, i, r, V, k, W, X, c int32
	_, _, _ = H, Q, X
	d = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == d {
		goto b
	}
	l = 4
	u = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&l == 0 {
		goto b
	}
	if l2 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if x&536870912 == 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 32
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = Fn4235(m, l1+16, y, l2, 0, 16984676, 20428108, e+12)
	a = m.M
	n = z
j:
	m.G0 = e + 16
	if n == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto c
	}
	if f == 20198636 {
		goto c
	}
	if f != 0 {
		goto k
	}
	o = 0
l:
	if o != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4103(m, G, 16848151, b)
	a = m.M
	c = F
a:
	m.G0 = b + 48
	return c
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	n = 0
	goto j
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		goto d
	}
	if g == 20198636 {
		goto d
	}
	if g != 0 {
		goto m
	}
	p = 0
n:
	if p != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = Fn4103(m, P, 16848190, b+16)
	a = m.M
	c = O
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+64)))
	o = base.B2i32(B != 0)
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = *(*int32)(unsafe.Add(a, uint32(R+132)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto g
	}
	if h == 20198636 {
		goto g
	}
	q = 0
	T = Fn3771(m, h)
	a = m.M
	if q <= T {
		goto e
	}
	c = q
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+64)))
	p = base.B2i32(J != 0)
	goto n
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		goto h
	}
	r = 20198636
	if i == r {
		goto h
	}
	V = Fn3769(m, i)
	a = m.M
	if V < 0 {
		goto f
	}
	c = r
	goto a
g:
	if h != 20198636 {
		goto e
	}
	j = 0
	U = Fn3771(m, j)
	a = m.M
	if U < j {
		c = j
		goto a
	}
	goto e
f:
	X = Fn3771(m, S)
	a = m.M
	c = 0
	goto a
h:
	k = 20198636
	if i != k {
		c = k
		goto a
	}
	W = Fn3769(m, 0)
	a = m.M
	if -1 < W {
		c = k
		goto a
	}
	goto f
	goto f
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, d, P, Q, n, h, t, o, u, v, R, w, p, e, x, S int32
	var y, f, z, A, T, U, V, W, X, Y, Z, aa, ab, ac, q, B int32
	var ad, C, D, i, E, j, ae, k, af, F, ag, ah, ai, aj, g, b int32
	var ak, r, s, al, am, G, H, an, ao, ap, aq, I, ar, as, at, J int32
	var au, K, av, L, N, aw, c int32
	var l, ax int64
	_, _, _, _, _, _, _, _, _, _, _ = X, ab, ac, ad, ae, af, aj, an, ao, as, aw
	O = m.G0
	d = O - 32
	m.G0 = d
	if l3 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = P + l2
c:
	h = 0
	t = 1
	o = Fn4244(m, l1, l2, h, l3, 20432708, t, t, h, h, d+24)
	a = m.M
	if o == h {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if n == 1 {
		p = 0
		e = u
		goto d
	}
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(o+4)))
	w = Fn2163(m, R)
	a = m.M
	if w < v {
		c = v
		goto a
	}
	p = w
	e = u
d:
	if e != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if x != 0 {
		goto j
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	return c
h:
	if l1 == 0 {
		n = l2
		goto c
	}
	if l2 != 1 {
		n = l2
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 0
	e = Q
	goto d
e:
	if p == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+3664)))
	if ak != 5 {
		goto l
	}
k:
	r = 0
	if b == r {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if s != 0 {
		goto m
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G0
	y = 48
	f = S - y
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+y)))
	if A == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+132)))
	if T != 0 {
		goto o
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn4103(m, W, 16855859, f)
	a = m.M
	g = V
b:
	m.G0 = f + 48
	if g != 0 {
		b = g
		goto e
	}
	c = 0
	goto a
j:
	b = x
	goto e
o:
	l = Fn1671(m, e)
	a = m.M
	if l != -1 {
		goto p
	}
	Y = Fn4117(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	g = 0
	goto b
q:
	ac = 920
	q = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if q != 0 {
		goto r
	}
	B = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(B)
	if q == 0 {
		goto t
	}
	ad = Fn4595(m, 20243960, -1, 0)
	a = m.M
t:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	if D == C {
		j = C
		goto g
	}
	i = D
u:
	ax = *(*int64)(unsafe.Add(a, uint32(i+3648)))
	if l != ax {
		goto v
	}
	j = i
g:
	ae = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	af = base.B2i32(k == 1)
	if k == 1 {
		goto w
	}
	F = k
x:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(F)
	if k == 1 {
		goto y
	}
	Fn4611(m, 20243960)
	a = m.M
y:
	if j != 0 {
		g = j
		goto b
	}
	ag = Fn4117(m)
	a = m.M
	if ag == 0 {
		goto z
	}
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4103(m, aa, 16980910, f+16)
	a = m.M
	g = Z
	goto b
p:
	if -1 < l {
		goto q
	}
	goto f
r:
	B = q
	goto s
A:
	j = 0
	goto g
v:
	E = *(*int32)(unsafe.Add(a, uint32(i+3644)))
	if E != 0 {
		i = E
		goto u
	}
	goto A
w:
	F = 0
	goto x
z:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[74]))
	aj = Fn4103(m, ai, 16945370, f+32)
	a = m.M
	g = ah
	goto b
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b+3704)))
	if ap != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, _consts[75]))
	if b != aq {
		goto D
	}
C:
	I = 0
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	as = Fn4103(m, ar, 16903963, I)
	a = m.M
	c = I
	goto a
l:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	if e != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16783121
	an = Fn4103(m, H, 16865946, d)
	a = m.M
	c = G
	goto a
m:
	if s == 0 {
		c = r
		goto a
	}
	if b != s {
		goto B
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn4116(m, am, 16865907)
	a = m.M
	c = al
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16783121
	ao = Fn4103(m, H, 16981939, d+16)
	a = m.M
	c = G
	goto a
D:
	at = Fn4770(m, b)
	a = m.M
	if at != 0 {
		goto F
	}
	Fn4762(m, b)
	a = m.M
G:
	c = 20198636
	goto a
F:
	J = Fn4805(m)
	a = m.M
	au = Fn4797(m, J)
	a = m.M
	if au != b {
		goto H
	}
	L = 0
	N = J
I:
	Fn4733(m, N)
	a = m.M
	aw = Fn4806(m, L)
	a = m.M
	goto G
J:
	av = Fn4806(m, K)
	a = m.M
	L = av
	N = K
	goto I
H:
	K = Fn4782(m, b, 2)
	a = m.M
	goto J
}
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, Q, R, q, i, w, r, x, y, S, z, s, d, A, B int32
	var T, C, e, D, E, U, V, W, X, Y, Z, aa, ab, ac, ad, t int32
	var F, ae, G, H, l, I, n, af, o, ag, J, ah, ai, aj, ak, f int32
	var j, al, u, K, am, an, g, ao, L, h, k, v, N, O, c int32
	var p, ap int64
	_, _, _, _, _, _, _, _, _ = Y, ac, ad, ae, af, ag, ak, am, an
	P = m.G0
	b = P - 64
	m.G0 = b
	if l3 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = Q + l2
c:
	i = 0
	w = 1
	r = Fn4244(m, l1, l2, i, l3, 20432932, w, w, i, i, b+28)
	a = m.M
	if r == i {
		c = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if q == 1 {
		s = 0
		d = x
		goto d
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(r+4)))
	z = Fn2163(m, S)
	a = m.M
	if z < y {
		c = y
		goto a
	}
	s = z
	d = x
d:
	A = base.B2i32(d == 20198636) | base.B2i32(d == 0)
	if A != 1 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B != 0 {
		goto j
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return c
h:
	if l1 == 0 {
		q = l2
		goto c
	}
	if l2 != 1 {
		q = l2
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 0
	d = R
	goto d
e:
	if s == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(j+3664)))
	if al != 5 {
		goto l
	}
k:
	if j != 0 {
		goto m
	}
	c = 0
	goto a
i:
	T = m.G0
	C = 48
	e = T - C
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C)))
	if E == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if U != 0 {
		goto o
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = Fn4103(m, X, 16855859, e)
	a = m.M
	f = W
b:
	m.G0 = e + 48
	if f != 0 {
		j = f
		goto e
	}
	c = 0
	goto a
j:
	j = B
	goto e
o:
	p = Fn1671(m, d)
	a = m.M
	if p != -1 {
		goto p
	}
	Z = Fn4117(m)
	a = m.M
	if Z == 0 {
		goto f
	}
	f = 0
	goto b
q:
	ad = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if t != 0 {
		goto r
	}
	F = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(F)
	if t == 0 {
		goto t
	}
	ae = Fn4595(m, 20243960, -1, 0)
	a = m.M
t:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	if H == G {
		n = G
		goto g
	}
	l = H
u:
	ap = *(*int64)(unsafe.Add(a, uint32(l+3648)))
	if p != ap {
		goto v
	}
	n = l
g:
	af = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	ag = base.B2i32(o == 1)
	if o == 1 {
		goto w
	}
	J = o
x:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(J)
	if o == 1 {
		goto y
	}
	Fn4611(m, 20243960)
	a = m.M
y:
	if n != 0 {
		f = n
		goto b
	}
	ah = Fn4117(m)
	a = m.M
	if ah == 0 {
		goto z
	}
	f = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4103(m, ab, 16980910, e+16)
	a = m.M
	f = aa
	goto b
p:
	if -1 < p {
		goto q
	}
	goto f
r:
	F = t
	goto s
A:
	n = 0
	goto g
v:
	I = *(*int32)(unsafe.Add(a, uint32(l+3644)))
	if I != 0 {
		l = I
		goto u
	}
	goto A
w:
	J = 0
	goto x
z:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	ak = Fn4103(m, aj, 16945370, e+32)
	a = m.M
	f = ai
	goto b
m:
	g = b + 36
	ao = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ao != 0 {
		goto B
	}
	L = 1
C:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h & 256
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h & 2048
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h & 1024
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h & 65536
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h & 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = h & 32
	k = Fn4488(m, b+36)
	a = m.M
	if k == 0 {
		c = 0
		goto a
	}
	v = Fn2138(m, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		c = v
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		c = v
		goto a
	}
	Fn2144(m, k)
	a = m.M
	c = v
	goto a
l:
	u = 0
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	if A != u {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16905779
		am = Fn4103(m, K, 16865946, b)
		a = m.M
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16905779
	an = Fn4103(m, K, 16981939, b+16)
	a = m.M
	c = u
	goto a
B:
	L = 2
	goto C
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, n, L, o, i, s, t, k, u, v, e, N, O, P, f, Q int32
	var R, S, w, T, g, x, U, y, z, l, V, b, W, A, j, X int32
	var Y, B, C, Z, D, E, aa, ab, ac, d, p, q, ad, ae, af, r int32
	var ag, ah, h, ai, F, aj, G, ak, H, al, I, am, J, an, ao, c int32
	_, _, _, _, _, _ = T, Z, aa, ab, ac, ai
	K = m.G0
	n = K - 16
	m.G0 = n
	if l3 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = L + l2
d:
	i = 0
	s = 2
	t = Fn4244(m, l1, l2, i, l3, 20433428, s, s, i, i, n+4)
	a = m.M
	if t == i {
		c = i
		goto a
	}
	k = t
	u = o
f:
	v = 4
	e = *(*int32)(unsafe.Add(a, uint32(k+v)))
	N = *(*int32)(unsafe.Add(a, uint32(e+v)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&32 != 0 {
		goto g
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if e != 20198636 {
		goto h
	}
	w = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17042870
	*(*int32)(unsafe.Add(a, uint32(f))) = 16809684
	T = Fn4103(m, Q, 16847981, f)
	a = m.M
	m.G0 = f + 16
	c = 0
a:
	m.G0 = n + 16
	return c
e:
	if l1 == 0 {
		o = l2
		goto d
	}
	if l2 != 2 {
		o = l2
		goto d
	}
	k = l1
	u = 2
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 2 {
		z = 0
		goto j
	}
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(k+8)))
	y = Fn2163(m, U)
	a = m.M
	if y < x {
		c = x
		goto a
	}
	z = y
j:
	l = 16864223
	V = m.G0
	b = V - 64
	m.G0 = b
	if g != 0 {
		goto k
	}
	W = Fn4784(m)
	a = m.M
	j = W
l:
	X = Fn4770(m, j)
	a = m.M
	if X == 0 {
		goto m
	}
	if z == 0 {
		d = j
		goto b
	}
	Y = Fn4771(m, j)
	a = m.M
	if Y == 5 {
		d = j
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Z = Fn4103(m, C, 16865946, b)
	a = m.M
	d = B
b:
	m.G0 = b + 64
	if d == 0 {
		c = 0
		goto a
	}
	p = 0
	if e == p {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if q == 20193232 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ad&536870912 != 0 {
		goto c
	}
	ae = Fn2627(m, q, 20193232)
	a = m.M
	if ae != 0 {
		goto c
	}
o:
	Fn4147(m, 16960634, 4611)
	a = m.M
	r = -1
p:
	if r < 0 {
		c = p
		goto a
	}
	if r != 0 {
		goto q
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ah, 16798340)
	a = m.M
	c = ag
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	w = S
	goto i
k:
	A = Fn4786(m, g)
	a = m.M
	if A != 0 {
		j = A
		goto l
	}
	d = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ac = Fn4103(m, C, 16981939, b+16)
	a = m.M
	d = B
	goto b
m:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
		aa = Fn4103(m, E, 17023206, b+32)
		a = m.M
		d = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	ab = Fn4103(m, E, 17023248, b+48)
	a = m.M
	d = D
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = af
	goto p
q:
	h = Fn2359(m, 1, 32)
	a = m.M
	if h != 0 {
		goto r
	}
	ai = Fn4137(m)
	a = m.M
r:
	if h == 0 {
		c = p
		goto a
	}
	F = 0
	aj = Fn4059(m, h, d, e, F)
	a = m.M
	if !(-1 < aj) {
		Fn2361(m, h)
		a = m.M
		c = F
		goto a
	}
	G = 0
	ak = Fn4074(m, h, G, G)
	a = m.M
	Fn2361(m, h)
	a = m.M
	if !(ak <= -1) {
		c = 20198636
		goto a
	}
	H = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == H {
		J = H
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
s:
	if J != 0 {
		c = 0
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, ao, 16862807)
	a = m.M
	c = an
	goto a
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, d, f, K, L, N, g, ae, af, b, O, k, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, l, at, au, av, P, n, Q int32
	var aw, y, o, ax, R, c, ay, p, az, z, q, aA, S, T, aB, aC int32
	var aD, aE, A, B, C, r, aF, U, aG, h, aH, aI, s, aJ, V, aK int32
	var D, E, aL, aM, t, u, aN, aO, i, aP, W, v, F, X, Y, G int32
	var w, H, j, x int32
	var aQ, aR, I, Z, aS, e, aa, ab, J, ac int64
	_, _, _, _, _, _, _, _, _, _, _ = al, an, as, au, ax, aA, aC, aF, aH, aJ, aP
	ad = m.G0
	d = ad - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		N = l1
		goto h
	}
d:
	f = 0
	K = 1
	L = Fn4244(m, l1, l2, f, l3, 20434616, K, K, f, f, d+12)
	a = m.M
	if L == f {
		x = f
		goto b
	}
	N = L
h:
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	ae = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
	af = m.G0
	b = af - 64
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if O != 0 {
		goto i
	}
	k = 16992139
j:
	ag = Fn559(m, g)
	a = m.M
	if ag == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	I = Fn1673(m, g, b+60)
	a = m.M
	if I != -1 {
		goto l
	}
	ah = Fn4117(m)
	a = m.M
	if ah != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	al = Fn4103(m, ak, 16981156, b+16)
	a = m.M
	l = aj
c:
	m.G0 = b + 64
	if l == 0 {
		x = ae
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	au = Fn4595(m, at, -1, 0)
	a = m.M
	av = 0
	P = *(*int32)(unsafe.Add(a, _consts[81]))
	if P == av {
		goto m
	}
	n = P
n:
	aS = *(*int64)(unsafe.Add(a, uint32(n+8)))
	if aS == Z {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q != 0 {
		n = Q
		goto n
	}
m:
	aw = 0
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ax = base.B2i32(o == 1)
	if o == 1 {
		goto p
	}
	R = o
q:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	if o == 1 {
		goto r
	}
	Fn4611(m, y)
	a = m.M
r:
	D = -14
	E = -1
g:
	aL = Fn5359(m, D, l0, Z)
	a = m.M
	if aL != 0 {
		x = 0
		goto b
	}
	e = base.I64_extend_i32_s(E)
	if 1029 < uint64(e+5) {
		goto s
	}
	j = base.I32_wrap_i64(e)<<4 + 20252432
a:
	x = j
b:
	m.G0 = d + 32
	return x
i:
	k = O
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = Fn4103(m, ar, 16855829, b)
	a = m.M
	l = aq
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = I
	l = 1
	goto c
e:
	l = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4103(m, am, 16980872, b+48)
	a = m.M
	goto e
l:
	if -1 < I {
		goto t
	}
	goto f
o:
	c = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + p
	az = 0
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aA = base.B2i32(q == p)
	if q == p {
		goto u
	}
	S = q
v:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	if q == p {
		goto w
	}
	Fn4611(m, z)
	a = m.M
w:
	T = c + 4
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = Fn4595(m, aB, -1, 0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aD != 0 {
		goto x
	}
	A = -14
	B = -1
y:
	C = *(*int32)(unsafe.Add(a, uint32(T)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = base.B2i32(r == 1)
	if r == 1 {
		goto z
	}
	U = r
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	if r == 1 {
		goto B
	}
	Fn4611(m, C)
	a = m.M
B:
	aG = 0
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if h == aG {
		goto C
	}
	aH = Fn4595(m, h, -1, 0)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + -1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aJ = base.B2i32(s == 1)
	if s == 1 {
		goto D
	}
	V = s
E:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	if s == 1 {
		goto F
	}
	Fn4611(m, h)
	a = m.M
F:
	D = A
	E = B
	goto g
p:
	R = aw
	goto q
u:
	S = az
	goto v
x:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = 0
	B = aE
	goto y
z:
	U = 0
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + -1
	D = A
	E = B
	goto g
D:
	V = 0
	goto E
s:
	if 2147483646 < uint64(e+1073741823) {
		goto G
	}
	aM = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if u == aM {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = aO + -1
	Fn2197(m, u)
	a = m.M
	v = u
I:
	F = base.I32_wrap_i64(e)
	X = F >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = F ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(v+Y))) = int32(uint32(F)>>30)&2 | Y
	j = v
	goto a
G:
	aa = e >> 63
	ab = e ^ aa - aa
	if uint64(ab) < 1152921504606846976 {
		goto J
	}
	G = 3
K:
	w = Fn1646(m, G)
	a = m.M
	if w != 0 {
		goto L
	}
	j = 0
	goto a
H:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aP = Fn4137(m)
		a = m.M
		j = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	W = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = W + 1
M:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	v = i
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = G<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	H = w + 12
	J = ab
N:
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(J) & 1073741823
	ac = int64(uint64(J) >> 30)
	if ac != 0 {
		H = H + 4
		J = ac
		goto N
	}
	j = w
	goto a
J:
	G = 2
	goto K
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, e, g, H, I, J, h, ab, ac, b, K, l, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, n, aq, ar, as, L, o, N int32
	var at, y, p, au, O, d, av, q, aw, z, r, ax, P, Q, ay, az int32
	var aA, aB, A, B, C, s, aC, R, aD, i, aE, aF, t, aG, S, aH int32
	var D, c, aI, aJ, u, v, aK, aL, j, aM, T, w, U, V, f, aN int32
	var W, X, E, F, Y, k, x int32
	var aO, aP, G, Z, aQ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ai, ak, ap, ar, au, ax, az, aC, aE, aG, aM, aN
	aa = m.G0
	e = aa - 32
	m.G0 = e
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		J = l1
		goto h
	}
d:
	g = 0
	H = 1
	I = Fn4244(m, l1, l2, g, l3, 20434832, H, H, g, g, e+12)
	a = m.M
	if I == g {
		x = g
		goto b
	}
	J = I
h:
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	ab = 0
	aO = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP
	ac = m.G0
	b = ac - 64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if K != 0 {
		goto i
	}
	l = 16992139
j:
	ad = Fn559(m, h)
	a = m.M
	if ad == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	G = Fn1673(m, h, b+60)
	a = m.M
	if G != -1 {
		goto l
	}
	ae = Fn4117(m)
	a = m.M
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = Fn4103(m, ah, 16981156, b+16)
	a = m.M
	n = ag
c:
	m.G0 = b + 64
	if n == 0 {
		x = ab
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	ar = Fn4595(m, aq, -1, 0)
	a = m.M
	as = 0
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	if L == as {
		goto m
	}
	o = L
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(o+8)))
	if aQ == Z {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != 0 {
		o = N
		goto n
	}
m:
	at = 0
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	au = base.B2i32(p == 1)
	if p == 1 {
		goto p
	}
	O = p
q:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(O)
	if p == 1 {
		goto r
	}
	Fn4611(m, y)
	a = m.M
r:
	D = -14
	c = -1
g:
	aI = Fn5359(m, D, l0, Z)
	a = m.M
	if aI != 0 {
		x = 0
		goto b
	}
	if 1029 < uint32(c+5) {
		goto s
	}
	k = c<<4 + 20252432
a:
	x = k
b:
	m.G0 = e + 32
	return x
i:
	l = K
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = Fn4103(m, ao, 16855829, b)
	a = m.M
	n = an
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = G
	n = 1
	goto c
e:
	n = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn4103(m, aj, 16980872, b+48)
	a = m.M
	goto e
l:
	if -1 < G {
		goto t
	}
	goto f
o:
	d = *(*int32)(unsafe.Add(a, uint32(o+20)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av + q
	aw = 0
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ax = base.B2i32(r == q)
	if r == q {
		goto u
	}
	P = r
v:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	if r == q {
		goto w
	}
	Fn4611(m, z)
	a = m.M
w:
	Q = d + 4
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = Fn4595(m, ay, -1, 0)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA != 0 {
		goto x
	}
	A = -14
	B = -1
y:
	C = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aC = base.B2i32(s == 1)
	if s == 1 {
		goto z
	}
	R = s
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(R)
	if s == 1 {
		goto B
	}
	Fn4611(m, C)
	a = m.M
B:
	aD = 0
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	if i == aD {
		goto C
	}
	aE = Fn4595(m, i, -1, 0)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + -1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aG = base.B2i32(t == 1)
	if t == 1 {
		goto D
	}
	S = t
E:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	if t == 1 {
		goto F
	}
	Fn4611(m, i)
	a = m.M
F:
	D = A
	c = B
	goto g
p:
	O = at
	goto q
u:
	P = aw
	goto v
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = 0
	B = aB
	goto y
z:
	R = 0
	goto A
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + -1
	D = A
	c = B
	goto g
D:
	S = 0
	goto E
s:
	if 2147483646 < uint32(c+1073741823) {
		goto G
	}
	aJ = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	if v == aJ {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29]))) = aL + -1
	Fn2197(m, v)
	a = m.M
	w = v
I:
	U = c >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c ^ U - U
	V = 8
	*(*int32)(unsafe.Add(a, uint32(w+V))) = int32(uint32(c)>>30)&2 | V
	k = w
	goto a
G:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto J
	}
	aN = Fn4137(m)
	a = m.M
	k = 0
	goto a
H:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aM = Fn4137(m)
		a = m.M
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = T + 1
K:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	w = j
	goto I
J:
	W = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = X + 1
L:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	E = f + 12
	F = c ^ W - W
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = F & 1073741823
	Y = int32(uint32(F) >> 30)
	if Y != 0 {
		E = E + 4
		F = Y
		goto M
	}
	k = f
	goto a
}
func Fn5383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, j, k, l, d, n, o, p, e, q, r, s, f, t, u int32
	var v, g, w, x, y, h, z, A, B, i, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	l = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	p = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	s = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = u
			if u != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	v = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	y = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	B = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, C, i, D, e, al, am, w, E, F, G, c, an, ao int32
	var ap, l, aq, H, I, J, K, ar, x, y, L, as, n, N, O, at int32
	var P, f, Q, R, S, au, T, av, U, aw, ax, V, W, z, o, ay int32
	var p, X, Y, az, aA, aB, Z, aC, aD, aE, aF, aG, q, aH, r, s int32
	var aI, b, aa, aJ, ab, aK, ac, aL, t, u, aM, aN, j, aO, ad, v int32
	var ae, af, g, aP, ag, ah, A, B, ai, k, h int32
	_, _, _ = aG, aO, aP
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l3 != 0 {
		goto n
	}
	C = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l3 != 0 {
		goto f
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l2+-2) < 3 {
		e = l1
		goto p
	}
f:
	i = 0
	D = Fn4244(m, l1, l2, i, l3, 20436388, 2, 4, i, i, d+16)
	a = m.M
	if D == i {
		h = i
		goto a
	}
	e = D
p:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 20198636
	E = C + l2
	F = E + -2
	if F != 0 {
		goto q
	}
	r = 0
	s = w
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn5492(m, am, al, r, aI, s)
	a = m.M
	if b != -1 {
		goto g
	}
	aa = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ab == aa {
		ac = aa
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aK
r:
	if ac == 0 {
		goto g
	}
	h = 0
a:
	m.G0 = d + 48
	return h
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	C = ak
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if G != 0 {
		goto s
	}
	W = F
	z = 0
t:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if o == 0 {
		goto h
	}
	ay = m.G0
	p = ay - 16
	m.G0 = p
	if o == 20198636 {
		q = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if Y == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if az == 0 {
		goto i
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = Fn505(m, o, aB)
	a = m.M
	if Z != -1 {
		goto u
	}
	aC = Fn4117(m)
	a = m.M
	if aC != 0 {
		q = aA
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Z
	q = 1
d:
	m.G0 = p + 16
	if q != 0 {
		goto v
	}
	h = 0
	goto a
s:
	c = Fn507(m, G)
	a = m.M
	if c == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	P = -1
y:
	f = P
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if f != -1 {
		goto z
	}
w:
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
A:
	if U == 0 {
		goto m
	}
	h = 0
	goto a
B:
	V = E + -3
	if V == 0 {
		r = f
		s = w
		goto c
	}
	W = V
	z = f
	goto t
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ax, 16908656)
	a = m.M
	h = aw
	goto a
z:
	if -1 < f {
		goto B
	}
	goto m
x:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ap, 16951298)
		a = m.M
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(l)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = aq * (1 - l&3)
		goto k
	}
	H = 3
	I = int32(uint32(l) >> (uint(H) % 32))
	J = l & H
	K = I<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = ar
	y = K + 4
	L = I + -1
C:
	if 3 < uint32(x) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	n = as | x<<30
	N = L + -1
	if 0 < N {
		x = n
		y = y + -4
		L = N
		goto C
	}
	if n < 0 {
		goto D
	}
	f = n * (1 - J)
	goto k
e:
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, at, 16803312)
	a = m.M
	goto j
D:
	if uint32(J) < 2 {
		goto e
	}
	O = -2147483648
	if n == O {
		P = O
		goto y
	}
	goto e
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	r = z
	s = aH
	goto c
v:
	if W == 1 {
		r = z
		s = w
		goto c
	}
	goto h
i:
	aD = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = Fn4103(m, aF, 17044222, p)
	a = m.M
	q = aE
	goto d
g:
	if 1029 < uint32(b+5) {
		goto E
	}
	k = b<<4 + 20252432
b:
	h = k
	goto a
E:
	if 2147483646 < uint32(b+1073741823) {
		goto F
	}
	aL = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if u == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = aN + -1
	Fn2197(m, u)
	a = m.M
	v = u
H:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = b ^ ae - ae
	af = 8
	*(*int32)(unsafe.Add(a, uint32(v+af))) = int32(uint32(b)>>30)&2 | af
	k = v
	goto b
F:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto I
	}
	aP = Fn4137(m)
	a = m.M
	k = 0
	goto b
G:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aO = Fn4137(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ad + 1
J:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	v = j
	goto H
I:
	ag = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ah + 1
K:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	A = g + 12
	B = b ^ ag - ag
L:
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 1073741823
	ai = int32(uint32(B) >> 30)
	if ai != 0 {
		A = A + 4
		B = ai
		goto L
	}
	k = g
	goto b
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, d, ak, C, i, D, e, al, am, w, E, F, G, c, an, ao int32
	var ap, l, aq, H, I, J, K, ar, x, y, L, as, n, N, O, at int32
	var P, f, Q, R, S, au, T, av, U, aw, ax, V, W, z, o, ay int32
	var p, X, Y, az, aA, aB, Z, aC, aD, aE, aF, aG, q, aH, r, s int32
	var aI, b, aa, aJ, ab, aK, ac, aL, t, u, aM, aN, j, aO, ad, v int32
	var ae, af, g, aP, ag, ah, A, B, ai, k, h int32
	_, _, _ = aG, aO, aP
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l3 != 0 {
		goto n
	}
	C = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l3 != 0 {
		goto f
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l2+-2) < 3 {
		e = l1
		goto p
	}
f:
	i = 0
	D = Fn4244(m, l1, l2, i, l3, 20436564, 2, 4, i, i, d+16)
	a = m.M
	if D == i {
		h = i
		goto a
	}
	e = D
p:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 20198636
	E = C + l2
	F = E + -2
	if F != 0 {
		goto q
	}
	r = 0
	s = w
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn5495(m, am, al, r, aI, s)
	a = m.M
	if b != -1 {
		goto g
	}
	aa = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ab == aa {
		ac = aa
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aK
r:
	if ac == 0 {
		goto g
	}
	h = 0
a:
	m.G0 = d + 48
	return h
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	C = ak
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if G != 0 {
		goto s
	}
	W = F
	z = 0
t:
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if o == 0 {
		goto h
	}
	ay = m.G0
	p = ay - 16
	m.G0 = p
	if o == 20198636 {
		q = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if Y == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if az == 0 {
		goto i
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = Fn505(m, o, aB)
	a = m.M
	if Z != -1 {
		goto u
	}
	aC = Fn4117(m)
	a = m.M
	if aC != 0 {
		q = aA
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Z
	q = 1
d:
	m.G0 = p + 16
	if q != 0 {
		goto v
	}
	h = 0
	goto a
s:
	c = Fn507(m, G)
	a = m.M
	if c == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	P = -1
y:
	f = P
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if f != -1 {
		goto z
	}
w:
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
A:
	if U == 0 {
		goto m
	}
	h = 0
	goto a
B:
	V = E + -3
	if V == 0 {
		r = f
		s = w
		goto c
	}
	W = V
	z = f
	goto t
m:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ax, 16908656)
	a = m.M
	h = aw
	goto a
z:
	if -1 < f {
		goto B
	}
	goto m
x:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ap, 16951298)
		a = m.M
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(l)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = aq * (1 - l&3)
		goto k
	}
	H = 3
	I = int32(uint32(l) >> (uint(H) % 32))
	J = l & H
	K = I<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = ar
	y = K + 4
	L = I + -1
C:
	if 3 < uint32(x) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	n = as | x<<30
	N = L + -1
	if 0 < N {
		x = n
		y = y + -4
		L = N
		goto C
	}
	if n < 0 {
		goto D
	}
	f = n * (1 - J)
	goto k
e:
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, at, 16803312)
	a = m.M
	goto j
D:
	if uint32(J) < 2 {
		goto e
	}
	O = -2147483648
	if n == O {
		P = O
		goto y
	}
	goto e
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	r = z
	s = aH
	goto c
v:
	if W == 1 {
		r = z
		s = w
		goto c
	}
	goto h
i:
	aD = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = Fn4103(m, aF, 17044222, p)
	a = m.M
	q = aE
	goto d
g:
	if 1029 < uint32(b+5) {
		goto E
	}
	k = b<<4 + 20252432
b:
	h = k
	goto a
E:
	if 2147483646 < uint32(b+1073741823) {
		goto F
	}
	aL = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if u == aL {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = aN + -1
	Fn2197(m, u)
	a = m.M
	v = u
H:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = b ^ ae - ae
	af = 8
	*(*int32)(unsafe.Add(a, uint32(v+af))) = int32(uint32(b)>>30)&2 | af
	k = v
	goto b
F:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto I
	}
	aP = Fn4137(m)
	a = m.M
	k = 0
	goto b
G:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aO = Fn4137(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ad + 1
J:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	v = j
	goto H
I:
	ag = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ah + 1
K:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	A = g + 12
	B = b ^ ag - ag
L:
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 1073741823
	ai = int32(uint32(B) >> 30)
	if ai != 0 {
		A = A + 4
		B = ai
		goto L
	}
	k = g
	goto b
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aa, c, ab, ac, ad, e, ae, af, ag, t, ah, b, ai, u, aj int32
	var f, v, w, x, y, z, A, ak, al, am, B, C, j, D, an, E int32
	var d, k, ao, F, G, ap, l, p, H, I, q, J, K, g, h, L int32
	var N, O, P, Q, R, S, aq, ar, i, n, T, U, as, V, at, W int32
	var au, X, av, r, Y, Z, o int32
	_ = ah
	if l2 == 2 {
		goto f
	}
	s = 2
	aa = Fn4245(m, 16873840, l2, s, s)
	a = m.M
	if aa == 0 {
		return 0
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 != 0 {
		goto g
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 20198636 {
		goto h
	}
	t = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16873840
	ah = Fn4103(m, ae, 16847981, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ai != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto k
	}
	return b
h:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	t = ag
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
l:
	w = 0
	x = Fn2162(m, f, b, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	if x < 0 {
		o = w
		goto a
	}
	if x != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto n
	}
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return b
a:
	return o
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak != 0 {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, am, 16929531)
	a = m.M
	return al
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
o:
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	E = an
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < k {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, ao, 16929531)
	a = m.M
	r = -1
c:
	if r == 0 {
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		o = d
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		o = d
		goto a
	}
	Fn2144(m, j)
	a = m.M
	o = d
	goto a
q:
	F = k >> 1
	if F <= d {
		W = d
		goto r
	}
	G = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	l = ap
	p = d
s:
	H = 1
	I = p << (uint(H) % 32)
	q = I | H
	J = I + 2
	if k <= J {
		i = q
		n = l
		goto t
	}
	K = 2
	g = *(*int32)(unsafe.Add(a, uint32(l+J<<(uint(K)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l+q<<(uint(K)%32))))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
u:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
v:
	O = Fn2162(m, h, g, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if O < 0 {
		X = -1
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k != aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	i = O ^ 1 + q
	n = ar
t:
	T = 2
	U = n + i<<(uint(T)%32)
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	V = n + p<<(uint(T)%32)
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	if i < F {
		l = n
		p = i
		goto s
	}
	W = i
r:
	au = Fn5540(m, c, d, W)
	a = m.M
	X = au
w:
	r = X
	goto c
x:
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, av, 16881473)
	a = m.M
	r = -1
	goto c
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aa, c, ab, ac, ad, e, ae, af, ag, t, ah, b, ai, u, aj int32
	var f, v, w, x, y, z, A, ak, al, am, B, C, j, D, an, E int32
	var d, k, ao, F, G, ap, l, p, H, I, q, J, K, g, h, L int32
	var N, O, P, Q, R, S, aq, ar, i, n, T, U, as, V, at, W int32
	var au, X, av, r, Y, Z, o int32
	_ = ah
	if l2 == 2 {
		goto f
	}
	s = 2
	aa = Fn4245(m, 16785434, l2, s, s)
	a = m.M
	if aa == 0 {
		return 0
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 != 0 {
		goto g
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 20198636 {
		goto h
	}
	t = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16785434
	ah = Fn4103(m, ae, 16847981, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ai != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto k
	}
	return b
h:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+12)))
	t = ag
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
l:
	w = 0
	x = Fn2162(m, b, f, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	if x < 0 {
		o = w
		goto a
	}
	if x != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto n
	}
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return b
a:
	return o
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak != 0 {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, am, 16929531)
	a = m.M
	return al
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
o:
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	E = an
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < k {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, ao, 16929531)
	a = m.M
	r = -1
c:
	if !(r <= -1) {
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		o = d
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		o = d
		goto a
	}
	Fn2144(m, j)
	a = m.M
	o = d
	goto a
q:
	F = k >> 1
	if F <= d {
		W = d
		goto r
	}
	G = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	l = ap
	p = d
s:
	H = 1
	I = p << (uint(H) % 32)
	q = I | H
	J = I + 2
	if k <= J {
		i = q
		n = l
		goto t
	}
	K = 2
	g = *(*int32)(unsafe.Add(a, uint32(l+q<<(uint(K)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l+J<<(uint(K)%32))))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
u:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
v:
	O = Fn2162(m, h, g, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if O < 0 {
		X = -1
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k != aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	i = O ^ 1 + q
	n = ar
t:
	T = 2
	U = n + i<<(uint(T)%32)
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	V = n + p<<(uint(T)%32)
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(V))) = as
	if i < F {
		l = n
		p = i
		goto s
	}
	W = i
r:
	au = Fn5549(m, c, d, W)
	a = m.M
	X = au
w:
	r = X
	goto c
x:
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, av, 16881473)
	a = m.M
	r = -1
	goto c
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, p, h, q, r, Q, s, t, u, v, c, w, x, i, j int32
	var y, b, z, A, B, C, D, d, E, F, k, l, G, n, H, I int32
	var R, J, K, L, N, e, O, P, S, o int32
	if !(1 <= l2) {
		return 2
	}
	switch l1 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	i = l0
	j = 2
	y = l2
h:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if 94 < uint32(b+-32) {
		goto i
	}
	z = 2
	if b == 34 {
		goto j
	}
	A = 1
k:
	if b == 92 {
		goto l
	}
	B = A
m:
	d = B
b:
	if d^2147483647 < j {
		goto a
	}
	E = d + j
	F = y + -1
	if F != 0 {
		i = i + 4
		j = E
		y = F
		goto h
	}
	o = E
c:
	return o
a:
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, S, 16918817)
	a = m.M
	return -1
g:
	k = l0
	l = l1
	G = l2
n:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32((n+-32)&65535) < 95 {
		goto o
	}
	H = 6
	I = (n + -8) & 65535
	if uint32(H) <= uint32(I) {
		e = H
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[82]))))
	e = R
d:
	if e^2147483647 < l {
		goto a
	}
	O = e + l
	P = G + -1
	if P != 0 {
		k = k + 2
		l = O
		G = P
		goto n
	}
	o = O
	goto c
f:
	f = l0
	g = 2
	p = l2
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((h+-32)&255) < 95 {
		goto q
	}
	q = 6
	r = (h + -8) & 255
	if uint32(q) <= uint32(r) {
		c = q
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[82]))))
	c = Q
e:
	if c^2147483647 < g {
		goto a
	}
	w = c + g
	x = p + -1
	if x != 0 {
		f = f + 1
		g = w
		p = x
		goto p
	}
	o = w
	goto c
q:
	s = 2
	t = h & 255
	if t == 34 {
		goto r
	}
	u = 1
s:
	if t == 92 {
		goto t
	}
	v = u
u:
	c = v
	goto e
r:
	u = s
	goto s
t:
	v = s
	goto u
i:
	C = b + -8
	if 5 < uint32(C) {
		goto v
	}
	if int32(base.Ui32(int32(55))>>(uint(C&255)%32))&1 != 0 {
		d = 2
		goto b
	}
v:
	if 65535 < uint32(b) {
		goto w
	}
	D = 6
x:
	d = D
	goto b
j:
	A = z
	goto k
l:
	B = z
	goto m
w:
	D = 12
	goto x
o:
	J = 2
	K = n & 65535
	if K == 34 {
		goto y
	}
	L = 1
z:
	if K == 92 {
		goto A
	}
	N = L
B:
	e = N
	goto d
y:
	L = J
	goto z
A:
	N = J
	goto B
}
func Fn5572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, h, c, y, g, i, z, A, B, C, D, E, j, d, F, b int32
	var G, f, k, l, n, H, o, I, p, J, q, K, r, L, s, N int32
	var t, O, u, v, w, e int32
	x = m.G0
	h = 16
	c = x - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	y = m.G0
	g = y - h
	m.G0 = g
	if l1 == 0 {
		goto c
	}
	i = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&i == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if C&536870912 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = Fn4235(m, l1+16, D, l2, 0, 16867831, 20438668, g+12)
	a = m.M
	j = E
e:
	m.G0 = g + 16
	if j != 0 {
		goto f
	}
	e = 0
b:
	m.G0 = c + 16
	return e
f:
	d = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if b == d {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn2166(m, G, 16798100)
	a = m.M
	if f == 0 {
		goto a
	}
	k = Fn2163(m, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		o = k
		goto g
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	o = H
g:
	if base.I32_extend8_s(o) < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = Fn2166(m, I, 16895708)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	if p == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = Fn2166(m, J, 16895720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = q
	if q == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = Fn2166(m, K, 16895697)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	if r == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = Fn2166(m, L, 16802085)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	if s == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = Fn2166(m, N, 16791046)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	if t == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn2166(m, O, 16794553)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u
	if u == 0 {
		goto a
	}
	e = b
	goto b
c:
	Fn4147(m, 16961155, 1435)
	a = m.M
	j = 0
	goto e
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		e = d
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = d
		goto b
	}
	Fn2144(m, b)
	a = m.M
	e = d
	goto b
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, f, q, C, g, D, i, E, r, s, j, t, u, F, k int32
	var G, v, H, I, J, K, l, L, N, O, w, d, x, P, Q, y int32
	var R, S, n, T, U, o, z, e, h, p, V, W, X, Y, A, Z int32
	var aa, c int32
	_, _, _, _, _ = K, Q, U, W, aa
	B = m.G0
	b = B - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 20442512
	C = m.G0
	g = C - 16
	m.G0 = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if D&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if E == q {
		l = i
		goto c
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(f+172)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s < 2 {
		goto b
	}
	j = r + 20
	t = s + -1
f:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if F&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(u+448)))
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if G == q {
		l = k
		goto c
	}
d:
	v = t + -1
	if v != 0 {
		j = j + 4
		t = v
		goto f
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = Fn4103(m, J, 16923199, g)
	a = m.M
	l = I
c:
	m.G0 = g + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L != 0 {
		goto g
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, O, 16947183)
	a = m.M
	c = N
a:
	m.G0 = b + 64
	return c
g:
	w = 12
	d = *(*int32)(unsafe.Add(a, uint32(l+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if l4 != x {
		P = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
		Q = Fn4103(m, P, 17033501, b+48)
		a = m.M
		c = 0
		goto a
	}
	if l2 < 0 {
		goto h
	}
	y = 8
	R = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	e = l2
	h = R
	p = S
i:
	if h <= p-e {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + e
	W = Fn4103(m, V, 17034028, b+32)
	a = m.M
	c = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aa = Fn4103(m, Z, 16871433, b+16)
	a = m.M
	c = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(n+l2 < 1) {
		T = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		U = Fn4103(m, T, 16938024, b)
		a = m.M
		c = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = o + l2
	if z <= -1 {
		goto k
	}
	e = z
	h = n
	p = o
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn5785(m, l0, l3, X+e, d)
	a = m.M
	if Y != 0 {
		goto l
	}
	A = 20198636
m:
	c = A
	goto a
l:
	A = 0
	goto m
}
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, F, G, c, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, d, t, u, v, w, x, y, z, A, B, C, D, b int32
	_ = F
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20198044 {
		goto b
	}
	E = Fn2627(m, e, 20198044)
	a = m.M
	if E != 0 {
		goto b
	}
	F = Fn4136(m)
	a = m.M
	c = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto d
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == 0 {
		goto f
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l == 0 {
		goto g
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if o == 0 {
		goto h
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if q == 0 {
		goto i
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if s == 0 {
		goto j
	}
	d = s
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u == 0 {
		goto l
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if w == 0 {
		goto m
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
m:
	if t != 0 {
		d = t
		goto k
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if y == 0 {
		goto n
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if A == 0 {
		goto o
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if C == 0 {
		goto p
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
p:
	b = 0
a:
	return b
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = G
	goto c
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, e, B, C, f, h, i, D, j, k, r, l, E, n, g, F int32
	var G, s, H, t, I, J, u, K, v, L, N, w, x, c int32
	var b, O, P, o, Q, R, d, y, p, z, q int64
	_, _ = E, N
	A = m.G0
	e = A - 16
	m.G0 = e
	if l2 != 20198636 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+100))))
	if B == 0 {
		goto d
	}
	c = l1 + 48
a:
	m.G0 = e + 16
	return c
c:
	C = Fn5912(m, l2, e+8)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2+23))))
	b = *(*int64)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+32)))
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	if O <= b {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	c = D
	goto a
d:
	c = l0 + 28
	goto a
b:
	s = l1 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+92))))
	if H != 0 {
		c = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
	u = I<<8 | J
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = m.T0[K].(func(*base.Module, int32, int32) int64)(m, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	R = m.T0[L].(func(*base.Module, int32, int32) int64)(m, v, u)
	a = m.M
	d = int64(*(*int32)(unsafe.Add(a, uint32(l1+80))))
	N = base.B2i32(f == base.B2i32(-1 < d))
	if f == base.B2i32(-1 < d) {
		goto f
	}
	y = d
g:
	p = Q + y
	if f == base.B2i32(-1 < d) {
		goto h
	}
	z = 0
i:
	q = R - z
	if q <= p {
		goto j
	}
	w = base.B2i32(p <= b) & base.B2i32(b < q)
k:
	if w != 0 {
		goto l
	}
	x = 0
m:
	c = s + x
	goto a
e:
	P = *(*int64)(unsafe.Add(a, uint32(i+h<<3+-8)))
	if P < b {
		goto b
	}
	j = h
	k = 0
n:
	r = 1
	l = int32(uint32(j+k) >> (uint(r) % 32))
	o = *(*int64)(unsafe.Add(a, uint32(i+l<<3)))
	E = base.B2i32(b < o)
	if b < o {
		goto o
	}
	n = l + r
p:
	if b < o {
		goto q
	}
	g = j
r:
	if uint32(n) < uint32(g) {
		j = g
		k = n
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	G = *(*int32)(unsafe.Add(a, uint32(F+g<<2+-4)))
	c = G
	goto a
o:
	n = k
	goto p
q:
	g = l
	goto r
j:
	w = base.B2i32(b < q) | base.B2i32(p <= b)
	goto k
f:
	y = 0
	goto g
h:
	z = d
	goto i
l:
	x = 16
	goto m
}
func Fn5920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, f, b, q, g, h, i, j, r, s, k, l, n, o, p, t int32
	var u, d, e, v, w, x, y, z, A, B, C int32
	c = Fn5922(m, l0, l3)
	a = m.M
	if c == 0 {
		goto a
	}
	f = 0
	b = Fn5922(m, l0, f)
	a = m.M
	if b == f {
		d = f
		e = f
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
h:
	if l2 != 0 {
		goto i
	}
	g = 0
	k = g
	l = g
	n = g
	o = g
	p = 1
e:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l7)+45)) = uint16(t)
	*(*uint8)(unsafe.Add(a, uint32(l7)+44)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l7)+40)) = l6
	*(*int32)(unsafe.Add(a, uint32(l7)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(l7)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l7)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l7)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l7))) = c
	*(*uint8)(unsafe.Add(a, uint32(l7)+47)) = uint8(t)
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	if b == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	return
g:
	d = l1
	e = u
	goto d
i:
	h = Fn5922(m, l0, l4)
	a = m.M
	if h == 0 {
		u = 0
		goto g
	}
	i = l4 - l3
	j = Fn5922(m, l0, i)
	a = m.M
	if j == 0 {
		u = h
		goto g
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		k = j
		l = l4
		n = i
		o = h
		p = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
	k = j
	l = l4
	n = i
	o = h
	p = r
	goto e
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, i, E, o, F, p, G, q, r, j, H, s, I, t, J int32
	var u, k, K, v, L, w, N, x, O, P, Q, R, S, f, l, T int32
	var U, g, V, y, e, z int32
	var W, A, b, X, B, c, Y, C, d, h float64
	if l2 == 3 {
		goto f
	}
	n = 3
	D = Fn4245(m, 16962775, l2, n, n)
	a = m.M
	if D == 0 {
		return 0
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if E != 20182860 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(i+8)))
	b = W
b:
	r = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	H = *(*int32)(unsafe.Add(a, uint32(j+r)))
	if H != 20182860 {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(j+8)))
	c = X
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if K != 20182860 {
		goto i
	}
	Y = *(*float64)(unsafe.Add(a, uint32(k+8)))
	d = Y
d:
	h = Fn12579(m, b, c, d)
	a = m.M
	if uint64(base.I64_reinterpret_f64(h)<<1) <= 18437736874454810623 {
		goto a
	}
	if base.F64_eq(h, h) != 0 {
		goto j
	}
	if base.F64_ne(b, b)|base.F64_ne(c, c) != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, P, 16962754)
	a = m.M
	return O
g:
	A = Fn1341(m, i)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		b = A
		goto b
	}
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if p == o {
		q = o
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = G
k:
	if q == 0 {
		b = float64(-1)
		goto b
	}
	return 0
h:
	B = Fn1341(m, j)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		c = B
		goto c
	}
	s = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == s {
		u = s
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
l:
	if u == 0 {
		c = float64(-1)
		goto c
	}
	return 0
i:
	C = Fn1341(m, k)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto d
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if w == v {
		x = v
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = N
m:
	if x == 0 {
		d = float64(-1)
		goto d
	}
	return 0
a:
	S = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if l == S {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = U + -1
	e = l
e:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = h
	z = e
o:
	return z
j:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, R, 16962738)
	a = m.M
	return Q
n:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4137(m)
		a = m.M
		z = V
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20182860
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < y {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = y + 1
	e = g
	goto e
}
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ad, b, B, ae, C, af, ag, D, E, ah, F, ai, G, e, t int32
	var aj, H, I, k, J, K, l, L, N, O, n, f, u, P, ak, Q int32
	var al, v, R, S, T, w, o, p, am, x, U, V, an, ao, W, X int32
	var Y, c, ap, q, r, aq, ar, g, as, Z, s, aa, d, at, ab, y int32
	var z, ac, h, i, au int32
	var j int64
	_, _ = as, at
	A = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if l2 == 2 {
		goto f
	}
	B = 2
	ae = Fn4245(m, 16784990, l2, B, B)
	a = m.M
	if ae == 0 {
		i = A
		goto a
	}
f:
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn516(m, af, b+16, C)
	a = m.M
	if ag != 0 {
		i = C
		goto a
	}
	D = 0
	E = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	F = Fn1665(m, ah, b+12, E, 23)
	a = m.M
	if F < D {
		i = D
		goto a
	}
	if uint32(F) < 5 {
		goto g
	}
	ai = 0
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	e = Fn3052(m, 16929885)
	a = m.M
	if e != 0 {
		goto h
	}
	O = -1
i:
	if O < 0 {
		i = ai
		goto a
	}
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 1 {
		c = n
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&1 != 0 {
		goto j
	}
	v = n
	R = u
	S = f
k:
	if f == 1 {
		c = v
		goto d
	}
	T = S + 2
	w = v
	o = R
l:
	p = 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(w)>>(uint(p)%32))^am)<<(uint(x)%32))+uint32(_consts[83]))))
	V = 65280
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o+x))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(w<<(uint(p)%32)&V^U)>>(uint(p)%32))^an)<<(uint(x)%32))+uint32(_consts[83]))))
	W = U<<(uint(p)%32)&V ^ ao
	X = 2
	Y = T + -2
	if X < Y {
		T = Y
		w = W
		o = o + X
		goto l
	}
	c = W
d:
	if 1024 < uint32(c) {
		goto m
	}
	h = c<<4 + 20252432
b:
	i = h
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto n
	}
	Fn515(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return i
h:
	t = 0
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	if G != 0 {
		goto o
	}
	H = aj
p:
	I = 0
	k = Fn3416(m, e, H, 1, I, I)
	a = m.M
	if k != 0 {
		goto q
	}
	l = -1
c:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	O = l
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		l = t
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		l = t
		goto c
	}
	Fn2144(m, k)
	a = m.M
	l = t
	goto c
o:
	H = G
	goto p
j:
	P = 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(n)>>(uint(P)%32))^ak)<<(uint(Q)%32))+uint32(_consts[83]))))
	v = n<<(uint(P)%32)&65280 ^ al
	R = u + Q
	S = f + -1
	goto k
m:
	if 1073741823 < uint32(c) {
		goto r
	}
	ap = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if r == ap {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = ar + -1
	Fn2197(m, r)
	a = m.M
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = c
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(s+aa))) = aa
	h = s
	goto b
r:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto u
	}
	at = Fn4137(m)
	a = m.M
	h = 0
	goto b
s:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		as = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Z + 1
v:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	s = g
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ab + 1
w:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	y = c
	z = d + 12
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = y & 1073741823
	ac = int32(uint32(y) >> 30)
	if ac != 0 {
		y = ac
		z = z + 4
		goto x
	}
	h = d
	goto b
}
func Fn6058(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ab, bh, bi, bj, z, bk, bl, N, bm, I, ac, bn, bo, ad, bp int32
	var bq, ae, br, bs, bt, bu, A, af, ag, O, bv, J, ah, bw, bx, ai int32
	var by, bz, aj, bA, bB, bC, bD, B, ak, r, al, bE, am, P, v, bF int32
	var an, ao, ap, C, bG, bH, bI, d, bJ, aq, ar, Q, e, bK, as, at int32
	var au, D, bL, bM, bN, f, bO, av, aw, R, g, bP, ax, ay, az, E int32
	var bQ, bR, bS, h, bT, aA, aB, S, i, bU, aC, aD, aE, F, bV, bW int32
	var bX, j, bY, aF, aG, T, k, bZ, aH, aI, aJ, s, aK, b0, aL, U int32
	var w, b1, aM, aN, aO, t, aP, b2, aQ, V, x, b3, aR, aS, aT, G int32
	var b4, b5, b6, l, b7, aU, aV, W, n, b8, aW, aX, aY, u, aZ, b9 int32
	var a0, X, y, ca, a1, a2, a3, H, cb, cc, cd, o, ce, a4, a5, Y int32
	var p, cf, a6, a7, cg, K, L, ch, ci, a8, q, a9, ba, bb, bc, bd int32
	var Z, be, cj, bf, ck, aa, bg, b int32
	_, _, _ = bi, bt, bC
	c = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 20198044 {
		goto z
	}
	bh = Fn2627(m, ab, 20198044)
	a = m.M
	if bh != 0 {
		goto z
	}
	bi = Fn4136(m)
	a = m.M
	z = 0
C:
	if z == 0 {
		b = c
		goto a
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	N = Fn4149(m, 16864138, bl, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	bm = m.G0
	I = bm - 16
	m.G0 = I
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 20198044 {
		goto A
	}
	bn = Fn2627(m, ac, 20198044)
	a = m.M
	if bn != 0 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bo, 16923486)
	a = m.M
	A = -1
b:
	m.G0 = I + 16
	if A < 0 {
		b = c
		goto a
	}
	af = 4
	ag = 0
	O = Fn4149(m, 16913685, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+af))) = O
	bv = m.G0
	J = bv - 16
	m.G0 = J
	ah = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ah == 20198044 {
		goto B
	}
	bw = Fn2627(m, ah, 20198044)
	a = m.M
	if bw != 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bx, 16923486)
	a = m.M
	B = -1
c:
	m.G0 = J + 16
	if B < 0 {
		b = c
		goto a
	}
	ak = 64
	r = Fn2372(m, 81)
	a = m.M
	if r == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20154224
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = al + 1
E:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ak
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(r+80))) = uint8(bE)
	P = r
F:
	base.MemoryCopy(m, P+16, int32(17588864), ak)
	v = P
G:
	bF = Fn4654(m, l0, 16972443, v)
	a = m.M
	if v == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
d:
	if bF < 0 {
		b = c
		goto a
	}
	ap = 16967055
	C = Fn12685(m, ap)
	a = m.M
	if uint32(C) < 2147483631 {
		goto H
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, bH, 16900434)
	a = m.M
	e = bG
e:
	bK = Fn4654(m, l0, 16972435, e)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	if bK < 0 {
		b = c
		goto a
	}
	au = 16781254
	D = Fn12685(m, au)
	a = m.M
	if uint32(D) < 2147483631 {
		goto I
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, bM, 16900434)
	a = m.M
	g = bL
g:
	bP = Fn4654(m, l0, 16972374, g)
	a = m.M
	if g == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	if bP < 0 {
		b = c
		goto a
	}
	az = 16966990
	E = Fn12685(m, az)
	a = m.M
	if uint32(E) < 2147483631 {
		goto J
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, bR, 16900434)
	a = m.M
	i = bQ
i:
	bU = Fn4654(m, l0, 16972362, i)
	a = m.M
	if i == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	if bU < 0 {
		b = c
		goto a
	}
	aE = 16859938
	F = Fn12685(m, aE)
	a = m.M
	if uint32(F) < 2147483631 {
		goto K
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, bW, 16900434)
	a = m.M
	k = bV
k:
	bZ = Fn4654(m, l0, 16972327, k)
	a = m.M
	if k == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
l:
	if bZ < 0 {
		b = c
		goto a
	}
	aJ = 85
	s = Fn2372(m, 102)
	a = m.M
	if s == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20154224
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aK + 1
M:
	Fn2197(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aJ
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+101))) = uint8(b0)
	U = s
N:
	base.MemoryCopy(m, U+16, int32(17589760), aJ)
	w = U
O:
	b1 = Fn4654(m, l0, 16972419, w)
	a = m.M
	if w == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto m
	}
	Fn2144(m, w)
	a = m.M
m:
	if b1 < 0 {
		b = c
		goto a
	}
	aO = 85
	t = Fn2372(m, 102)
	a = m.M
	if t == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20154224
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aP + 1
Q:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aO
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+101))) = uint8(b2)
	V = t
R:
	base.MemoryCopy(m, V+16, int32(17588992), aO)
	x = V
S:
	b3 = Fn4654(m, l0, 16972402, x)
	a = m.M
	if x == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto n
	}
	Fn2144(m, x)
	a = m.M
n:
	if b3 < 0 {
		b = c
		goto a
	}
	aT = 17051488
	G = Fn12685(m, aT)
	a = m.M
	if uint32(G) < 2147483631 {
		goto T
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, b5, 16900434)
	a = m.M
	n = b4
o:
	b8 = Fn4654(m, l0, 16972389, n)
	a = m.M
	if n == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto p
	}
	Fn2144(m, n)
	a = m.M
p:
	if b8 < 0 {
		b = c
		goto a
	}
	aY = 32
	u = Fn2372(m, 49)
	a = m.M
	if u == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20154224
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aZ + 1
V:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aY
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+48))) = uint8(b9)
	X = u
W:
	base.MemoryCopy(m, X+16, int32(17590208), aY)
	y = X
X:
	ca = Fn4654(m, l0, 16972459, y)
	a = m.M
	if y == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto q
	}
	Fn2144(m, y)
	a = m.M
q:
	if ca < 0 {
		b = c
		goto a
	}
	a3 = 16969919
	H = Fn12685(m, a3)
	a = m.M
	if uint32(H) < 2147483631 {
		goto Y
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, cc, 16900434)
	a = m.M
	p = cb
r:
	cf = Fn4654(m, l0, 16972343, p)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto s
	}
	Fn2144(m, p)
	a = m.M
s:
	if cf < 0 {
		b = c
		goto a
	}
	cg = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	if L == cg {
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35]))) = ci + -1
	Fn2197(m, L)
	a = m.M
	q = L
aa:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = q + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = q + -4
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | cj&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = a9
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = a9
	bf = ba + 3824
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	aa = q
ab:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aa
	if aa != 0 {
		goto ac
	}
	bg = -1
ad:
	b = bg
a:
	return b
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = bj
	goto C
A:
	if N != 0 {
		goto ae
	}
	ad = -1
	bp = Fn4117(m)
	a = m.M
	if bp != 0 {
		A = ad
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bq, 16986391)
	a = m.M
	A = ad
	goto b
ae:
	ae = Fn2105(m, l0)
	a = m.M
	if ae == 0 {
		br = *(*int32)(unsafe.Add(a, _consts[12]))
		bs = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(I))) = bs
		bt = Fn4103(m, br, 16964383, I)
		a = m.M
		A = -1
		goto b
	}
	bu = Fn1870(m, ae, 16864160, N)
	a = m.M
	A = bu
	goto b
B:
	if O != 0 {
		goto af
	}
	ai = -1
	by = Fn4117(m)
	a = m.M
	if by != 0 {
		B = ai
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bz, 16986391)
	a = m.M
	B = ai
	goto c
af:
	aj = Fn2105(m, l0)
	a = m.M
	if aj == 0 {
		bA = *(*int32)(unsafe.Add(a, _consts[12]))
		bB = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = bB
		bC = Fn4103(m, bA, 16964383, J)
		a = m.M
		B = -1
		goto c
	}
	bD = Fn1870(m, aj, 16913694, O)
	a = m.M
	B = bD
	goto c
ag:
	v = 0
	goto G
D:
	am = Fn4137(m)
	a = m.M
	if am != 0 {
		P = am
		goto F
	}
	goto ag
H:
	switch C {
	case 0:
		Q = 20268832
		goto t
	case 1:
		goto ah
	default:
	}
	d = Fn2372(m, C+17)
	a = m.M
	if d != 0 {
		goto ai
	}
	bJ = Fn4137(m)
	a = m.M
	e = bJ
	goto e
t:
	e = Q
	goto e
ah:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	e = bI*24 + 20268852
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aq + 1
aj:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	ar = C + 1
	if ar == 0 {
		Q = d
		goto t
	}
	base.MemoryCopy(m, d+16, ap, ar)
	Q = d
	goto t
I:
	switch D {
	case 0:
		R = 20268832
		goto u
	case 1:
		goto ak
	default:
	}
	f = Fn2372(m, D+17)
	a = m.M
	if f != 0 {
		goto al
	}
	bO = Fn4137(m)
	a = m.M
	g = bO
	goto g
u:
	g = R
	goto g
ak:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	g = bN*24 + 20268852
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = av + 1
am:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	aw = D + 1
	if aw == 0 {
		R = f
		goto u
	}
	base.MemoryCopy(m, f+16, au, aw)
	R = f
	goto u
J:
	switch E {
	case 0:
		S = 20268832
		goto v
	case 1:
		goto an
	default:
	}
	h = Fn2372(m, E+17)
	a = m.M
	if h != 0 {
		goto ao
	}
	bT = Fn4137(m)
	a = m.M
	i = bT
	goto i
v:
	i = S
	goto i
an:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	i = bS*24 + 20268852
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aA + 1
ap:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = E
	aB = E + 1
	if aB == 0 {
		S = h
		goto v
	}
	base.MemoryCopy(m, h+16, az, aB)
	S = h
	goto v
K:
	switch F {
	case 0:
		T = 20268832
		goto w
	case 1:
		goto aq
	default:
	}
	j = Fn2372(m, F+17)
	a = m.M
	if j != 0 {
		goto ar
	}
	bY = Fn4137(m)
	a = m.M
	k = bY
	goto k
w:
	k = T
	goto k
aq:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	k = bX*24 + 20268852
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aF + 1
as:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = F
	aG = F + 1
	if aG == 0 {
		T = j
		goto w
	}
	base.MemoryCopy(m, j+16, aE, aG)
	T = j
	goto w
at:
	w = 0
	goto O
L:
	aL = Fn4137(m)
	a = m.M
	if aL != 0 {
		U = aL
		goto N
	}
	goto at
au:
	x = 0
	goto S
P:
	aQ = Fn4137(m)
	a = m.M
	if aQ != 0 {
		V = aQ
		goto R
	}
	goto au
T:
	switch G {
	case 0:
		W = 20268832
		goto x
	case 1:
		goto av
	default:
	}
	l = Fn2372(m, G+17)
	a = m.M
	if l != 0 {
		goto aw
	}
	b7 = Fn4137(m)
	a = m.M
	n = b7
	goto o
x:
	n = W
	goto o
av:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	n = b6*24 + 20268852
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20154224
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aU + 1
ax:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = G
	aV = G + 1
	if aV == 0 {
		W = l
		goto x
	}
	base.MemoryCopy(m, l+16, aT, aV)
	W = l
	goto x
ay:
	y = 0
	goto X
U:
	a0 = Fn4137(m)
	a = m.M
	if a0 != 0 {
		X = a0
		goto W
	}
	goto ay
Y:
	switch H {
	case 0:
		Y = 20268832
		goto y
	case 1:
		goto az
	default:
	}
	o = Fn2372(m, H+17)
	a = m.M
	if o != 0 {
		goto aA
	}
	ce = Fn4137(m)
	a = m.M
	p = ce
	goto r
y:
	p = Y
	goto r
az:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	p = cd*24 + 20268852
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20154224
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = a4 + 1
aB:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = H
	a5 = H + 1
	if a5 == 0 {
		Y = o
		goto y
	}
	base.MemoryCopy(m, o+16, a3, a5)
	Y = o
	goto y
Z:
	a8 = Fn4220(m, 20190240)
	a = m.M
	if a8 != 0 {
		q = a8
		goto aa
	}
	Fn1777(m, 20193444)
	a = m.M
	aa = 0
	goto ab
ac:
	bg = 0
	goto ad
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, j, K, h, k, e, o, p, q, L, b, N, r, O, f, l int32
	var s, P, Q, R, t, S, T, U, u, V, v, W, g, w, X, Y int32
	var x, d, Z, i, aa, y, z, ab, ac, ad, ae, af, A, ag, n, c int32
	var B, C, D, E, F, ah, G, H, I int32
	_, _ = ae, ah
	J = m.G0
	j = J - 16
	m.G0 = j
	if l4 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	k = K
c:
	e = 0
	o = Fn4244(m, l2, l3, e, l4, 20458620, e, 1, e, e, j+12)
	a = m.M
	if o == e {
		I = e
		goto g
	}
	p = o
	q = k
h:
	if l3 == 0-q {
		b = 20198636
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	b = L
i:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if r&268435456 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if O != 1 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = f & 32
	switch int32(uint32(f)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l == 0 {
		goto m
	}
	if f&64 != 0 {
		goto n
	}
	u = 28
o:
	v = b + u
p:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	g = W
b:
	if g == 42 {
		goto q
	}
	w = b
r:
	d = w
a:
	Z = m.G0
	i = Z - 16
	m.G0 = i
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aa&2 != 0 {
		goto s
	}
	z = 16917258
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = Fn4103(m, ad, z, i)
	a = m.M
	A = ac
u:
	m.G0 = i + 16
	ag = *(*int32)(unsafe.Add(a, uint32(A+56)))
	n = 0
	c = Fn4220(m, ag)
	a = m.M
	if c == n {
		G = n
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l0
	D = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = D
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	ah = Fn4137(m)
	a = m.M
	H = 0
y:
	I = H
g:
	m.G0 = j + 16
	return I
f:
	h = 0
	if l2 == h {
		k = h
		goto c
	}
	if uint32(l3) < 2 {
		p = l2
		q = h
		goto h
	}
	k = h
	goto c
j:
	if r&134217728 == 0 {
		d = b
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if X != 1 {
		d = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if Y == 42 {
		goto z
	}
	x = b
A:
	d = x
	goto a
l:
	if l == 0 {
		goto B
	}
	if f&64 != 0 {
		goto C
	}
	t = 28
D:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b+t))))
	g = S
	goto b
k:
	if l == 0 {
		goto E
	}
	if f&64 != 0 {
		goto F
	}
	s = 28
G:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	g = P
	goto b
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	g = R
	goto b
F:
	s = 20
	goto G
B:
	T = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	g = U
	goto b
C:
	t = 20
	goto D
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	v = V
	goto p
n:
	u = 20
	goto o
q:
	w = 20198636
	goto r
z:
	x = 20198636
	goto A
H:
	af = *(*int32)(unsafe.Add(a, uint32(y+12)))
	A = af
	goto u
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if y != 0 {
		goto H
	}
	z = 16923433
	goto t
d:
	H = G
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 34359738368
	Fn4215(m, c)
	a = m.M
	G = c
	goto d
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, x, f, y, z, A, B, k, C, l, g, D, h, E, F int32
	var G, H, I, J, K, L, N, O, P, n, o, p, q, r, s, t int32
	var b, Q, R, S, T, U, u, V, v, w, i, W, j, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, c int32
	if l3 < 1048577 {
		s = l2
		t = l3
		goto b
	}
	d = l2
	e = l3
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	z = *(*int32)(unsafe.Add(a, uint32(y+36)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, d, 1048576, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if k == f {
		l = f
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = C
f:
	if l != 0 {
		c = 0
		goto a
	}
	if A != 0 {
		goto g
	}
	g = l1 + 8
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	h = l0 + 72
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+24)))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(I+32)))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	n = 0
	Fn6399(m, l0, G, K, P, n)
	a = m.M
	return n
a:
	return c
b:
	b = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	S = *(*int32)(unsafe.Add(a, uint32(R+36)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, s, t, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if u == b {
		v = b
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = V
h:
	if v != 0 {
		c = b
		goto a
	}
	if T != 0 {
		c = 20198636
		goto a
	}
	w = 0
	i = l1 + 8
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l0 + 72
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	Fn6399(m, l0, Z, ad, ah, w)
	a = m.M
	c = w
	goto a
c:
	s = r
	t = q
	goto b
g:
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, 20198636)
	a = m.M
d:
	q = e + -1048576
	r = d + 1048576
	if 2097152 < e {
		d = r
		e = q
		goto e
	}
	goto c
	goto c
}
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, p, q, c, e, X, Y, B, Z, aa, f, r, ab, ac, s, C int32
	var k, ad, ae, D, af, ag, g, t, ah, ai, u, E, d, l, F, v int32
	var aj, G, o, H, I, n, ak, al, J, am, an, h, w, ao, ap, x int32
	var K, y, L, N, aq, O, i, ar, as, P, at, au, j, z, av, aw int32
	var A, Q, R, S, ax, T, U, V, b int32
	if !(1 <= l3) {
		return 0
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = l3
	q = W
n:
	c = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	e = c & 255
	if c < 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(X) < uint32(e) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	B = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < Y-B {
		f = B
		goto c
	}
p:
	Z = Fn2996(m, l4, 1, e)
	a = m.M
	if 0 <= Z {
		goto q
	}
	C = -1
r:
	if C < 0 {
		goto b
	}
s:
	R = 1
	S = -1
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = ax + R
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	U = 0
	V = p + S
	if U < V {
		p = V
		q = T
		goto n
	}
	b = U
a:
	return b
d:
	R = 2
	S = -2
	goto t
b:
	b = -4
	goto a
o:
	if 62 < uint32((c+95)&255) {
		goto u
	}
	k = e + 65216
	ad = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ad) < uint32(k) {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ae-D {
		g = D
		goto e
	}
v:
	af = Fn2996(m, l4, 1, k)
	a = m.M
	if 0 <= af {
		goto w
	}
	E = -1
x:
	if 0 <= E {
		goto s
	}
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ab + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r+f<<2))) = e
	s = f
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = s + 1
	C = 0
	goto r
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = aa
	goto c
z:
	*(*uint16)(unsafe.Add(a, uint32(r+f<<1))) = uint16(e)
	s = f
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(e)
	ac = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = ac
	goto f
u:
	if base.B2i32(c != -128)&base.B2i32(uint32(c) < 4294967200) != 0 {
		goto g
	}
	if uint32((c+32)&255) <= 10 {
		goto g
	}
	return 1
e:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ah + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = k
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	E = 0
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = ag
	goto e
B:
	*(*uint16)(unsafe.Add(a, uint32(t+g<<1))) = uint16(k)
	u = g
	goto h
A:
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(k)
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = ai
	goto h
g:
	if p == 1 {
		return -2
	}
	d = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
	if uint32(l) < 64 {
		b = d
		goto a
	}
	if uint32(l+-253) < 3 {
		b = d
		goto a
	}
	if l == 127 {
		b = d
		goto a
	}
	if base.I32_extend8_s(l) < 0 {
		goto C
	}
	F = -64
D:
	v = F + l
	aj = base.B2i32(93 < uint32(v&255))
	if 93 < uint32(v&255) {
		goto E
	}
	G = 33
F:
	o = (G + v) & 255
	if uint32(c) < 4294967264 {
		goto G
	}
	H = 63
H:
	I = (H+c)<<1 | aj
	if I&255 != 0 {
		goto i
	}
	if o != 64 {
		goto i
	}
	n = 65340
	ak = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ak) < uint32(n) {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	J = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < al-J {
		h = J
		goto j
	}
I:
	am = Fn2996(m, l4, 1, n)
	a = m.M
	if 0 <= am {
		goto J
	}
	K = -1
K:
	if K < 0 {
		goto b
	}
	goto d
C:
	F = -65
	goto D
E:
	G = -61
	goto F
i:
	y = (I + 33) & 255 << 3
	L = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	if L == 0 {
		b = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[91]))))
	if uint32(o) < uint32(N) {
		b = d
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[92]))))
	if uint32(aq) < uint32(o) {
		b = d
		goto a
	}
	O = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L+(o-N)<<(uint(O)%32)))))
	if i == 65534 {
		b = O
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ar) < uint32(i) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	P = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < as-P {
		j = P
		goto k
	}
L:
	at = Fn2996(m, l4, 1, i)
	a = m.M
	if 0 <= at {
		goto M
	}
	Q = -1
N:
	if 0 <= Q {
		goto d
	}
	goto b
G:
	H = 127
	goto H
j:
	w = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ao + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w+h<<2))) = n
	x = h
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = x + 1
	K = 0
	goto K
J:
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = an
	goto j
P:
	*(*uint16)(unsafe.Add(a, uint32(w+h<<1))) = uint16(n)
	x = h
	goto l
O:
	*(*uint8)(unsafe.Add(a, uint32(w+h))) = uint8(n)
	ap = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = ap
	goto l
k:
	z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	av = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch av + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(z+j<<2))) = i
	A = j
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = A + 1
	Q = 0
	goto N
M:
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = au
	goto k
R:
	*(*uint16)(unsafe.Add(a, uint32(z+j<<1))) = uint16(i)
	A = j
	goto m
Q:
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(i)
	aw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	A = aw
	goto m
}
func Fn6557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, b, c, q, r, s, h, t, u, N, v, O, k, P, Q, R int32
	var i, S, w, x, T, U, V, W, X, y, Y, l, n, d, Z, z int32
	var A, e, aa, j, B, C, o, D, E, f, F, G, H, ab, p, ac int32
	var I, ad, J, K, g int32
	_ = W
	L = m.G0
	b = L - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	if l3 != 1 {
		goto c
	}
	if l4 == 0 {
		s = l2
		goto g
	}
c:
	c = 0
	q = 1
	r = Fn4244(m, l2, l3, c, l4, 20461556, q, q, c, c, b+4)
	a = m.M
	if r == c {
		g = c
		goto a
	}
	s = r
g:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if N&32 != 0 {
		k = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if v == 0 {
		k = t
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+12)))
	k = base.B2i32(O != 0)
d:
	if k != 0 {
		goto h
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Q, 16801195)
	a = m.M
	g = P
a:
	m.G0 = b + 16
	return g
h:
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto i
	}
	x = 16917258
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = Fn4103(m, V, x, i)
	a = m.M
	y = U
k:
	m.G0 = i + 16
	Y = Fn565(m, h)
	a = m.M
	if Y < 1 {
		goto l
	}
	l = 0
	n = l
m:
	d = Fn506(m, h, n)
	a = m.M
	if d == 0 {
		g = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y+20)))
	z = 1
	A = 0
	e = Fn6529(m, l0, d, A)
	a = m.M
	if e == A {
		f = z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = Fn873(m, Z, b+8, -2147483646, 0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	if j == 0 {
		f = z
		goto b
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		f = o
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		f = o
		goto b
	}
	Fn2144(m, j)
	a = m.M
	f = o
b:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if f != 0 {
		g = l
		goto a
	}
	H = n + 1
	ab = Fn565(m, h)
	a = m.M
	if H < ab {
		n = H
		goto m
	}
l:
	p = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if I == p {
		J = p
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ad
n:
	if J != 0 {
		goto o
	}
	K = 20198636
p:
	g = K
	goto a
q:
	X = *(*int32)(unsafe.Add(a, uint32(w+12)))
	y = X
	goto k
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if w != 0 {
		goto q
	}
	x = 16923433
	goto j
o:
	K = p
	goto p
}
func Fn6563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, p, e, A, B, C, b, D, E, F, q, G, r, H, I, J int32
	var d, f, s, K, L, N, t, O, P, Q, u, R, v, S, c, g int32
	var h, i, j, T, U, k, l, V, W, n, w, X, Y, x, Z, y int32
	var o int32
	_, _ = G, J
	z = m.G0
	p = 16
	e = z - p
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&p != 0 {
		goto c
	}
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if l1 != 20198636 {
		goto d
	}
	q = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16896243
	G = Fn4103(m, D, 16847981, b)
	a = m.M
	m.G0 = b + 16
	o = 0
b:
	m.G0 = e + 16
	return o
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if r == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn4103(m, I, 16940962, e)
	a = m.M
	o = H
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	q = F
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	u = 28
k:
	v = l1 + u
l:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	c = S
a:
	g = 345
	h = 0
m:
	i = base.I32_div_s(g+h, int32(2))
	j = i * 12
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if uint32(T) <= uint32(c) {
		goto n
	}
	k = i + -1
	l = h
o:
	if l <= k {
		g = k
		h = l
		goto m
	}
	n = 16896303
p:
	w = Fn12685(m, n)
	a = m.M
	if -1 < w {
		goto q
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, Y, 16900328)
	a = m.M
	y = X
r:
	o = y
	goto b
h:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	t = 28
u:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1+t))))
	c = O
	goto a
g:
	if f == 0 {
		goto v
	}
	if d&64 != 0 {
		goto w
	}
	s = 28
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	c = K
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	c = N
	goto a
w:
	s = 20
	goto x
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	c = Q
	goto a
t:
	t = 20
	goto u
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	v = R
	goto l
j:
	u = 20
	goto k
y:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[95])))
	n = W
	goto p
n:
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	if uint32(c) <= uint32(U) {
		goto y
	}
	k = g
	l = i + 1
	goto o
q:
	x = 0
	Z = Fn3050(m, n, w, 1, x, x)
	a = m.M
	y = Z
	goto r
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, c, F, G, H, d, I, J, K, o, L, p, b, N, O int32
	var P, e, Q, R, S, q, T, U, r, V, s, W, t, X, Y, Z int32
	var aa, g, h, u, v, f, ab, w, i, x, y, z, ac, ad, ae, A int32
	var af, ag, ah, ai, j, B, C, k, l, D int32
	_, _, _ = L, T, ai
	if l2 == 2 {
		goto e
	}
	n = 2
	E = Fn4245(m, 16946971, l2, n, n)
	a = m.M
	if E == 0 {
		return 0
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 != 0 {
		goto f
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	if c != 20198636 {
		goto g
	}
	o = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16946971
	L = Fn4103(m, I, 16847981, d)
	a = m.M
	m.G0 = d + 16
	return 0
f:
	p = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	N = *(*int32)(unsafe.Add(a, uint32(b+p)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto i
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if b != 20198636 {
		goto j
	}
	q = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16946971
	T = Fn4103(m, Q, 16847981, e)
	a = m.M
	m.G0 = e + 16
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	o = K
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if U != 0 {
		goto l
	}
	return 20150616
j:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	q = S
	goto k
l:
	r = 0
	V = Fn3169(m, c, 16993355)
	a = m.M
	if V == r {
		g = 1
		h = r
		goto b
	}
	s = 1
	W = Fn3169(m, c, 16993187)
	a = m.M
	if W != 0 {
		goto m
	}
	g = 1
	h = s
b:
	u = Fn6584(m, l0, b, g, h, 0)
	a = m.M
	if u != 1 {
		k = u
		goto a
	}
	if g != 0 {
		goto n
	}
	v = 3199
o:
	f = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, h)
	a = m.M
	if f != 0 {
		goto p
	}
	return 0
m:
	t = 0
	X = Fn3169(m, c, 16992147)
	a = m.M
	if X == 0 {
		g = t
		h = 0
		goto b
	}
	Y = Fn3169(m, c, 16991958)
	a = m.M
	if Y == 0 {
		g = t
		h = s
		goto b
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aa, 16891292)
	a = m.M
	return Z
a:
	if k != 0 {
		goto q
	}
	l = 20150616
r:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
s:
	return l
p:
	ab = m.G0
	w = 16
	i = ab - w
	m.G0 = i
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(f+x)))
	z = *(*int32)(unsafe.Add(a, uint32(b+x)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if ac&w == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if ad&16 == 0 {
		goto c
	}
	if b != f {
		goto t
	}
	j = 0
d:
	m.G0 = i + 16
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		k = j
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		k = j
		goto a
	}
	Fn2144(m, f)
	a = m.M
	k = j
	goto a
n:
	v = 3198
	goto o
c:
	A = 12
	af = *(*int32)(unsafe.Add(a, uint32(y+A)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+A)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = Fn4103(m, ah, 16856136, i)
	a = m.M
	j = -1
	goto d
t:
	ae = Fn3168(m, b, f)
	a = m.M
	j = ae
	goto d
q:
	l = 20150632
	goto r
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, j, k, l, e, A, B, f, C, n, D, E, o, p, q, F int32
	var g, r, h, s, d, t, u, i, v, b, G, H, w, x, y, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	switch z + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Fn4116(m, C, 17004832)
	a = m.M
	return -1
a:
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, H, G, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w <= 1073741823 {
		goto e
	}
	return -1
d:
	n = l1 + 58
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = D & 254
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if p != 0 {
		goto g
	}
	q = 20198636
h:
	F = Fn1100(m, o, q)
	a = m.M
	if 0 <= F {
		goto i
	}
	return -1
c:
	j = l1 + 44
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		b = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if e == 0 {
		goto j
	}
	if e != 20198636 {
		goto k
	}
j:
	A = Fn849(m, l)
	a = m.M
	f = A
l:
	if f != 0 {
		b = f
		goto b
	}
	return -1
k:
	B = Fn862(m, l, e)
	a = m.M
	f = B
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	c = 0
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	h = 1
	s = l1 + 28
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		c = h
		goto a
	}
	Fn2144(m, d)
	a = m.M
	return 1
g:
	q = p
	goto h
e:
	x = -1
	y = w + x
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = x
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	B = Fn1904(m, l0, l1, l2)
	a = m.M
	b = B
a:
	return b
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, am int32
	var an, n, ao, ap, c, aq, e, s, h, ar, t, as, o, at, au, av int32
	var p, u, v, aw, ax, w, j, x, y, ay, az, aA, z, aB, q, A int32
	var B, aC, aD, aE, C, k, D, aF, aG, aH, l, aI, d, aJ, E, F int32
	var G, H, aK, I, aL, J, aM, K, L, aN, aO, aP, aQ, aR, aS, aT int32
	var N, aU, O, P, Q, R, S, i int32
	var f, aV, aW, aX, aY, T, g, U, V, W, X, Y, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 int64
	_, _, _, _, _, _ = aa, af, aj, an, at, aH
	Z = m.G0
	b = Z - 192
	m.G0 = b
	aa = base.B2i32(l2 == -2)
	if l2 == -2 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16802013
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4103(m, ae, 16899296, b)
	a = m.M
	i = ad
b:
	m.G0 = b + 192
	return i
d:
	if l2 == -2 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ag != -1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16802013
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[6]))
		aj = Fn4103(m, ai, 16946683, b+16)
		a = m.M
		i = ah
		goto b
	}
h:
	r = l1 + 40
	if l3 != 0 {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16802013
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		an = Fn4103(m, am, 16869800, b+32)
		a = m.M
		i = al
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, n)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao != 1 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	c = b + 48
	aq = m.G0
	e = aq - 64
	m.G0 = e
	s = Fn12348(m, ap, e)
	a = m.M
	if s == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = s
	o = -1
f:
	m.G0 = e + 64
	k = o
e:
	if n != 0 {
		goto l
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = base.B2i32(l2 != -2)
	if l2 != -2 {
		goto g
	}
	if l3 != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	av = m.G0
	p = av - 16
	m.G0 = p
	u = Fn12405(m, au, p+12, 20539868, 20539872, 1)
	a = m.M
	v = -1
	if u != v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 44
	w = v
n:
	m.G0 = p + 16
	k = w
	goto e
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	T = *(*int64)(unsafe.Add(a, uint32(e)+56))
	g = 1000000000
	U = base.I64_div_u_s(T, g)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)+48))
	W = base.I64_div_u_s(V, g)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+40))
	Y = base.I64_div_u_s(X, g)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Y
	aZ = X - Y*g
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(aZ)
	a0 = V - W*g
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(a0)
	a1 = T - U*g
	*(*uint32)(unsafe.Add(a, uint32(c)+112)) = uint32(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = f
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	t = (ar + -2) & 255
	if 5 < uint32(t) {
		o = h
		goto f
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = as
	o = h
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if l2 != -2 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
o:
	x = b + 48
	y = base.B2i32(l3 == 0)
	if l2 == -2 {
		goto q
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ay != 47 {
		goto r
	}
q:
	az = Fn12435(m, j, x, y)
	a = m.M
	z = az
s:
	k = z
	goto e
m:
	aw = *(*int32)(unsafe.Add(a, _consts[98]))
	ax = Fn12388(m, u, aw, b+48, 1)
	a = m.M
	w = ax
	goto n
p:
	aB = m.G0
	q = aB - 16
	m.G0 = q
	A = Fn12405(m, j, q+12, 20539868, 20539872, 1)
	a = m.M
	B = -1
	if A != B {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 44
	C = B
u:
	m.G0 = q + 16
	k = C
	goto e
r:
	aA = Fn12388(m, l2, j, x, y)
	a = m.M
	z = aA
	goto s
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[98]))
	aE = Fn12388(m, A, aD, b+48, aC)
	a = m.M
	C = aE
	goto u
v:
	if k == 0 {
		goto w
	}
	D = 0
	aF = *(*int32)(unsafe.Add(a, _consts[99]))
	aG = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	aH = Fn4139(m, aF, aG, D)
	a = m.M
	i = D
	goto b
l:
	Fn4781(m, n)
	a = m.M
	goto v
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(l+16)))
	d = Fn2539(m, aI)
	a = m.M
	if d == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+72)))
	E = Fn1648(m, aJ)
	a = m.M
	if E == 0 {
		goto a
	}
	F = 0
	Fn2540(m, d, F, E)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	G = Fn1650(m, a2)
	a = m.M
	if G == F {
		goto a
	}
	Fn2540(m, d, 1, G)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b+48)))
	H = Fn1650(m, a3)
	a = m.M
	if H == 0 {
		goto a
	}
	Fn2540(m, d, 2, H)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b+64)))
	I = Fn1648(m, aK)
	a = m.M
	if I == 0 {
		goto a
	}
	Fn2540(m, d, 3, I)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b+76)))
	J = Fn6804(m, aL)
	a = m.M
	if J == 0 {
		goto a
	}
	Fn2540(m, d, 4, J)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b+80)))
	K = Fn6805(m, aM)
	a = m.M
	if K == 0 {
		goto a
	}
	Fn2540(m, d, 5, K)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b+96)))
	L = Fn1669(m, a4)
	a = m.M
	if L == 0 {
		goto a
	}
	Fn2540(m, d, 6, L)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+144)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aQ = Fn6888(m, l, d, 7, 10, 13, a5, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b+136)))
	aR = Fn6888(m, l, d, 8, 11, 14, a6, aO)
	a = m.M
	if aR < 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b+152)))
	aS = Fn6888(m, l, d, 9, 12, 15, a7, aN)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+104)))
	N = Fn1648(m, aT)
	a = m.M
	if N == 0 {
		goto a
	}
	Fn2540(m, d, 16, N)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b+112)))
	O = Fn1648(m, aU)
	a = m.M
	if O == 0 {
		goto a
	}
	Fn2540(m, d, 17, O)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	P = Fn1650(m, a8)
	a = m.M
	if P == 0 {
		goto a
	}
	Fn2540(m, d, 18, P)
	a = m.M
	S = d
x:
	i = S
	goto b
c:
	S = 0
	goto x
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, P, b, Q, n, t, u, v, R, S, T, e, U, V, W, w int32
	var o, X, Y, p, Z, d, x, y, i, aa, ab, ac, ad, ae, q, r int32
	var j, af, ag, z, A, B, C, ah, D, ai, E, F, s, G, H, f int32
	var aj, ak, al, am, I, an, ao, ap, g, J, aq, ar, c, h, as, K int32
	var L, k, N, O int32
	var at, au, av, aw, ax, ay, az int64
	_, _ = am, ar
	l = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	at = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	if l1 == l {
		goto e
	}
	if l2 != 1 {
		goto e
	}
	if l3 == 0 {
		v = l1
		goto f
	}
e:
	n = 0
	t = 1
	u = Fn4244(m, l1, l2, n, l3, 20469484, t, t, n, n, b+76)
	a = m.M
	if u != 0 {
		v = u
		goto f
	}
	c = 0
	h = l
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2365(m, as)
	a = m.M
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	m.G0 = b + 80
	return h
f:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = Fn6812(m, R, b+16)
	a = m.M
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)+68))
		c = T
		h = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = 0
	W = m.G0
	w = 16
	o = W - w
	m.G0 = o
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Y = Fn5018(m, X, 16864667, 17037674, b)
	a = m.M
	m.G0 = o + w
	if Y < 0 {
		c = e
		h = V
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, p)
	a = m.M
	Z = m.G0
	d = Z - 160
	m.G0 = d
	x = -1
	y = Fn12405(m, U, d+156, 20539840, 20539844, 1)
	a = m.M
	if y == x {
		g = x
		goto b
	}
	i = -1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[108]))
	ac = Fn12399(m, y, ab, d+8, aa)
	a = m.M
	if ac == i {
		g = i
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ad&61440 == 16384 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 54
	g = i
b:
	m.G0 = d + 160
	if p != 0 {
		goto i
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+156))
	r = Fn12685(m, q)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af != 46 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ag != 0 {
		goto g
	}
	z = 1
	A = 0
	B = r + z
	E = B
	F = z
	s = A
	G = B
	H = A
j:
	f = Fn12722(m, E+H+1)
	a = m.M
	if f != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 48
	g = i
	goto b
g:
	C = r + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = base.B2i32(ah != 0)
	ai = Fn12685(m, j)
	a = m.M
	E = C + D
	F = ae
	s = D
	G = C
	H = ai
	goto j
k:
	aj = 47
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	ak = Fn12681(m, f+1, q)
	a = m.M
	if s == 0 {
		goto l
	}
	al = 47
	*(*uint8)(unsafe.Add(a, uint32(f+G))) = uint8(al)
l:
	if F != 0 {
		goto m
	}
	am = Fn12681(m, ak+r+s, j)
	a = m.M
m:
	I = 0
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = f
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if ao == I {
		goto n
	}
	Fn12725(m, an)
	a = m.M
n:
	ap = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(ap)
	g = I
	goto b
o:
	if g != 0 {
		goto p
	}
	c = e
	h = 20198636
	goto a
i:
	Fn4781(m, p)
	a = m.M
	goto o
p:
	J = 0
	aq = *(*int32)(unsafe.Add(a, _consts[99]))
	ar = Fn4139(m, aq, e, J)
	a = m.M
	c = e
	h = J
	goto a
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, aq, p, z, j, K, q, A, ar, k, as, at, au, e, av int32
	var aw, ax, L, ay, b, az, r, aA, s, aB, N, t, aC, B, h, O int32
	var P, Q, R, C, S, T, U, D, V, W, aD, l, X, aE, aF, E int32
	var u, aG, aH, aI, f, aJ, aK, aL, Y, aM, c, aN, v, aO, w, aP int32
	var Z, x, aQ, F, i, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai int32
	var aR, n, aj, aS, aT, aU, ak, y, I, o, J, al, am, an, aV, ao int32
	var g int32
	_, _ = ay, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = l2 + aq + -1
f:
	j = 0
	K = Fn4244(m, l1, l2, j, l3, 20480308, 1, 3, j, j, d+20)
	a = m.M
	if K == j {
		g = j
		goto a
	}
	q = K
	A = z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if A != 0 {
		goto k
	}
	ak = 0
l:
	y = 16999566
	I = ak
g:
	o = Fn3792(m, y)
	a = m.M
	if o != 0 {
		goto m
	}
	ao = 0
n:
	g = ao
a:
	m.G0 = d + 32
	return g
i:
	p = l2 + -1
	if l1 == 0 {
		z = p
		goto f
	}
	if uint32(p) < 3 {
		q = l1
		A = p
		goto j
	}
	z = p
	goto f
k:
	k = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if k != 0 {
		goto o
	}
	E = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 != 0 {
		goto q
	}
	aI = m.G0
	f = aI - 16
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != 20198636 {
		goto r
	}
	Y = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934178
	aM = Fn4103(m, aJ, 16847981, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto t
	}
	au = m.G0
	e = au - 16
	m.G0 = e
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 20198636 {
		goto u
	}
	L = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934178
	ay = Fn4103(m, av, 16847981, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
t:
	b = Fn3114(m, k, d+16)
	a = m.M
	if b == 0 {
		goto w
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto x
	}
	X = b - b
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16867040)
	a = m.M
w:
	g = 0
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = ax
	goto v
z:
	if A == 1 {
		y = b
		I = 0
		goto g
	}
	E = b
	goto p
c:
	X = l - b
	goto y
b:
	O = h + -5
	P = h + -4
A:
	Q = 4
	R = O + Q
	C = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = C
		goto A
	}
	U = R
	D = C
B:
	V = 1
	W = U + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 0 {
		U = W
		D = D + V
		goto B
	}
	l = W
	goto c
x:
	r = b + 1
	if r&3 == 0 {
		h = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		l = r
		goto c
	}
	s = b + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 0 {
		l = s
		goto c
	}
	N = 3
	t = b + N
	if t&N == 0 {
		h = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 0 {
		l = t
		goto c
	}
	B = b + 4
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
q:
	c = Fn3114(m, u, d+12)
	a = m.M
	if c != 0 {
		goto C
	}
	g = 0
	goto a
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Y = aL
	goto s
C:
	if c&3 == 0 {
		i = c
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN != 0 {
		goto D
	}
	aj = c - c
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != aS {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aU, 16867040)
		a = m.M
		g = aT
		goto a
	}
	if E != 0 {
		y = E
		I = c
		goto g
	}
	ak = c
	goto l
e:
	aj = n - c
	goto E
d:
	aa = i + -5
	ab = i + -4
F:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto F
	}
	ag = ad
	H = G
G:
	ah = 1
	ai = ag + ah
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		ag = ai
		H = H + ah
		goto G
	}
	n = ai
	goto e
D:
	v = c + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		n = v
		goto e
	}
	w = c + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		n = w
		goto e
	}
	Z = 3
	x = c + Z
	if x&Z == 0 {
		i = x
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == 0 {
		n = x
		goto e
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto e
	}
	i = F
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	aV = Fn3797(m, ar, J, y, I)
	a = m.M
	ao = aV
	goto n
}
func Fn7143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, aq, p, z, j, K, q, A, ar, k, as, at, au, e, av int32
	var aw, ax, L, ay, b, az, r, aA, s, aB, N, t, aC, B, h, O int32
	var P, Q, R, C, S, T, U, D, V, W, aD, l, X, aE, aF, E int32
	var u, aG, aH, aI, f, aJ, aK, aL, Y, aM, c, aN, v, aO, w, aP int32
	var Z, x, aQ, F, i, aa, ab, ac, ad, G, ae, af, ag, H, ah, ai int32
	var aR, n, aj, aS, aT, aU, ak, y, I, o, J, al, am, an, aV, ao int32
	var g int32
	_, _ = ay, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = l2 + aq + -1
f:
	j = 0
	K = Fn4244(m, l1, l2, j, l3, 20480388, 1, 3, j, j, d+20)
	a = m.M
	if K == j {
		g = j
		goto a
	}
	q = K
	A = z
j:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if A != 0 {
		goto k
	}
	ak = 0
l:
	y = 16999566
	I = ak
g:
	o = Fn3792(m, y)
	a = m.M
	if o != 0 {
		goto m
	}
	ao = 0
n:
	g = ao
a:
	m.G0 = d + 32
	return g
i:
	p = l2 + -1
	if l1 == 0 {
		z = p
		goto f
	}
	if uint32(p) < 3 {
		q = l1
		A = p
		goto j
	}
	z = p
	goto f
k:
	k = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if k != 0 {
		goto o
	}
	E = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 != 0 {
		goto q
	}
	aI = m.G0
	f = aI - 16
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != 20198636 {
		goto r
	}
	Y = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934465
	aM = Fn4103(m, aJ, 16847981, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto t
	}
	au = m.G0
	e = au - 16
	m.G0 = e
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 20198636 {
		goto u
	}
	L = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934465
	ay = Fn4103(m, av, 16847981, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
t:
	b = Fn3114(m, k, d+16)
	a = m.M
	if b == 0 {
		goto w
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto x
	}
	X = b - b
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16867040)
	a = m.M
w:
	g = 0
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = ax
	goto v
z:
	if A == 1 {
		y = b
		I = 0
		goto g
	}
	E = b
	goto p
c:
	X = l - b
	goto y
b:
	O = h + -5
	P = h + -4
A:
	Q = 4
	R = O + Q
	C = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = C
		goto A
	}
	U = R
	D = C
B:
	V = 1
	W = U + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 0 {
		U = W
		D = D + V
		goto B
	}
	l = W
	goto c
x:
	r = b + 1
	if r&3 == 0 {
		h = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		l = r
		goto c
	}
	s = b + 2
	if s&3 == 0 {
		h = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 0 {
		l = s
		goto c
	}
	N = 3
	t = b + N
	if t&N == 0 {
		h = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 0 {
		l = t
		goto c
	}
	B = b + 4
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
q:
	c = Fn3114(m, u, d+12)
	a = m.M
	if c != 0 {
		goto C
	}
	g = 0
	goto a
r:
	aK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Y = aL
	goto s
C:
	if c&3 == 0 {
		i = c
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN != 0 {
		goto D
	}
	aj = c - c
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != aS {
		aT = 0
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aU, 16867040)
		a = m.M
		g = aT
		goto a
	}
	if E != 0 {
		y = E
		I = c
		goto g
	}
	ak = c
	goto l
e:
	aj = n - c
	goto E
d:
	aa = i + -5
	ab = i + -4
F:
	ac = 4
	ad = aa + ac
	G = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = G
		goto F
	}
	ag = ad
	H = G
G:
	ah = 1
	ai = ag + ah
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		ag = ai
		H = H + ah
		goto G
	}
	n = ai
	goto e
D:
	v = c + 1
	if v&3 == 0 {
		i = v
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		n = v
		goto e
	}
	w = c + 2
	if w&3 == 0 {
		i = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		n = w
		goto e
	}
	Z = 3
	x = c + Z
	if x&Z == 0 {
		i = x
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == 0 {
		n = x
		goto e
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto e
	}
	i = F
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(o+20)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
H:
	aV = Fn3799(m, ar, J, y, I)
	a = m.M
	ao = aV
	goto n
}
func Fn7145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ah, b, ai, w, aj, ak, C, D, p, al, am, E, F, G, H int32
	var I, J, K, an, L, k, ao, ap, c, aq, q, ar, r, as, N, s int32
	var at, x, j, O, P, Q, R, y, S, T, U, z, V, W, au, l int32
	var X, av, aw, ax, i, ay, az, aA, Y, aB, A, aC, aD, aE, e, f int32
	var t, Z, aF, aa, ab, ac, aG, ad, ae, af, g, aH, ag, B, aI, d int32
	var u, aJ, aK, aL, v, h, aM int32
	var n int64
	_ = aB
	o = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	if uint32(l2+-1) < 2 {
		goto k
	}
	ai = Fn4245(m, 16934321, l2, 1, 2)
	a = m.M
	if ai == 0 {
		h = o
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto l
	}
	C = Fn3114(m, w, b+12)
	a = m.M
	if C == 0 {
		h = o
		goto a
	}
	D = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4116(m, am, 16913812)
	a = m.M
	J = -1
n:
	if -1 < J {
		goto g
	}
	h = o
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM == 0 {
		goto o
	}
	Fn515(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return h
g:
	L = 0
	if l2 < 2 {
		A = L
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20198636 {
		A = 0
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&16 == 0 {
		goto p
	}
	c = Fn3114(m, k, b+12)
	a = m.M
	if c == 0 {
		goto q
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 0 {
		goto r
	}
	X = c - c
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == av {
		A = c
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aw, 16867040)
	a = m.M
q:
	h = 0
	goto a
l:
	K = 0
	an = Fn516(m, w, b+16, K)
	a = m.M
	if an != 0 {
		h = K
		goto a
	}
	goto g
m:
	if p == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	F = b + 24
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = H
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = I & F
	J = I
	goto n
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = m.G0
	e = aE - 32
	m.G0 = e
	f = Fn756(m, aC, aD, A, e+28, e+24)
	a = m.M
	if f == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t != -1 {
		goto t
	}
	g = f
b:
	m.G0 = e + 32
	if g == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	ag = 16890631
	B = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	u = Fn4648(m, ag, B)
	a = m.M
	if u < B {
		v = B
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 20198636
f:
	m.G0 = d + 16
	h = v
	goto a
p:
	ax = m.G0
	i = ax - 16
	m.G0 = i
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 20198636 {
		goto v
	}
	Y = 16920033
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(i))) = 16934321
	aB = Fn4103(m, ay, 16847981, i)
	a = m.M
	m.G0 = i + 16
	h = 0
	goto a
d:
	X = l - c
	goto s
c:
	O = j + -5
	P = j + -4
x:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto x
	}
	U = R
	z = y
y:
	V = 1
	W = U + V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		U = W
		z = z + V
		goto y
	}
	l = W
	goto d
r:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if at == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto c
v:
	az = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	Y = aA
	goto w
i:
	g = 0
	goto b
t:
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if t < 256 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aF = Fn3415(m, Z, 1, 17053085, e)
	a = m.M
	if aF <= -1 {
		goto A
	}
	g = f
	goto b
j:
	Fn2144(m, f)
	a = m.M
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	aG = Fn3415(m, Z, 1, 17053174, e+16)
	a = m.M
	if aG <= -1 {
		goto B
	}
	g = f
	goto b
A:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		g = aa
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac == 0 {
		goto j
	}
	g = aa
	goto b
B:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		g = ad
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		g = ad
		goto b
	}
	goto j
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if u == 1 {
		aK = Fn4649(m, d+8, d+4)
		a = m.M
		v = aK
		goto f
	}
	aL = Fn4650(m, d+8, d+4, 0, u)
	a = m.M
	v = aL
	goto f
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ac, b, ad, w, ae, af, D, E, p, ag, ah, F, G, H, I int32
	var J, K, L, ai, k, aj, ak, c, al, q, am, r, an, N, s, ao int32
	var x, j, O, P, Q, R, y, S, T, U, z, V, W, ap, l, X int32
	var aq, ar, as, f, at, au, av, Y, aw, t, e, ax, ay, az, aA, aB int32
	var g, Z, aC, aa, n, A, h, aD, ab, B, aE, d, u, aF, aG, aH int32
	var v, i, aI int32
	var o int64
	_ = aw
	C = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	if uint32(l2+-1) < 2 {
		goto j
	}
	ad = Fn4245(m, 16933946, l2, 1, 2)
	a = m.M
	if ad == 0 {
		i = C
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto k
	}
	D = Fn3114(m, w, b+12)
	a = m.M
	if D == 0 {
		goto l
	}
	E = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4116(m, ah, 16913812)
	a = m.M
	K = -1
n:
	if -1 < K {
		goto h
	}
l:
	i = 0
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI == 0 {
		goto o
	}
	Fn515(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return i
h:
	if l2 < 2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20198636 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto p
	}
	c = Fn3114(m, k, b+12)
	a = m.M
	if c == 0 {
		goto q
	}
	if c&3 == 0 {
		j = c
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		goto r
	}
	X = c - c
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == aq {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ar, 16867040)
	a = m.M
q:
	i = 0
	goto a
k:
	L = 0
	ai = Fn516(m, w, b+16, L)
	a = m.M
	if ai != 0 {
		i = L
		goto a
	}
	goto h
m:
	if p == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	G = b + 24
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = H
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = I
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = J & G
	K = J
	goto n
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < e {
		goto t
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ay, 16907759)
	a = m.M
	h = ax
c:
	if h == 0 {
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	ab = 16890631
	B = 0
	aE = m.G0
	d = aE - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	u = Fn4648(m, ab, B)
	a = m.M
	if u < B {
		v = B
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 20198636
f:
	m.G0 = d + 16
	i = v
	goto a
p:
	as = m.G0
	f = as - 16
	m.G0 = f
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if k != 20198636 {
		goto v
	}
	Y = 16920033
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16933946
	aw = Fn4103(m, at, 16847981, f)
	a = m.M
	m.G0 = f + 16
	i = 0
	goto a
d:
	X = l - c
	goto s
b:
	O = j + -5
	P = j + -4
x:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto x
	}
	U = R
	z = y
y:
	V = 1
	W = U + V
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap != 0 {
		U = W
		z = z + V
		goto y
	}
	l = W
	goto d
r:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(k+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	Y = av
	goto w
t:
	if t == 0 {
		goto z
	}
	if e == 1 {
		az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		h = az*24 + 20268852
		goto c
	}
z:
	if e == 0 {
		h = 20268832
		goto c
	}
	if !(uint32(e) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, aB, 16928966)
		a = m.M
		h = aA
		goto c
	}
	g = Fn2372(m, e+17)
	a = m.M
	if g == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = Z + 1
B:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(aC)
	n = g
C:
	if t == 0 {
		A = n
		goto g
	}
	if e == 0 {
		A = n
		goto g
	}
	base.MemoryCopy(m, n+16, t, e)
	h = n
	goto c
g:
	h = A
	goto c
A:
	aa = Fn4137(m)
	a = m.M
	if aa != 0 {
		n = aa
		goto C
	}
	A = 0
	goto g
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	if u == 1 {
		aG = Fn4649(m, d+8, d+4)
		a = m.M
		v = aG
		goto f
	}
	aH = Fn4650(m, d+8, d+4, 0, u)
	a = m.M
	v = aH
	goto f
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, u, v, ae, l, n, w, x, o, D, E, F, G, af, c, ag int32
	var ah, p, ai, H, q, I, J, K, aj, L, ak, h, al, y, am, an int32
	var ao, i, ap, f, aq, ar, as, N, O, at, P, z, Q, A, R, au int32
	var av, S, T, aw, ax, g, b, ay, r, s, az, aA, k, aB, U, t int32
	var V, W, j, aC, X, Y, B, C, Z, d, aa, ab, ac, e int32
	_, _ = aB, aC
	ad = m.G0
	u = ad - 16
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	w = l1 + 16
	x = ae
e:
	o = 0
	D = Fn4244(m, w, v, l2, o, 20484820, o, 1, o, o, u+12)
	a = m.M
	if D != 0 {
		E = D
		F = x
		goto f
	}
	e = -1
a:
	m.G0 = u + 16
	return e
f:
	G = 0
	if v == G-F {
		c = G
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	c = af
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ag < 1 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4116(m, ah, 16946906)
	a = m.M
	e = -1
	goto a
i:
	l = 0
	n = l1 + 16
	if n == l {
		w = n
		x = l
		goto e
	}
	if uint32(v) < 2 {
		E = n
		F = l
		goto f
	}
	w = n
	x = l
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	p = 0
	if c == p {
		e = p
		goto a
	}
	if c == 20198636 {
		e = p
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ai != 20154224 {
		goto l
	}
	H = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if q == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aj
	e = p
	goto a
l:
	L = -1
	ak = m.G0
	h = ak - 48
	m.G0 = h
	al = Fn516(m, c, h+4, 8)
	a = m.M
	if 0 <= al {
		goto n
	}
	b = -1
o:
	m.G0 = h + 48
	if b < 0 {
		e = L
		goto a
	}
	if 1029 < uint32(b+5) {
		goto p
	}
	d = b<<4 + 20252432
c:
	if d == 0 {
		e = L
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ac
	e = ac
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, am, 17015398)
	a = m.M
	g = -1
b:
	Fn515(m, h+4)
	a = m.M
	b = g
	goto o
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(an < 1) {
		ao = *(*int32)(unsafe.Add(a, _consts[111]))
		Fn4116(m, ao, 16946906)
		a = m.M
		g = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		g = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = ap + i
	aq = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if uint32(f) <= uint32(aq) {
		goto r
	}
	ar = Fn7358(m, l0, f)
	a = m.M
	if !(0 <= ar) {
		g = -1
		goto b
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = l0 + 16
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	if z <= A {
		S = z
		T = P
		goto s
	}
	R = z - A
	if R == 0 {
		goto t
	}
	base.MemoryFill(m, P+A+16, int32(0), R)
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = au
	T = av
s:
	if i == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, T+S+16, aw, i)
u:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(f) <= uint32(ax) {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	g = i
	goto b
r:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(N) < uint32(f) {
		goto v
	}
	O = N
w:
	at = Fn7362(m, l0, O)
	a = m.M
	if 0 <= at {
		goto h
	}
	g = -1
	goto b
v:
	O = f
	goto w
p:
	if 2147483646 < uint32(b+1073741823) {
		goto x
	}
	ay = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if s == ay {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))) = aA + -1
	Fn2197(m, s)
	a = m.M
	t = s
z:
	V = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b ^ V - V
	W = 8
	*(*int32)(unsafe.Add(a, uint32(t+W))) = int32(uint32(b)>>30)&2 | W
	d = t
	goto c
x:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto A
	}
	aC = Fn4137(m)
	a = m.M
	d = 0
	goto c
y:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aB = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = U + 1
B:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	t = k
	goto z
A:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	Y = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Y + 1
C:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(b)>>30)&2 | 16
	B = j + 12
	C = b ^ X - X
D:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	Z = int32(uint32(C) >> 30)
	if Z != 0 {
		B = B + 4
		C = Z
		goto D
	}
	d = j
	goto c
}
func Fn7387(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, f, ab, w, ac, b, c, g, x, y, ad, h, z, A, B, C int32
	var ae, D, E, af, ag, ah, F, o, ai, G, H, aj, I, l, J, K int32
	var L, ak, al, am, N, p, an, i, q, ao, ap, O, P, Q, j, r int32
	var R, aq, ar, as, at, au, av, s, d int32
	var S, T, U, V, W, X, t, k, n, u, e, aw, Y, v, ax, Z int64
	_ = ah
	aa = m.G0
	f = aa - 16
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if S == -1 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if T == S {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	V = 0
	w = l0 + 64
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	if W < V {
		goto l
	}
	X = W - U
m:
	t = U - T + X
	if t == 0 {
		goto e
	}
	ac = m.G0
	b = ac - 32
	m.G0 = b
	k = -1
	c = Fn1669(m, 0-t)
	a = m.M
	if c == 0 {
		e = k
		goto a
	}
	g = Fn1648(m, 1)
	a = m.M
	if g != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		e = k
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		e = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = k
a:
	m.G0 = b + 32
	if 0 <= e {
		goto o
	}
	d = 0
b:
	m.G0 = f + 16
	return d
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	d = 20198636
	goto b
e:
	o = l0 + 80
p:
	Y = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if Y <= v {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	G = Fn7389(m, l0, ai+base.I32_wrap_i64(v), base.I32_wrap_i64(Y-v))
	a = m.M
	switch G + 2 {
	case 0:
		goto q
	case 1:
		d = 0
		goto b
	default:
	}
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	Z = ax + base.I64_extend_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(w))) = Z
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	r = j + 12
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R&16 == Q {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq & -17
	Fn4219(m, j)
	a = m.M
r:
	if R&8 == 0 {
		goto f
	}
	ar = Fn4282(m, j)
	a = m.M
	if 0 <= ar {
		goto f
	}
	s = -1
g:
	if 0 <= s {
		goto p
	}
	d = Q
	goto b
l:
	X = V
	goto m
o:
	F = l0 + 64
	aw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = aw - t
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	h = Fn874(m, ad, 20298564, b+16)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	if h == 0 {
		e = k
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	n = Fn7260(m, h, ae)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	u = -1
	if u < n {
		goto s
	}
	af = Fn4117(m)
	a = m.M
	if af != 0 {
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	ag = *(*int32)(unsafe.Add(a, _consts[99]))
	ah = Fn4103(m, ag, 16945270, b)
	a = m.M
	e = u
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = n
	e = n
	goto a
q:
	H = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	I = aj + 88
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if l == H {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16904159
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[112]))
	am = m.G0
	N = 16
	p = am - N
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Fn868(m, an, al, 16876901, f)
	a = m.M
	m.G0 = p + N
	if i == 0 {
		d = L
		goto b
	}
	q = 0
	ao = *(*int32)(unsafe.Add(a, _consts[112]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, ap, ao, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = q
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		d = q
		goto b
	}
	Fn2144(m, i)
	a = m.M
	d = q
	goto b
f:
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = Fn4829(m)
	a = m.M
	if at == 0 {
		goto k
	}
	au = Fn4809(m)
	a = m.M
	if as != au {
		goto k
	}
	av = Fn6924(m, j)
	a = m.M
	if !(0 <= av) {
		s = -1
		goto g
	}
k:
	s = 0
	goto g
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, h, b, F, c, i, j, k, p, d, q, l, G, r, s, e int32
	var t, n, u, f, v, w, x, g, y, z, A, B, C, H, D, I int32
	var o int32
	E = m.G0
	h = E - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = l1 + 16
	j = F + b
c:
	k = 0
	p = Fn4244(m, i, b, l2, k, 20488488, 2, 3, k, k, h+4)
	a = m.M
	if p != 0 {
		d = p
		q = j
		goto d
	}
	o = -1
e:
	m.G0 = h + 16
	return o
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = Fn2163(m, G)
	a = m.M
	if 0 <= r {
		goto h
	}
	o = -1
	goto e
g:
	c = l1 + 16
	if c == 0 {
		i = c
		j = b
		goto c
	}
	if b&-2 != 2 {
		i = c
		j = b
		goto c
	}
	d = c
	q = b
	goto d
h:
	s = 20300032
	if q == 2 {
		n = s
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e == 0 {
		n = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
i:
	n = e
f:
	u = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	x = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	B = 0
	C = l0 + 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if r != 0 {
		goto k
	}
	D = B
l:
	I = H&224 | D
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(I)
	o = B
	goto e
k:
	D = 2
	goto l
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+68)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+76)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+84)))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0+96)))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0+104)))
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
	b = 0
a:
	return b
}
func Fn7459(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, c, v, w, x, y, z, f, A, B, C, j, d, k, D int32
	var E, h, F, G, l, n, o, e, H, p, q, r, g, s, t, I int32
	var b int32
	_ = G
	i = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i < v {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, w, 16801249)
	a = m.M
	b = i
a:
	m.G0 = c + 16
	return b
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, z, 16954031)
		a = m.M
		b = y
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(f)
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	C = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if A == C {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	j = 0
	d = Fn873(m, 20297572, c+12, -2147483647, j)
	a = m.M
	if d == j {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if D&16 != 0 {
		e = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[99]))
	G = Fn4103(m, F, 17043645, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = h
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = h
	goto a
c:
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if H == 0 {
		goto g
	}
	b = e
	goto a
f:
	o = Fn7460(m, l0, -1)
	a = m.M
	if o == 0 {
		b = f
		goto a
	}
	e = o
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	r = l0 + 84
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(I)
	b = f
	goto a
}
func Fn7545(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, c, g, l, n, B, f, o, h, p, C, D, b, i, q, r int32
	var E, s, F, t, j, G, H, d, u, v, w, x, k, y, z, e int32
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 20198636 {
		h = 0
		p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		C = *(*int32)(unsafe.Add(a, uint32(p+4)))
		D = *(*int32)(unsafe.Add(a, uint32(C+112)))
		b = m.T0[D].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		if b == h {
			e = h
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if i != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if r != 0 {
					s = 0
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
					*(*int32)(unsafe.Add(a, uint32(c))) = i
					F = m.G0
					t = 16
					j = F - t
					m.G0 = j
					G = *(*int32)(unsafe.Add(a, _consts[4]))
					*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
					H = Fn875(m, G, s, r, c)
					a = m.M
					m.G0 = j + t
					d = H
				} else {
					E = Fn531(m, i, b)
					a = m.M
					d = E
				}
				u = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < u {
				} else {
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = v
					if v != 0 {
					} else {
						Fn2144(m, b)
						a = m.M
					}
				}
				if d == 0 {
					e = h
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < w {
					} else {
						*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
					}
					x = l0 + 8
					k = *(*int32)(unsafe.Add(a, uint32(x)))
					*(*int32)(unsafe.Add(a, uint32(x))) = d
					y = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < y {
					} else {
						z = y + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = z
						if z != 0 {
						} else {
							Fn2144(m, k)
							a = m.M
						}
					}
					e = d
				}
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < q {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
				}
				*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
				e = b
			}
		}
	} else {
		l = l0 + 8
		*(*int32)(unsafe.Add(a, uint32(l))) = g
		n = *(*int32)(unsafe.Add(a, _consts[42]))
		if 1073741823 < n {
			f = g
		} else {
			*(*int32)(unsafe.Add(a, _consts[42])) = n + 1
			B = *(*int32)(unsafe.Add(a, uint32(l)))
			f = B
		}
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = 20198636
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < o {
			e = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
			e = f
		}
	}
	m.G0 = c + 16
	return e
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, n, G, H, I, J, K, L, i, o, N, f, p, q, O, g int32
	var P, r, s, t, d, b, Q, u, v, R, j, w, S, k, x, y int32
	var z, T, h, U, A, B, C, D, e, c, V, E, l int32
	_, _, _, _, _, _, _, _, _, _ = L, N, O, P, Q, R, S, T, U, V
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	if G&1024 == F {
		H = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4116(m, H, 16810264)
		a = m.M
		return -1
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+3724)))
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, _consts[113]))
		Fn4116(m, J, 16876649)
		a = m.M
		return -1
	}
	if l5 != 0 {
		K = Fn7728(m, l4, l1, l2, l3, l5)
		a = m.M
		return K
	}
	L = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if i != 0 {
		goto e
	}
	o = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(o)
	if i == 0 {
		goto g
	}
	N = Fn4595(m, 20243960, -1, 0)
	a = m.M
g:
	f = l4 + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 24
	p = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	O = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	P = base.B2i32(g == 1)
	if g == 1 {
		goto h
	}
	r = g
i:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(r)
	if g == 1 {
		goto a
	}
	s = 20243960
	t = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if t&1 == 0 {
		goto b
	}
	d = t
j:
	if d&2 == 0 {
		goto k
	}
	Fn4674(m, s, 1904, s)
	a = m.M
a:
	v = Fn7728(m, l4, l1, l2, l3, 0)
	a = m.M
	if -1 < v {
		l = v
		goto c
	}
	R = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if j != 0 {
		goto l
	}
	w = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(w)
	if j == 0 {
		goto n
	}
	S = Fn4595(m, 20243960, -1, 0)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto o
	}
	x = l4 + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(k+4))) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = z
	*(*int32)(unsafe.Add(a, uint32(x))) = z
o:
	T = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	U = base.B2i32(h == 1)
	if h == 1 {
		goto p
	}
	A = h
q:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(A)
	B = -1
	if h == 1 {
		l = B
		goto c
	}
	C = 20243960
	D = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if D&1 == 0 {
		goto d
	}
	e = D
r:
	if e&2 == 0 {
		goto s
	}
	Fn4674(m, C, 1904, C)
	a = m.M
t:
	l = B
c:
	return l
e:
	o = i
	goto f
h:
	r = 0
	goto i
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto b
k:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	Q = base.B2i32(b == d&255)
	if b == d&255 {
		goto v
	}
	u = b
w:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(u)
	if b == d&255 {
		goto a
	}
	if b&1 != 0 {
		d = b
		goto j
	}
	goto u
v:
	u = 0
	goto w
l:
	w = j
	goto m
p:
	A = 0
	goto q
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
s:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	V = base.B2i32(c == e&255)
	if c == e&255 {
		goto y
	}
	E = c
z:
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(E)
	if c == e&255 {
		goto t
	}
	if c&1 != 0 {
		e = c
		goto r
	}
	goto x
y:
	E = 0
	goto z
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, l, N, q, d, r, e, O, P, f, Q, R, S, b, s, T int32
	var t, U, u, v, V, n, w, W, g, X, h, x, Y, Z, y, aa int32
	var z, ab, A, i, o, j, ac, B, C, D, p, E, F, c, G, ad int32
	var H, ae, I, af, J, K, ag, k int32
	L = m.G0
	l = L - 16
	m.G0 = l
	if l3 != 0 {
		goto i
	}
	q = 0
j:
	if l3 != 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if uint32(l2+-1) < 2 {
		e = l1
		goto k
	}
c:
	d = 0
	r = Fn4244(m, l1, l2, d, l3, 20500788, 1, 2, d, d, l+4)
	a = m.M
	if r == d {
		k = d
		goto b
	}
	e = r
k:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = Fn1653(m, O, f+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R == 0 {
		b = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, S, 16791302)
	a = m.M
	b = -1
l:
	m.G0 = f + 16
	if b != -1 {
		goto d
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if t == s {
		u = s
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = U
m:
	if u == 0 {
		goto d
	}
	k = 0
b:
	m.G0 = l + 16
	return k
i:
	N = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = N
	goto j
d:
	v = q + l2
	if 2 <= l2 {
		goto n
	}
	n = 20198636
	w = v + -1
o:
	if w == 0 {
		g = 20198636
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = W
p:
	if n != 20198636 {
		goto q
	}
	i = 0
e:
	if g == 20198636 {
		o = -1
		goto f
	}
	if g != 20150616 {
		goto r
	}
	o = 1
f:
	j = 2147483647
	if b < 0 {
		c = j
		goto a
	}
	if 254 < uint32(b) {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))))
	if b != ac {
		c = j
		goto a
	}
s:
	B = Fn3824(m, b, i)
	a = m.M
	C = Fn3825(m, b, i)
	a = m.M
	if B < 0 {
		c = j
		goto a
	}
	if C < 0 {
		c = j
		goto a
	}
	D = C - B
	if o != 0 {
		goto t
	}
	p = 0
u:
	if b&2147483646 != 264 {
		goto v
	}
	E = p
w:
	if b != 263 {
		goto x
	}
	F = p
y:
	c = F
a:
	if c == -1 {
		goto g
	}
	if c != 2147483647 {
		K = c
		goto h
	}
	G = 16899953
z:
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ad, G)
	a = m.M
g:
	H = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if I == H {
		J = H
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = af
A:
	if J == 0 {
		goto B
	}
	k = 0
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = V
	w = v + -2
	goto o
h:
	ag = Fn1648(m, K)
	a = m.M
	k = ag
	goto b
q:
	X = m.G0
	h = X - 16
	m.G0 = h
	x = Fn1653(m, n, h+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, Z, 16900847)
	a = m.M
C:
	m.G0 = h + 16
	if x != -1 {
		i = x
		goto e
	}
	y = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if z == y {
		A = y
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ab
D:
	if A != 0 {
		goto g
	}
	i = -1
	goto e
r:
	if g != 20150632 {
		G = 16919438
		goto z
	}
	o = 0
	goto f
t:
	p = D
	goto u
v:
	E = D
	goto w
x:
	F = E
	goto y
B:
	K = -1
	goto h
}
func Fn8101(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g int32
	c = 0
	for {
		d = l0 + c
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(d+152))) = uint16(e)
		*(*uint16)(unsafe.Add(a, uint32(d+148))) = uint16(e)
		f = c + 8
		if f != 1144 {
			c = f
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = 0
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = b
	return
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, z, h, i, j, A, k, B, C, l, n, D, o, e, f int32
	var p, q, E, r, F, G, s, H, g, t, d, I, u, J, v, K int32
	var w, L, x, y, N, O, P, Q, R int32
	b = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if c < 14 {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))))
		o = int32(int64(D) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = uint16(o)
		e = c + 3
		f = o
	} else {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))))
		h = int32(int64(z) | int64(l3<<(uint(c)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = uint16(n)
		e = l + -13
		f = n
	}
	if e < 9 {
		if e < 1 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(f)
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + q
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(p+E))) = uint8(f)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))))
		*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(G)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = uint16(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+I))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	K = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+J))) = uint8(K)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+L))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+N))) = uint8(O)
	if b == g {
	} else {
		if b == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			base.MemoryCopy(m, P+Q, l1, b)
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + b
	return
}
func Fn8118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, ef, gc, gd, ge, f4, gf, gg, f5 int64
	var gh, gi, gj, dz, by, gk, hc, f6, c, l, hd, n, he, u, hf, hg int32
	var d, gl, dA, bz, y, f7, hh, eg, C, dB, eh, hi, dC, D, ei, hj int32
	var ej, E, ek, hk, el, F, dD, em, hl, G, dE, en, hm, H, eo, hn int32
	var I, ep, ho, J, eq, hp, K, er, hq, L, es, hr, N, et, hs, bA int32
	var eu, ht, bB, ev, hu, O, ew, hv, h, gm, P, ex, hw, gn, bC, hx int32
	var ey, Q, hy, ez, R, hz, eA, S, hA, T, hB, U, hC, V, hD, W int32
	var hE, X, hF, Y, hG, Z, hH, aa, hI, ab, hJ, ac, hK, ad, hL, dF int32
	var hM, dG, hN, gp, dH, hO, eB, dI, hP, gq, bD, hQ, eC, bE, hR, bF int32
	var hS, bG, hT, bH, hU, bI, hV, bJ, hW, bK, hX, bL, hY, bM, hZ, bN int32
	var h0, bO, h1, bP, h2, bQ, h3, eD, bR, h4, eE, bS, h5, eF, bT, h6 int32
	var eG, bU, h7, bV, h8, bW, h9, bX, ia, bY, ib, bZ, ic, b0, id, b1 int32
	var ie, b2, ig, b3, ih, dJ, ii, eH, ij, gr, gs, gt, gu, gv, gw, gx int32
	var gy, o, ik, p, il, v, im, in, e, gz, dK, b4, z, f8, io, eI int32
	var ae, dL, eJ, ip, dM, af, eK, iq, eL, ag, eM, ir, eN, ah, dN, eO int32
	var is, ai, dO, eP, it, aj, eQ, iu, ak, eR, iv, al, eS, iw, am, eT int32
	var ix, an, eU, iy, ao, eV, iz, b5, eW, iA, b6, eX, iB, ap, eY, iC int32
	var i, gA, aq, eZ, iD, gB, b7, iE, e0, ar, iF, e1, as, iG, e2, at int32
	var iH, au, iI, av, iJ, aw, iK, ax, iL, ay, iM, az, iN, aA, iO, aB int32
	var iP, aC, iQ, aD, iR, aE, iS, dP, iT, dQ, iU, gC, dR, iV, e3, dS int32
	var iW, gD, b8, iX, e4, b9, iY, ca, iZ, cb, i0, cc, i1, cd, i2, ce int32
	var i3, cf, i4, cg, i5, ch, i6, ci, i7, cj, i8, ck, i9, cl, ja, e5 int32
	var cm, jb, e6, cn, jc, e7, co, jd, e8, cp, je, cq, jf, cr, jg, cs int32
	var jh, ct, ji, cu, jj, cv, jk, cw, jl, cx, jm, cy, jn, dT, jo, e9 int32
	var jp, gE, gF, gG, gH, gI, gJ, gK, dU, b, gL, q, jq, r, jr, w int32
	var js, jt, f, gM, dV, cz, A, f9, ju, fa, aF, dW, fb, jv, dX, aG int32
	var fc, jw, fd, aH, fe, jx, ff, aI, dY, fg, jy, aJ, dZ, fh, jz, aK int32
	var fi, jA, aL, fj, jB, aM, fk, jC, aN, fl, jD, aO, fm, jE, aP, fn int32
	var jF, cA, fo, jG, cB, fp, jH, aQ, fq, jI, j, gN, aR, fr, jJ, gO int32
	var cC, jK, fs, aS, jL, ft, aT, jM, fu, aU, jN, aV, jO, aW, jP, aX int32
	var jQ, aY, jR, aZ, jS, a0, jT, a1, jU, a2, jV, a3, jW, a4, jX, a5 int32
	var jY, d0, jZ, d1, j0, gP, d2, j1, fv, d3, j2, gQ, cD, j3, fw, cE int32
	var j4, cF, j5, cG, j6, cH, j7, cI, j8, cJ, j9, cK, ka, cL, kb, cM int32
	var kc, cN, kd, cO, ke, cP, kf, cQ, kg, fx, cR, kh, fy, cS, ki, fz int32
	var cT, kj, fA, cU, kk, cV, kl, cW, km, cX, kn, cY, ko, cZ, kp, c0 int32
	var kq, c1, kr, c2, ks, c3, kt, d4, ku, fB, kv, gR, gS, gT, gU, gV int32
	var ga, gW, gX, gY, s, kw, t, kx, x, ky, kz, g, gZ, d5, c4, B int32
	var gb, kA, fC, a6, d6, fD, kB, d7, a7, fE, kC, fF, a8, fG, kD, fH int32
	var a9, d8, fI, kE, ba, d9, fJ, kF, bb, fK, kG, bc, fL, kH, bd, fM int32
	var kI, be, fN, kJ, bf, fO, kK, bg, fP, kL, c5, fQ, kM, c6, fR, kN int32
	var bh, fS, kO, k, g0, bi, fT, kP, g1, c7, kQ, fU, bj, kR, fV, bk int32
	var kS, fW, bl, kT, bm, kU, bn, kV, bo, kW, bp, kX, bq, kY, br, kZ int32
	var bs, k0, bt, k1, bu, k2, bv, k3, bw, k4, ea, k5, eb, k6, g2, ec int32
	var k7, fX, ed, k8, g3, c8, k9, fY, c9, la, da, lb, db, lc, dc, ld int32
	var dd, le, de, lf, df, lg, dg, lh, dh, li, di, lj, dj, lk, dk, ll int32
	var dl, lm, fZ, dm, ln, f0, dn, lo, f1, do, lp, f2, dp, lq, dq, lr int32
	var dr, ls, ds, lt, dt, lu, du, lv, dv, lw, dw, lx, dx, ly, dy, lz int32
	var ee, lA, f3, lB, g4, g5, g6, g7, g8, g9, ha, hb int32
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ef = base.I64_extend_i32_u(l2)
	if uint64(2305843009213693951-bx) < uint64(ef) {
		hb = 3
	} else {
		gh = 64
		gc = bx & 63
		gd = 0
		gi = base.B2i32(gc == gd)
		gj = base.B2i32(bx != gd) & gi
		if gj != 0 {
			dz = gh
		} else {
			dz = base.I32_wrap_i64(gc)
		}
		by = gh - dz
		if uint32(by) < uint32(l2) {
			if dz != 0 {
				dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				b = *(*int32)(unsafe.Add(a, uint32(l0)))
				if by == 0 {
				} else {
					base.MemoryCopy(m, dU+dz, l1, by)
				}
				f4 = bx + base.I64_extend_i32_u(by)
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f4
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
				*(*int32)(unsafe.Add(a, uint32(l0))) = b
				gL = l1 + by
				if f4 == 0 {
				} else {
					q = b + 12
					jq = *(*int32)(unsafe.Add(a, uint32(q)))
					r = b + 8
					jr = *(*int32)(unsafe.Add(a, uint32(r)))
					w = b + 4
					js = *(*int32)(unsafe.Add(a, uint32(w)))
					jt = *(*int32)(unsafe.Add(a, uint32(b)))
					f = dU
					gM = 1
					dV = jq
					cz = jr
					A = js
					f9 = jt
					for {
						ju = *(*int32)(unsafe.Add(a, uint32(f)))
						fa = 7
						aF = base.I32_rotl(f9+ju+((cz^dV)&A^dV)+-680876936, fa) + A
						*(*int32)(unsafe.Add(a, uint32(b))) = aF
						dW = 4
						fb = f + dW
						jv = *(*int32)(unsafe.Add(a, uint32(fb)))
						dX = 12
						aG = base.I32_rotl(dV+jv+((A^cz)&aF^cz)+-389564586, dX) + aF
						*(*int32)(unsafe.Add(a, uint32(q))) = aG
						fc = f + 8
						jw = *(*int32)(unsafe.Add(a, uint32(fc)))
						fd = 17
						aH = base.I32_rotl(cz+jw+((aF^A)&aG^A)+606105819, fd) + aG
						*(*int32)(unsafe.Add(a, uint32(r))) = aH
						fe = f + dX
						jx = *(*int32)(unsafe.Add(a, uint32(fe)))
						ff = 22
						aI = base.I32_rotl(A+jx+((aG^aF)&aH^aF)+-1044525330, ff) + aH
						*(*int32)(unsafe.Add(a, uint32(w))) = aI
						dY = 16
						fg = f + dY
						jy = *(*int32)(unsafe.Add(a, uint32(fg)))
						aJ = base.I32_rotl(aF+jy+((aH^aG)&aI^aG)+-176418897, fa) + aI
						*(*int32)(unsafe.Add(a, uint32(b))) = aJ
						dZ = 20
						fh = f + dZ
						jz = *(*int32)(unsafe.Add(a, uint32(fh)))
						aK = base.I32_rotl(aG+jz+((aI^aH)&aJ^aH)+1200080426, dX) + aJ
						*(*int32)(unsafe.Add(a, uint32(q))) = aK
						fi = f + 24
						jA = *(*int32)(unsafe.Add(a, uint32(fi)))
						aL = base.I32_rotl(jA+aH+((aJ^aI)&aK^aI)+-1473231341, fd) + aK
						*(*int32)(unsafe.Add(a, uint32(r))) = aL
						fj = f + 28
						jB = *(*int32)(unsafe.Add(a, uint32(fj)))
						aM = base.I32_rotl(jB+aI+((aK^aJ)&aL^aJ)+-45705983, ff) + aL
						*(*int32)(unsafe.Add(a, uint32(w))) = aM
						fk = f + 32
						jC = *(*int32)(unsafe.Add(a, uint32(fk)))
						aN = base.I32_rotl(jC+aJ+((aL^aK)&aM^aK)+1770035416, fa) + aM
						*(*int32)(unsafe.Add(a, uint32(b))) = aN
						fl = f + 36
						jD = *(*int32)(unsafe.Add(a, uint32(fl)))
						aO = base.I32_rotl(jD+aK+((aM^aL)&aN^aL)+-1958414417, dX) + aN
						*(*int32)(unsafe.Add(a, uint32(q))) = aO
						fm = f + 40
						jE = *(*int32)(unsafe.Add(a, uint32(fm)))
						aP = base.I32_rotl(jE+aL+((aN^aM)&aO^aM)+-42063, fd) + aO
						*(*int32)(unsafe.Add(a, uint32(r))) = aP
						fn = f + 44
						jF = *(*int32)(unsafe.Add(a, uint32(fn)))
						cA = base.I32_rotl(jF+aM+((aO^aN)&aP^aN)+-1990404162, ff) + aP
						*(*int32)(unsafe.Add(a, uint32(w))) = cA
						fo = f + 48
						jG = *(*int32)(unsafe.Add(a, uint32(fo)))
						cB = base.I32_rotl(jG+aN+((aP^aO)&cA^aO)+1804603682, fa) + cA
						*(*int32)(unsafe.Add(a, uint32(b))) = cB
						fp = f + 52
						jH = *(*int32)(unsafe.Add(a, uint32(fp)))
						aQ = base.I32_rotl(jH+aO+((cA^aP)&cB^aP)+-40341101, dX) + cB
						*(*int32)(unsafe.Add(a, uint32(q))) = aQ
						fq = f + 56
						jI = *(*int32)(unsafe.Add(a, uint32(fq)))
						j = -1
						gN = aQ ^ j
						aR = base.I32_rotl(jI+aP+(aQ&cB|cA&gN)+-1502002290, fd) + aQ
						*(*int32)(unsafe.Add(a, uint32(r))) = aR
						fr = f + 60
						jJ = *(*int32)(unsafe.Add(a, uint32(fr)))
						gO = aR ^ j
						cC = base.I32_rotl(jJ+cA+(aR&aQ|cB&gO)+1236535329, ff) + aR
						*(*int32)(unsafe.Add(a, uint32(w))) = cC
						jK = *(*int32)(unsafe.Add(a, uint32(fb)))
						fs = 5
						aS = base.I32_rotl(jK+cB+(cC&aQ|aR&gN)+-165796510, fs) + cC
						*(*int32)(unsafe.Add(a, uint32(b))) = aS
						jL = *(*int32)(unsafe.Add(a, uint32(fi)))
						ft = 9
						aT = base.I32_rotl(jL+aQ+(aS&aR|cC&gO)+-1069501632, ft) + aS
						*(*int32)(unsafe.Add(a, uint32(q))) = aT
						jM = *(*int32)(unsafe.Add(a, uint32(fn)))
						fu = 14
						aU = base.I32_rotl(jM+aR+((aT^aS)&cC^aS)+643717713, fu) + aT
						*(*int32)(unsafe.Add(a, uint32(r))) = aU
						jN = *(*int32)(unsafe.Add(a, uint32(f)))
						aV = base.I32_rotl(jN+cC+((aU^aT)&aS^aT)+-373897302, dZ) + aU
						*(*int32)(unsafe.Add(a, uint32(w))) = aV
						jO = *(*int32)(unsafe.Add(a, uint32(fh)))
						aW = base.I32_rotl(jO+aS+((aV^aU)&aT^aU)+-701558691, fs) + aV
						*(*int32)(unsafe.Add(a, uint32(b))) = aW
						jP = *(*int32)(unsafe.Add(a, uint32(fm)))
						aX = base.I32_rotl(jP+aT+((aW^aV)&aU^aV)+38016083, ft) + aW
						*(*int32)(unsafe.Add(a, uint32(q))) = aX
						jQ = *(*int32)(unsafe.Add(a, uint32(fr)))
						aY = base.I32_rotl(jQ+aU+((aX^aW)&aV^aW)+-660478335, fu) + aX
						*(*int32)(unsafe.Add(a, uint32(r))) = aY
						jR = *(*int32)(unsafe.Add(a, uint32(fg)))
						aZ = base.I32_rotl(jR+aV+((aY^aX)&aW^aX)+-405537848, dZ) + aY
						*(*int32)(unsafe.Add(a, uint32(w))) = aZ
						jS = *(*int32)(unsafe.Add(a, uint32(fl)))
						a0 = base.I32_rotl(jS+aW+((aZ^aY)&aX^aY)+568446438, fs) + aZ
						*(*int32)(unsafe.Add(a, uint32(b))) = a0
						jT = *(*int32)(unsafe.Add(a, uint32(fq)))
						a1 = base.I32_rotl(jT+aX+((a0^aZ)&aY^aZ)+-1019803690, ft) + a0
						*(*int32)(unsafe.Add(a, uint32(q))) = a1
						jU = *(*int32)(unsafe.Add(a, uint32(fe)))
						a2 = base.I32_rotl(jU+aY+((a1^a0)&aZ^a0)+-187363961, fu) + a1
						*(*int32)(unsafe.Add(a, uint32(r))) = a2
						jV = *(*int32)(unsafe.Add(a, uint32(fk)))
						a3 = base.I32_rotl(jV+aZ+((a2^a1)&a0^a1)+1163531501, dZ) + a2
						*(*int32)(unsafe.Add(a, uint32(w))) = a3
						jW = *(*int32)(unsafe.Add(a, uint32(fp)))
						a4 = base.I32_rotl(jW+a0+((a3^a2)&a1^a2)+-1444681467, fs) + a3
						*(*int32)(unsafe.Add(a, uint32(b))) = a4
						jX = *(*int32)(unsafe.Add(a, uint32(fc)))
						a5 = base.I32_rotl(jX+a1+((a4^a3)&a2^a3)+-51403784, ft) + a4
						*(*int32)(unsafe.Add(a, uint32(q))) = a5
						jY = *(*int32)(unsafe.Add(a, uint32(fj)))
						d0 = base.I32_rotl(jY+a2+((a5^a4)&a3^a4)+1735328473, fu) + a5
						*(*int32)(unsafe.Add(a, uint32(r))) = d0
						jZ = *(*int32)(unsafe.Add(a, uint32(fo)))
						d1 = base.I32_rotl(jZ+a3+((d0^a5)&a4^a5)+-1926607734, dZ) + d0
						*(*int32)(unsafe.Add(a, uint32(w))) = d1
						j0 = *(*int32)(unsafe.Add(a, uint32(fh)))
						gP = d1 ^ d0
						d2 = base.I32_rotl(j0+a4+(gP^a5)+-378558, dW) + d1
						*(*int32)(unsafe.Add(a, uint32(b))) = d2
						j1 = *(*int32)(unsafe.Add(a, uint32(fk)))
						fv = 11
						d3 = base.I32_rotl(j1+a5+(d2^gP)+-2022574463, fv) + d2
						*(*int32)(unsafe.Add(a, uint32(q))) = d3
						j2 = *(*int32)(unsafe.Add(a, uint32(fn)))
						gQ = d3 ^ d2
						cD = base.I32_rotl(j2+d0+(gQ^d1)+1839030562, dY) + d3
						*(*int32)(unsafe.Add(a, uint32(r))) = cD
						j3 = *(*int32)(unsafe.Add(a, uint32(fq)))
						fw = 23
						cE = base.I32_rotl(j3+d1+(gQ^cD)+-35309556, fw) + cD
						*(*int32)(unsafe.Add(a, uint32(w))) = cE
						j4 = *(*int32)(unsafe.Add(a, uint32(fb)))
						cF = base.I32_rotl(j4+d2+(cD^d3^cE)+-1530992060, dW) + cE
						*(*int32)(unsafe.Add(a, uint32(b))) = cF
						j5 = *(*int32)(unsafe.Add(a, uint32(fg)))
						cG = base.I32_rotl(j5+d3+(cE^cD^cF)+1272893353, fv) + cF
						*(*int32)(unsafe.Add(a, uint32(q))) = cG
						j6 = *(*int32)(unsafe.Add(a, uint32(fj)))
						cH = base.I32_rotl(j6+cD+(cF^cE^cG)+-155497632, dY) + cG
						*(*int32)(unsafe.Add(a, uint32(r))) = cH
						j7 = *(*int32)(unsafe.Add(a, uint32(fm)))
						cI = base.I32_rotl(j7+cE+(cG^cF^cH)+-1094730640, fw) + cH
						*(*int32)(unsafe.Add(a, uint32(w))) = cI
						j8 = *(*int32)(unsafe.Add(a, uint32(fp)))
						cJ = base.I32_rotl(j8+cF+(cH^cG^cI)+681279174, dW) + cI
						*(*int32)(unsafe.Add(a, uint32(b))) = cJ
						j9 = *(*int32)(unsafe.Add(a, uint32(f)))
						cK = base.I32_rotl(j9+cG+(cI^cH^cJ)+-358537222, fv) + cJ
						*(*int32)(unsafe.Add(a, uint32(q))) = cK
						ka = *(*int32)(unsafe.Add(a, uint32(fe)))
						cL = base.I32_rotl(ka+cH+(cJ^cI^cK)+-722521979, dY) + cK
						*(*int32)(unsafe.Add(a, uint32(r))) = cL
						kb = *(*int32)(unsafe.Add(a, uint32(fi)))
						cM = base.I32_rotl(kb+cI+(cK^cJ^cL)+76029189, fw) + cL
						*(*int32)(unsafe.Add(a, uint32(w))) = cM
						kc = *(*int32)(unsafe.Add(a, uint32(fl)))
						cN = base.I32_rotl(kc+cJ+(cL^cK^cM)+-640364487, dW) + cM
						*(*int32)(unsafe.Add(a, uint32(b))) = cN
						kd = *(*int32)(unsafe.Add(a, uint32(fo)))
						cO = base.I32_rotl(kd+cK+(cM^cL^cN)+-421815835, fv) + cN
						*(*int32)(unsafe.Add(a, uint32(q))) = cO
						ke = *(*int32)(unsafe.Add(a, uint32(fr)))
						cP = base.I32_rotl(ke+cL+(cN^cM^cO)+530742520, dY) + cO
						*(*int32)(unsafe.Add(a, uint32(r))) = cP
						kf = *(*int32)(unsafe.Add(a, uint32(fc)))
						cQ = base.I32_rotl(kf+cM+(cO^cN^cP)+-995338651, fw) + cP
						*(*int32)(unsafe.Add(a, uint32(w))) = cQ
						kg = *(*int32)(unsafe.Add(a, uint32(f)))
						fx = 6
						cR = base.I32_rotl(kg+cN+(cQ|(cO^j)^cP)+-198630844, fx) + cQ
						*(*int32)(unsafe.Add(a, uint32(b))) = cR
						kh = *(*int32)(unsafe.Add(a, uint32(fj)))
						fy = 10
						cS = base.I32_rotl(kh+cO+(cR|(cP^j)^cQ)+1126891415, fy) + cR
						*(*int32)(unsafe.Add(a, uint32(q))) = cS
						ki = *(*int32)(unsafe.Add(a, uint32(fq)))
						fz = 15
						cT = base.I32_rotl(ki+cP+(cS|(cQ^j)^cR)+-1416354905, fz) + cS
						*(*int32)(unsafe.Add(a, uint32(r))) = cT
						kj = *(*int32)(unsafe.Add(a, uint32(fh)))
						fA = 21
						cU = base.I32_rotl(kj+cQ+(cT|(cR^j)^cS)+-57434055, fA) + cT
						*(*int32)(unsafe.Add(a, uint32(w))) = cU
						kk = *(*int32)(unsafe.Add(a, uint32(fo)))
						cV = base.I32_rotl(kk+cR+(cU|(cS^j)^cT)+1700485571, fx) + cU
						*(*int32)(unsafe.Add(a, uint32(b))) = cV
						kl = *(*int32)(unsafe.Add(a, uint32(fe)))
						cW = base.I32_rotl(kl+cS+(cV|(cT^j)^cU)+-1894986606, fy) + cV
						*(*int32)(unsafe.Add(a, uint32(q))) = cW
						km = *(*int32)(unsafe.Add(a, uint32(fm)))
						cX = base.I32_rotl(km+cT+(cW|(cU^j)^cV)+-1051523, fz) + cW
						*(*int32)(unsafe.Add(a, uint32(r))) = cX
						kn = *(*int32)(unsafe.Add(a, uint32(fb)))
						cY = base.I32_rotl(kn+cU+(cX|(cV^j)^cW)+-2054922799, fA) + cX
						*(*int32)(unsafe.Add(a, uint32(w))) = cY
						ko = *(*int32)(unsafe.Add(a, uint32(fk)))
						cZ = base.I32_rotl(ko+cV+(cY|(cW^j)^cX)+1873313359, fx) + cY
						*(*int32)(unsafe.Add(a, uint32(b))) = cZ
						kp = *(*int32)(unsafe.Add(a, uint32(fr)))
						c0 = base.I32_rotl(kp+cW+(cZ|(cX^j)^cY)+-30611744, fy) + cZ
						*(*int32)(unsafe.Add(a, uint32(q))) = c0
						kq = *(*int32)(unsafe.Add(a, uint32(fi)))
						c1 = base.I32_rotl(kq+cX+(c0|(cY^j)^cZ)+-1560198380, fz) + c0
						*(*int32)(unsafe.Add(a, uint32(r))) = c1
						kr = *(*int32)(unsafe.Add(a, uint32(fp)))
						c2 = base.I32_rotl(kr+cY+(c1|(cZ^j)^c0)+1309151649, fA) + c1
						*(*int32)(unsafe.Add(a, uint32(w))) = c2
						ks = *(*int32)(unsafe.Add(a, uint32(fg)))
						c3 = base.I32_rotl(ks+cZ+(c2|(c0^j)^c1)+-145523070, fx) + c2
						*(*int32)(unsafe.Add(a, uint32(b))) = c3
						kt = *(*int32)(unsafe.Add(a, uint32(fn)))
						d4 = base.I32_rotl(kt+c0+(c3|(c1^j)^c2)+-1120210379, fy) + c3
						*(*int32)(unsafe.Add(a, uint32(q))) = d4
						ku = *(*int32)(unsafe.Add(a, uint32(fc)))
						fB = base.I32_rotl(ku+c1+(d4|(c2^j)^c3)+718787259, fz) + d4
						*(*int32)(unsafe.Add(a, uint32(r))) = fB
						kv = *(*int32)(unsafe.Add(a, uint32(fl)))
						gR = d4 + dV
						*(*int32)(unsafe.Add(a, uint32(q))) = gR
						gS = fB + cz
						*(*int32)(unsafe.Add(a, uint32(r))) = gS
						gT = c3 + f9
						*(*int32)(unsafe.Add(a, uint32(b))) = gT
						gU = fB + A + base.I32_rotl(kv+c2+(fB|(c3^j)^d4)+-343485551, fA)
						*(*int32)(unsafe.Add(a, uint32(w))) = gU
						gV = gM + j
						if gV != 0 {
							f = f + 64
							gM = gV
							dV = gR
							cz = gS
							A = gU
							f9 = gT
							continue
						}
						break
						break
					}
				}
				ga = l2 - by
				gf = base.I64_extend_i32_u(ga)
				gg = gf & 63
				if gg == 0 {
					gW = 64
				} else {
					gW = base.I32_wrap_i64(gg)
				}
				gX = ga - gW
				gY = int32(uint32(gX) >> 6)
				if gY == 0 {
				} else {
					s = b + 12
					kw = *(*int32)(unsafe.Add(a, uint32(s)))
					t = b + 8
					kx = *(*int32)(unsafe.Add(a, uint32(t)))
					x = b + 4
					ky = *(*int32)(unsafe.Add(a, uint32(x)))
					kz = *(*int32)(unsafe.Add(a, uint32(b)))
					g = gL
					gZ = gY
					d5 = kw
					c4 = kx
					B = ky
					gb = kz
					for {
						kA = *(*int32)(unsafe.Add(a, uint32(g)))
						fC = 7
						a6 = base.I32_rotl(gb+kA+((c4^d5)&B^d5)+-680876936, fC) + B
						*(*int32)(unsafe.Add(a, uint32(b))) = a6
						d6 = 4
						fD = g + d6
						kB = *(*int32)(unsafe.Add(a, uint32(fD)))
						d7 = 12
						a7 = base.I32_rotl(d5+kB+((B^c4)&a6^c4)+-389564586, d7) + a6
						*(*int32)(unsafe.Add(a, uint32(s))) = a7
						fE = g + 8
						kC = *(*int32)(unsafe.Add(a, uint32(fE)))
						fF = 17
						a8 = base.I32_rotl(c4+kC+((a6^B)&a7^B)+606105819, fF) + a7
						*(*int32)(unsafe.Add(a, uint32(t))) = a8
						fG = g + d7
						kD = *(*int32)(unsafe.Add(a, uint32(fG)))
						fH = 22
						a9 = base.I32_rotl(B+kD+((a7^a6)&a8^a6)+-1044525330, fH) + a8
						*(*int32)(unsafe.Add(a, uint32(x))) = a9
						d8 = 16
						fI = g + d8
						kE = *(*int32)(unsafe.Add(a, uint32(fI)))
						ba = base.I32_rotl(a6+kE+((a8^a7)&a9^a7)+-176418897, fC) + a9
						*(*int32)(unsafe.Add(a, uint32(b))) = ba
						d9 = 20
						fJ = g + d9
						kF = *(*int32)(unsafe.Add(a, uint32(fJ)))
						bb = base.I32_rotl(a7+kF+((a9^a8)&ba^a8)+1200080426, d7) + ba
						*(*int32)(unsafe.Add(a, uint32(s))) = bb
						fK = g + 24
						kG = *(*int32)(unsafe.Add(a, uint32(fK)))
						bc = base.I32_rotl(kG+a8+((ba^a9)&bb^a9)+-1473231341, fF) + bb
						*(*int32)(unsafe.Add(a, uint32(t))) = bc
						fL = g + 28
						kH = *(*int32)(unsafe.Add(a, uint32(fL)))
						bd = base.I32_rotl(kH+a9+((bb^ba)&bc^ba)+-45705983, fH) + bc
						*(*int32)(unsafe.Add(a, uint32(x))) = bd
						fM = g + 32
						kI = *(*int32)(unsafe.Add(a, uint32(fM)))
						be = base.I32_rotl(kI+ba+((bc^bb)&bd^bb)+1770035416, fC) + bd
						*(*int32)(unsafe.Add(a, uint32(b))) = be
						fN = g + 36
						kJ = *(*int32)(unsafe.Add(a, uint32(fN)))
						bf = base.I32_rotl(kJ+bb+((bd^bc)&be^bc)+-1958414417, d7) + be
						*(*int32)(unsafe.Add(a, uint32(s))) = bf
						fO = g + 40
						kK = *(*int32)(unsafe.Add(a, uint32(fO)))
						bg = base.I32_rotl(kK+bc+((be^bd)&bf^bd)+-42063, fF) + bf
						*(*int32)(unsafe.Add(a, uint32(t))) = bg
						fP = g + 44
						kL = *(*int32)(unsafe.Add(a, uint32(fP)))
						c5 = base.I32_rotl(kL+bd+((bf^be)&bg^be)+-1990404162, fH) + bg
						*(*int32)(unsafe.Add(a, uint32(x))) = c5
						fQ = g + 48
						kM = *(*int32)(unsafe.Add(a, uint32(fQ)))
						c6 = base.I32_rotl(kM+be+((bg^bf)&c5^bf)+1804603682, fC) + c5
						*(*int32)(unsafe.Add(a, uint32(b))) = c6
						fR = g + 52
						kN = *(*int32)(unsafe.Add(a, uint32(fR)))
						bh = base.I32_rotl(kN+bf+((c5^bg)&c6^bg)+-40341101, d7) + c6
						*(*int32)(unsafe.Add(a, uint32(s))) = bh
						fS = g + 56
						kO = *(*int32)(unsafe.Add(a, uint32(fS)))
						k = -1
						g0 = bh ^ k
						bi = base.I32_rotl(kO+bg+(bh&c6|c5&g0)+-1502002290, fF) + bh
						*(*int32)(unsafe.Add(a, uint32(t))) = bi
						fT = g + 60
						kP = *(*int32)(unsafe.Add(a, uint32(fT)))
						g1 = bi ^ k
						c7 = base.I32_rotl(kP+c5+(bi&bh|c6&g1)+1236535329, fH) + bi
						*(*int32)(unsafe.Add(a, uint32(x))) = c7
						kQ = *(*int32)(unsafe.Add(a, uint32(fD)))
						fU = 5
						bj = base.I32_rotl(kQ+c6+(c7&bh|bi&g0)+-165796510, fU) + c7
						*(*int32)(unsafe.Add(a, uint32(b))) = bj
						kR = *(*int32)(unsafe.Add(a, uint32(fK)))
						fV = 9
						bk = base.I32_rotl(kR+bh+(bj&bi|c7&g1)+-1069501632, fV) + bj
						*(*int32)(unsafe.Add(a, uint32(s))) = bk
						kS = *(*int32)(unsafe.Add(a, uint32(fP)))
						fW = 14
						bl = base.I32_rotl(kS+bi+((bk^bj)&c7^bj)+643717713, fW) + bk
						*(*int32)(unsafe.Add(a, uint32(t))) = bl
						kT = *(*int32)(unsafe.Add(a, uint32(g)))
						bm = base.I32_rotl(kT+c7+((bl^bk)&bj^bk)+-373897302, d9) + bl
						*(*int32)(unsafe.Add(a, uint32(x))) = bm
						kU = *(*int32)(unsafe.Add(a, uint32(fJ)))
						bn = base.I32_rotl(kU+bj+((bm^bl)&bk^bl)+-701558691, fU) + bm
						*(*int32)(unsafe.Add(a, uint32(b))) = bn
						kV = *(*int32)(unsafe.Add(a, uint32(fO)))
						bo = base.I32_rotl(kV+bk+((bn^bm)&bl^bm)+38016083, fV) + bn
						*(*int32)(unsafe.Add(a, uint32(s))) = bo
						kW = *(*int32)(unsafe.Add(a, uint32(fT)))
						bp = base.I32_rotl(kW+bl+((bo^bn)&bm^bn)+-660478335, fW) + bo
						*(*int32)(unsafe.Add(a, uint32(t))) = bp
						kX = *(*int32)(unsafe.Add(a, uint32(fI)))
						bq = base.I32_rotl(kX+bm+((bp^bo)&bn^bo)+-405537848, d9) + bp
						*(*int32)(unsafe.Add(a, uint32(x))) = bq
						kY = *(*int32)(unsafe.Add(a, uint32(fN)))
						br = base.I32_rotl(kY+bn+((bq^bp)&bo^bp)+568446438, fU) + bq
						*(*int32)(unsafe.Add(a, uint32(b))) = br
						kZ = *(*int32)(unsafe.Add(a, uint32(fS)))
						bs = base.I32_rotl(kZ+bo+((br^bq)&bp^bq)+-1019803690, fV) + br
						*(*int32)(unsafe.Add(a, uint32(s))) = bs
						k0 = *(*int32)(unsafe.Add(a, uint32(fG)))
						bt = base.I32_rotl(k0+bp+((bs^br)&bq^br)+-187363961, fW) + bs
						*(*int32)(unsafe.Add(a, uint32(t))) = bt
						k1 = *(*int32)(unsafe.Add(a, uint32(fM)))
						bu = base.I32_rotl(k1+bq+((bt^bs)&br^bs)+1163531501, d9) + bt
						*(*int32)(unsafe.Add(a, uint32(x))) = bu
						k2 = *(*int32)(unsafe.Add(a, uint32(fR)))
						bv = base.I32_rotl(k2+br+((bu^bt)&bs^bt)+-1444681467, fU) + bu
						*(*int32)(unsafe.Add(a, uint32(b))) = bv
						k3 = *(*int32)(unsafe.Add(a, uint32(fE)))
						bw = base.I32_rotl(k3+bs+((bv^bu)&bt^bu)+-51403784, fV) + bv
						*(*int32)(unsafe.Add(a, uint32(s))) = bw
						k4 = *(*int32)(unsafe.Add(a, uint32(fL)))
						ea = base.I32_rotl(k4+bt+((bw^bv)&bu^bv)+1735328473, fW) + bw
						*(*int32)(unsafe.Add(a, uint32(t))) = ea
						k5 = *(*int32)(unsafe.Add(a, uint32(fQ)))
						eb = base.I32_rotl(k5+bu+((ea^bw)&bv^bw)+-1926607734, d9) + ea
						*(*int32)(unsafe.Add(a, uint32(x))) = eb
						k6 = *(*int32)(unsafe.Add(a, uint32(fJ)))
						g2 = eb ^ ea
						ec = base.I32_rotl(k6+bv+(g2^bw)+-378558, d6) + eb
						*(*int32)(unsafe.Add(a, uint32(b))) = ec
						k7 = *(*int32)(unsafe.Add(a, uint32(fM)))
						fX = 11
						ed = base.I32_rotl(k7+bw+(ec^g2)+-2022574463, fX) + ec
						*(*int32)(unsafe.Add(a, uint32(s))) = ed
						k8 = *(*int32)(unsafe.Add(a, uint32(fP)))
						g3 = ed ^ ec
						c8 = base.I32_rotl(k8+ea+(g3^eb)+1839030562, d8) + ed
						*(*int32)(unsafe.Add(a, uint32(t))) = c8
						k9 = *(*int32)(unsafe.Add(a, uint32(fS)))
						fY = 23
						c9 = base.I32_rotl(k9+eb+(g3^c8)+-35309556, fY) + c8
						*(*int32)(unsafe.Add(a, uint32(x))) = c9
						la = *(*int32)(unsafe.Add(a, uint32(fD)))
						da = base.I32_rotl(la+ec+(c8^ed^c9)+-1530992060, d6) + c9
						*(*int32)(unsafe.Add(a, uint32(b))) = da
						lb = *(*int32)(unsafe.Add(a, uint32(fI)))
						db = base.I32_rotl(lb+ed+(c9^c8^da)+1272893353, fX) + da
						*(*int32)(unsafe.Add(a, uint32(s))) = db
						lc = *(*int32)(unsafe.Add(a, uint32(fL)))
						dc = base.I32_rotl(lc+c8+(da^c9^db)+-155497632, d8) + db
						*(*int32)(unsafe.Add(a, uint32(t))) = dc
						ld = *(*int32)(unsafe.Add(a, uint32(fO)))
						dd = base.I32_rotl(ld+c9+(db^da^dc)+-1094730640, fY) + dc
						*(*int32)(unsafe.Add(a, uint32(x))) = dd
						le = *(*int32)(unsafe.Add(a, uint32(fR)))
						de = base.I32_rotl(le+da+(dc^db^dd)+681279174, d6) + dd
						*(*int32)(unsafe.Add(a, uint32(b))) = de
						lf = *(*int32)(unsafe.Add(a, uint32(g)))
						df = base.I32_rotl(lf+db+(dd^dc^de)+-358537222, fX) + de
						*(*int32)(unsafe.Add(a, uint32(s))) = df
						lg = *(*int32)(unsafe.Add(a, uint32(fG)))
						dg = base.I32_rotl(lg+dc+(de^dd^df)+-722521979, d8) + df
						*(*int32)(unsafe.Add(a, uint32(t))) = dg
						lh = *(*int32)(unsafe.Add(a, uint32(fK)))
						dh = base.I32_rotl(lh+dd+(df^de^dg)+76029189, fY) + dg
						*(*int32)(unsafe.Add(a, uint32(x))) = dh
						li = *(*int32)(unsafe.Add(a, uint32(fN)))
						di = base.I32_rotl(li+de+(dg^df^dh)+-640364487, d6) + dh
						*(*int32)(unsafe.Add(a, uint32(b))) = di
						lj = *(*int32)(unsafe.Add(a, uint32(fQ)))
						dj = base.I32_rotl(lj+df+(dh^dg^di)+-421815835, fX) + di
						*(*int32)(unsafe.Add(a, uint32(s))) = dj
						lk = *(*int32)(unsafe.Add(a, uint32(fT)))
						dk = base.I32_rotl(lk+dg+(di^dh^dj)+530742520, d8) + dj
						*(*int32)(unsafe.Add(a, uint32(t))) = dk
						ll = *(*int32)(unsafe.Add(a, uint32(fE)))
						dl = base.I32_rotl(ll+dh+(dj^di^dk)+-995338651, fY) + dk
						*(*int32)(unsafe.Add(a, uint32(x))) = dl
						lm = *(*int32)(unsafe.Add(a, uint32(g)))
						fZ = 6
						dm = base.I32_rotl(lm+di+(dl|(dj^k)^dk)+-198630844, fZ) + dl
						*(*int32)(unsafe.Add(a, uint32(b))) = dm
						ln = *(*int32)(unsafe.Add(a, uint32(fL)))
						f0 = 10
						dn = base.I32_rotl(ln+dj+(dm|(dk^k)^dl)+1126891415, f0) + dm
						*(*int32)(unsafe.Add(a, uint32(s))) = dn
						lo = *(*int32)(unsafe.Add(a, uint32(fS)))
						f1 = 15
						do = base.I32_rotl(lo+dk+(dn|(dl^k)^dm)+-1416354905, f1) + dn
						*(*int32)(unsafe.Add(a, uint32(t))) = do
						lp = *(*int32)(unsafe.Add(a, uint32(fJ)))
						f2 = 21
						dp = base.I32_rotl(lp+dl+(do|(dm^k)^dn)+-57434055, f2) + do
						*(*int32)(unsafe.Add(a, uint32(x))) = dp
						lq = *(*int32)(unsafe.Add(a, uint32(fQ)))
						dq = base.I32_rotl(lq+dm+(dp|(dn^k)^do)+1700485571, fZ) + dp
						*(*int32)(unsafe.Add(a, uint32(b))) = dq
						lr = *(*int32)(unsafe.Add(a, uint32(fG)))
						dr = base.I32_rotl(lr+dn+(dq|(do^k)^dp)+-1894986606, f0) + dq
						*(*int32)(unsafe.Add(a, uint32(s))) = dr
						ls = *(*int32)(unsafe.Add(a, uint32(fO)))
						ds = base.I32_rotl(ls+do+(dr|(dp^k)^dq)+-1051523, f1) + dr
						*(*int32)(unsafe.Add(a, uint32(t))) = ds
						lt = *(*int32)(unsafe.Add(a, uint32(fD)))
						dt = base.I32_rotl(lt+dp+(ds|(dq^k)^dr)+-2054922799, f2) + ds
						*(*int32)(unsafe.Add(a, uint32(x))) = dt
						lu = *(*int32)(unsafe.Add(a, uint32(fM)))
						du = base.I32_rotl(lu+dq+(dt|(dr^k)^ds)+1873313359, fZ) + dt
						*(*int32)(unsafe.Add(a, uint32(b))) = du
						lv = *(*int32)(unsafe.Add(a, uint32(fT)))
						dv = base.I32_rotl(lv+dr+(du|(ds^k)^dt)+-30611744, f0) + du
						*(*int32)(unsafe.Add(a, uint32(s))) = dv
						lw = *(*int32)(unsafe.Add(a, uint32(fK)))
						dw = base.I32_rotl(lw+ds+(dv|(dt^k)^du)+-1560198380, f1) + dv
						*(*int32)(unsafe.Add(a, uint32(t))) = dw
						lx = *(*int32)(unsafe.Add(a, uint32(fR)))
						dx = base.I32_rotl(lx+dt+(dw|(du^k)^dv)+1309151649, f2) + dw
						*(*int32)(unsafe.Add(a, uint32(x))) = dx
						ly = *(*int32)(unsafe.Add(a, uint32(fI)))
						dy = base.I32_rotl(ly+du+(dx|(dv^k)^dw)+-145523070, fZ) + dx
						*(*int32)(unsafe.Add(a, uint32(b))) = dy
						lz = *(*int32)(unsafe.Add(a, uint32(fP)))
						ee = base.I32_rotl(lz+dv+(dy|(dw^k)^dx)+-1120210379, f0) + dy
						*(*int32)(unsafe.Add(a, uint32(s))) = ee
						lA = *(*int32)(unsafe.Add(a, uint32(fE)))
						f3 = base.I32_rotl(lA+dw+(ee|(dx^k)^dy)+718787259, f1) + ee
						*(*int32)(unsafe.Add(a, uint32(t))) = f3
						lB = *(*int32)(unsafe.Add(a, uint32(fN)))
						g4 = ee + d5
						*(*int32)(unsafe.Add(a, uint32(s))) = g4
						g5 = f3 + c4
						*(*int32)(unsafe.Add(a, uint32(t))) = g5
						g6 = dy + gb
						*(*int32)(unsafe.Add(a, uint32(b))) = g6
						g7 = f3 + B + base.I32_rotl(lB+dx+(f3|(dy^k)^ee)+-343485551, f2)
						*(*int32)(unsafe.Add(a, uint32(x))) = g7
						g8 = gZ + k
						if g8 != 0 {
							g = g + 64
							gZ = g8
							d5 = g4
							c4 = g5
							B = g7
							gb = g6
							continue
						}
						break
						break
					}
				}
				g9 = gX & -64
				ha = ga - g9
				if ha == 0 {
				} else {
					base.MemoryCopy(m, dU, gL+g9, ha)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
				*(*int32)(unsafe.Add(a, uint32(l0))) = b
				f5 = f4 + gf
			} else {
				f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if gi^gj != 0 {
				} else {
					l = c + 12
					hd = *(*int32)(unsafe.Add(a, uint32(l)))
					n = c + 8
					he = *(*int32)(unsafe.Add(a, uint32(n)))
					u = c + 4
					hf = *(*int32)(unsafe.Add(a, uint32(u)))
					hg = *(*int32)(unsafe.Add(a, uint32(c)))
					d = f6
					gl = 1
					dA = hd
					bz = he
					y = hf
					f7 = hg
					for {
						hh = *(*int32)(unsafe.Add(a, uint32(d)))
						eg = 7
						C = base.I32_rotl(f7+hh+((bz^dA)&y^dA)+-680876936, eg) + y
						*(*int32)(unsafe.Add(a, uint32(c))) = C
						dB = 4
						eh = d + dB
						hi = *(*int32)(unsafe.Add(a, uint32(eh)))
						dC = 12
						D = base.I32_rotl(dA+hi+((y^bz)&C^bz)+-389564586, dC) + C
						*(*int32)(unsafe.Add(a, uint32(l))) = D
						ei = d + 8
						hj = *(*int32)(unsafe.Add(a, uint32(ei)))
						ej = 17
						E = base.I32_rotl(bz+hj+((C^y)&D^y)+606105819, ej) + D
						*(*int32)(unsafe.Add(a, uint32(n))) = E
						ek = d + dC
						hk = *(*int32)(unsafe.Add(a, uint32(ek)))
						el = 22
						F = base.I32_rotl(y+hk+((D^C)&E^C)+-1044525330, el) + E
						*(*int32)(unsafe.Add(a, uint32(u))) = F
						dD = 16
						em = d + dD
						hl = *(*int32)(unsafe.Add(a, uint32(em)))
						G = base.I32_rotl(C+hl+((E^D)&F^D)+-176418897, eg) + F
						*(*int32)(unsafe.Add(a, uint32(c))) = G
						dE = 20
						en = d + dE
						hm = *(*int32)(unsafe.Add(a, uint32(en)))
						H = base.I32_rotl(D+hm+((F^E)&G^E)+1200080426, dC) + G
						*(*int32)(unsafe.Add(a, uint32(l))) = H
						eo = d + 24
						hn = *(*int32)(unsafe.Add(a, uint32(eo)))
						I = base.I32_rotl(hn+E+((G^F)&H^F)+-1473231341, ej) + H
						*(*int32)(unsafe.Add(a, uint32(n))) = I
						ep = d + 28
						ho = *(*int32)(unsafe.Add(a, uint32(ep)))
						J = base.I32_rotl(ho+F+((H^G)&I^G)+-45705983, el) + I
						*(*int32)(unsafe.Add(a, uint32(u))) = J
						eq = d + 32
						hp = *(*int32)(unsafe.Add(a, uint32(eq)))
						K = base.I32_rotl(hp+G+((I^H)&J^H)+1770035416, eg) + J
						*(*int32)(unsafe.Add(a, uint32(c))) = K
						er = d + 36
						hq = *(*int32)(unsafe.Add(a, uint32(er)))
						L = base.I32_rotl(hq+H+((J^I)&K^I)+-1958414417, dC) + K
						*(*int32)(unsafe.Add(a, uint32(l))) = L
						es = d + 40
						hr = *(*int32)(unsafe.Add(a, uint32(es)))
						N = base.I32_rotl(hr+I+((K^J)&L^J)+-42063, ej) + L
						*(*int32)(unsafe.Add(a, uint32(n))) = N
						et = d + 44
						hs = *(*int32)(unsafe.Add(a, uint32(et)))
						bA = base.I32_rotl(hs+J+((L^K)&N^K)+-1990404162, el) + N
						*(*int32)(unsafe.Add(a, uint32(u))) = bA
						eu = d + 48
						ht = *(*int32)(unsafe.Add(a, uint32(eu)))
						bB = base.I32_rotl(ht+K+((N^L)&bA^L)+1804603682, eg) + bA
						*(*int32)(unsafe.Add(a, uint32(c))) = bB
						ev = d + 52
						hu = *(*int32)(unsafe.Add(a, uint32(ev)))
						O = base.I32_rotl(hu+L+((bA^N)&bB^N)+-40341101, dC) + bB
						*(*int32)(unsafe.Add(a, uint32(l))) = O
						ew = d + 56
						hv = *(*int32)(unsafe.Add(a, uint32(ew)))
						h = -1
						gm = O ^ h
						P = base.I32_rotl(hv+N+(O&bB|bA&gm)+-1502002290, ej) + O
						*(*int32)(unsafe.Add(a, uint32(n))) = P
						ex = d + 60
						hw = *(*int32)(unsafe.Add(a, uint32(ex)))
						gn = P ^ h
						bC = base.I32_rotl(hw+bA+(P&O|bB&gn)+1236535329, el) + P
						*(*int32)(unsafe.Add(a, uint32(u))) = bC
						hx = *(*int32)(unsafe.Add(a, uint32(eh)))
						ey = 5
						Q = base.I32_rotl(hx+bB+(bC&O|P&gm)+-165796510, ey) + bC
						*(*int32)(unsafe.Add(a, uint32(c))) = Q
						hy = *(*int32)(unsafe.Add(a, uint32(eo)))
						ez = 9
						R = base.I32_rotl(hy+O+(Q&P|bC&gn)+-1069501632, ez) + Q
						*(*int32)(unsafe.Add(a, uint32(l))) = R
						hz = *(*int32)(unsafe.Add(a, uint32(et)))
						eA = 14
						S = base.I32_rotl(hz+P+((R^Q)&bC^Q)+643717713, eA) + R
						*(*int32)(unsafe.Add(a, uint32(n))) = S
						hA = *(*int32)(unsafe.Add(a, uint32(d)))
						T = base.I32_rotl(hA+bC+((S^R)&Q^R)+-373897302, dE) + S
						*(*int32)(unsafe.Add(a, uint32(u))) = T
						hB = *(*int32)(unsafe.Add(a, uint32(en)))
						U = base.I32_rotl(hB+Q+((T^S)&R^S)+-701558691, ey) + T
						*(*int32)(unsafe.Add(a, uint32(c))) = U
						hC = *(*int32)(unsafe.Add(a, uint32(es)))
						V = base.I32_rotl(hC+R+((U^T)&S^T)+38016083, ez) + U
						*(*int32)(unsafe.Add(a, uint32(l))) = V
						hD = *(*int32)(unsafe.Add(a, uint32(ex)))
						W = base.I32_rotl(hD+S+((V^U)&T^U)+-660478335, eA) + V
						*(*int32)(unsafe.Add(a, uint32(n))) = W
						hE = *(*int32)(unsafe.Add(a, uint32(em)))
						X = base.I32_rotl(hE+T+((W^V)&U^V)+-405537848, dE) + W
						*(*int32)(unsafe.Add(a, uint32(u))) = X
						hF = *(*int32)(unsafe.Add(a, uint32(er)))
						Y = base.I32_rotl(hF+U+((X^W)&V^W)+568446438, ey) + X
						*(*int32)(unsafe.Add(a, uint32(c))) = Y
						hG = *(*int32)(unsafe.Add(a, uint32(ew)))
						Z = base.I32_rotl(hG+V+((Y^X)&W^X)+-1019803690, ez) + Y
						*(*int32)(unsafe.Add(a, uint32(l))) = Z
						hH = *(*int32)(unsafe.Add(a, uint32(ek)))
						aa = base.I32_rotl(hH+W+((Z^Y)&X^Y)+-187363961, eA) + Z
						*(*int32)(unsafe.Add(a, uint32(n))) = aa
						hI = *(*int32)(unsafe.Add(a, uint32(eq)))
						ab = base.I32_rotl(hI+X+((aa^Z)&Y^Z)+1163531501, dE) + aa
						*(*int32)(unsafe.Add(a, uint32(u))) = ab
						hJ = *(*int32)(unsafe.Add(a, uint32(ev)))
						ac = base.I32_rotl(hJ+Y+((ab^aa)&Z^aa)+-1444681467, ey) + ab
						*(*int32)(unsafe.Add(a, uint32(c))) = ac
						hK = *(*int32)(unsafe.Add(a, uint32(ei)))
						ad = base.I32_rotl(hK+Z+((ac^ab)&aa^ab)+-51403784, ez) + ac
						*(*int32)(unsafe.Add(a, uint32(l))) = ad
						hL = *(*int32)(unsafe.Add(a, uint32(ep)))
						dF = base.I32_rotl(hL+aa+((ad^ac)&ab^ac)+1735328473, eA) + ad
						*(*int32)(unsafe.Add(a, uint32(n))) = dF
						hM = *(*int32)(unsafe.Add(a, uint32(eu)))
						dG = base.I32_rotl(hM+ab+((dF^ad)&ac^ad)+-1926607734, dE) + dF
						*(*int32)(unsafe.Add(a, uint32(u))) = dG
						hN = *(*int32)(unsafe.Add(a, uint32(en)))
						gp = dG ^ dF
						dH = base.I32_rotl(hN+ac+(gp^ad)+-378558, dB) + dG
						*(*int32)(unsafe.Add(a, uint32(c))) = dH
						hO = *(*int32)(unsafe.Add(a, uint32(eq)))
						eB = 11
						dI = base.I32_rotl(hO+ad+(dH^gp)+-2022574463, eB) + dH
						*(*int32)(unsafe.Add(a, uint32(l))) = dI
						hP = *(*int32)(unsafe.Add(a, uint32(et)))
						gq = dI ^ dH
						bD = base.I32_rotl(hP+dF+(gq^dG)+1839030562, dD) + dI
						*(*int32)(unsafe.Add(a, uint32(n))) = bD
						hQ = *(*int32)(unsafe.Add(a, uint32(ew)))
						eC = 23
						bE = base.I32_rotl(hQ+dG+(gq^bD)+-35309556, eC) + bD
						*(*int32)(unsafe.Add(a, uint32(u))) = bE
						hR = *(*int32)(unsafe.Add(a, uint32(eh)))
						bF = base.I32_rotl(hR+dH+(bD^dI^bE)+-1530992060, dB) + bE
						*(*int32)(unsafe.Add(a, uint32(c))) = bF
						hS = *(*int32)(unsafe.Add(a, uint32(em)))
						bG = base.I32_rotl(hS+dI+(bE^bD^bF)+1272893353, eB) + bF
						*(*int32)(unsafe.Add(a, uint32(l))) = bG
						hT = *(*int32)(unsafe.Add(a, uint32(ep)))
						bH = base.I32_rotl(hT+bD+(bF^bE^bG)+-155497632, dD) + bG
						*(*int32)(unsafe.Add(a, uint32(n))) = bH
						hU = *(*int32)(unsafe.Add(a, uint32(es)))
						bI = base.I32_rotl(hU+bE+(bG^bF^bH)+-1094730640, eC) + bH
						*(*int32)(unsafe.Add(a, uint32(u))) = bI
						hV = *(*int32)(unsafe.Add(a, uint32(ev)))
						bJ = base.I32_rotl(hV+bF+(bH^bG^bI)+681279174, dB) + bI
						*(*int32)(unsafe.Add(a, uint32(c))) = bJ
						hW = *(*int32)(unsafe.Add(a, uint32(d)))
						bK = base.I32_rotl(hW+bG+(bI^bH^bJ)+-358537222, eB) + bJ
						*(*int32)(unsafe.Add(a, uint32(l))) = bK
						hX = *(*int32)(unsafe.Add(a, uint32(ek)))
						bL = base.I32_rotl(hX+bH+(bJ^bI^bK)+-722521979, dD) + bK
						*(*int32)(unsafe.Add(a, uint32(n))) = bL
						hY = *(*int32)(unsafe.Add(a, uint32(eo)))
						bM = base.I32_rotl(hY+bI+(bK^bJ^bL)+76029189, eC) + bL
						*(*int32)(unsafe.Add(a, uint32(u))) = bM
						hZ = *(*int32)(unsafe.Add(a, uint32(er)))
						bN = base.I32_rotl(hZ+bJ+(bL^bK^bM)+-640364487, dB) + bM
						*(*int32)(unsafe.Add(a, uint32(c))) = bN
						h0 = *(*int32)(unsafe.Add(a, uint32(eu)))
						bO = base.I32_rotl(h0+bK+(bM^bL^bN)+-421815835, eB) + bN
						*(*int32)(unsafe.Add(a, uint32(l))) = bO
						h1 = *(*int32)(unsafe.Add(a, uint32(ex)))
						bP = base.I32_rotl(h1+bL+(bN^bM^bO)+530742520, dD) + bO
						*(*int32)(unsafe.Add(a, uint32(n))) = bP
						h2 = *(*int32)(unsafe.Add(a, uint32(ei)))
						bQ = base.I32_rotl(h2+bM+(bO^bN^bP)+-995338651, eC) + bP
						*(*int32)(unsafe.Add(a, uint32(u))) = bQ
						h3 = *(*int32)(unsafe.Add(a, uint32(d)))
						eD = 6
						bR = base.I32_rotl(h3+bN+(bQ|(bO^h)^bP)+-198630844, eD) + bQ
						*(*int32)(unsafe.Add(a, uint32(c))) = bR
						h4 = *(*int32)(unsafe.Add(a, uint32(ep)))
						eE = 10
						bS = base.I32_rotl(h4+bO+(bR|(bP^h)^bQ)+1126891415, eE) + bR
						*(*int32)(unsafe.Add(a, uint32(l))) = bS
						h5 = *(*int32)(unsafe.Add(a, uint32(ew)))
						eF = 15
						bT = base.I32_rotl(h5+bP+(bS|(bQ^h)^bR)+-1416354905, eF) + bS
						*(*int32)(unsafe.Add(a, uint32(n))) = bT
						h6 = *(*int32)(unsafe.Add(a, uint32(en)))
						eG = 21
						bU = base.I32_rotl(h6+bQ+(bT|(bR^h)^bS)+-57434055, eG) + bT
						*(*int32)(unsafe.Add(a, uint32(u))) = bU
						h7 = *(*int32)(unsafe.Add(a, uint32(eu)))
						bV = base.I32_rotl(h7+bR+(bU|(bS^h)^bT)+1700485571, eD) + bU
						*(*int32)(unsafe.Add(a, uint32(c))) = bV
						h8 = *(*int32)(unsafe.Add(a, uint32(ek)))
						bW = base.I32_rotl(h8+bS+(bV|(bT^h)^bU)+-1894986606, eE) + bV
						*(*int32)(unsafe.Add(a, uint32(l))) = bW
						h9 = *(*int32)(unsafe.Add(a, uint32(es)))
						bX = base.I32_rotl(h9+bT+(bW|(bU^h)^bV)+-1051523, eF) + bW
						*(*int32)(unsafe.Add(a, uint32(n))) = bX
						ia = *(*int32)(unsafe.Add(a, uint32(eh)))
						bY = base.I32_rotl(ia+bU+(bX|(bV^h)^bW)+-2054922799, eG) + bX
						*(*int32)(unsafe.Add(a, uint32(u))) = bY
						ib = *(*int32)(unsafe.Add(a, uint32(eq)))
						bZ = base.I32_rotl(ib+bV+(bY|(bW^h)^bX)+1873313359, eD) + bY
						*(*int32)(unsafe.Add(a, uint32(c))) = bZ
						ic = *(*int32)(unsafe.Add(a, uint32(ex)))
						b0 = base.I32_rotl(ic+bW+(bZ|(bX^h)^bY)+-30611744, eE) + bZ
						*(*int32)(unsafe.Add(a, uint32(l))) = b0
						id = *(*int32)(unsafe.Add(a, uint32(eo)))
						b1 = base.I32_rotl(id+bX+(b0|(bY^h)^bZ)+-1560198380, eF) + b0
						*(*int32)(unsafe.Add(a, uint32(n))) = b1
						ie = *(*int32)(unsafe.Add(a, uint32(ev)))
						b2 = base.I32_rotl(ie+bY+(b1|(bZ^h)^b0)+1309151649, eG) + b1
						*(*int32)(unsafe.Add(a, uint32(u))) = b2
						ig = *(*int32)(unsafe.Add(a, uint32(em)))
						b3 = base.I32_rotl(ig+bZ+(b2|(b0^h)^b1)+-145523070, eD) + b2
						*(*int32)(unsafe.Add(a, uint32(c))) = b3
						ih = *(*int32)(unsafe.Add(a, uint32(et)))
						dJ = base.I32_rotl(ih+b0+(b3|(b1^h)^b2)+-1120210379, eE) + b3
						*(*int32)(unsafe.Add(a, uint32(l))) = dJ
						ii = *(*int32)(unsafe.Add(a, uint32(ei)))
						eH = base.I32_rotl(ii+b1+(dJ|(b2^h)^b3)+718787259, eF) + dJ
						*(*int32)(unsafe.Add(a, uint32(n))) = eH
						ij = *(*int32)(unsafe.Add(a, uint32(er)))
						gr = dJ + dA
						*(*int32)(unsafe.Add(a, uint32(l))) = gr
						gs = eH + bz
						*(*int32)(unsafe.Add(a, uint32(n))) = gs
						gt = b3 + f7
						*(*int32)(unsafe.Add(a, uint32(c))) = gt
						gu = eH + y + base.I32_rotl(ij+b2+(eH|(b3^h)^dJ)+-343485551, eG)
						*(*int32)(unsafe.Add(a, uint32(u))) = gu
						gv = gl + h
						if gv != 0 {
							d = d + 64
							gl = gv
							dA = gr
							bz = gs
							y = gu
							f7 = gt
							continue
						}
						break
						break
					}
				}
				ge = ef & 63
				if ge == 0 {
					gw = 64
				} else {
					gw = base.I32_wrap_i64(ge)
				}
				gx = l2 - gw
				gy = int32(uint32(gx) >> 6)
				if gy == 0 {
				} else {
					o = c + 12
					ik = *(*int32)(unsafe.Add(a, uint32(o)))
					p = c + 8
					il = *(*int32)(unsafe.Add(a, uint32(p)))
					v = c + 4
					im = *(*int32)(unsafe.Add(a, uint32(v)))
					in = *(*int32)(unsafe.Add(a, uint32(c)))
					e = l1
					gz = gy
					dK = ik
					b4 = il
					z = im
					f8 = in
					for {
						io = *(*int32)(unsafe.Add(a, uint32(e)))
						eI = 7
						ae = base.I32_rotl(f8+io+((b4^dK)&z^dK)+-680876936, eI) + z
						*(*int32)(unsafe.Add(a, uint32(c))) = ae
						dL = 4
						eJ = e + dL
						ip = *(*int32)(unsafe.Add(a, uint32(eJ)))
						dM = 12
						af = base.I32_rotl(dK+ip+((z^b4)&ae^b4)+-389564586, dM) + ae
						*(*int32)(unsafe.Add(a, uint32(o))) = af
						eK = e + 8
						iq = *(*int32)(unsafe.Add(a, uint32(eK)))
						eL = 17
						ag = base.I32_rotl(b4+iq+((ae^z)&af^z)+606105819, eL) + af
						*(*int32)(unsafe.Add(a, uint32(p))) = ag
						eM = e + dM
						ir = *(*int32)(unsafe.Add(a, uint32(eM)))
						eN = 22
						ah = base.I32_rotl(z+ir+((af^ae)&ag^ae)+-1044525330, eN) + ag
						*(*int32)(unsafe.Add(a, uint32(v))) = ah
						dN = 16
						eO = e + dN
						is = *(*int32)(unsafe.Add(a, uint32(eO)))
						ai = base.I32_rotl(ae+is+((ag^af)&ah^af)+-176418897, eI) + ah
						*(*int32)(unsafe.Add(a, uint32(c))) = ai
						dO = 20
						eP = e + dO
						it = *(*int32)(unsafe.Add(a, uint32(eP)))
						aj = base.I32_rotl(af+it+((ah^ag)&ai^ag)+1200080426, dM) + ai
						*(*int32)(unsafe.Add(a, uint32(o))) = aj
						eQ = e + 24
						iu = *(*int32)(unsafe.Add(a, uint32(eQ)))
						ak = base.I32_rotl(iu+ag+((ai^ah)&aj^ah)+-1473231341, eL) + aj
						*(*int32)(unsafe.Add(a, uint32(p))) = ak
						eR = e + 28
						iv = *(*int32)(unsafe.Add(a, uint32(eR)))
						al = base.I32_rotl(iv+ah+((aj^ai)&ak^ai)+-45705983, eN) + ak
						*(*int32)(unsafe.Add(a, uint32(v))) = al
						eS = e + 32
						iw = *(*int32)(unsafe.Add(a, uint32(eS)))
						am = base.I32_rotl(iw+ai+((ak^aj)&al^aj)+1770035416, eI) + al
						*(*int32)(unsafe.Add(a, uint32(c))) = am
						eT = e + 36
						ix = *(*int32)(unsafe.Add(a, uint32(eT)))
						an = base.I32_rotl(ix+aj+((al^ak)&am^ak)+-1958414417, dM) + am
						*(*int32)(unsafe.Add(a, uint32(o))) = an
						eU = e + 40
						iy = *(*int32)(unsafe.Add(a, uint32(eU)))
						ao = base.I32_rotl(iy+ak+((am^al)&an^al)+-42063, eL) + an
						*(*int32)(unsafe.Add(a, uint32(p))) = ao
						eV = e + 44
						iz = *(*int32)(unsafe.Add(a, uint32(eV)))
						b5 = base.I32_rotl(iz+al+((an^am)&ao^am)+-1990404162, eN) + ao
						*(*int32)(unsafe.Add(a, uint32(v))) = b5
						eW = e + 48
						iA = *(*int32)(unsafe.Add(a, uint32(eW)))
						b6 = base.I32_rotl(iA+am+((ao^an)&b5^an)+1804603682, eI) + b5
						*(*int32)(unsafe.Add(a, uint32(c))) = b6
						eX = e + 52
						iB = *(*int32)(unsafe.Add(a, uint32(eX)))
						ap = base.I32_rotl(iB+an+((b5^ao)&b6^ao)+-40341101, dM) + b6
						*(*int32)(unsafe.Add(a, uint32(o))) = ap
						eY = e + 56
						iC = *(*int32)(unsafe.Add(a, uint32(eY)))
						i = -1
						gA = ap ^ i
						aq = base.I32_rotl(iC+ao+(ap&b6|b5&gA)+-1502002290, eL) + ap
						*(*int32)(unsafe.Add(a, uint32(p))) = aq
						eZ = e + 60
						iD = *(*int32)(unsafe.Add(a, uint32(eZ)))
						gB = aq ^ i
						b7 = base.I32_rotl(iD+b5+(aq&ap|b6&gB)+1236535329, eN) + aq
						*(*int32)(unsafe.Add(a, uint32(v))) = b7
						iE = *(*int32)(unsafe.Add(a, uint32(eJ)))
						e0 = 5
						ar = base.I32_rotl(iE+b6+(b7&ap|aq&gA)+-165796510, e0) + b7
						*(*int32)(unsafe.Add(a, uint32(c))) = ar
						iF = *(*int32)(unsafe.Add(a, uint32(eQ)))
						e1 = 9
						as = base.I32_rotl(iF+ap+(ar&aq|b7&gB)+-1069501632, e1) + ar
						*(*int32)(unsafe.Add(a, uint32(o))) = as
						iG = *(*int32)(unsafe.Add(a, uint32(eV)))
						e2 = 14
						at = base.I32_rotl(iG+aq+((as^ar)&b7^ar)+643717713, e2) + as
						*(*int32)(unsafe.Add(a, uint32(p))) = at
						iH = *(*int32)(unsafe.Add(a, uint32(e)))
						au = base.I32_rotl(iH+b7+((at^as)&ar^as)+-373897302, dO) + at
						*(*int32)(unsafe.Add(a, uint32(v))) = au
						iI = *(*int32)(unsafe.Add(a, uint32(eP)))
						av = base.I32_rotl(iI+ar+((au^at)&as^at)+-701558691, e0) + au
						*(*int32)(unsafe.Add(a, uint32(c))) = av
						iJ = *(*int32)(unsafe.Add(a, uint32(eU)))
						aw = base.I32_rotl(iJ+as+((av^au)&at^au)+38016083, e1) + av
						*(*int32)(unsafe.Add(a, uint32(o))) = aw
						iK = *(*int32)(unsafe.Add(a, uint32(eZ)))
						ax = base.I32_rotl(iK+at+((aw^av)&au^av)+-660478335, e2) + aw
						*(*int32)(unsafe.Add(a, uint32(p))) = ax
						iL = *(*int32)(unsafe.Add(a, uint32(eO)))
						ay = base.I32_rotl(iL+au+((ax^aw)&av^aw)+-405537848, dO) + ax
						*(*int32)(unsafe.Add(a, uint32(v))) = ay
						iM = *(*int32)(unsafe.Add(a, uint32(eT)))
						az = base.I32_rotl(iM+av+((ay^ax)&aw^ax)+568446438, e0) + ay
						*(*int32)(unsafe.Add(a, uint32(c))) = az
						iN = *(*int32)(unsafe.Add(a, uint32(eY)))
						aA = base.I32_rotl(iN+aw+((az^ay)&ax^ay)+-1019803690, e1) + az
						*(*int32)(unsafe.Add(a, uint32(o))) = aA
						iO = *(*int32)(unsafe.Add(a, uint32(eM)))
						aB = base.I32_rotl(iO+ax+((aA^az)&ay^az)+-187363961, e2) + aA
						*(*int32)(unsafe.Add(a, uint32(p))) = aB
						iP = *(*int32)(unsafe.Add(a, uint32(eS)))
						aC = base.I32_rotl(iP+ay+((aB^aA)&az^aA)+1163531501, dO) + aB
						*(*int32)(unsafe.Add(a, uint32(v))) = aC
						iQ = *(*int32)(unsafe.Add(a, uint32(eX)))
						aD = base.I32_rotl(iQ+az+((aC^aB)&aA^aB)+-1444681467, e0) + aC
						*(*int32)(unsafe.Add(a, uint32(c))) = aD
						iR = *(*int32)(unsafe.Add(a, uint32(eK)))
						aE = base.I32_rotl(iR+aA+((aD^aC)&aB^aC)+-51403784, e1) + aD
						*(*int32)(unsafe.Add(a, uint32(o))) = aE
						iS = *(*int32)(unsafe.Add(a, uint32(eR)))
						dP = base.I32_rotl(iS+aB+((aE^aD)&aC^aD)+1735328473, e2) + aE
						*(*int32)(unsafe.Add(a, uint32(p))) = dP
						iT = *(*int32)(unsafe.Add(a, uint32(eW)))
						dQ = base.I32_rotl(iT+aC+((dP^aE)&aD^aE)+-1926607734, dO) + dP
						*(*int32)(unsafe.Add(a, uint32(v))) = dQ
						iU = *(*int32)(unsafe.Add(a, uint32(eP)))
						gC = dQ ^ dP
						dR = base.I32_rotl(iU+aD+(gC^aE)+-378558, dL) + dQ
						*(*int32)(unsafe.Add(a, uint32(c))) = dR
						iV = *(*int32)(unsafe.Add(a, uint32(eS)))
						e3 = 11
						dS = base.I32_rotl(iV+aE+(dR^gC)+-2022574463, e3) + dR
						*(*int32)(unsafe.Add(a, uint32(o))) = dS
						iW = *(*int32)(unsafe.Add(a, uint32(eV)))
						gD = dS ^ dR
						b8 = base.I32_rotl(iW+dP+(gD^dQ)+1839030562, dN) + dS
						*(*int32)(unsafe.Add(a, uint32(p))) = b8
						iX = *(*int32)(unsafe.Add(a, uint32(eY)))
						e4 = 23
						b9 = base.I32_rotl(iX+dQ+(gD^b8)+-35309556, e4) + b8
						*(*int32)(unsafe.Add(a, uint32(v))) = b9
						iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
						ca = base.I32_rotl(iY+dR+(b8^dS^b9)+-1530992060, dL) + b9
						*(*int32)(unsafe.Add(a, uint32(c))) = ca
						iZ = *(*int32)(unsafe.Add(a, uint32(eO)))
						cb = base.I32_rotl(iZ+dS+(b9^b8^ca)+1272893353, e3) + ca
						*(*int32)(unsafe.Add(a, uint32(o))) = cb
						i0 = *(*int32)(unsafe.Add(a, uint32(eR)))
						cc = base.I32_rotl(i0+b8+(ca^b9^cb)+-155497632, dN) + cb
						*(*int32)(unsafe.Add(a, uint32(p))) = cc
						i1 = *(*int32)(unsafe.Add(a, uint32(eU)))
						cd = base.I32_rotl(i1+b9+(cb^ca^cc)+-1094730640, e4) + cc
						*(*int32)(unsafe.Add(a, uint32(v))) = cd
						i2 = *(*int32)(unsafe.Add(a, uint32(eX)))
						ce = base.I32_rotl(i2+ca+(cc^cb^cd)+681279174, dL) + cd
						*(*int32)(unsafe.Add(a, uint32(c))) = ce
						i3 = *(*int32)(unsafe.Add(a, uint32(e)))
						cf = base.I32_rotl(i3+cb+(cd^cc^ce)+-358537222, e3) + ce
						*(*int32)(unsafe.Add(a, uint32(o))) = cf
						i4 = *(*int32)(unsafe.Add(a, uint32(eM)))
						cg = base.I32_rotl(i4+cc+(ce^cd^cf)+-722521979, dN) + cf
						*(*int32)(unsafe.Add(a, uint32(p))) = cg
						i5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
						ch = base.I32_rotl(i5+cd+(cf^ce^cg)+76029189, e4) + cg
						*(*int32)(unsafe.Add(a, uint32(v))) = ch
						i6 = *(*int32)(unsafe.Add(a, uint32(eT)))
						ci = base.I32_rotl(i6+ce+(cg^cf^ch)+-640364487, dL) + ch
						*(*int32)(unsafe.Add(a, uint32(c))) = ci
						i7 = *(*int32)(unsafe.Add(a, uint32(eW)))
						cj = base.I32_rotl(i7+cf+(ch^cg^ci)+-421815835, e3) + ci
						*(*int32)(unsafe.Add(a, uint32(o))) = cj
						i8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
						ck = base.I32_rotl(i8+cg+(ci^ch^cj)+530742520, dN) + cj
						*(*int32)(unsafe.Add(a, uint32(p))) = ck
						i9 = *(*int32)(unsafe.Add(a, uint32(eK)))
						cl = base.I32_rotl(i9+ch+(cj^ci^ck)+-995338651, e4) + ck
						*(*int32)(unsafe.Add(a, uint32(v))) = cl
						ja = *(*int32)(unsafe.Add(a, uint32(e)))
						e5 = 6
						cm = base.I32_rotl(ja+ci+(cl|(cj^i)^ck)+-198630844, e5) + cl
						*(*int32)(unsafe.Add(a, uint32(c))) = cm
						jb = *(*int32)(unsafe.Add(a, uint32(eR)))
						e6 = 10
						cn = base.I32_rotl(jb+cj+(cm|(ck^i)^cl)+1126891415, e6) + cm
						*(*int32)(unsafe.Add(a, uint32(o))) = cn
						jc = *(*int32)(unsafe.Add(a, uint32(eY)))
						e7 = 15
						co = base.I32_rotl(jc+ck+(cn|(cl^i)^cm)+-1416354905, e7) + cn
						*(*int32)(unsafe.Add(a, uint32(p))) = co
						jd = *(*int32)(unsafe.Add(a, uint32(eP)))
						e8 = 21
						cp = base.I32_rotl(jd+cl+(co|(cm^i)^cn)+-57434055, e8) + co
						*(*int32)(unsafe.Add(a, uint32(v))) = cp
						je = *(*int32)(unsafe.Add(a, uint32(eW)))
						cq = base.I32_rotl(je+cm+(cp|(cn^i)^co)+1700485571, e5) + cp
						*(*int32)(unsafe.Add(a, uint32(c))) = cq
						jf = *(*int32)(unsafe.Add(a, uint32(eM)))
						cr = base.I32_rotl(jf+cn+(cq|(co^i)^cp)+-1894986606, e6) + cq
						*(*int32)(unsafe.Add(a, uint32(o))) = cr
						jg = *(*int32)(unsafe.Add(a, uint32(eU)))
						cs = base.I32_rotl(jg+co+(cr|(cp^i)^cq)+-1051523, e7) + cr
						*(*int32)(unsafe.Add(a, uint32(p))) = cs
						jh = *(*int32)(unsafe.Add(a, uint32(eJ)))
						ct = base.I32_rotl(jh+cp+(cs|(cq^i)^cr)+-2054922799, e8) + cs
						*(*int32)(unsafe.Add(a, uint32(v))) = ct
						ji = *(*int32)(unsafe.Add(a, uint32(eS)))
						cu = base.I32_rotl(ji+cq+(ct|(cr^i)^cs)+1873313359, e5) + ct
						*(*int32)(unsafe.Add(a, uint32(c))) = cu
						jj = *(*int32)(unsafe.Add(a, uint32(eZ)))
						cv = base.I32_rotl(jj+cr+(cu|(cs^i)^ct)+-30611744, e6) + cu
						*(*int32)(unsafe.Add(a, uint32(o))) = cv
						jk = *(*int32)(unsafe.Add(a, uint32(eQ)))
						cw = base.I32_rotl(jk+cs+(cv|(ct^i)^cu)+-1560198380, e7) + cv
						*(*int32)(unsafe.Add(a, uint32(p))) = cw
						jl = *(*int32)(unsafe.Add(a, uint32(eX)))
						cx = base.I32_rotl(jl+ct+(cw|(cu^i)^cv)+1309151649, e8) + cw
						*(*int32)(unsafe.Add(a, uint32(v))) = cx
						jm = *(*int32)(unsafe.Add(a, uint32(eO)))
						cy = base.I32_rotl(jm+cu+(cx|(cv^i)^cw)+-145523070, e5) + cx
						*(*int32)(unsafe.Add(a, uint32(c))) = cy
						jn = *(*int32)(unsafe.Add(a, uint32(eV)))
						dT = base.I32_rotl(jn+cv+(cy|(cw^i)^cx)+-1120210379, e6) + cy
						*(*int32)(unsafe.Add(a, uint32(o))) = dT
						jo = *(*int32)(unsafe.Add(a, uint32(eK)))
						e9 = base.I32_rotl(jo+cw+(dT|(cx^i)^cy)+718787259, e7) + dT
						*(*int32)(unsafe.Add(a, uint32(p))) = e9
						jp = *(*int32)(unsafe.Add(a, uint32(eT)))
						gE = dT + dK
						*(*int32)(unsafe.Add(a, uint32(o))) = gE
						gF = e9 + b4
						*(*int32)(unsafe.Add(a, uint32(p))) = gF
						gG = cy + f8
						*(*int32)(unsafe.Add(a, uint32(c))) = gG
						gH = e9 + z + base.I32_rotl(jp+cx+(e9|(cy^i)^dT)+-343485551, e8)
						*(*int32)(unsafe.Add(a, uint32(v))) = gH
						gI = gz + i
						if gI != 0 {
							e = e + 64
							gz = gI
							dK = gE
							b4 = gF
							z = gH
							f8 = gG
							continue
						}
						break
						break
					}
				}
				gJ = gx & -64
				gK = l2 - gJ
				if gK == 0 {
				} else {
					base.MemoryCopy(m, f6, l1+gJ, gK)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f6
				*(*int32)(unsafe.Add(a, uint32(l0))) = c
				f5 = bx + ef
			}
		} else {
			gk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			hc = *(*int32)(unsafe.Add(a, uint32(l0)))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, gk+dz, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
			*(*int32)(unsafe.Add(a, uint32(l0))) = hc
			f5 = bx + ef
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f5
		hb = 0
	}
	return hb
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, bi, bj, bk, L, bl, bm, N int64
	var bn, bo, bp, w, r, bq, c7, O, c, c8, x, br, c9, bs, da, bt int32
	var db, bu, dc, dd, P, Q, R, S, T, U, bv, bw, V, d, W, X int32
	var bx, de, df, dg, dh, by, bz, bA, e, Y, bB, Z, D, aa, f, ab int32
	var ac, ad, E, ae, s, af, di, ag, bC, bD, bE, ah, ai, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dj, y, bR, dk, bS, dl, bT int32
	var dm, bU, dn, do, aj, ak, al, am, an, ao, bV, bW, ap, g, aq, ar int32
	var bX, dp, dq, dr, ds, bY, bZ, b0, h, as, b1, at, F, au, i, av int32
	var aw, ax, G, ay, t, az, dt, aA, b2, b3, b4, aB, aC, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, z, b, cg, du, A, ch, dv, ci int32
	var dw, cj, dx, ck, dy, dz, aD, aE, aF, aG, aH, aI, cl, cm, aJ, j int32
	var aK, aL, cn, dA, dB, dC, dD, co, cp, cq, k, aM, cr, aN, H, aO int32
	var l, aP, aQ, aR, I, aS, u, aT, dE, aU, cs, ct, cu, aV, aW, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, aX, cE, cF, cG, dF, B, cH, dG int32
	var cI, dH, cJ, dI, cK, dJ, dK, aY, aZ, a0, a1, a2, a3, cL, cM, a4 int32
	var n, a5, a6, cN, dL, dM, dN, dO, cO, cP, cQ, o, a7, cR, a8, J int32
	var a9, p, ba, bb, bc, K, bd, v, be, dP, bf, cS, cT, cU, bg, bh int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = base.I64_extend_i32_u(l2)
	if uint64(2305843009213693951-q) < uint64(C) {
		c6 = 3
		goto f
	}
	bn = 64
	bi = q & 63
	bj = 0
	bo = base.B2i32(bi == bj)
	bp = base.B2i32(q != bj) & bo
	if bp != 0 {
		goto g
	}
	w = base.I32_wrap_i64(bi)
h:
	r = bn - w
	if uint32(r) < uint32(l2) {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, bq+w, l1, l2)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	N = q + C
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	c6 = 0
f:
	return c6
i:
	if w != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo^bp != 0 {
		goto l
	}
	c8 = m.G0
	x = c8 - 320
	m.G0 = x
	br = c + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c + 12
	da = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = c + 8
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = c + 4
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	P = O
	Q = c9
	R = da
	S = db
	T = dc
	U = dd
	bv = 0
m:
	bw = 0
	base.MemoryFill(m, x, bw, int32(320))
	V = P
	d = x + -64
	W = bw
n:
	if 15 < uint32(W) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	bx = 8
	by = int32(uint32((X^base.I32_rotr(X, int32(16)))&-16711936)>>(uint(bx)%32)) ^ base.I32_rotr(X, bx)
p:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = by
	bz = 4
	bA = W + 1
	if bA != 80 {
		V = V + bz
		d = d + bz
		W = bA
		goto n
	}
	Y = R
	Z = Q
	aa = -40
	ab = S
	ad = x
	ae = U
	af = T
	e = Y
	bB = Z
	D = aa
	f = ab
	ac = ad
	E = ae
	s = af
q:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = D + 40
	if uint32(ag) < 20 {
		goto r
	}
	if 19 < uint32(D) {
		goto s
	}
	bD = (f^s)&e ^ f&s
t:
	if uint32(ag) < 60 {
		goto u
	}
	bE = -899497514
v:
	ah = bE
	ai = bD
b:
	bF = base.I32_rotl(s, int32(30))
	bG = bB + base.I32_rotl(E, int32(5)) + di + ai + ah
	bH = D + 1
	if bH != 40 {
		Y = f
		Z = e
		aa = bH
		ab = bF
		ad = ac + 4
		ae = bG
		af = E
		e = Y
		bB = Z
		D = aa
		f = ab
		ac = ad
		E = ae
		s = af
		goto q
	}
	bI = e + Q
	*(*int32)(unsafe.Add(a, uint32(br))) = bI
	bJ = f + R
	*(*int32)(unsafe.Add(a, uint32(bs))) = bJ
	bK = bF + S
	*(*int32)(unsafe.Add(a, uint32(bt))) = bK
	bL = E + T
	*(*int32)(unsafe.Add(a, uint32(bu))) = bL
	bM = bG + U
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	bN = bv + 1
	if bN != 1 {
		P = P + 64
		Q = bI
		R = bJ
		S = bK
		T = bL
		U = bM
		bv = bN
		goto m
	}
	m.G0 = x + 320
l:
	bk = C & 63
	if bk == 0 {
		goto w
	}
	bO = base.I32_wrap_i64(bk)
x:
	bP = l2 - bO
	bQ = int32(uint32(bP) >> 6)
	dj = m.G0
	y = dj - 320
	m.G0 = y
	if bQ == 0 {
		goto y
	}
	bR = c + 16
	dk = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = c + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = c + 8
	dm = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = c + 4
	dn = *(*int32)(unsafe.Add(a, uint32(bU)))
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = l1
	ak = dk
	al = dl
	am = dm
	an = dn
	ao = do
	bV = 0
z:
	bW = 0
	base.MemoryFill(m, y, bW, int32(320))
	ap = aj
	g = y + -64
	aq = bW
A:
	if 15 < uint32(aq) {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = 8
	bY = int32(uint32((ar^base.I32_rotr(ar, int32(16)))&-16711936)>>(uint(bX)%32)) ^ base.I32_rotr(ar, bX)
C:
	*(*int32)(unsafe.Add(a, uint32(g+64))) = bY
	bZ = 4
	b0 = aq + 1
	if b0 != 80 {
		ap = ap + bZ
		g = g + bZ
		aq = b0
		goto A
	}
	as = al
	at = ak
	au = -40
	av = am
	ax = y
	ay = ao
	az = an
	h = as
	b1 = at
	F = au
	i = av
	aw = ax
	G = ay
	t = az
D:
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	aA = F + 40
	if uint32(aA) < 20 {
		goto E
	}
	if 19 < uint32(F) {
		goto F
	}
	b3 = (i^t)&h ^ i&t
G:
	if uint32(aA) < 60 {
		goto H
	}
	b4 = -899497514
I:
	aB = b4
	aC = b3
c:
	b5 = base.I32_rotl(t, int32(30))
	b6 = b1 + base.I32_rotl(G, int32(5)) + dt + aC + aB
	b7 = F + 1
	if b7 != 40 {
		as = i
		at = h
		au = b7
		av = b5
		ax = aw + 4
		ay = b6
		az = G
		h = as
		b1 = at
		F = au
		i = av
		aw = ax
		G = ay
		t = az
		goto D
	}
	b8 = h + ak
	*(*int32)(unsafe.Add(a, uint32(bR))) = b8
	b9 = i + al
	*(*int32)(unsafe.Add(a, uint32(bS))) = b9
	ca = b5 + am
	*(*int32)(unsafe.Add(a, uint32(bT))) = ca
	cb = G + an
	*(*int32)(unsafe.Add(a, uint32(bU))) = cb
	cc = b6 + ao
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	cd = bV + 1
	if cd != bQ {
		aj = aj + 64
		ak = b8
		al = b9
		am = ca
		an = cb
		ao = cc
		bV = cd
		goto z
	}
y:
	m.G0 = y + 320
	ce = bP & -64
	cf = l2 - ce
	if cf == 0 {
		goto J
	}
	base.MemoryCopy(m, O, l1+ce, cf)
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	N = q + C
	goto a
g:
	w = bn
	goto h
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto K
	}
	base.MemoryCopy(m, z+w, l1, r)
K:
	L = q + base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cg = l1 + r
	if L == 0 {
		goto L
	}
	du = m.G0
	A = du - 320
	m.G0 = A
	ch = b + 16
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = b + 12
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = b + 8
	dx = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = b + 4
	dy = *(*int32)(unsafe.Add(a, uint32(ck)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = z
	aE = dv
	aF = dw
	aG = dx
	aH = dy
	aI = dz
	cl = 0
M:
	cm = 0
	base.MemoryFill(m, A, cm, int32(320))
	aJ = aD
	j = A + -64
	aK = cm
N:
	if 15 < uint32(aK) {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cn = 8
	co = int32(uint32((aL^base.I32_rotr(aL, int32(16)))&-16711936)>>(uint(cn)%32)) ^ base.I32_rotr(aL, cn)
P:
	*(*int32)(unsafe.Add(a, uint32(j+64))) = co
	cp = 4
	cq = aK + 1
	if cq != 80 {
		aJ = aJ + cp
		j = j + cp
		aK = cq
		goto N
	}
	aM = aF
	aN = aE
	aO = -40
	aP = aG
	aR = A
	aS = aI
	aT = aH
	k = aM
	cr = aN
	H = aO
	l = aP
	aQ = aR
	I = aS
	u = aT
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = H + 40
	if uint32(aU) < 20 {
		goto R
	}
	if 19 < uint32(H) {
		goto S
	}
	ct = (l^u)&k ^ l&u
T:
	if uint32(aU) < 60 {
		goto U
	}
	cu = -899497514
V:
	aV = cu
	aW = ct
d:
	cv = base.I32_rotl(u, int32(30))
	cw = cr + base.I32_rotl(I, int32(5)) + dE + aW + aV
	cx = H + 1
	if cx != 40 {
		aM = l
		aN = k
		aO = cx
		aP = cv
		aR = aQ + 4
		aS = cw
		aT = I
		k = aM
		cr = aN
		H = aO
		l = aP
		aQ = aR
		I = aS
		u = aT
		goto Q
	}
	cy = k + aE
	*(*int32)(unsafe.Add(a, uint32(ch))) = cy
	cz = l + aF
	*(*int32)(unsafe.Add(a, uint32(ci))) = cz
	cA = cv + aG
	*(*int32)(unsafe.Add(a, uint32(cj))) = cA
	cB = I + aH
	*(*int32)(unsafe.Add(a, uint32(ck))) = cB
	cC = cw + aI
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = cl + 1
	if cD != 1 {
		aD = aD + 64
		aE = cy
		aF = cz
		aG = cA
		aH = cB
		aI = cC
		cl = cD
		goto M
	}
	m.G0 = A + 320
L:
	aX = l2 - r
	bl = base.I64_extend_i32_u(aX)
	bm = bl & 63
	if bm == 0 {
		goto W
	}
	cE = base.I32_wrap_i64(bm)
X:
	cF = aX - cE
	cG = int32(uint32(cF) >> 6)
	dF = m.G0
	B = dF - 320
	m.G0 = B
	if cG == 0 {
		goto Y
	}
	cH = b + 16
	dG = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = b + 12
	dH = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = b + 8
	dI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = b + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = cg
	aZ = dG
	a0 = dH
	a1 = dI
	a2 = dJ
	a3 = dK
	cL = 0
Z:
	cM = 0
	base.MemoryFill(m, B, cM, int32(320))
	a4 = aY
	n = B + -64
	a5 = cM
aa:
	if 15 < uint32(a5) {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cN = 8
	cO = int32(uint32((a6^base.I32_rotr(a6, int32(16)))&-16711936)>>(uint(cN)%32)) ^ base.I32_rotr(a6, cN)
ac:
	*(*int32)(unsafe.Add(a, uint32(n+64))) = cO
	cP = 4
	cQ = a5 + 1
	if cQ != 80 {
		a4 = a4 + cP
		n = n + cP
		a5 = cQ
		goto aa
	}
	a7 = a0
	a8 = aZ
	a9 = -40
	ba = a1
	bc = B
	bd = a3
	be = a2
	o = a7
	cR = a8
	J = a9
	p = ba
	bb = bc
	K = bd
	v = be
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	bf = J + 40
	if uint32(bf) < 20 {
		goto ae
	}
	if 19 < uint32(J) {
		goto af
	}
	cT = (p^v)&o ^ p&v
ag:
	if uint32(bf) < 60 {
		goto ah
	}
	cU = -899497514
ai:
	bg = cU
	bh = cT
e:
	cV = base.I32_rotl(v, int32(30))
	cW = cR + base.I32_rotl(K, int32(5)) + dP + bh + bg
	cX = J + 1
	if cX != 40 {
		a7 = p
		a8 = o
		a9 = cX
		ba = cV
		bc = bb + 4
		bd = cW
		be = K
		o = a7
		cR = a8
		J = a9
		p = ba
		bb = bc
		K = bd
		v = be
		goto ad
	}
	cY = o + aZ
	*(*int32)(unsafe.Add(a, uint32(cH))) = cY
	cZ = p + a0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cZ
	c0 = cV + a1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = c0
	c1 = K + a2
	*(*int32)(unsafe.Add(a, uint32(cK))) = c1
	c2 = cW + a3
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = cL + 1
	if c3 != cG {
		aY = aY + 64
		aZ = cY
		a0 = cZ
		a1 = c0
		a2 = c1
		a3 = c2
		cL = c3
		goto Z
	}
Y:
	m.G0 = B + 320
	c4 = cF & -64
	c5 = aX - c4
	if c5 == 0 {
		goto aj
	}
	base.MemoryCopy(m, z, cg+c4, c5)
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	N = L + bl
	goto a
o:
	de = *(*int32)(unsafe.Add(a, uint32(d+32)))
	df = *(*int32)(unsafe.Add(a, uint32(d+52)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.I32_rotl(de^df^dg^dh, int32(1))
	goto p
s:
	bC = f ^ s ^ e
	if uint32(ag) < 40 {
		ah = 1859775393
		ai = bC
		goto b
	}
	bD = bC
	goto t
r:
	ah = 1518500249
	ai = (f^e)&s ^ e
	goto b
u:
	bE = -1894007588
	goto v
w:
	bO = 64
	goto x
B:
	dp = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dq = *(*int32)(unsafe.Add(a, uint32(g+52)))
	dr = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = base.I32_rotl(dp^dq^dr^ds, int32(1))
	goto C
F:
	b2 = i ^ t ^ h
	if uint32(aA) < 40 {
		aB = 1859775393
		aC = b2
		goto c
	}
	b3 = b2
	goto G
E:
	aB = 1518500249
	aC = (i^h)&t ^ h
	goto c
H:
	b4 = -1894007588
	goto I
O:
	dA = *(*int32)(unsafe.Add(a, uint32(j+32)))
	dB = *(*int32)(unsafe.Add(a, uint32(j+52)))
	dC = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	co = base.I32_rotl(dA^dB^dC^dD, int32(1))
	goto P
S:
	cs = l ^ u ^ k
	if uint32(aU) < 40 {
		aV = 1859775393
		aW = cs
		goto d
	}
	ct = cs
	goto T
R:
	aV = 1518500249
	aW = (l^k)&u ^ k
	goto d
U:
	cu = -1894007588
	goto V
W:
	cE = 64
	goto X
ab:
	dL = *(*int32)(unsafe.Add(a, uint32(n+32)))
	dM = *(*int32)(unsafe.Add(a, uint32(n+52)))
	dN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = base.I32_rotl(dL^dM^dN^dO, int32(1))
	goto ac
af:
	cS = p ^ v ^ o
	if uint32(bf) < 40 {
		bg = 1859775393
		bh = cS
		goto e
	}
	cT = cS
	goto ag
ae:
	bg = 1518500249
	bh = (p^o)&v ^ o
	goto e
ah:
	cU = -1894007588
	goto ai
}
func Fn8339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, y, n, o, h, z, e, i, j, k, p, A, q, l, r, B int32
	var c, f, s, t, C, D, g, u, v, w, d int32
	var x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	y = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if y != 0 {
		goto b
	}
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	if 1073741823 < uint32(o) {
		d = n
		goto a
	}
	h = Fn8243(m, l0, o<<2, 8688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+184))) = h
	if h == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = z
b:
	e = -1
	i = *(*int32)(unsafe.Add(a, uint32(b+176)))
	if i < 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+164)))
	k = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if uint32(k) <= uint32(i) {
		goto c
	}
	c = i
	f = j
d:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = c + 1
	s = f + c*28
	t = *(*int32)(unsafe.Add(a, uint32(b+180)))
	if t == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+184)))
	D = *(*int32)(unsafe.Add(a, uint32(C+t<<2+-4)))
	g = f + D*28
	u = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f+u*28+24))) = c
f:
	v = g + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = c
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = c
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s+20))) = x
	*(*int64)(unsafe.Add(a, uint32(s+12))) = x
	d = c
a:
	return d
c:
	if j == 0 {
		goto h
	}
	if 76695844 < uint32(k) {
		d = e
		goto a
	}
	p = Fn8338(m, l0, j, k*56, 8718)
	a = m.M
	if p == 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+172)))
	l = p
	r = A << 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+164))) = l
	*(*int32)(unsafe.Add(a, uint32(b+172))) = r
	B = *(*int32)(unsafe.Add(a, uint32(b+176)))
	c = B
	f = l
	goto d
h:
	q = Fn8243(m, l0, 896, 8723)
	a = m.M
	if q == 0 {
		d = e
		goto a
	}
	l = q
	r = 32
	goto i
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var p, f, a, j, c, w, x, y, z, A, B, C, D, q, r, k int32
	var E, l, F, s, t, n, G, o, H, u, g, h, d, e, v, i int32
	p = l2 - l1
	if p < 1 {
		goto d
	}
	f = 0
	a = l1
	j = p
	c = f
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+w))))
	switch x {
	case 0, 1, 8:
		g = a
		h = f
		goto b
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	}
	d = a + 1
	e = c
a:
	v = l2 - d
	if 0 < v {
		a = d
		j = v
		c = e
		goto e
	}
d:
	i = -1
c:
	return i
k:
	d = u
	e = c + -1
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	return h
g:
	s = -1
	t = 1
	n = a + t
	if l2-n < t {
		i = s
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G == 93 {
		goto l
	}
	d = n
	e = c
	goto a
f:
	q = -1
	r = 1
	k = a + r
	if l2-k < r {
		i = q
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E == 33 {
		goto m
	}
	d = k
	e = c
	goto a
j:
	if 4 <= uint32(j) {
		goto n
	}
	return -2
i:
	if 3 <= uint32(j) {
		goto o
	}
	return -2
h:
	if j == 1 {
		return -2
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if z != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 2
	e = c
	goto a
o:
	A = *(*int32)(unsafe.Add(b, uint32(l0+356)))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if B != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 3
	e = c
	goto a
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0+360)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if D != 0 {
		g = a
		h = f
		goto b
	}
	d = a + 4
	e = c
	goto a
m:
	l = a + 2
	if l2-l < 1 {
		i = q
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 91 {
		d = l
		e = c
		goto a
	}
	d = a + 3
	e = c + 1
	goto a
l:
	o = a + 2
	if l2-o < 1 {
		i = s
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if H != 62 {
		d = o
		e = c
		goto a
	}
	u = a + 3
	if c != 0 {
		goto k
	}
	g = u
	h = 42
	goto b
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, d, I, J, am, K, an, l, n, o, i, p, L, N, t, u int32
	var ao, v, O, ap, j, P, k, f, e, h, Q, w, x, aq, y, R int32
	var ar, as, S, q, T, at, g, z, U, A, V, au, W, B, C, av int32
	var aw, ax, ay, az, D, X, Y, Z, aA, b, aa, aB, aC, aD, r, aE int32
	var ab, aF, ac, aG, c, aH, ad, ae, af, aI, aJ, aK, s, aL, ag int32
	var E, ah, F, ai, aM, G, aj, H, ak, aN int64
	_ = aH
	al = m.G0
	d = al - 16
	m.G0 = d
	I = l3 << 2
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = am << 3
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = l2
	n = an
	o = I
	i = J
	p = K
e:
	if n == 0 {
		goto a
	}
	if p == 0 {
		goto a
	}
	if o == 0 {
		goto a
	}
	L = p + -8
	N = o + -4
	t = i + 8
	u = n + -1
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	v = l + 4
	if ao != 0 {
		l = v
		n = u
		o = N
		i = t
		p = L
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		l = v
		n = u
		o = N
		i = t
		p = L
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = Fn12723(m, 32)
	a = m.M
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	P = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	k = u
	f = t
	e = P
	h = v
	Q = j
b:
	if k == 0 {
		goto c
	}
	if f == J+K {
		goto c
	}
	if h == l2+I {
		goto c
	}
	w = f + 8
	x = k + -1
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	y = h + 4
	if aq != 0 {
		k = x
		f = w
		h = y
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		k = x
		f = w
		h = y
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != as {
		D = Q
		goto f
	}
	S = 4
	q = d + S
	T = 1
	at = m.G0
	g = at - 16
	m.G0 = g
	z = T + e
	if uint32(T) <= uint32(z) {
		goto h
	}
	U = 0
	Fn8633(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 16
	return
c:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = m.G0
	c = aG - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19764915
	aH = base.B2i32(e == 1)
	if e == 1 {
		goto i
	}
	ad = 9
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	if e == 1 {
		goto k
	}
	ae = 19764892
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if af == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = af
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aI
	G = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = G | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G | base.I64_extend_i32_u(c+88)
	Fn8591(m, c+28, 17040216, c+40)
	a = m.M
	H = G
n:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = H | base.I64_extend_i32_u(c+20)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = H | base.I64_extend_i32_u(c+12)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(c+88)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(ak)%64) | base.I64_extend_i32_u(c+28)
	Fn8591(m, c+76, 17053045, c+40)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aJ == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12725(m, aK)
	a = m.M
o:
	Fn11451(m, c+76, ac, e)
	a = m.M
	s = Fn12722(m, 12)
	a = m.M
	if s != 0 {
		goto p
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Z = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764915
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19764892
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aa == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	E = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E | base.I64_extend_i32_u(b+88)
	Fn8591(m, b+28, 17040216, b+40)
	a = m.M
	F = E
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F | base.I64_extend_i32_u(b+12)
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(ai)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(ai)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+76, 17053045, b+40)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12725(m, aD)
	a = m.M
s:
	Fn11451(m, b+76, 4, Z)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r != 0 {
		goto t
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = D + e<<3
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(X))) = R
	Y = e + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	k = x
	f = w
	e = Y
	h = y
	Q = D
	goto b
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = az
	goto f
h:
	A = 4
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = V << 1
	if uint32(z) < uint32(W) {
		goto v
	}
	B = z
w:
	if uint32(B) < uint32(A) {
		goto x
	}
	C = B
y:
	Fn11412(m, g+A, V, au, C, S, 8)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av != 1 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	B = W
	goto w
x:
	C = A
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ay
	m.G0 = g + 16
	goto u
q:
	ah = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah | base.I64_extend_i32_u(l1)
	Fn8591(m, b+28, 17040219, b+40)
	a = m.M
	F = ah
	goto r
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	aM = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(r))) = aM
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	m.G0 = b + 96
	goto d
A:
	if aF == 0 {
		goto d
	}
	Fn12726(m, ac)
	a = m.M
	goto d
i:
	ad = 8
	goto j
k:
	ae = 19764884
	goto l
m:
	aj = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj | base.I64_extend_i32_u(l1)
	Fn8591(m, c+28, 17040219, c+40)
	a = m.M
	H = aj
	goto n
p:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aL
	aN = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(s))) = aN
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	m.G0 = c + 96
	goto A
}
func Fn8688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, o, N, O, P, Q, i, p, u, R, v, w, x, y, z int32
	var A, S, q, r, B, C, D, T, U, c, E, V, W, j, k, l int32
	var X, Y, F, G, Z, aa, ab, h, e, f, ac, ad, H, n, I, J int32
	var ae, af, ag, g, K, s, ah, ai, aj, t, ak, d, al int32
	_, _ = R, ah
	L = m.G0
	b = L - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o <= -1 {
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = o + 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O == N {
		goto g
	}
	P = 0
	Q = m.G0
	i = Q - 16
	m.G0 = i
	p = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if p == 1 {
		goto h
	}
	u = p
i:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(u)
	if p != 1 {
		goto b
	}
	R = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(v)
	if v == w {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == x {
		goto k
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = z
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(z)
	q = x
l:
	r = *(*int32)(unsafe.Add(a, uint32(A+q)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	D = q + 4
	if y<<2 != D {
		q = D
		goto l
	}
	if S == 0 {
		goto b
	}
	Fn12725(m, A)
	a = m.M
b:
	m.G0 = i + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8609(m, b+8, 19592516, l1, l2, b+4, 1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
o:
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn8599(m, b+8, V, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 1 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[120]))
	if X < Y {
		goto q
	}
	Fn8601(m, c)
	a = m.M
	h = l
	e = j
	f = k
a:
	if h != 1 {
		goto r
	}
	if f != 0 {
		goto s
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	H = ad + 88
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	if n == ac {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	s = 0
e:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ai + -1
	m.G0 = b + 48
	return s
n:
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759420
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G0
	t = aj - 16
	m.G0 = t
	if o != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = P
	goto i
k:
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(T)
	goto b
j:
	Fn10203(m, i+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = c
	s = K
	goto e
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = ab
	e = Z
	f = aa
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		h = l
		e = j
		f = k
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		h = l
		e = j
		f = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	h = l
	e = j
	f = k
	goto a
r:
	ag = m.G0
	g = ag - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8567(m, f, ae, af)
	a = m.M
	s = 0
	goto e
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, c, I, J, r, K, L, f, s, t, N, O, P, Q, u int32
	var R, S, g, T, U, v, j, V, W, X, Y, h, w, x, Z, aa int32
	var ab, ac, k, y, ad, z, d, ae, i, l, A, n, e, af, b, ag int32
	var ah, o, ai, B, C, p, aj, ak, D, E, F int32
	var al, am, an, ao, ap, aq, ar, as, at, au, q, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE int64
	_ = G
	G = 0
	H = m.G0
	c = H - 96
	m.G0 = c
	al = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = al
	I = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if I == 2 {
		u = 20507956
		goto f
	}
	J = 20507952
	r = c + 48
	K = 0
	L = m.G0
	f = L - 32
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = K
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	am = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if O != 2 {
		goto g
	}
	Fn4273(m, t)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = s
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if Q == P {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 32
	u = 20507956
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	g = Fn2167(m, R, S)
	a = m.M
	if g != 0 {
		goto h
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	v = U + 88
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if j == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, _consts[128]))
	if W == 2 {
		goto j
	}
	X = 0
	Y = m.G0
	h = Y - 16
	m.G0 = h
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = X
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 95
	Z = *(*int32)(unsafe.Add(a, _consts[128]))
	if Z != 2 {
		goto k
	}
	Fn4273(m, x)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = w
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ab == aa {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = h + 16
j:
	ac = *(*int32)(unsafe.Add(a, _consts[129]))
	if V == ac {
		goto l
	}
	k = c + 16
	y = 0
	ad = m.G0
	z = 48
	d = ad - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ae)
	Fn11411(m, d+36, d+47)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aq
	m.G0 = d + z
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = c + 16
	ar = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
a:
	m.G0 = c + 96
	return
g:
	Fn8670(m, J, f+8)
	a = m.M
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if g == 20198636 {
		goto n
	}
	e = c + 48
	af = m.G0
	b = af - 80
	m.G0 = b
	Fn9706(m, b+8, g)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if av != 1 {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	p = 1
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.G0 = b + 80
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aj == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	D = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	goto d
i:
	i = c + 16
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, h+4)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	goto m
s:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8600(m, 20089860, 55, b+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if !(4294967295 < uint64(q)) {
		*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(q)
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 64
	ag = Fn8815(m, b+8, 19642000, 38)
	a = m.M
	if ag != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	o = Fn12722(m, 12)
	a = m.M
	if o == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	C = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(B)
	p = C
	goto e
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	D = 0
	goto q
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var T, b, k, v, w, x, y, z, A, B, U, V, C, l, D, E int32
	var F, G, H, W, n, e, I, X, J, Y, o, K, Z, f, d, aa int32
	var g, L, ab, c, p, N, O, ac, P, Q, q, r, ad, ae, af, ag int32
	var ah, h, ai, s int32
	var R, t, i, S, u, j int64
	T = m.G0
	b = T - 48
	m.G0 = b
	R = l2 >> 63
	t = l2 ^ R - R
	if uint64(t) < 10000 {
		l = 20
		j = t
		goto c
	}
	k = 20
	i = t
d:
	v = b + 8 + k
	w = -4
	S = 10000
	u = base.I64_div_u_s(i, S)
	x = base.I32_wrap_i64(i - u*S)
	y = 65535
	z = 100
	A = base.I32_div_u_s(x&y, z)
	B = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(U)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((x-A*z)&y<<(uint(B)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(V)
	C = k + w
	if 99999999 < uint64(i) {
		k = C
		i = u
		goto d
	}
	l = C
	j = u
c:
	if 99 < uint64(j) {
		goto e
	}
	n = l
	e = base.I32_wrap_i64(j)
f:
	if uint32(e) < 10 {
		goto g
	}
	I = n + -2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+I))) = uint16(X)
	o = I
h:
	if -1 < l2 {
		f = o
		goto i
	}
	K = o + -1
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+K))) = uint8(Z)
	f = K
i:
	d = 20 - f
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(aa-g) {
		goto j
	}
	L = 1
	ab = m.G0
	c = ab - 16
	m.G0 = c
	p = d + g
	if uint32(d) <= uint32(p) {
		goto k
	}
	N = 0
	Fn8633(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = l + -2
	E = base.I32_wrap_i64(j)
	F = 65535
	G = 100
	H = base.I32_div_u_s(E&F, G)
	W = int32(*(*uint16)(unsafe.Add(a, uint32((E-H*G)&F<<1)+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+D))) = uint16(W)
	n = D
	e = H
	goto f
g:
	J = n + -1
	Y = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+J))) = uint8(Y)
	o = J
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = b + 48
	return
b:
	if d == 0 {
		s = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ai+h, b+8+f, d)
	s = h
	goto a
j:
	if f == 20 {
		s = g
		goto a
	}
	h = g
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = ah
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = 8
	Q = O << 1
	if uint32(p) < uint32(Q) {
		goto m
	}
	q = p
n:
	if uint32(q) < uint32(P) {
		goto o
	}
	r = q
p:
	Fn8635(m, c+4, O, ac, r, L, L)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad != 1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ae, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = Q
	goto n
o:
	r = P
	goto p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	m.G0 = c + 16
	goto l
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var T, b, k, v, w, x, y, z, A, B, U, V, C, l, D, E int32
	var F, G, H, W, n, e, I, X, J, Y, o, K, Z, f, d, aa int32
	var g, L, ab, c, p, N, O, ac, P, Q, q, r, ad, ae, af, ag int32
	var ah, h, ai, s int32
	var R, t, i, S, u, j int64
	T = m.G0
	b = T - 48
	m.G0 = b
	R = l2 >> 63
	t = l2 ^ R - R
	if uint64(t) < 10000 {
		l = 20
		j = t
		goto c
	}
	k = 20
	i = t
d:
	v = b + 8 + k
	w = -4
	S = 10000
	u = base.I64_div_u_s(i, S)
	x = base.I32_wrap_i64(i - u*S)
	y = 65535
	z = 100
	A = base.I32_div_u_s(x&y, z)
	B = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(U)
	V = int32(*(*uint16)(unsafe.Add(a, uint32((x-A*z)&y<<(uint(B)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(V)
	C = k + w
	if 99999999 < uint64(i) {
		k = C
		i = u
		goto d
	}
	l = C
	j = u
c:
	if 99 < uint64(j) {
		goto e
	}
	n = l
	e = base.I32_wrap_i64(j)
f:
	if uint32(e) < 10 {
		goto g
	}
	I = n + -2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+I))) = uint16(X)
	o = I
h:
	if -1 < l2 {
		f = o
		goto i
	}
	K = o + -1
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+K))) = uint8(Z)
	f = K
i:
	d = 20 - f
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) <= uint32(aa-g) {
		goto j
	}
	L = 1
	ab = m.G0
	c = ab - 16
	m.G0 = c
	p = d + g
	if uint32(d) <= uint32(p) {
		goto k
	}
	N = 0
	Fn8633(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = l + -2
	E = base.I32_wrap_i64(j)
	F = 65535
	G = 100
	H = base.I32_div_u_s(E&F, G)
	W = int32(*(*uint16)(unsafe.Add(a, uint32((E-H*G)&F<<1)+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+D))) = uint16(W)
	n = D
	e = H
	goto f
g:
	J = n + -1
	Y = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+J))) = uint8(Y)
	o = J
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = b + 48
	return
b:
	if d == 0 {
		s = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, ai+h, b+8+f, d)
	s = h
	goto a
j:
	if f == 20 {
		s = g
		goto a
	}
	h = g
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = ah
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = 8
	Q = O << 1
	if uint32(p) < uint32(Q) {
		goto m
	}
	q = p
n:
	if uint32(q) < uint32(P) {
		goto o
	}
	r = q
p:
	Fn8635(m, c+4, O, ac, r, L, L)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad != 1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ae, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = Q
	goto n
o:
	r = P
	goto p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	m.G0 = c + 16
	goto l
}
func Fn9354(m *base.Module, l0 int32) {
	a := m.M
	var t, j, u, k, Z, v, w, aa, ab, ac, x, ad, ae, l, af, ag int32
	var ah, ai, g, n, y, aj, z, A, B, C, D, E, ak, o, p, F int32
	var G, H, al, am, an, ao, q, I, J, K, c, ap, h, aq, ar, L int32
	var N, O, as, i, at, au, P, Q, b, R, f, S, T, av, d, U int32
	var aw, e, ax, r, s, V, W, X, Y, ay, az int32
	_, _ = aj, ay
	t = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == 0 {
		goto h
	}
	u = -4
	k = l0 + u
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	v = Z & u
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = j + 4
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa&3 | v
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	x = ac + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + -1
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae & 1
h:
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	if l <= -1 {
		goto i
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = l + 1
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ag == af {
		goto j
	}
	ah = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if n == 1 {
		goto k
	}
	y = n
l:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(y)
	if n != 1 {
		goto b
	}
	aj = 0
	z = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(z)
	if z == A {
		goto m
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if C == B {
		goto n
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	ak = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = D
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(D)
	o = B
o:
	p = *(*int32)(unsafe.Add(a, uint32(E+o)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	H = o + 4
	if C<<2 != H {
		o = H
		goto o
	}
	if ak == 0 {
		goto b
	}
	Fn12725(m, E)
	a = m.M
b:
	m.G0 = g + 16
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if am != -1 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		Fn12726(m, ao)
		a = m.M
	}
a:
	b = *(*int32)(unsafe.Add(a, _consts[131]))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto r
	}
	if b == 20217688 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		s = S
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		s = T
		goto c
	}
	av = m.G0
	d = av - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = az + -1
	return
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G0
	r = ax - 16
	m.G0 = r
	if l != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, r+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = ah
	goto l
n:
	al = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(al)
	goto b
m:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q = l0 + 36
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if J == 0 {
		goto u
	}
	K = J
	c = I + 44
v:
	Fn9357(m, c+-44)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == -1 {
		goto w
	}
	Fn9358(m, c)
	a = m.M
w:
	h = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	if aq < ar {
		goto x
	}
	Fn8601(m, h)
	a = m.M
d:
	O = K + -1
	if O != 0 {
		K = O
		c = c + 56
		goto v
	}
u:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as == 0 {
		goto y
	}
	Fn12725(m, I)
	a = m.M
y:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	if at < au {
		goto z
	}
	Fn8601(m, i)
	a = m.M
	goto a
x:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if U != 0 {
		s = U
		goto c
	}
	aw = m.G0
	e = aw - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, j, d, k, z, A, l, B, C, D, i, n, o int32
	var p, e, E, F, G, g, H, I, q, r, s, J, h, K, L, t int32
	var u, c, v, N, f int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af int64
	w = m.G0
	b = w - 96
	m.G0 = b
	O = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	x = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if x == 3 {
		l = 20514720
		goto d
	}
	y = m.G0
	j = 16
	d = y - j
	m.G0 = d
	k = 19619716
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b+56, 20514680, 4751, 19580056, 11, d+4)
	a = m.M
	m.G0 = d + j
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = A
d:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn8599(m, b+56, 20217688, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C != 1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9357(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == -1 {
		goto c
	}
	i = b + 44
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o == 0 {
		goto g
	}
	p = o
	e = n
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	switch E {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	s = p + -1
	if s != 0 {
		p = s
		e = e + 16
		goto h
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto c
	}
	Fn12725(m, n)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[120]))
	if K < L {
		goto k
	}
	Fn8601(m, h)
	a = m.M
b:
	m.G0 = b + 96
	return
e:
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(f))) = 19580056
	Fn11408(m, b+64)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	if H < I {
		goto l
	}
	Fn8601(m, g)
	a = m.M
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Fn12725(m, G)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, f, K, b, L, N, j, g, O, c, k, v, w, P, x, y int32
	var l, n, Q, R, S, T, U, o, V, W, X, Y, Z, p, h, aa int32
	var d, q, z, A, ab, B, C, r, s, ac, ad, ae, af, ag, t, ah int32
	var ai, aj, ak, D, u, al, e, E, am, F, an, G, H, I, ao, ap int32
	var aq, ar, i int32
	J = m.G0
	f = J - 16
	m.G0 = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != j {
		o = j
		goto b
	}
	g = 1
	O = m.G0
	c = O - 16
	m.G0 = c
	k = g + j
	if uint32(g) <= uint32(k) {
		goto g
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = m.G0
	i = ar - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(i+15)
	Fn8594(m, 16780778, i, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(X)
	Fn9023(m, l0, b, l2, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != -1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z != p {
		t = p
		goto d
	}
	h = 1
	aa = m.G0
	d = aa - 16
	m.G0 = d
	q = h + p
	if uint32(h) <= uint32(q) {
		goto i
	}
	z = 0
	Fn8633(m, z, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = 44
	*(*uint8)(unsafe.Add(a, uint32(V+o))) = uint8(W)
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = U
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = 8
	y = w << 1
	if uint32(k) < uint32(y) {
		goto k
	}
	l = k
l:
	if uint32(l) < uint32(x) {
		goto m
	}
	n = l
n:
	Fn8635(m, c+4, w, P, n, g, g)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 1 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = y
	goto l
m:
	n = x
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	m.G0 = c + 16
	goto j
c:
	m.G0 = f + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 58
	*(*uint8)(unsafe.Add(a, uint32(ah+t))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+180))
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(al)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	am = Fn8694(m, D, u, f+12)
	a = m.M
	F = am & 255
	if F != 39 {
		G = F
		goto q
	}
	an = Fn8695(m, D, u)
	a = m.M
	G = an & 255
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn9011(m, l0, G, ao, b, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aq + 1
	goto c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = ag
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 8
	C = A << 1
	if uint32(q) < uint32(C) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(B) {
		goto u
	}
	s = r
v:
	Fn8635(m, d+4, A, ab, s, h, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != 1 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = C
	goto t
u:
	s = B
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	m.G0 = d + 16
	goto r
}
func Fn9711(m *base.Module, l0 int32) {
	a := m.M
	var ab, b, w, n, x, o, ac, y, z, ad, ae, af, A, ag, ah, p int32
	var ai, aj, ak, al, j, q, B, am, C, D, E, F, G, H, an, r int32
	var s, I, J, K, ao, e, L, ap, f, N, aq, O, ar, P, Q, as int32
	var R, k, at, au, av, l, t, aw, ax, d, S, i, T, U, ay, g int32
	var V, az, h, aA, u, aB, c, v, W, X, Y, Z, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aa int64
	_, _, _ = am, ar, aC
	ab = m.G0
	b = ab - 80
	m.G0 = b
	w = l0 + -8
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		goto h
	}
	x = -4
	o = l0 + x
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	y = ac & x
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	z = n + 4
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ad&3 | y
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	A = af + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + -1
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah & 1
h:
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	if p <= -1 {
		goto i
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = p + 1
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if aj == ai {
		goto j
	}
	ak = 0
	al = m.G0
	j = al - 16
	m.G0 = j
	q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if q == 1 {
		goto k
	}
	B = q
l:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(B)
	if q != 1 {
		goto a
	}
	am = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(C)
	if C == D {
		goto m
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	if F == E {
		goto n
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	an = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = G
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(G)
	r = E
o:
	s = *(*int32)(unsafe.Add(a, uint32(H+r)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
c:
	K = r + 4
	if F<<2 != K {
		r = K
		goto o
	}
	if an == 0 {
		goto a
	}
	Fn12725(m, H)
	a = m.M
a:
	m.G0 = j + 16
j:
	e = b + 8
	L = 0
	ap = m.G0
	f = ap - 48
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	if N == L {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	t = L
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	m.G0 = f + 48
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 1 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto s
	}
	if d == 20217688 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T != 0 {
		v = T
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if U != 0 {
		v = U
		goto b
	}
	ay = m.G0
	g = ay - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = aD + -1
	m.G0 = b + 80
	return
s:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aB = m.G0
	c = aB - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aa)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aa)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G0
	u = aA - 16
	m.G0 = u
	if p != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, u+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = ak
	goto l
n:
	ao = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(ao)
	goto a
m:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = *(*int32)(unsafe.Add(a, _consts[133]))
	if aq != 0 {
		goto g
	}
	O = Fn882(m, 16987679, 1)
	a = m.M
	if O == 0 {
		goto g
	}
	ar = 0
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	if P != 0 {
		goto v
	}
	Q = O
w:
	*(*int32)(unsafe.Add(a, _consts[133])) = Q
g:
	as = 0
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	if R == as {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	t = 0
	goto d
v:
	Q = P
	goto w
x:
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, _consts[128]))
	if au == 2 {
		goto z
	}
	Fn8564(m, f+47)
	a = m.M
z:
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	if at == av {
		goto A
	}
	Fn8565(m, f+8, k)
	a = m.M
B:
	l = f + 8
	aE = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aH
	t = 1
	goto d
A:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8566(m, f+8)
	a = m.M
	goto B
t:
	V = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if V != 0 {
		v = V
		goto b
	}
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16780778, h+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, f, j, k, s, t, u, d, v, e, g, h, c, l int32
	var n, i, o, w, p int32
	var x, y, z int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10425(m, b+8, r, l2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 48
	return
d:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j == 0 {
		goto f
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if t < u {
		goto g
	}
	Fn8594(m, 19765812, 145, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	p = w
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto i
	}
	g = 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
j:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto e
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, v, d)
	g = e
	goto b
}
func Fn10371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, e, o, p, d, q, r, s, c, f, g, t int32
	var u, v, h, i, j, k, l int64
	_ = t
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if p&4 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, 20216096)
	a = m.M
a:
	if l2 != 0 {
		goto b
	}
	Fn10396(m, b, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != -1 {
		goto e
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	u = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 48
	return
b:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	t = 0
	h = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	i = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	k = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	l = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
e:
	Fn9637(m, b)
	a = m.M
	goto b
d:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto c
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, w, x, R, d, S, o, g, p, y, q, r, h, s, T int32
	var z, t, u, A, U, B, C, V, W, i, X, Y, v, Z, aa, D int32
	var j, ab, ac, ad, ae, e, E, F, af, ag, ah, ai, k, G, aj, H int32
	var c, ak, f, l, I, J, K, n int32
	var L, N, O, P, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	Q = m.G0
	b = Q - 128
	m.G0 = b
	w = b + 8
	x = 19576036
	R = m.G0
	d = R - 48
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	p = Fn2567(m, g)
	a = m.M
	if p == 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	y = g << 2
	q = y
	r = p + 16
	h = 0
	s = o
g:
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	B = h
i:
	if g != B {
		goto j
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	if S == C {
		goto k
	}
	Fn12725(m, o)
	a = m.M
k:
	m.G0 = d + 48
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != 1 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = O
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = N
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
a:
	m.G0 = b + 128
	return
j:
	Fn8840(m, d, d+4, 19579554, 223, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	if u == o+y {
		B = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	Fn8859(m, d+8)
	a = m.M
	Fn8594(m, 19579444, 221, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	z = 4
	t = h + 1
	u = s + z
	A = q + -4
	if A != 0 {
		q = A
		r = r + z
		h = t
		s = u
		goto g
	}
	goto m
n:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Fn860(m, Y, l1, i, X)
	a = m.M
	if v != 0 {
		goto b
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	D = aa + 88
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	if j == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[128]))
	if ac == 2 {
		goto p
	}
	ad = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ad
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	if af != 2 {
		goto q
	}
	Fn4273(m, F)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = E
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ah == ag {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
p:
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ab == ai {
		goto n
	}
	k = b + 88
	G = 0
	aj = m.G0
	H = 48
	c = aj - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ak)
	Fn11411(m, c+36, c+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	m.G0 = c + H
b:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	if v != 0 {
		goto r
	}
	n = b + 88
	at = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10417(m, l0, b+8, l2)
	a = m.M
	goto a
o:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, e+4)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
}
func Fn10414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, g, x, y, h, n, o, i, z, e, p, f, q, j int32
	var k, l, r, A, B, s, t, C, D, u, E, c, F, G, d, H int32
	var I, J, K, L, N, O, P, Q int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != x {
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = -1
		E = m.G0
		c = E - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590536
		F = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(F)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19590576
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn11145(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		if y == -1 {
			*(*int32)(unsafe.Add(a, uint32(l1)+48)) = -1
			G = m.G0
			d = G - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19590479
			H = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(H)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19590520
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn11145(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = 0
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
			n = 44
			o = Fn1785(m, g, l1+n, b+40, b+n, h)
			a = m.M
			if o != 0 {
				i = -1
				z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
				*(*int32)(unsafe.Add(a, uint32(l1)+52)) = z + i
				e = *(*int32)(unsafe.Add(a, uint32(b)+40))
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < p {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+44))
				q = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < q {
					j = f
					k = i
					l = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
					j = f
					k = i
					l = e
				}
			} else {
				j = g
				k = -2
				l = 0
			}
			I = *(*int64)(unsafe.Add(a, uint32(l1)+4))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
			r = *(*int32)(unsafe.Add(a, uint32(l1)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = k
			*(*int64)(unsafe.Add(a, uint32(b))) = I
			J = *(*int64)(unsafe.Add(a, uint32(l1)+12))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
			K = *(*int64)(unsafe.Add(a, uint32(l1)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
			L = *(*int64)(unsafe.Add(a, uint32(l1)+28))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
			A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
			if r == -2 {
				u = -2
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(b)+32))
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
				N = *(*int64)(unsafe.Add(a, uint32(b)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+36)) = N
				O = *(*int64)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(l0)+28)) = O
				P = *(*int64)(unsafe.Add(a, uint32(b)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+20)) = P
				Q = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
				s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int32)(unsafe.Add(a, uint32(l1)+56)) = s + 1
				t = 0
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
				D = base.B2i32(o == t) & base.B2i32(C != t)
				*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(D)
				u = r
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
			m.G0 = b + 48
			return
		}
	}
}
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, g, c, e, h, i, j, x, y, k, l, n, o int32
	var p, f, q, z, d, A, r, s int32
	var B, C, D, t int64
	u = m.G0
	b = u - 80
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if v == 0 {
		goto a
	}
	Fn10343(m, b, l2, l3, 0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != -1 {
		goto d
	}
	g = l1 + 64
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != -2 {
		goto e
	}
	Fn9641(m, b+40, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == -1 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	m.G0 = b + 80
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(f) < uint32(q) {
		goto h
	}
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto b
d:
	Fn9637(m, b)
	a = m.M
	goto a
f:
	l = Fn10597(m, g, i, h)
	a = m.M
	if l != 0 {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn10597(m, g, c, y)
	a = m.M
	if k != 0 {
		p = k
		goto c
	}
	if e < 1 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + f<<2
	if e == -2 {
		goto g
	}
	if e < 1 {
		goto b
	}
	Fn12726(m, c)
	a = m.M
	goto b
	goto b
}
func Fn10438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, v, w, x, o, al, am, H, b, j, an, c, I, ao, ap int32
	var y, p, aq, ar, J, d, k, as, e, K, at, au, z, q, av, aw int32
	var L, f, l, ax, g, N, ay, az, A, r, aA, aB, O, h, n, aC int32
	var i, P, aD, aE, Q, R, B, C, S, T, s, aF, U, aG, V, aH int32
	var D, aI, aJ, aK, E, W, X, Y int32
	var Z, aa, ab, aL, aM, aN, aO, aP, ac, ad, ae, aQ, aR, t, af, ag int64
	var ah, aS, aT, aU, aV, aW, ai, aj, ak, aX, aY, u int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F&G != 0 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if v == w {
		goto h
	}
	s = base.B2i32(uint32(w) < uint32(v)) - base.B2i32(uint32(v) < uint32(w))
e:
	if s != 0 {
		Y = s
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	U = 60
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	V = 3600
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	D = aF*U + aG*V + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	E = aI*U + aJ*V + aK
	if D == E {
		goto i
	}
	return base.B2i32(uint32(E) < uint32(D)) - base.B2i32(uint32(D) < uint32(E))
f:
	return Y
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if B == C {
		goto j
	}
	s = base.B2i32(uint32(C) < uint32(B)) - base.B2i32(uint32(B) < uint32(C))
	goto e
g:
	if G == 0 {
		goto k
	}
	x = l0 + 16
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	al = base.I32_rem_u_s(o, int32(100))
	if al == 0 {
		goto l
	}
	H = o & 3
m:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	j = base.B2i32(H == 0)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	switch an + -1 {
	case 0:
		c = b
		goto a
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	default:
	}
	c = j + b + 334
a:
	Z = base.I64_extend_i32_u(o)
	if o != 0 {
		goto x
	}
	ab = 0
y:
	aL = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	t = (Z*365+base.I64_extend_i32_u(c+-1)&65535+ab)*86400 + -62167219200 - aL + aM*3600 + aN*60 + aO
z:
	if F == 0 {
		goto A
	}
	z = l1 + 16
	q = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	av = base.I32_rem_u_s(q, int32(100))
	if av == 0 {
		goto B
	}
	L = q & 3
C:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	l = base.B2i32(L == 0)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	switch ax + -1 {
	case 0:
		g = f
		goto b
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	default:
	}
	g = l + f + 334
b:
	af = base.I64_extend_i32_u(q)
	if q != 0 {
		goto N
	}
	ah = 0
O:
	aS = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	u = (af*365+base.I64_extend_i32_u(g+-1)&65535+ah)*86400 + -62167219200 - aS + aT*3600 + aU*60 + aV
P:
	if t == u {
		goto Q
	}
	return base.B2i32(u < t) - base.B2i32(t < u)
k:
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = l0 + 16
	p = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aq = base.I32_rem_u_s(p, int32(100))
	if aq == 0 {
		goto R
	}
	J = p & 3
S:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	k = base.B2i32(J == 0)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	switch as + -1 {
	case 0:
		e = d
		goto c
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	default:
	}
	e = k + d + 334
c:
	ac = base.I64_extend_i32_u(p)
	if p != 0 {
		goto ad
	}
	ae = 0
ae:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	t = aP*3600 + ((ac*365+base.I64_extend_i32_u(e+-1)&65535+ae)*86400 + -62167219200) + aQ*60 + aR
	goto z
l:
	am = base.I32_rem_u_s(o, int32(400))
	H = am
	goto m
w:
	c = j + b + 304
	goto a
v:
	c = j + b + 273
	goto a
u:
	c = j + b + 243
	goto a
t:
	c = j + b + 212
	goto a
s:
	c = j + b + 181
	goto a
r:
	c = j + b + 151
	goto a
q:
	c = j + b + 120
	goto a
p:
	c = j + b + 90
	goto a
o:
	c = j + b + 59
	goto a
n:
	c = b + 31
	goto a
x:
	aa = Z + -1
	I = base.I32_wrap_i64(aa) & 65535
	ao = base.I32_div_u_s(I, int32(100))
	ap = base.I32_div_u_s(I, int32(400))
	ab = int64(uint64(aa)>>2) - base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(ap) + 1
	goto y
R:
	ar = base.I32_rem_u_s(p, int32(400))
	J = ar
	goto S
ac:
	e = k + d + 304
	goto c
ab:
	e = k + d + 273
	goto c
aa:
	e = k + d + 243
	goto c
Z:
	e = k + d + 212
	goto c
Y:
	e = k + d + 181
	goto c
X:
	e = k + d + 151
	goto c
W:
	e = k + d + 120
	goto c
V:
	e = k + d + 90
	goto c
U:
	e = k + d + 59
	goto c
T:
	e = d + 31
	goto c
ad:
	ad = ac + -1
	K = base.I32_wrap_i64(ad) & 65535
	at = base.I32_div_u_s(K, int32(100))
	au = base.I32_div_u_s(K, int32(400))
	ae = int64(uint64(ad)>>2) - base.I64_extend_i32_u(at) + base.I64_extend_i32_u(au) + 1
	goto ae
A:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	A = l1 + 16
	r = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aA = base.I32_rem_u_s(r, int32(100))
	if aA == 0 {
		goto af
	}
	O = r & 3
ag:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	n = base.B2i32(O == 0)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	switch aC + -1 {
	case 0:
		i = h
		goto d
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	case 8:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	default:
	}
	i = n + h + 334
d:
	ai = base.I64_extend_i32_u(r)
	if r != 0 {
		goto ar
	}
	ak = 0
as:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	u = aW*3600 + ((ai*365+base.I64_extend_i32_u(i+-1)&65535+ak)*86400 + -62167219200) + aX*60 + aY
	goto P
B:
	aw = base.I32_rem_u_s(q, int32(400))
	L = aw
	goto C
M:
	g = l + f + 304
	goto b
L:
	g = l + f + 273
	goto b
K:
	g = l + f + 243
	goto b
J:
	g = l + f + 212
	goto b
I:
	g = l + f + 181
	goto b
H:
	g = l + f + 151
	goto b
G:
	g = l + f + 120
	goto b
F:
	g = l + f + 90
	goto b
E:
	g = l + f + 59
	goto b
D:
	g = f + 31
	goto b
N:
	ag = af + -1
	N = base.I32_wrap_i64(ag) & 65535
	ay = base.I32_div_u_s(N, int32(100))
	az = base.I32_div_u_s(N, int32(400))
	ah = int64(uint64(ag)>>2) - base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(az) + 1
	goto O
af:
	aB = base.I32_rem_u_s(r, int32(400))
	O = aB
	goto ag
aq:
	i = n + h + 304
	goto d
ap:
	i = n + h + 273
	goto d
ao:
	i = n + h + 243
	goto d
an:
	i = n + h + 212
	goto d
am:
	i = n + h + 181
	goto d
al:
	i = n + h + 151
	goto d
ak:
	i = n + h + 120
	goto d
aj:
	i = n + h + 90
	goto d
ai:
	i = n + h + 59
	goto d
ah:
	i = h + 31
	goto d
ar:
	aj = ai + -1
	P = base.I32_wrap_i64(aj) & 65535
	aD = base.I32_div_u_s(P, int32(100))
	aE = base.I32_div_u_s(P, int32(400))
	ak = int64(uint64(aj)>>2) - base.I64_extend_i32_u(aD) + base.I64_extend_i32_u(aE) + 1
	goto as
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
	goto f
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	s = base.B2i32(uint32(T) < uint32(S)) - base.B2i32(uint32(S) < uint32(T))
	goto e
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
}
func Fn10527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, j, u, v, H, I, J, d, K, f, k, l, c, w int32
	var x, L, N, g, O, h, i, n, y, e, z, P, o, p, q, r int32
	var A, s, B, C, t, D, Q, E int32
	var R, S, T, U int64
	var V float64
	F = m.G0
	b = F - 96
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10595(m, b+8, G, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == -1 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	R = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
b:
	m.G0 = b + 96
	return
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if u == 0 {
		goto j
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	if I < J {
		goto k
	}
	Fn8594(m, 19765812, 145, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		E = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Q
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto b
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto m
	}
	k = 1
c:
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto h
	}
	c = b + 80
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w < 0 {
		goto n
	}
	x = 3
o:
	switch x {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	C = b + 8
	Fn10560(m, C, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -2147483587
	base.MemoryCopy(m, l, C, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn12723(m, d)
	a = m.M
	if f == 0 {
		goto i
	}
	if d == 0 {
		k = f
		goto c
	}
	base.MemoryCopy(m, f, K, d)
	k = f
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8633(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
	if B < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	if 0 <= A {
		goto w
	}
	goto d
t:
	y = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if P != y {
		goto z
	}
	p = z
	q = y
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	V = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = V
	goto a
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g != 0 {
		goto A
	}
	n = 4
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(L)
	goto a
n:
	x = w ^ -2147483648
	goto o
A:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = g << 2
	i = Fn12722(m, h)
	a = m.M
	if i == 0 {
		goto y
	}
	if h == 0 {
		n = i
		goto f
	}
	base.MemoryCopy(m, i, O, h)
	n = i
	goto f
z:
	if e == 0 {
		p = 1
		q = 0
		goto e
	}
	o = Fn12722(m, e)
	a = m.M
	if o == 0 {
		goto x
	}
	if e == 0 {
		goto B
	}
	base.MemoryCopy(m, o, z, e)
B:
	p = o
	q = e
	goto e
}
func Fn10578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, w, x, R, d, S, o, g, p, y, q, r, h, s, T int32
	var z, t, u, A, U, B, C, V, W, i, X, Y, v, Z, aa, D int32
	var j, ab, ac, ad, ae, e, E, F, af, ag, ah, ai, k, G, aj, H int32
	var c, ak, f, l, I, J, K, n int32
	var L, N, O, P, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	Q = m.G0
	b = Q - 128
	m.G0 = b
	w = b + 8
	x = 19576036
	R = m.G0
	d = R - 48
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	p = Fn2567(m, g)
	a = m.M
	if p == 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	y = g << 2
	q = y
	r = p + 16
	h = 0
	s = o
g:
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	B = h
i:
	if g != B {
		goto j
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	if S == C {
		goto k
	}
	Fn12725(m, o)
	a = m.M
k:
	m.G0 = d + 48
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != 1 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = O
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = N
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
a:
	m.G0 = b + 128
	return
j:
	Fn8840(m, d, d+4, 19579554, 223, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	if u == o+y {
		B = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	Fn8859(m, d+8)
	a = m.M
	Fn8594(m, 19579444, 221, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	z = 4
	t = h + 1
	u = s + z
	A = q + -4
	if A != 0 {
		q = A
		r = r + z
		h = t
		s = u
		goto g
	}
	goto m
n:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Fn860(m, Y, l1, i, X)
	a = m.M
	if v != 0 {
		goto b
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	D = aa + 88
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	if j == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[128]))
	if ac == 2 {
		goto p
	}
	ad = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ad
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	if af != 2 {
		goto q
	}
	Fn4273(m, F)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = E
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ah == ag {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
p:
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ab == ai {
		goto n
	}
	k = b + 88
	G = 0
	aj = m.G0
	H = 48
	c = aj - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ak)
	Fn11411(m, c+36, c+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	m.G0 = c + H
b:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	if v != 0 {
		goto r
	}
	n = b + 88
	at = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10570(m, l0, b+8, l2)
	a = m.M
	goto a
o:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, e+4)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, n, c, B, C, X, Y, g, Z int32
	var h, i, o, D, e, E, aa, p, q, r, s, F, t, G, H, ab int32
	var u, d, I, J, ac, ad, j, ae, k, l, v, K, f, L, af, w int32
	var x, y, z, N, A, O, P int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au float64
	_ = ab
	Q = m.G0
	b = Q - 128
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R != -2147483643 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9642(m, b, l2, S, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != -1 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	ag = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ag
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 128
	return
l:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto l
	}
	d = b + 112
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I < 0 {
		goto n
	}
	J = 3
o:
	switch J {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
a:
	P = b + 40
	Fn10560(m, P, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	base.MemoryCopy(m, u, P, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
j:
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto m
	}
	c = b + 112
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B < 0 {
		goto w
	}
	C = 3
x:
	switch C {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	H = b + 40
	Fn10560(m, H, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	ab = 0
	ai = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	base.MemoryCopy(m, n, H, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	goto b
d:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8633(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	if G < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	goto b
D:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	if 0 <= F {
		goto F
	}
	goto d
C:
	D = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != D {
		goto I
	}
	q = E
	r = D
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	at = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = at
	goto b
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto J
	}
	o = 4
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(X)
	goto b
w:
	C = B ^ -2147483648
	goto x
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = g << 2
	i = Fn12722(m, h)
	a = m.M
	if i == 0 {
		goto H
	}
	if h == 0 {
		o = i
		goto f
	}
	base.MemoryCopy(m, i, Z, h)
	o = i
	goto f
I:
	if e == 0 {
		q = 1
		r = 0
		goto e
	}
	p = Fn12722(m, e)
	a = m.M
	if p == 0 {
		goto G
	}
	if e == 0 {
		goto K
	}
	base.MemoryCopy(m, p, E, e)
K:
	q = p
	r = e
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8633(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	goto a
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
	if 0 <= N {
		goto L
	}
	goto g
t:
	K = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af != K {
		goto O
	}
	x = L
	y = K
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	au = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = au
	goto a
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto P
	}
	v = 4
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ac)
	goto a
n:
	J = I ^ -2147483648
	goto o
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = j << 2
	l = Fn12722(m, k)
	a = m.M
	if l == 0 {
		goto N
	}
	if k == 0 {
		v = l
		goto i
	}
	base.MemoryCopy(m, l, ae, k)
	v = l
	goto i
O:
	if f == 0 {
		x = 1
		y = 0
		goto h
	}
	w = Fn12722(m, f)
	a = m.M
	if w == 0 {
		goto M
	}
	if f == 0 {
		goto Q
	}
	base.MemoryCopy(m, w, L, f)
Q:
	x = w
	y = f
	goto h
}
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var aa, d, D, o, E, F, g, G, ab, H, I, ac, p, b, J, K int32
	var ad, ae, h, af, i, j, q, L, e, N, ag, r, s, t, u, O int32
	var v, P, Q, w, c, R, S, ah, ai, k, aj, l, n, x, T, f int32
	var U, ak, y, z, A, B, V, C, W, X int32
	var Y, Z, al, am int64
	var an, ao float64
	aa = m.G0
	d = aa - 96
	m.G0 = d
	if l2 < 0 {
		goto k
	}
	Y = 4294967295
	if uint64(l2) < uint64(Y) {
		goto l
	}
	Z = Y
m:
	D = base.I32_wrap_i64(Z)
	if uint32(l3) < 1000000 {
		F = l3
		g = D
		goto n
	}
	o = base.I32_div_u_s(l3, int32(1000000))
	E = o + D
	if uint32(E) < uint32(o) {
		goto c
	}
	F = l3 - o*1000000
	g = E
n:
	if 86399 < uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	G = 60
	ab = base.I32_rem_u_s(g, G)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ab)
	H = 3600
	I = base.I32_div_u_s(g, H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(I)
	ac = base.I32_div_u_s((g-I*H)&65535, G)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
d:
	m.G0 = d + 96
	return
o:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = Fn12723(m, 72)
	a = m.M
	if w == 0 {
		goto o
	}
	c = d + 80
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < 0 {
		goto q
	}
	S = 3
r:
	switch S {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	X = d + 8
	Fn10560(m, X, d+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 43
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19610477
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -2147483577
	base.MemoryCopy(m, w, X, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
k:
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto p
	}
	b = d + 80
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < 0 {
		goto z
	}
	K = 3
A:
	switch K {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
b:
	Q = d + 8
	Fn10560(m, Q, d+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19579360
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -2147483577
	base.MemoryCopy(m, p, Q, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
l:
	Z = l2
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	goto b
e:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8633(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
	if P < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	goto b
G:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	if 0 <= O {
		goto I
	}
	goto e
F:
	L = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag != L {
		goto L
	}
	s = N
	t = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	an = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = an
	goto b
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto M
	}
	q = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ad)
	goto b
z:
	K = J ^ -2147483648
	goto A
M:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = Fn12722(m, i)
	a = m.M
	if j == 0 {
		goto K
	}
	if i == 0 {
		q = j
		goto g
	}
	base.MemoryCopy(m, j, af, i)
	q = j
	goto g
L:
	if e == 0 {
		s = 1
		t = 0
		goto f
	}
	r = Fn12722(m, e)
	a = m.M
	if r == 0 {
		goto J
	}
	if e == 0 {
		goto N
	}
	base.MemoryCopy(m, r, N, e)
N:
	s = r
	t = e
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8633(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	goto a
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
	if 0 <= V {
		goto O
	}
	goto h
w:
	T = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak != T {
		goto R
	}
	z = U
	A = T
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ao
	goto a
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto S
	}
	x = 4
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ah)
	goto a
q:
	S = R ^ -2147483648
	goto r
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k << 2
	n = Fn12722(m, l)
	a = m.M
	if n == 0 {
		goto Q
	}
	if l == 0 {
		x = n
		goto j
	}
	base.MemoryCopy(m, n, aj, l)
	x = n
	goto j
R:
	if f == 0 {
		z = 1
		A = 0
		goto i
	}
	y = Fn12722(m, f)
	a = m.M
	if y == 0 {
		goto P
	}
	if f == 0 {
		goto T
	}
	base.MemoryCopy(m, y, U, f)
T:
	z = y
	A = f
	goto i
}
func Fn10625(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var X, bA, G, bB, H, bC, Y, bD, I, bE, bF, Z, aa, ab, bG, ac int64
	var ad, ae, af, ag, ah, bH, bI, bJ, bK, J, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, bL, K, bM, L, bN, ay int64
	var bO, N, bP, O, bQ, az, bR, P, bS, bT, aA, aB, aC, bU, aD, aE int64
	var aF, aG, aH, aI, bV, bW, bX, bY, Q, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, bZ, R, b0, S, b1, aZ, b2 int64
	var a0, b3, b4, b5, b6, a1, a2, q, a3, a4, r, a5, e, a6, a7, s int64
	var a8, a9, ba, bb, t, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var b7, d, b, b8, u, l, b9, v, h, w, n, bu, x, bv, T, U int32
	var y, bw, i, z, ca, c, f, g, cb, A, o, cc, B, j, C, p int32
	var bx, D, by, V, W, E, bz, k, F int32
	_, _ = b9, cc
	X = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	b = d + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + l3
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto a
	}
	n = 0
b:
	bu = l3 - n
	x = bu & 7
	bv = bu & -8
	if uint32(bv) <= uint32(n) {
		y = n
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	T = n
	J = bI
	ai = bH
	aj = bJ
	ak = bK
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2+T)))
	am = aj ^ al
	an = ai + am
	ao = J + ak
	ap = base.I64_rotl(J, int64(13)) ^ ao
	aq = an + ap
	ar = aq ^ base.I64_rotl(ap, int64(17))
	as = an ^ base.I64_rotl(am, int64(16))
	at = 32
	au = as + base.I64_rotl(ao, at)
	av = base.I64_rotl(as, int64(21)) ^ au
	aw = base.I64_rotl(aq, at)
	ax = au ^ al
	U = T + 8
	if uint32(U) < uint32(bv) {
		T = U
		J = ar
		ai = aw
		aj = av
		ak = ax
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	y = U
c:
	bw = 4
	if uint32(bw) <= uint32(x) {
		goto e
	}
	i = 0
	K = 0
f:
	if uint32(x) <= uint32(i|1) {
		z = i
		L = K
		goto g
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(l2+y+i))))
	z = i | 2
	L = bM<<(uint(base.I64_extend_i32_u(i<<3))%64) | K
g:
	if uint32(x) <= uint32(z) {
		ay = L
		goto h
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l2+(z+y)))))
	ay = bN<<(uint(base.I64_extend_i32_u(z<<3))%64) | L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
i:
	ca = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(ca)
	c = d + 8
	f = d + 79
	g = 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cb + g
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A != 0 {
		goto j
	}
	p = 0
k:
	bx = g - p
	D = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		E = p
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	V = p
	Q = bW
	aJ = bV
	aK = bX
	aL = bY
m:
	aM = *(*int64)(unsafe.Add(a, uint32(f+V)))
	aN = aK ^ aM
	aO = aJ + aN
	aP = Q + aL
	aQ = base.I64_rotl(Q, int64(13)) ^ aP
	aR = aO + aQ
	aS = aR ^ base.I64_rotl(aQ, int64(17))
	aT = aO ^ base.I64_rotl(aN, int64(16))
	aU = 32
	aV = aT + base.I64_rotl(aP, aU)
	aW = base.I64_rotl(aT, int64(21)) ^ aV
	aX = base.I64_rotl(aR, aU)
	aY = aV ^ aM
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		Q = aS
		aJ = aX
		aK = aW
		aL = aY
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	E = W
l:
	bz = 4
	if uint32(bz) <= uint32(D) {
		goto n
	}
	k = 0
	R = 0
o:
	if uint32(D) <= uint32(k|1) {
		F = k
		S = R
		goto p
	}
	b0 = int64(*(*uint16)(unsafe.Add(a, uint32(f+E+k))))
	F = k | 2
	S = b0<<(uint(base.I64_extend_i32_u(k<<3))%64) | R
p:
	if uint32(D) <= uint32(F) {
		aZ = S
		goto q
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(f+(F+E)))))
	aZ = b1<<(uint(base.I64_extend_i32_u(F<<3))%64) | S
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a1 = b4 | b3<<56
	a2 = b5 ^ a1
	q = 16
	a3 = a2 + b6
	a4 = base.I64_rotl(a2, q) ^ a3
	r = 21
	a5 = a0 + b2
	e = 32
	a6 = a4 + base.I64_rotl(a5, e)
	a7 = base.I64_rotl(a4, r) ^ a6
	s = 13
	a8 = base.I64_rotl(a0, s) ^ a5
	a9 = a3 + a8
	ba = a7 + (base.I64_rotl(a9, e) ^ 255)
	bb = base.I64_rotl(a7, q) ^ ba
	t = 17
	bc = a9 ^ base.I64_rotl(a8, t)
	bd = a6 ^ a1 + bc
	be = bb + base.I64_rotl(bd, e)
	bf = base.I64_rotl(bb, r) ^ be
	bg = bd ^ base.I64_rotl(bc, s)
	bh = bg + ba
	bi = bf + base.I64_rotl(bh, e)
	bj = base.I64_rotl(bf, q) ^ bi
	bk = bh ^ base.I64_rotl(bg, t)
	bl = bk + be
	bm = bj + base.I64_rotl(bl, e)
	bn = base.I64_rotl(bj, r) ^ bm
	bo = base.I64_rotl(bk, s) ^ bl
	bp = bo + bi
	bq = bn + base.I64_rotl(bp, e)
	br = base.I64_rotl(bo, t) ^ bp
	bs = base.I64_rotl(br, s) ^ (br + bm)
	bt = bs + bq
	return base.I64_rotl(base.I64_rotl(bn, q)^bq, r) ^ base.I64_rotl(bs, t) ^ base.I64_rotl(bt, e) ^ bt
a:
	l = 8 - u
	b9 = base.B2i32(uint32(l3) < uint32(l))
	if uint32(l3) < uint32(l) {
		goto s
	}
	v = l
t:
	if 4 <= uint32(v) {
		goto u
	}
	h = 0
	G = 0
v:
	if uint32(v) <= uint32(h|1) {
		w = h
		H = G
		goto w
	}
	bB = int64(*(*uint16)(unsafe.Add(a, uint32(l2+h))))
	w = h | 2
	H = bB<<(uint(base.I64_extend_i32_u(h<<3))%64) | G
w:
	if uint32(v) <= uint32(w) {
		Y = H
		goto x
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l2+w))))
	Y = bC<<(uint(base.I64_extend_i32_u(w<<3))%64) | H
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	I = bD | Y<<(uint(base.I64_extend_i32_u(u<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	if uint32(l3) < uint32(l) {
		goto y
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = bF ^ I
	aa = bE + Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = ab + bG
	ad = base.I64_rotl(ab, int64(13)) ^ ac
	ae = aa + ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ base.I64_rotl(ad, int64(17))
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ae, af)
	ag = aa ^ base.I64_rotl(Z, int64(16))
	ah = ag + base.I64_rotl(ac, af)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ag, int64(21)) ^ ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ah ^ I
	n = l
	goto b
u:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	h = 4
	G = bA
	goto v
s:
	v = l3
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + l3
	goto i
e:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l2+y))))
	i = bw
	K = bL
	goto f
j:
	o = 8 - A
	cc = base.B2i32(uint32(g) < uint32(o))
	if uint32(g) < uint32(o) {
		goto z
	}
	B = o
A:
	if 4 <= uint32(B) {
		goto B
	}
	j = 0
	N = 0
C:
	if uint32(B) <= uint32(j|1) {
		C = j
		O = N
		goto D
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(f+j))))
	C = j | 2
	O = bP<<(uint(base.I64_extend_i32_u(j<<3))%64) | N
D:
	if uint32(B) <= uint32(C) {
		az = O
		goto E
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(f+C))))
	az = bQ<<(uint(base.I64_extend_i32_u(C<<3))%64) | O
E:
	bR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	P = bR | az<<(uint(base.I64_extend_i32_u(A<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	if uint32(g) < uint32(o) {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aA = bT ^ P
	aB = bS + aA
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = aC + bU
	aE = base.I64_rotl(aC, int64(13)) ^ aD
	aF = aB + aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF ^ base.I64_rotl(aE, int64(17))
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aF, aG)
	aH = aB ^ base.I64_rotl(aA, int64(16))
	aI = aH + base.I64_rotl(aD, aG)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aH, int64(21)) ^ aI
	*(*int64)(unsafe.Add(a, uint32(c))) = aI ^ P
	p = o
	goto k
B:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	j = 4
	N = bO
	goto C
z:
	B = g
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A + g
	goto r
n:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(f+E))))
	k = bz
	R = bZ
	goto o
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, d, e, K, L, s, j, N, O, P, Q, f, t, u, R, S int32
	var T, U, k, v, V, w, b, W, g, l, x, n, y, X, z, Y int32
	var Z, A, o, aa, ab, ac, ad, h, B, C, ae, af, ag, ah, p, D int32
	var ai, E, c, aj, i, q, F, r, G, H, I int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	J = m.G0
	d = J - 96
	m.G0 = d
	e = Fn2167(m, l1, l2)
	a = m.M
	if e != 0 {
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	s = L + 88
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if j == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, _consts[128]))
	if O == 2 {
		goto f
	}
	P = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = P
	u = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 95
	R = *(*int32)(unsafe.Add(a, _consts[128]))
	if R != 2 {
		goto g
	}
	Fn4273(m, u)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = t
	T = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if T == S {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 16
f:
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	if N == U {
		goto h
	}
	k = d + 16
	v = 0
	V = m.G0
	w = 48
	b = V - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(W)
	Fn11411(m, b+36, b+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = an
	m.G0 = b + w
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = d + 16
	ao = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
a:
	m.G0 = d + 96
	return
j:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	y = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	z = Fn860(m, X, e, l3, y)
	a = m.M
	if z == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	G = y
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
e:
	g = d + 16
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto m
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, f+4)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	goto i
k:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = Z + 88
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	if o == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	if ab == 2 {
		goto o
	}
	ac = 0
	ad = m.G0
	h = ad - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ac
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 95
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	if ae != 2 {
		goto p
	}
	Fn4273(m, C)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = B
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ag == af {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = h + 16
o:
	ah = *(*int32)(unsafe.Add(a, _consts[129]))
	if aa == ah {
		goto j
	}
	p = d + 56
	D = 0
	ai = m.G0
	E = 48
	c = ai - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aj)
	Fn11411(m, c+36, c+47)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = av
	m.G0 = c + E
q:
	r = d + 56
	aw = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	G = 1
	goto l
n:
	i = d + 56
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11406(m, h+4)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	goto q
}
func Fn10765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, f, r, e, g, h, s, d, t, i, j, k, l, n, o int32
	var u, c int32
	var v, w, p int64
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 56
	r = Fn9156(m, b+16, b+40)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = h
		if h != 0 {
		} else {
			Fn2144(m, e)
			a = m.M
		}
	}
	if r != 0 {
		u = m.G0
		c = u - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		p = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(p)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(p)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+16, 20089916)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
		v = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		d = Fn12723(m, 12)
		a = m.M
		if d == 0 {
			Fn11121(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
			w = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = w
			i = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
			j = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
			*(*int32)(unsafe.Add(a, uint32(l0))) = j
			k = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(l1))) = l
				if l != 0 {
				} else {
					Fn2144(m, l1)
					a = m.M
				}
			}
			n = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(l2))) = o
				if o != 0 {
				} else {
					Fn2144(m, l2)
					a = m.M
				}
			}
			m.G0 = b + 64
			return
		}
	}
}
func Fn10824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, g, y, z, o, h, p, q, r, s, ab, ac, i, A int32
	var B, C, D, t, ad, c, u, E, ae, F, v, af, ag, ah, ai, aj int32
	var j, G, f, H, I, k, J, K, L, w, ak, N, d, O, al, am int32
	var l, an, ao, P, Q, R, S, ap, T, x, aq, e, U, V, ar, as int32
	var n, at, au, W, X, Y, av, aw int32
	Z = m.G0
	b = Z - 144
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y == z {
		K = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = b + 128
	p = g
	q = y
f:
	r = 72
	base.MemoryCopy(m, b+r, q, r)
	s = q + r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[120]))
	if ac <= ab {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == -1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != D {
		goto d
	}
	ad = m.G0
	c = ad - 16
	m.G0 = c
	u = 4
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = E << 1
	if uint32(u) < uint32(F) {
		goto j
	}
	v = u
k:
	Fn8635(m, c+u, E, ae, v, 8, 16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 34359738368
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 34359738376
	ak = base.I32_div_u_s(L-w, int32(72))
	if L == w {
		goto n
	}
	N = ak
	d = w
o:
	Fn9357(m, d+16)
	a = m.M
	O = d + 56
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al == -1 {
		goto p
	}
	Fn9358(m, O)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != -1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[120]))
	if an < ao {
		goto r
	}
	Fn8601(m, l)
	a = m.M
a:
	R = N + -1
	if R != 0 {
		N = R
		d = d + 72
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	S = 72
	ap = base.I32_div_u_s(K-g, S)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = base.I32_div_u_s(T-x, S)
	if T == x {
		goto s
	}
	e = x
	U = aq
t:
	Fn9357(m, e+16)
	a = m.M
	V = e + 56
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if ar == -1 {
		goto u
	}
	Fn9358(m, V)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != -1 {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	if at < au {
		goto w
	}
	Fn8601(m, n)
	a = m.M
b:
	Y = U + -1
	if Y != 0 {
		e = e + 72
		U = Y
		goto t
	}
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12725(m, aw)
	a = m.M
x:
	m.G0 = b + 144
	return
y:
	K = J
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	k = 72
	base.MemoryCopy(m, b, b+k, k)
	base.MemoryCopy(m, p, b, k)
	J = p + k
	if s != z {
		p = J
		q = s
		goto f
	}
	goto y
i:
	f = Fn12723(m, 48)
	a = m.M
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	H = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	I = H
	goto e
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = aj + t<<4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	G = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	I = t + G
	goto e
j:
	v = F
	goto k
l:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ai
	m.G0 = c + 16
	goto d
q:
	Fn9645(m, d)
	a = m.M
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
v:
	Fn9645(m, e)
	a = m.M
	goto b
w:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
}
func Fn10865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, f, j, k, s, t, u, d, v, e, g, h, c, l int32
	var n, i, o, w, p int32
	var x, y, z int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10909(m, b+8, r, l2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 48
	return
d:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j == 0 {
		goto f
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if t < u {
		goto g
	}
	Fn8594(m, 19765812, 145, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		p = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	p = w
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto i
	}
	g = 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
j:
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto e
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, v, d)
	g = e
	goto b
}
func Fn10927(m *base.Module, l0 int32) {
	a := m.M
	var q, h, r, i, Q, s, t, R, S, T, u, U, V, j, W, X int32
	var Y, Z, g, k, v, aa, w, x, y, z, A, B, ab, l, n, C int32
	var D, E, ac, ad, ae, af, ag, e, ah, ai, F, G, b, H, f, I int32
	var J, aj, c, K, ak, d, al, o, p, L, N, O, P, am, an int32
	_, _ = aa, am
	q = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		goto g
	}
	r = -4
	i = l0 + r
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	s = Q & r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	t = h + 4
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R&3 | s
	S = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	u = T + 3824
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V & 1
g:
	j = *(*int32)(unsafe.Add(a, _consts[120]))
	if j <= -1 {
		goto h
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = j + 1
	X = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if X == W {
		goto i
	}
	Y = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	k = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if k == 1 {
		goto j
	}
	v = k
k:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(v)
	if k != 1 {
		goto b
	}
	aa = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(w)
	if w == x {
		goto l
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if z == y {
		goto m
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = A
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(A)
	l = y
n:
	n = *(*int32)(unsafe.Add(a, uint32(B+l)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	E = l + 4
	if z<<2 != E {
		l = E
		goto n
	}
	if ab == 0 {
		goto b
	}
	Fn12725(m, B)
	a = m.M
b:
	m.G0 = g + 16
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		Fn12726(m, ae)
		a = m.M
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Fn12726(m, ag)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	if ah < ai {
		goto o
	}
	Fn8601(m, e)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto q
	}
	if b == 20217688 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		p = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J != 0 {
		p = J
		goto c
	}
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765632
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = an + -1
	return
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = m.G0
	o = al - 16
	m.G0 = o
	if j != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = Y
	goto k
m:
	ac = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(ac)
	goto b
l:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if K != 0 {
		p = K
		goto c
	}
	ak = m.G0
	d = ak - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10972(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, S, T, c, e, f, U, w, x, y, o, p, g, h, V int32
	var z, A, B, C, D, E, F, W, q, r, s, t, X, Y, G, Z int32
	var aa, ab, i, ac, ad, H, ae, af, ag, j, ah, l, n, ai, aj, I int32
	var d, J, K, L, N, u, O, ak, P, al, k, v int32
	var Q int64
	R = m.G0
	b = R - 48
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = S
	e = T
e:
	if e != 0 {
		goto f
	}
	v = 0
c:
	m.G0 = b + 48
	return v
g:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = 0
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if V == 61 {
		goto l
	}
	z = 1
	A = h + z
	if g != A {
		h = A
		goto k
	}
	C = 0
	D = z
	E = g
m:
	Fn10973(m, b+36, c, E)
	a = m.M
	Fn10973(m, b+20, D, C)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	F = base.I32_wrap_i64(Q)
	if F != -2 {
		goto n
	}
	v = 0
	goto c
f:
	f = 0
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if U == 38 {
		goto p
	}
	w = 1
	x = f + w
	if e != x {
		f = x
		goto o
	}
	o = w
	p = 0
	g = e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if g == 0 {
		c = o
		e = p
		goto e
	}
	goto j
p:
	y = f + 1
	o = c + y
	p = e - y
	g = f
	goto q
l:
	B = h + 1
	C = g - B
	D = c + B
	E = h
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if -1 < t {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Y, 16907809)
	a = m.M
	i = X
a:
	if i == 0 {
		goto i
	}
	if !(F < 1) {
		Fn12726(m, s)
		a = m.M
	}
	if -1 < r {
		goto s
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ad, 16907809)
	a = m.M
	j = ac
b:
	if j == 0 {
		goto h
	}
	if !(W < 1) {
		Fn12726(m, q)
		a = m.M
	}
	ah = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	if n == ah {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145]))) = aj + -1
	Fn2197(m, n)
	a = m.M
	d = n
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	base.MemoryFill(m, d+16, int32(0), int32(8))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	O = d + -4
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ak&3
	P = J + 3824
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	k = d
v:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	v = k
	goto c
r:
	if s != 0 {
		G = 0
		Z = Fn3050(m, s, t, 1, G, G)
		a = m.M
		i = Z
		goto a
	}
	if t == 0 {
		i = 20275416
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ab, 16907861)
	a = m.M
	i = aa
	goto a
s:
	if q != 0 {
		H = 0
		ae = Fn3050(m, q, r, 1, H, H)
		a = m.M
		j = ae
		goto b
	}
	if r == 0 {
		j = 20275416
		goto b
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ag, 16907861)
	a = m.M
	j = af
	goto b
d:
	k = 0
	goto v
t:
	I = Fn4222(m, 20216096, 2)
	a = m.M
	if I != 0 {
		d = I
		goto u
	}
	goto d
	goto d
}
func Fn11036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, F, n, s, t, i, u, G, v, w, x, o, j, p, f int32
	var H, y, z, I, A, B, q, J, K, L, k, C, N, D, E, g int32
	var l, O, r, h, b, c int32
	d = 0
	if l4 != 0 {
		goto d
	}
	b = l1
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(l4) < 4 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = e * 16843009
	s = F ^ n
	t = -2139062144
	if (16843008-s|s)&t == t {
		goto f
	}
	i = l3
	u = l4
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == G {
		h = i
		goto b
	}
	v = i + 1
	w = u + -1
	if w != 0 {
		i = v
		u = w
		goto g
	}
	b = v
	c = d
	goto a
b:
	b = h - l3
	c = 1
	goto a
c:
	if uint32(g) < uint32(p) {
		goto h
	}
	b = g
	c = d
	goto a
i:
	if uint32(o) < uint32(l4) {
		goto j
	}
	b = j
	c = d
	goto a
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if e == J {
		h = l3
		goto b
	}
	if l4 != 1 {
		goto k
	}
	b = l3
	c = d
	goto a
f:
	x = l3 & 3
	o = 4 - x
	j = l3 + o
	if uint32(l4) < 9 {
		goto i
	}
	p = l3 + l4
	if uint32(l4+-8) < uint32(o) {
		g = j
		goto c
	}
	f = j
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	y = H ^ n
	z = -2139062144
	if (16843008-y|y)&z != z {
		g = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = I ^ n
	B = -2139062144
	if (16843008-A|A)&B != B {
		g = f
		goto c
	}
	q = f + 8
	if uint32(q) <= uint32(p+-8) {
		f = q
		goto l
	}
	g = q
	goto c
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if e == K {
		h = l3 + 1
		goto b
	}
	if l4 == 2 {
		b = l3
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	if e != L {
		b = l3
		c = d
		goto a
	}
	h = l3 + 2
	goto b
j:
	k = j
	C = l4 + x + -4
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e == N {
		h = k
		goto b
	}
	D = k + 1
	E = C + -1
	if E != 0 {
		k = D
		C = E
		goto m
	}
	b = D
	c = d
	goto a
h:
	l = g
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if e == O {
		h = l
		goto b
	}
	r = l + 1
	if r != p {
		l = r
		goto n
	}
	b = r
	c = d
	goto a
}
func Fn11059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, w, j, N, x, O, r, y, z, A, k, P, B int32
	var C, s, t, u, f, Q, D, E, R, F, G, v, l, S, b, H int32
	var n, T, I, h, o, U, J, p, c int32
	var q, K, L int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	w = i
	j = e
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == N {
		p = j
		goto b
	}
	x = w + -1
	if x != 0 {
		w = x
		j = j + 1
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p - e + l4
	c = 2
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == U {
		p = o
		goto b
	}
	J = o + 1
	if J != u {
		o = J
		goto g
	}
	c = d
	goto a
h:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	H = l5 + C - l4 + -4
	n = t
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == T {
		p = n
		goto b
	}
	I = H + -1
	if I != 0 {
		H = I
		n = n + 1
		goto i
	}
	c = d
	goto a
d:
	l = 19623900
	S = m.G0
	b = S - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	y = O ^ r
	z = -2139062144
	if (16843008-y|y)&z == z {
		goto m
	}
	A = i
	k = e
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == P {
		p = k
		goto b
	}
	B = A + -1
	if B != 0 {
		A = B
		k = k + 1
		goto n
	}
	c = d
	goto a
m:
	C = e & 3
	s = 4 - C
	t = e + s
	if uint32(i) < 9 {
		goto h
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
o:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	D = Q ^ r
	E = -2139062144
	if (16843008-D|D)&E != E {
		h = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = R ^ r
	G = -2139062144
	if (16843008-F|F)&G != G {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto o
	}
	h = v
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11192(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var p, af, b, w, x, y, i, ag, z, A, d int32
	var q, j, r, B, e, f, C, D, k, E, F, G, H, I, J, s int64
	var K, t, L, g, N, O, l, P, Q, R, S, T, U, V, n, u int64
	var W, X, c, Y, Z, aa, v, o, ab, ac, ad, ae, h int64
	_ = ag
	p = 0
	q = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	if l1 < -342 {
		h = q
		d = p
		goto a
	}
	if l2 == 0 {
		h = q
		d = p
		goto a
	}
	if 308 < l1 {
		goto b
	}
	j = 0
	w = b + 16
	x = base.I32_wrap_i64(l1)
	y = x << 4
	r = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	B = base.I64_clz(l2)
	e = l2 << (uint(B) % 64)
	f = 32
	C = int64(uint64(e) >> (uint(f) % 64))
	D = int64(uint64(r) >> (uint(f) % 64))
	k = 4294967295
	E = e & k
	F = r & k
	G = E * F
	H = int64(uint64(G)>>(uint(f)%64)) + E*D
	I = H&k + C*F
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = j*r + j*e + C*D + int64(uint64(H)>>(uint(f)%64)) + int64(uint64(I)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(w))) = I<<(uint(f)%64) | G&k
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	K = 511
	if s&K != K {
		n = s
		u = J
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	L = 0
	g = 32
	N = int64(uint64(e) >> (uint(g) % 64))
	O = int64(uint64(t) >> (uint(g) % 64))
	l = 4294967295
	P = e & l
	Q = t & l
	R = P * Q
	S = int64(uint64(R)>>(uint(g)%64)) + P*O
	T = S&l + N*Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L*t + L*e + N*O + int64(uint64(S)>>(uint(g)%64)) + int64(uint64(T)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = T<<(uint(g)%64) | R&l
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = U + J
	n = base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(U))) + s
	u = V
d:
	if uint64(l1+27) < 83 {
		goto c
	}
	if u != -1 {
		goto c
	}
	h = j
	d = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
b:
	m.G0 = b + 32
	return
c:
	W = int64(uint64(n) >> 63)
	X = W + 9
	c = int64(uint64(n) >> (uint(X) % 64))
	i = x*217706>>16 - base.I32_wrap_i64(B) + base.I32_wrap_i64(W) + 63
	if i < -1022 {
		goto e
	}
	if c<<(uint(X)%64) == n {
		goto f
	}
	Y = c
g:
	if c&3 == 1 {
		goto h
	}
	Z = c
i:
	if uint64(u) < 2 {
		goto j
	}
	aa = c
k:
	if uint64(l1+4) < 28 {
		goto l
	}
	v = c
m:
	o = v&1 + v
	ag = base.B2i32(18014398509481983 < uint64(o))
	if 18014398509481983 < uint64(o) {
		goto n
	}
	z = 1023
o:
	A = z + i
	if 2046 < uint32(A) {
		goto b
	}
	if 18014398509481983 < uint64(o) {
		goto p
	}
	ab = int64(uint64(o)>>1) & 9218868437227405311
q:
	h = ab
	d = A
	goto a
e:
	if uint32(i) < 4294966211 {
		h = j
		d = p
		goto a
	}
	ac = int64(uint64(c) >> (uint(base.I64_extend_i32_u(-1022-i)) % 64))
	ad = 1
	ae = ac&ad + ac
	h = int64(uint64(ae) >> (uint(ad) % 64))
	d = base.B2i32(9007199254740991 < uint64(ae))
	goto a
f:
	Y = c & 72057594037927932
	goto g
h:
	Z = Y
	goto i
j:
	aa = Z
	goto k
l:
	v = aa
	goto m
n:
	z = 1024
	goto o
p:
	ab = 0
	goto q
}
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, g, d, f, t, h, i, e, u, j, v, k, w, l, x, n int32
	var y, o, z, p, A, r, s, b, c int32
	var B, C, D int64
	_, _ = t, A
	if l5 != 0 {
		goto d
	}
	if l4 != 0 {
		goto e
	}
	q = 13
f:
	b = l3
	c = q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	g = l3 + 8
	d = l3 + 1
	f = l3 + 7
	t = base.B2i32(uint32(l2) <= uint32(f))
	if uint32(l2) <= uint32(f) {
		goto c
	}
	if uint32(g) < uint32(d) {
		goto c
	}
	h = l1 + d
	B = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if B|(C<<48|D<<32) != 34186468354778734 {
		goto c
	}
	if l4 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4503599627370496
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
e:
	q = 11
	goto f
c:
	if uint32(d) < uint32(l2) {
		goto i
	}
	i = d
j:
	if uint32(l2) <= uint32(d) {
		goto b
	}
	e = 10
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	if u == 110 {
		goto k
	}
	b = d
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9218868437227405312
	goto h
i:
	i = l2
	goto j
b:
	b = i
	c = 6
	goto a
k:
	j = l3 + 2
	if uint32(l2) <= uint32(j) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if v != 102 {
		b = j
		c = e
		goto a
	}
	k = l3 + 3
	if uint32(l2) <= uint32(k) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if w != 105 {
		b = k
		c = e
		goto a
	}
	l = l3 + 4
	if uint32(l2) <= uint32(l) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if x != 110 {
		b = l
		c = e
		goto a
	}
	n = l3 + 5
	if uint32(l2) <= uint32(n) {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if y != 105 {
		b = n
		c = e
		goto a
	}
	o = l3 + 6
	if uint32(l2) <= uint32(o) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if z != 116 {
		b = o
		c = e
		goto a
	}
	if uint32(l2) <= uint32(f) {
		b = i
		c = 6
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	A = base.B2i32(p == 121)
	if p == 121 {
		goto l
	}
	r = 10
m:
	if p == 121 {
		goto n
	}
	s = f
o:
	b = s
	c = r
	goto a
l:
	r = 6
	goto m
n:
	s = g
	goto o
}
func Fn11301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, b, G, H, o, I, J, K, g, p, L, N, O, e, P int32
	var q, r, Q, R, c, S, s, i, T, U, V, W, X, t, u, Y int32
	var j, Z, aa, ab, v, ac, ad, ae, h, w, af, x, ag, y, ah, z int32
	var ai, A, aj, B, ak, C, al, D, am, E, k, d, F, an, l int32
	_ = X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+-2) < 62 {
		goto g
	}
	if n&1 != 0 {
		goto h
	}
	if -1 < b {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, H, 16907809)
	a = m.M
	g = G
c:
	if g != 0 {
		l = g
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return l
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		F = w
		goto k
	}
	af = 0
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = af
	if x != 0 {
		d = x
		goto a
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = ag
	if y != 0 {
		d = y
		goto a
	}
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = ah
	if z != 0 {
		d = z
		goto a
	}
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = ai
	if A != 0 {
		d = A
		goto a
	}
	aj = 0
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aj
	if B != 0 {
		d = B
		goto a
	}
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ak
	if C != 0 {
		d = C
		goto a
	}
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = al
	if D != 0 {
		d = D
		goto a
	}
	am = 0
	E = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = am
	if E != 0 {
		d = E
		goto a
	}
	k = Fn12723(m, 40)
	a = m.M
	if k == 0 {
		goto j
	}
	Fn11346(m, k)
	a = m.M
	d = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	F = d
k:
	an = Fn11347(m, F, f, b, n&1)
	a = m.M
	l = an
	goto d
h:
	if uint32(b) < 2 {
		goto l
	}
	if b != 0 {
		goto m
	}
	c = 20275416
b:
	if c == 0 {
		goto n
	}
	S = m.G0
	s = 16
	i = S - s
	m.G0 = i
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&s != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn4103(m, W, 16977036, i)
	a = m.M
	j = V
f:
	m.G0 = i + 16
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, j, f, b)
p:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(Z)
	return c
i:
	if f != 0 {
		o = 0
		I = Fn3050(m, f, b, 1, o, o)
		a = m.M
		g = I
		goto c
	}
	if b == 0 {
		g = 20275416
		goto c
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, K, 16907861)
	a = m.M
	g = J
	goto c
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if -1 < b {
		goto q
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ab, 16907809)
	a = m.M
	h = aa
e:
	if h != 0 {
		l = h
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p = 1
	if !(-1 < b) {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, N, 16786371)
		a = m.M
		c = L
		goto b
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(p))%32)))) {
		O = Fn4137(m)
		a = m.M
		c = O
		goto b
	}
	e = Fn2372(m, 20+p*(b+1))
	a = m.M
	if e == 0 {
		P = Fn4137(m)
		a = m.M
		c = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	q = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = q + 1
r:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	r = e + 16
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q&-256 | 4 | 64 | 32
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+20+b))) = uint8(R)
	c = e
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if t&32 == 0 {
		goto s
	}
	if t&64 != 0 {
		goto t
	}
	u = 28
u:
	j = c + u
	goto f
s:
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	j = Y
	goto f
t:
	u = 20
	goto u
q:
	if f != 0 {
		v = 0
		ac = Fn3050(m, f, b, 1, v, v)
		a = m.M
		h = ac
		goto e
	}
	if b == 0 {
		h = 20275416
		goto e
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ae, 16907861)
	a = m.M
	h = ad
	goto e
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, d, k, f, r, g, s, l, e, t, n, c, A, b, u, i int32
	var j, B, h, C, v, o, w, D, E, x, p, q, y int32
	var F, G, H, I, J, K, L, N, O, P, Q, R int64
	z = m.G0
	d = z - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(k) {
		y = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = k
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	switch s + -9 {
	case 0, 1, 4, 23:
		goto h
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto i
	case 35:
		goto j
	default:
	}
	if s == 125 {
		goto k
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
a:
	m.G0 = d + 32
	return
c:
	if t == 125 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto a
m:
	y = f
	goto b
h:
	q = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if f != q {
		g = q
		goto g
	}
	goto m
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 1
	goto a
j:
	l = g + 1
	if uint32(f) <= uint32(l) {
		p = l
		goto d
	}
	e = l
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	n = t + -9
	if 25 < uint32(n) {
		goto c
	}
	if int32(1)<<(uint(n)%32)&8388627 != 0 {
		goto o
	}
	if n != 25 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	c = d + 12
	A = m.G0
	b = A - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn11299(m, b+24, u, i, e, l2, 0)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 1 {
		goto p
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
e:
	m.G0 = b + 48
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != -1 {
		E = *(*int32)(unsafe.Add(a, uint32(d)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
		O = *(*int64)(unsafe.Add(a, uint32(d)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		P = *(*int64)(unsafe.Add(a, uint32(d)+12))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto a
q:
	p = f
	goto d
o:
	x = e + 1
	if uint32(x) < uint32(f) {
		e = x
		goto n
	}
	goto q
p:
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	if uint32(i) <= uint32(j) {
		o = j
		goto f
	}
	h = j
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u+h))))
	switch C + -9 {
	case 0, 1, 4, 23:
		goto s
	default:
	case 49:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	w = h
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto e
t:
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	w = o
	goto u
v:
	o = i
	goto f
s:
	v = h + 1
	if i != v {
		h = v
		goto r
	}
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto a
}
func Fn11426(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var X, bA, G, bB, H, bC, Y, bD, I, bE, bF, Z, aa, ab, bG, ac int64
	var ad, ae, af, ag, ah, bH, bI, bJ, bK, J, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, bL, K, bM, L, bN, ay int64
	var bO, N, bP, O, bQ, az, bR, P, bS, bT, aA, aB, aC, bU, aD, aE int64
	var aF, aG, aH, aI, bV, bW, bX, bY, Q, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, bZ, R, b0, S, b1, aZ, b2 int64
	var a0, b3, b4, b5, b6, a1, a2, q, a3, a4, r, a5, e, a6, a7, s int64
	var a8, a9, ba, bb, t, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var b7, d, b, f, g, b8, u, l, b9, v, h, w, n, bu, x, bv int32
	var T, U, y, bw, i, z, c, ca, A, o, cb, B, j, C, p, bx int32
	var D, by, V, W, E, bz, k, F int32
	_, _ = b9, cb
	X = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l3
	b = d + 8
	f = d + 76
	g = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8 + g
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto a
	}
	n = 0
b:
	bu = g - n
	x = bu & 7
	bv = bu & -8
	if uint32(bv) <= uint32(n) {
		y = n
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	T = n
	J = bI
	ai = bH
	aj = bJ
	ak = bK
d:
	al = *(*int64)(unsafe.Add(a, uint32(f+T)))
	am = al ^ aj
	an = am + ai
	ao = ak + J
	ap = ao ^ base.I64_rotl(J, int64(13))
	aq = an + ap
	ar = aq ^ base.I64_rotl(ap, int64(17))
	as = an ^ base.I64_rotl(am, int64(16))
	at = 32
	au = as + base.I64_rotl(ao, at)
	av = base.I64_rotl(as, int64(21)) ^ au
	aw = base.I64_rotl(aq, at)
	ax = au ^ al
	U = T + 8
	if uint32(U) < uint32(bv) {
		T = U
		J = ar
		ai = aw
		aj = av
		ak = ax
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	y = U
c:
	bw = 4
	if uint32(bw) <= uint32(x) {
		goto e
	}
	i = 0
	K = 0
f:
	if uint32(x) <= uint32(i|1) {
		z = i
		L = K
		goto g
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(f+y+i))))
	z = i | 2
	L = bM<<(uint(base.I64_extend_i32_u(i<<3))%64) | K
g:
	if uint32(x) <= uint32(z) {
		ay = L
		goto h
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(f+(z+y)))))
	ay = bN<<(uint(base.I64_extend_i32_u(z<<3))%64) | L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
i:
	c = d + 8
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ca + l3
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A != 0 {
		goto j
	}
	p = 0
k:
	bx = l3 - p
	D = bx & 7
	by = bx & -8
	if uint32(by) <= uint32(p) {
		E = p
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	V = p
	Q = bW
	aJ = bV
	aK = bX
	aL = bY
m:
	aM = *(*int64)(unsafe.Add(a, uint32(l2+V)))
	aN = aM ^ aK
	aO = aN + aJ
	aP = aL + Q
	aQ = aP ^ base.I64_rotl(Q, int64(13))
	aR = aO + aQ
	aS = aR ^ base.I64_rotl(aQ, int64(17))
	aT = aO ^ base.I64_rotl(aN, int64(16))
	aU = 32
	aV = aT + base.I64_rotl(aP, aU)
	aW = base.I64_rotl(aT, int64(21)) ^ aV
	aX = base.I64_rotl(aR, aU)
	aY = aV ^ aM
	W = V + 8
	if uint32(W) < uint32(by) {
		V = W
		Q = aS
		aJ = aX
		aK = aW
		aL = aY
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	E = W
l:
	bz = 4
	if uint32(bz) <= uint32(D) {
		goto n
	}
	k = 0
	R = 0
o:
	if uint32(D) <= uint32(k|1) {
		F = k
		S = R
		goto p
	}
	b0 = int64(*(*uint16)(unsafe.Add(a, uint32(l2+E+k))))
	F = k | 2
	S = b0<<(uint(base.I64_extend_i32_u(k<<3))%64) | R
p:
	if uint32(D) <= uint32(F) {
		aZ = S
		goto q
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(l2+(F+E)))))
	aZ = b1<<(uint(base.I64_extend_i32_u(F<<3))%64) | S
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a1 = b4 | b3<<56
	a2 = b5 ^ a1
	q = 16
	a3 = a2 + b6
	a4 = base.I64_rotl(a2, q) ^ a3
	r = 21
	a5 = a0 + b2
	e = 32
	a6 = a4 + base.I64_rotl(a5, e)
	a7 = base.I64_rotl(a4, r) ^ a6
	s = 13
	a8 = base.I64_rotl(a0, s) ^ a5
	a9 = a3 + a8
	ba = a7 + (base.I64_rotl(a9, e) ^ 255)
	bb = base.I64_rotl(a7, q) ^ ba
	t = 17
	bc = a9 ^ base.I64_rotl(a8, t)
	bd = a6 ^ a1 + bc
	be = bb + base.I64_rotl(bd, e)
	bf = base.I64_rotl(bb, r) ^ be
	bg = bd ^ base.I64_rotl(bc, s)
	bh = bg + ba
	bi = bf + base.I64_rotl(bh, e)
	bj = base.I64_rotl(bf, q) ^ bi
	bk = bh ^ base.I64_rotl(bg, t)
	bl = bk + be
	bm = bj + base.I64_rotl(bl, e)
	bn = base.I64_rotl(bj, r) ^ bm
	bo = base.I64_rotl(bk, s) ^ bl
	bp = bo + bi
	bq = bn + base.I64_rotl(bp, e)
	br = base.I64_rotl(bo, t) ^ bp
	bs = base.I64_rotl(br, s) ^ (br + bm)
	bt = bs + bq
	return base.I64_rotl(base.I64_rotl(bn, q)^bq, r) ^ base.I64_rotl(bs, t) ^ base.I64_rotl(bt, e) ^ bt
a:
	l = 8 - u
	b9 = base.B2i32(uint32(g) < uint32(l))
	if uint32(g) < uint32(l) {
		goto s
	}
	v = l
t:
	if 4 <= uint32(v) {
		goto u
	}
	h = 0
	G = 0
v:
	if uint32(v) <= uint32(h|1) {
		w = h
		H = G
		goto w
	}
	bB = int64(*(*uint16)(unsafe.Add(a, uint32(f+h))))
	w = h | 2
	H = bB<<(uint(base.I64_extend_i32_u(h<<3))%64) | G
w:
	if uint32(v) <= uint32(w) {
		Y = H
		goto x
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	Y = bC<<(uint(base.I64_extend_i32_u(w<<3))%64) | H
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	I = bD | Y<<(uint(base.I64_extend_i32_u(u<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	if uint32(g) < uint32(l) {
		goto y
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = bF ^ I
	aa = bE + Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = ab + bG
	ad = base.I64_rotl(ab, int64(13)) ^ ac
	ae = aa + ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ base.I64_rotl(ad, int64(17))
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ae, af)
	ag = aa ^ base.I64_rotl(Z, int64(16))
	ah = ag + base.I64_rotl(ac, af)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ag, int64(21)) ^ ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ah ^ I
	n = l
	goto b
u:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	h = 4
	G = bA
	goto v
s:
	v = g
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + g
	goto i
e:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(f+y))))
	i = bw
	K = bL
	goto f
j:
	o = 8 - A
	cb = base.B2i32(uint32(l3) < uint32(o))
	if uint32(l3) < uint32(o) {
		goto z
	}
	B = o
A:
	if 4 <= uint32(B) {
		goto B
	}
	j = 0
	N = 0
C:
	if uint32(B) <= uint32(j|1) {
		C = j
		O = N
		goto D
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	C = j | 2
	O = bP<<(uint(base.I64_extend_i32_u(j<<3))%64) | N
D:
	if uint32(B) <= uint32(C) {
		az = O
		goto E
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	az = bQ<<(uint(base.I64_extend_i32_u(C<<3))%64) | O
E:
	bR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	P = bR | az<<(uint(base.I64_extend_i32_u(A<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	if uint32(l3) < uint32(o) {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aA = bT ^ P
	aB = bS + aA
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = aC + bU
	aE = base.I64_rotl(aC, int64(13)) ^ aD
	aF = aB + aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF ^ base.I64_rotl(aE, int64(17))
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aF, aG)
	aH = aB ^ base.I64_rotl(aA, int64(16))
	aI = aH + base.I64_rotl(aD, aG)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aH, int64(21)) ^ aI
	*(*int64)(unsafe.Add(a, uint32(c))) = aI ^ P
	p = o
	goto k
B:
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	j = 4
	N = bO
	goto C
z:
	B = l3
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A + l3
	goto r
n:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2+E))))
	k = bz
	R = bZ
	goto o
}
func Fn11452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, f, g, h, o, p, q, c, r, i int32
	var d, j, e, k, s int64
	_ = n
	l = m.G0
	b = l - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = base.B2i32(l5 == 1)
	if l5 == 1 {
		f = 8
	} else {
		f = 9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l5 == 1 {
		g = 19764884
	} else {
		g = 19764892
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		j = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j | base.I64_extend_i32_u(l1)
		Fn8591(m, b+28, 17040219, b+40)
		a = m.M
		e = j
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
		o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
		d = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d | base.I64_extend_i32_u(b+88)
		Fn8591(m, b+28, 17040216, b+40)
		a = m.M
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e | base.I64_extend_i32_u(b+12)
	k = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(k)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<(uint(k)%64) | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+76, 17053045, b+40)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+32))
		Fn12726(m, q)
		a = m.M
	}
	Fn11451(m, b+76, l4, l5)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(c))) = s
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
		m.G0 = b + 96
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11508(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var Y, bC, H, bD, I, bE, Z, bF, J, bG, bH, aa, ab, ac, bI, ad int64
	var ae, af, ag, ah, ai, bJ, bK, bL, bM, K, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, bN, L, bO, N, bP, az int64
	var bQ, O, bR, P, bS, aA, bT, Q, bU, bV, aB, aC, aD, bW, aE, aF int64
	var aG, aH, aI, aJ, bX, bY, bZ, b0, R, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b1, S, b2, T, b3, a0, b4 int64
	var a1, b5, b6, b7, b8, a2, a3, r, a4, a5, s, a6, e, a7, a8, t int64
	var a9, ba, bb, bc, u, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu int64
	var b9, d, bv, b, f, ca, v, n, cb, w, i, x, o, bw, y, bx int32
	var U, V, z, by, j, A, cc, c, g, h, cd, B, p, ce, C, k int32
	var D, q, bz, E, bA, W, X, F, bB, l, G int32
	_, _ = cb, ce
	Y = 0
	b9 = m.G0
	d = b9 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	bv = 8
	b = d + bv
	f = l2 + bv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + l3
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = 0
b:
	bw = l3 - o
	y = bw & 7
	bx = bw & -8
	if uint32(bx) <= uint32(o) {
		z = o
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	U = o
	K = bK
	aj = bJ
	ak = bL
	al = bM
d:
	am = *(*int64)(unsafe.Add(a, uint32(f+U)))
	an = ak ^ am
	ao = aj + an
	ap = K + al
	aq = base.I64_rotl(K, int64(13)) ^ ap
	ar = ao + aq
	as = ar ^ base.I64_rotl(aq, int64(17))
	at = ao ^ base.I64_rotl(an, int64(16))
	au = 32
	av = at + base.I64_rotl(ap, au)
	aw = base.I64_rotl(at, int64(21)) ^ av
	ax = base.I64_rotl(ar, au)
	ay = av ^ am
	V = U + 8
	if uint32(V) < uint32(bx) {
		U = V
		K = as
		aj = ax
		ak = aw
		al = ay
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	z = V
c:
	by = 4
	if uint32(by) <= uint32(y) {
		goto e
	}
	j = 0
	L = 0
f:
	if uint32(y) <= uint32(j|1) {
		A = j
		N = L
		goto g
	}
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(f+z+j))))
	A = j | 2
	N = bO<<(uint(base.I64_extend_i32_u(j<<3))%64) | L
g:
	if uint32(y) <= uint32(A) {
		az = N
		goto h
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(f+(A+z)))))
	az = bP<<(uint(base.I64_extend_i32_u(A<<3))%64) | N
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
i:
	cc = 255
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(cc)
	c = d + 8
	g = d + 79
	h = 1
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cd + h
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto j
	}
	q = 0
k:
	bz = h - q
	E = bz & 7
	bA = bz & -8
	if uint32(bA) <= uint32(q) {
		F = q
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)))
	W = q
	R = bY
	aK = bX
	aL = bZ
	aM = b0
m:
	aN = *(*int64)(unsafe.Add(a, uint32(g+W)))
	aO = aL ^ aN
	aP = aK + aO
	aQ = R + aM
	aR = base.I64_rotl(R, int64(13)) ^ aQ
	aS = aP + aR
	aT = aS ^ base.I64_rotl(aR, int64(17))
	aU = aP ^ base.I64_rotl(aO, int64(16))
	aV = 32
	aW = aU + base.I64_rotl(aQ, aV)
	aX = base.I64_rotl(aU, int64(21)) ^ aW
	aY = base.I64_rotl(aS, aV)
	aZ = aW ^ aN
	X = W + 8
	if uint32(X) < uint32(bA) {
		W = X
		R = aT
		aK = aY
		aL = aX
		aM = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	F = X
l:
	bB = 4
	if uint32(bB) <= uint32(E) {
		goto n
	}
	l = 0
	S = 0
o:
	if uint32(E) <= uint32(l|1) {
		G = l
		T = S
		goto p
	}
	b2 = int64(*(*uint16)(unsafe.Add(a, uint32(g+F+l))))
	G = l | 2
	T = b2<<(uint(base.I64_extend_i32_u(l<<3))%64) | S
p:
	if uint32(E) <= uint32(G) {
		a0 = T
		goto q
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(g+(G+F)))))
	a0 = b3<<(uint(base.I64_extend_i32_u(G<<3))%64) | T
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a2 = b6 | b5<<56
	a3 = b7 ^ a2
	r = 16
	a4 = a3 + b8
	a5 = base.I64_rotl(a3, r) ^ a4
	s = 21
	a6 = a1 + b4
	e = 32
	a7 = a5 + base.I64_rotl(a6, e)
	a8 = base.I64_rotl(a5, s) ^ a7
	t = 13
	a9 = base.I64_rotl(a1, t) ^ a6
	ba = a4 + a9
	bb = a8 + (base.I64_rotl(ba, e) ^ 255)
	bc = base.I64_rotl(a8, r) ^ bb
	u = 17
	bd = ba ^ base.I64_rotl(a9, u)
	be = a7 ^ a2 + bd
	bf = bc + base.I64_rotl(be, e)
	bg = base.I64_rotl(bc, s) ^ bf
	bh = be ^ base.I64_rotl(bd, t)
	bi = bh + bb
	bj = bg + base.I64_rotl(bi, e)
	bk = base.I64_rotl(bg, r) ^ bj
	bl = bi ^ base.I64_rotl(bh, u)
	bm = bl + bf
	bn = bk + base.I64_rotl(bm, e)
	bo = base.I64_rotl(bk, s) ^ bn
	bp = base.I64_rotl(bl, t) ^ bm
	bq = bp + bj
	br = bo + base.I64_rotl(bq, e)
	bs = base.I64_rotl(bp, u) ^ bq
	bt = base.I64_rotl(bs, t) ^ (bs + bn)
	bu = bt + br
	return base.I64_rotl(base.I64_rotl(bo, r)^br, s) ^ base.I64_rotl(bt, u) ^ base.I64_rotl(bu, e) ^ bu
a:
	n = 8 - v
	cb = base.B2i32(uint32(l3) < uint32(n))
	if uint32(l3) < uint32(n) {
		goto s
	}
	w = n
t:
	if 4 <= uint32(w) {
		goto u
	}
	i = 0
	H = 0
v:
	if uint32(w) <= uint32(i|1) {
		x = i
		I = H
		goto w
	}
	bD = int64(*(*uint16)(unsafe.Add(a, uint32(f+i))))
	x = i | 2
	I = bD<<(uint(base.I64_extend_i32_u(i<<3))%64) | H
w:
	if uint32(w) <= uint32(x) {
		Z = I
		goto x
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Z = bE<<(uint(base.I64_extend_i32_u(x<<3))%64) | I
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = bF | Z<<(uint(base.I64_extend_i32_u(v<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	if uint32(l3) < uint32(n) {
		goto y
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aa = bH ^ J
	ab = bG + aa
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac + bI
	ae = base.I64_rotl(ac, int64(13)) ^ ad
	af = ab + ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af ^ base.I64_rotl(ae, int64(17))
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(af, ag)
	ah = ab ^ base.I64_rotl(aa, int64(16))
	ai = ah + base.I64_rotl(ad, ag)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ah, int64(21)) ^ ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai ^ J
	o = n
	goto b
u:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	i = 4
	H = bC
	goto v
s:
	w = l3
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + l3
	goto i
e:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(f+z))))
	j = by
	L = bN
	goto f
j:
	p = 8 - B
	ce = base.B2i32(uint32(h) < uint32(p))
	if uint32(h) < uint32(p) {
		goto z
	}
	C = p
A:
	if 4 <= uint32(C) {
		goto B
	}
	k = 0
	O = 0
C:
	if uint32(C) <= uint32(k|1) {
		D = k
		P = O
		goto D
	}
	bR = int64(*(*uint16)(unsafe.Add(a, uint32(g+k))))
	D = k | 2
	P = bR<<(uint(base.I64_extend_i32_u(k<<3))%64) | O
D:
	if uint32(C) <= uint32(D) {
		aA = P
		goto E
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	aA = bS<<(uint(base.I64_extend_i32_u(D<<3))%64) | P
E:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = bT | aA<<(uint(base.I64_extend_i32_u(B<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	if uint32(h) < uint32(p) {
		goto F
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = bV ^ Q
	aC = bU + aB
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = aD + bW
	aF = base.I64_rotl(aD, int64(13)) ^ aE
	aG = aC + aF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG ^ base.I64_rotl(aF, int64(17))
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aG, aH)
	aI = aC ^ base.I64_rotl(aB, int64(16))
	aJ = aI + base.I64_rotl(aE, aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aI, int64(21)) ^ aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ ^ Q
	q = p
	goto k
B:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	k = 4
	O = bQ
	goto C
z:
	C = h
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B + h
	goto r
n:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(g+F))))
	l = bB
	S = b1
	goto o
}
func Fn11510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var Y, bC, H, bD, I, bE, Z, bF, J, bG, bH, aa, ab, ac, bI, ad int64
	var ae, af, ag, ah, ai, bJ, bK, bL, bM, K, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, bN, L, bO, N, bP, az int64
	var bQ, O, bR, P, bS, aA, bT, Q, bU, bV, aB, aC, aD, bW, aE, aF int64
	var aG, aH, aI, aJ, bX, bY, bZ, b0, R, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b1, S, b2, T, b3, a0, b4 int64
	var a1, b5, b6, b7, b8, a2, a3, r, a4, a5, s, a6, e, a7, a8, t int64
	var a9, ba, bb, bc, u, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu int64
	var b9, d, b, f, g, ca, v, n, cb, w, i, x, o, bv, y, bw int32
	var U, V, z, bx, j, A, by, c, h, cc, B, p, cd, C, k, D int32
	var q, bz, E, bA, W, X, F, bB, l, G int32
	_, _ = cb, cd
	Y = 0
	b9 = m.G0
	d = b9 - 80
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l3
	b = d + 8
	f = d + 76
	g = 4
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + g
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = 0
b:
	bv = g - o
	y = bv & 7
	bw = bv & -8
	if uint32(bw) <= uint32(o) {
		z = o
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	U = o
	K = bK
	aj = bJ
	ak = bL
	al = bM
d:
	am = *(*int64)(unsafe.Add(a, uint32(f+U)))
	an = ak ^ am
	ao = aj + an
	ap = K + al
	aq = base.I64_rotl(K, int64(13)) ^ ap
	ar = ao + aq
	as = ar ^ base.I64_rotl(aq, int64(17))
	at = ao ^ base.I64_rotl(an, int64(16))
	au = 32
	av = at + base.I64_rotl(ap, au)
	aw = base.I64_rotl(at, int64(21)) ^ av
	ax = base.I64_rotl(ar, au)
	ay = av ^ am
	V = U + 8
	if uint32(V) < uint32(bw) {
		U = V
		K = as
		aj = ax
		ak = aw
		al = ay
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	z = V
c:
	bx = 4
	if uint32(bx) <= uint32(y) {
		goto e
	}
	j = 0
	L = 0
f:
	if uint32(y) <= uint32(j|1) {
		A = j
		N = L
		goto g
	}
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(f+z+j))))
	A = j | 2
	N = bO<<(uint(base.I64_extend_i32_u(j<<3))%64) | L
g:
	if uint32(y) <= uint32(A) {
		az = N
		goto h
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(f+(A+z)))))
	az = bP<<(uint(base.I64_extend_i32_u(A<<3))%64) | N
h:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
i:
	by = 8
	c = d + by
	h = l2 + by
	cc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cc + l3
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto j
	}
	q = 0
k:
	bz = l3 - q
	E = bz & 7
	bA = bz & -8
	if uint32(bA) <= uint32(q) {
		F = q
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)))
	W = q
	R = bY
	aK = bX
	aL = bZ
	aM = b0
m:
	aN = *(*int64)(unsafe.Add(a, uint32(h+W)))
	aO = aL ^ aN
	aP = aK + aO
	aQ = R + aM
	aR = base.I64_rotl(R, int64(13)) ^ aQ
	aS = aP + aR
	aT = aS ^ base.I64_rotl(aR, int64(17))
	aU = aP ^ base.I64_rotl(aO, int64(16))
	aV = 32
	aW = aU + base.I64_rotl(aQ, aV)
	aX = base.I64_rotl(aU, int64(21)) ^ aW
	aY = base.I64_rotl(aS, aV)
	aZ = aW ^ aN
	X = W + 8
	if uint32(X) < uint32(bA) {
		W = X
		R = aT
		aK = aY
		aL = aX
		aM = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	F = X
l:
	bB = 4
	if uint32(bB) <= uint32(E) {
		goto n
	}
	l = 0
	S = 0
o:
	if uint32(E) <= uint32(l|1) {
		G = l
		T = S
		goto p
	}
	b2 = int64(*(*uint16)(unsafe.Add(a, uint32(h+F+l))))
	G = l | 2
	T = b2<<(uint(base.I64_extend_i32_u(l<<3))%64) | S
p:
	if uint32(E) <= uint32(G) {
		a0 = T
		goto q
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(h+(G+F)))))
	a0 = b3<<(uint(base.I64_extend_i32_u(G<<3))%64) | T
q:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = d + 80
	a2 = b6 | b5<<56
	a3 = b7 ^ a2
	r = 16
	a4 = a3 + b8
	a5 = base.I64_rotl(a3, r) ^ a4
	s = 21
	a6 = a1 + b4
	e = 32
	a7 = a5 + base.I64_rotl(a6, e)
	a8 = base.I64_rotl(a5, s) ^ a7
	t = 13
	a9 = base.I64_rotl(a1, t) ^ a6
	ba = a4 + a9
	bb = a8 + (base.I64_rotl(ba, e) ^ 255)
	bc = base.I64_rotl(a8, r) ^ bb
	u = 17
	bd = ba ^ base.I64_rotl(a9, u)
	be = a7 ^ a2 + bd
	bf = bc + base.I64_rotl(be, e)
	bg = base.I64_rotl(bc, s) ^ bf
	bh = be ^ base.I64_rotl(bd, t)
	bi = bh + bb
	bj = bg + base.I64_rotl(bi, e)
	bk = base.I64_rotl(bg, r) ^ bj
	bl = bi ^ base.I64_rotl(bh, u)
	bm = bl + bf
	bn = bk + base.I64_rotl(bm, e)
	bo = base.I64_rotl(bk, s) ^ bn
	bp = base.I64_rotl(bl, t) ^ bm
	bq = bp + bj
	br = bo + base.I64_rotl(bq, e)
	bs = base.I64_rotl(bp, u) ^ bq
	bt = base.I64_rotl(bs, t) ^ (bs + bn)
	bu = bt + br
	return base.I64_rotl(base.I64_rotl(bo, r)^br, s) ^ base.I64_rotl(bt, u) ^ base.I64_rotl(bu, e) ^ bu
a:
	n = 8 - v
	cb = base.B2i32(uint32(g) < uint32(n))
	if uint32(g) < uint32(n) {
		goto s
	}
	w = n
t:
	if 4 <= uint32(w) {
		goto u
	}
	i = 0
	H = 0
v:
	if uint32(w) <= uint32(i|1) {
		x = i
		I = H
		goto w
	}
	bD = int64(*(*uint16)(unsafe.Add(a, uint32(f+i))))
	x = i | 2
	I = bD<<(uint(base.I64_extend_i32_u(i<<3))%64) | H
w:
	if uint32(w) <= uint32(x) {
		Z = I
		goto x
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	Z = bE<<(uint(base.I64_extend_i32_u(x<<3))%64) | I
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = bF | Z<<(uint(base.I64_extend_i32_u(v<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	if uint32(g) < uint32(n) {
		goto y
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aa = bH ^ J
	ab = bG + aa
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = ac + bI
	ae = base.I64_rotl(ac, int64(13)) ^ ad
	af = ab + ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af ^ base.I64_rotl(ae, int64(17))
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(af, ag)
	ah = ab ^ base.I64_rotl(aa, int64(16))
	ai = ah + base.I64_rotl(ad, ag)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ah, int64(21)) ^ ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai ^ J
	o = n
	goto b
u:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	i = 4
	H = bC
	goto v
s:
	w = g
	goto t
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + g
	goto i
e:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(f+z))))
	j = bx
	L = bN
	goto f
j:
	p = 8 - B
	cd = base.B2i32(uint32(l3) < uint32(p))
	if uint32(l3) < uint32(p) {
		goto z
	}
	C = p
A:
	if 4 <= uint32(C) {
		goto B
	}
	k = 0
	O = 0
C:
	if uint32(C) <= uint32(k|1) {
		D = k
		P = O
		goto D
	}
	bR = int64(*(*uint16)(unsafe.Add(a, uint32(h+k))))
	D = k | 2
	P = bR<<(uint(base.I64_extend_i32_u(k<<3))%64) | O
D:
	if uint32(C) <= uint32(D) {
		aA = P
		goto E
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	aA = bS<<(uint(base.I64_extend_i32_u(D<<3))%64) | P
E:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Q = bT | aA<<(uint(base.I64_extend_i32_u(B<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	if uint32(l3) < uint32(p) {
		goto F
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = bV ^ Q
	aC = bU + aB
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aE = aD + bW
	aF = base.I64_rotl(aD, int64(13)) ^ aE
	aG = aC + aF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG ^ base.I64_rotl(aF, int64(17))
	aH = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(aG, aH)
	aI = aC ^ base.I64_rotl(aB, int64(16))
	aJ = aI + base.I64_rotl(aE, aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aI, int64(21)) ^ aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ ^ Q
	q = p
	goto k
B:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	k = 4
	O = bQ
	goto C
z:
	C = l3
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B + l3
	goto r
n:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(h+F))))
	l = bB
	S = b1
	goto o
}
func Fn11718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, c, e, v, w, x, k, l, y, n, o, z, g, d, h, p int32
	var A, B, q, C, r, s, i, j, D, b int32
	var f, t int64
	u = m.G0
	c = u - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+354)))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+355)))
	if w != 0 {
		goto d
	}
c:
	Fn11721(m, l0, l1, l2, l3, l4, l5)
	a = m.M
a:
	m.G0 = c + 16
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+324))
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	l = k << 1
	if uint32(l) <= uint32(l5) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if y != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	n = 2
	Fn11721(m, c+8, l1, l2, l3, c, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != n {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	goto a
h:
	s = 0
	i = 2
	j = 19769316
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(i) < uint32(l5) {
		goto i
	}
	f = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(s) <= uint32(l5) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11721(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	goto a
b:
	Fn12726(m, d)
	a = m.M
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = l5 << 2
	if r == 0 {
		goto m
	}
	base.MemoryCopy(m, l4, d, r)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
g:
	if 3 <= uint32(l5) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = l5 << 2
	if q == 0 {
		goto n
	}
	base.MemoryCopy(m, l4, c, q)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
f:
	g = k << 3
	d = Fn12723(m, g)
	a = m.M
	if d == 0 {
		goto k
	}
	h = g + -4
	if h == 0 {
		goto o
	}
	base.MemoryFill(m, d, int32(0), h)
o:
	*(*int32)(unsafe.Add(a, uint32(h+d))) = 0
	Fn11721(m, c+8, l1, l2, l3, d, l)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 2 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, w, j, P, x, Q, r, y, z, A, k, R, B int32
	var C, s, t, u, f, S, D, E, T, F, G, v, l, U, b, H int32
	var n, V, I, h, o, W, J, p, K, L, c int32
	var q, N, O int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	w = i
	j = e
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == P {
		p = j
		goto b
	}
	x = w + -1
	if x != 0 {
		w = x
		j = j + 1
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	K = p - e + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K + L
	c = L
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == W {
		p = o
		goto b
	}
	J = o + 1
	if J != u {
		o = J
		goto g
	}
	c = d
	goto a
h:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	H = l5 + C - l4 + -4
	n = t
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == V {
		p = n
		goto b
	}
	I = H + -1
	if I != 0 {
		H = I
		n = n + 1
		goto i
	}
	c = d
	goto a
d:
	l = 19776772
	U = m.G0
	b = U - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	y = Q ^ r
	z = -2139062144
	if (16843008-y|y)&z == z {
		goto m
	}
	A = i
	k = e
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == R {
		p = k
		goto b
	}
	B = A + -1
	if B != 0 {
		A = B
		k = k + 1
		goto n
	}
	c = d
	goto a
m:
	C = e & 3
	s = 4 - C
	t = e + s
	if uint32(i) < 9 {
		goto h
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
o:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	D = S ^ r
	E = -2139062144
	if (16843008-D|D)&E != E {
		h = f
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = T ^ r
	G = -2139062144
	if (16843008-F|F)&G != G {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto o
	}
	h = v
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, l, c, n, f, g, D, d, o, j, p, q, r, s, t, b int32
	var u, k, v, w, h, x, y, z, E, F, e, G int32
	var A, B, C, H int64
	if 178956971 <= uint32(l2) {
		goto c
	}
	i = l2 * 12
	if i != 0 {
		goto d
	}
	c = 4
	n = 0
e:
	if uint32(l2) < 2 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto g
	}
	g = f * 24
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c
	o = l2 + -1
h:
	j = Fn12723(m, g)
	a = m.M
	if j == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, j, D, g)
j:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	*(*int32)(unsafe.Add(a, uint32(d+4))) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = d + 12
	q = o + -1
	if q != 0 {
		d = p
		o = q
		goto h
	}
	e = p
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
i:
	Fn8571(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = Fn12723(m, i)
	a = m.M
	if l == 0 {
		goto k
	}
	c = l
	n = l2
	goto e
f:
	if l2 != 0 {
		e = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, F)
	a = m.M
	goto b
g:
	r = l2 + -1
	s = 3
	t = r & s
	if uint32(l2+-2) < uint32(s) {
		w = c
		goto l
	}
	b = c
	u = r & -4
m:
	A = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = 4
	*(*int64)(unsafe.Add(a, uint32(b+40))) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = C
	*(*int64)(unsafe.Add(a, uint32(b+24))) = A
	*(*int64)(unsafe.Add(a, uint32(b+16))) = B
	*(*int64)(unsafe.Add(a, uint32(b+8))) = C
	k = b + 48
	v = u + -4
	if v != 0 {
		b = k
		u = v
		goto m
	}
	if t == 0 {
		e = k
		goto a
	}
	w = k
l:
	h = w
	x = t
n:
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	y = h + 12
	z = x + -1
	if z != 0 {
		h = y
		x = z
		goto n
	}
	e = y
	goto a
}
func Fn12373(m *base.Module) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Sched_yield(m)
	return a & 65535
}
func Fn12505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, f, u, j, v, P, k, Q, l, w, R, n, b, x, S, T int32
	var y, U, V, z, W, o, A, X, p, g, B, C, Y, q, Z, aa int32
	var ab, c, D, E, F, G, ac, h, ad, ae, H, r, I, J, K, i int32
	var af, ag, d, L, ah, s, N, ai, t, e int32
	_, _ = ad, ag
	O = m.G0
	f = O - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&15 != 0 {
		k = u
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	v = 10
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if j != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = f + 16
	return e
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q&15 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto j
	}
	w = 10
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	n = l & 10
l:
	if n != 10 {
		e = n
		goto a
	}
	b = l0 + 4
	x = -100
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == y {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	z = x + 2
	if z != 0 {
		x = z
		goto m
	}
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W&15 != 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto o
	}
	A = 10
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	p = o & 10
q:
	if p != 10 {
		e = p
		goto a
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	B = g & 1073741823
	if B != 0 {
		goto s
	}
	C = 0
	if base.B2i32(g != C)&base.B2i32(k&4 == 0) == C {
		goto c
	}
s:
	if k&3 != 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[156]))
	if Y == 20541328 {
		goto t
	}
	q = 20541328
	*(*int32)(unsafe.Add(a, _consts[156])) = q
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = Z
	*(*int32)(unsafe.Add(a, _consts[158])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[159])) = 16777216
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[161])) = aa
	*(*int32)(unsafe.Add(a, _consts[162])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[163])) = q
	*(*int32)(unsafe.Add(a, _consts[164])) = q
t:
	ab = *(*int32)(unsafe.Add(a, _consts[165]))
	if B != ab {
		goto d
	}
	e = 16
	goto a
f:
	v = j
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = P
	goto e
i:
	R = Fn12506(m, l0)
	a = m.M
	n = R
	goto l
j:
	w = l
	goto k
n:
	X = Fn12506(m, l0)
	a = m.M
	p = X
	goto q
o:
	A = o
	goto p
u:
	e = t
	goto a
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah&15 != 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto w
	}
	N = 10
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	t = s & 10
y:
	if t == 10 {
		goto r
	}
	goto u
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == c {
		goto z
	}
	D = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	if c != c {
		goto d
	}
	E = g | -2147483648
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == g {
		goto B
	}
	G = F
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ac = m.G0
	h = ac - 16
	m.G0 = h
	ad = Fn12498(m, 1, h+12)
	a = m.M
	if l1 == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(ae) {
		i = 28
		goto E
	}
D:
	H = 0
	r = Fn12711(m, b, E, 20130276, l1, 2)
	a = m.M
	I = H - r
	if r&-17 != -27 {
		goto F
	}
	J = I
G:
	if r != -73 {
		goto H
	}
	K = I
I:
	i = K
E:
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = Fn12498(m, af, 0)
	a = m.M
	m.G0 = h + 16
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == d {
		goto K
	}
	L = d
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if d != d {
		goto J
	}
	if i == 27 {
		goto c
	}
	if i != 0 {
		e = i
		goto a
	}
	goto c
z:
	D = c + 1
	goto A
B:
	G = E
	goto C
F:
	J = H
	goto G
H:
	K = J
	goto I
K:
	L = d + -1
	goto L
v:
	ai = Fn12506(m, l0)
	a = m.M
	t = ai
	goto y
w:
	N = s
	goto x
}
