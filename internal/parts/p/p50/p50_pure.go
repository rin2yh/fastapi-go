//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p49"
	"unsafe"
)

func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, g, h, i, j, k, l, A, B, C, D, E, n, F int32
	var G, H, o, I, J, K, L, N, p, O, P, Q, c, R, q, S int32
	var d, r, s, t, u, e, v, w, x, f, T int64
	_ = z
	y = m.G0
	a = y - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	z = base.B2i32(l2 == 1)
	if l2 == 1 {
		g = 3
	} else {
		g = 4
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = g
	h = m.G1
	if l2 == 1 {
		i = h + 205375
	} else {
		i = h + 205378
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j != k {
		o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
		if o == 0 {
			L = m.G2
			v = base.I64_extend_i32_u(L+8) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = v | base.I64_extend_i32_u(l1)
			N = m.G1
			Fn214(m, a+64, N+32114, a+24)
			b = m.M
			w = v
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = o
			I = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			*(*int32)(unsafe.Add(b, uint32(a)+92)) = I
			J = m.G2
			e = base.I64_extend_i32_u(J+8) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = e | base.I64_extend_i32_u(l1)
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+88)
			K = m.G1
			Fn214(m, a+64, K+32111, a+24)
			b = m.M
			w = e
		}
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = k
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = w | base.I64_extend_i32_u(a+16)
		p = m.G2
		x = 32
		f = base.I64_extend_i32_u(p+32) << (uint(x) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a+88)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = f | base.I64_extend_i32_u(l1+36)
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(p+33)<<(uint(x)%64) | base.I64_extend_i32_u(a+64)
		O = m.G1
		Fn214(m, a+76, O+28707, a+24)
		b = m.M
		P = *(*int32)(unsafe.Add(b, uint32(a)+64))
		if P == 0 {
		} else {
			Q = *(*int32)(unsafe.Add(b, uint32(a)+68))
			m.Env.Free(m, Q)
			b = m.M
		}
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l1)+24))
		if l == 0 {
			D = m.G2
			r = base.I64_extend_i32_u(D+8) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = r | base.I64_extend_i32_u(l1)
			E = m.G1
			Fn214(m, a+64, E+32114, a+24)
			b = m.M
			s = r
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = l
			A = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			*(*int32)(unsafe.Add(b, uint32(a)+92)) = A
			B = m.G2
			d = base.I64_extend_i32_u(B+8) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = d | base.I64_extend_i32_u(l1)
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+88)
			C = m.G1
			Fn214(m, a+64, C+32111, a+24)
			b = m.M
			s = d
		}
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = j
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = s | base.I64_extend_i32_u(a+16)
		n = m.G2
		t = 32
		u = base.I64_extend_i32_u(n+32) << (uint(t) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = u | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = u | base.I64_extend_i32_u(a+88)
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(n+33)<<(uint(t)%64) | base.I64_extend_i32_u(a+64)
		F = m.G1
		Fn214(m, a+76, F+28658, a+24)
		b = m.M
		G = *(*int32)(unsafe.Add(b, uint32(a)+64))
		if G == 0 {
		} else {
			H = *(*int32)(unsafe.Add(b, uint32(a)+68))
			m.Env.Free(m, H)
			b = m.M
		}
	}
	c = m.Env.Malloc(m, int32(12))
	b = m.M
	if c != 0 {
		R = *(*int32)(unsafe.Add(b, uint32(a)+84))
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = R
		T = *(*int64)(unsafe.Add(b, uint32(a)+76))
		*(*int64)(unsafe.Add(b, uint32(c))) = T
		q = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(q)
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
		S = m.G1
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = S + 525636
		m.G0 = a + 96
		return
	}
	Fn2746(m, 12, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, e, o, c, p, q, f, r, s, t, g, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, h, T, U, V, W, X, Y, d, i, Z, j, k, l int32
	var b int32
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o != c {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		if p == c {
			if l1 != 0 {
				f = 1
			} else {
				f = 2
			}
			b = f
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			if q != c {
				r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
				if r == c {
					if l1 != 0 {
						l = 4
					} else {
						l = 5
					}
					b = l
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
					if s == c {
						if l1 != 0 {
							g = 8
						} else {
							g = 9
						}
						b = g
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
						if t != c {
							u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
							if u != c {
								v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
								if v != c {
									w = *(*int32)(unsafe.Add(a, uint32(l0)))
									if c != w {
										x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
										if c != x {
											y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
											if c != y {
												z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
												if c != z {
													A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
													if A != c {
														B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
														if B != c {
															C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
															if C != c {
																D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
																if D != c {
																	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
																	if c != E {
																		F = *(*int32)(unsafe.Add(a, uint32(l0)+108))
																		if F != c {
																			G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
																			if G != c {
																				H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
																				if H != c {
																					I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
																					if I != c {
																						J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
																						if J != c {
																							K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
																							if K != c {
																								L = *(*int32)(unsafe.Add(a, uint32(l0)+128))
																								if L != c {
																									N = *(*int32)(unsafe.Add(a, uint32(l0)+132))
																									if N != c {
																										O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
																										if c != O {
																											P = Fn325(m, l1)
																											a = m.M
																											if P == 0 {
																												Q = Fn326(m, l1)
																												a = m.M
																												if Q == 0 {
																													R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
																													S = Fn327(m, R, l1, c)
																													a = m.M
																													if S == 0 {
																														h = 30
																														T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
																														if c == T {
																															b = h
																														} else {
																															U = Fn328(m, l1)
																															a = m.M
																															if U != 0 {
																																b = h
																															} else {
																																V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
																																if c != V {
																																	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
																																	if c != W {
																																		X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
																																		if c != X {
																																			Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
																																			if c != Y {
																																				d = *(*int32)(unsafe.Add(a, uint32(c)+128))
																																				if d != 0 {
																																					i = *(*int32)(unsafe.Add(a, uint32(d)))
																																					if 1073741823 < i {
																																					} else {
																																						*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
																																					}
																																					*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
																																					Z = Fn314(m, l0, 0, e+12)
																																					a = m.M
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
																																					b = Z & 255
																																				} else {
																																					b = 39
																																				}
																																			} else {
																																				b = 36
																																			}
																																		} else {
																																			b = 35
																																		}
																																	} else {
																																		b = 32
																																	}
																																} else {
																																	b = 31
																																}
																															}
																														}
																													} else {
																														b = 29
																													}
																												} else {
																													b = 28
																												}
																											} else {
																												b = 27
																											}
																										} else {
																											b = 33
																										}
																									} else {
																										b = 34
																									}
																								} else {
																									b = 26
																								}
																							} else {
																								b = 25
																							}
																						} else {
																							b = 11
																						}
																					} else {
																						b = 24
																					}
																				} else {
																					b = 23
																				}
																			} else {
																				b = 22
																			}
																		} else {
																			b = 21
																		}
																	} else {
																		b = 16
																	}
																} else {
																	b = 15
																}
															} else {
																b = 14
															}
														} else {
															b = 13
														}
													} else {
														b = 10
													}
												} else {
													b = 7
												}
											} else {
												b = 6
											}
										} else {
											b = 20
										}
									} else {
										b = 19
									}
								} else {
									b = 18
								}
							} else {
								b = 17
							}
						} else {
							b = 12
						}
					}
				}
			} else {
				b = 3
			}
		}
	} else {
		b = 0
	}
	m.G0 = e + 16
	return b
}
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, v, g, e, f, w, x, h, j, P, Q, q, k, r, d int32
	var l, s, n, y, o, R, S, T, U, V, z, W, A, c, X, B int32
	var C, t, D, E, u, F, Y, p, Z, G, H, I, J, K, aa, ab int32
	var i, ac, L, N, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	O = m.G0
	b = O - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = m.Env.PyList_New(m, e)
	a = m.M
	if f == 0 {
		goto g
	}
	if e == 0 {
		k = g
		goto h
	}
	w = e << 2
	x = 0
	h = x
	j = x
i:
	if w == h {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(P+h))) = Q
	q = h + 4
	if w != q {
		h = q
		j = j + 1
		goto i
	}
	k = g + q
h:
	r = g + e<<2
	if k == r {
		goto b
	}
	d = b + 56
	l = k
	s = g + e<<2 - k + -4
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	y = m.Env.PyList_Append(m, f, n)
	a = m.M
	if -1 < y {
		goto c
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto l
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	if T == 2 {
		goto m
	}
	Fn187(m, b+95)
	a = m.M
m:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	if S == V {
		goto n
	}
	z = 0
	W = m.G0
	A = 48
	c = W - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	m.G0 = c + A
	ai = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
c:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	t = l + 4
	if y < 0 {
		goto o
	}
	if t != r {
		l = t
		s = s + -4
		goto k
	}
b:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if v == N {
		goto e
	}
p:
	m.Env.Free(m, g)
	a = m.M
e:
	m.G0 = b + 96
	return
g:
	ad = m.G1
	Fn167(m, ad+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if e == j {
		goto b
	}
	J = 8
	K = 12
	aa = m.G1
	ab = m.G0
	i = ab - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + J
	ac = m.G1
	L = ac + 595048
	Fn781(m, 0, i+J, L, i+K, L, aa+201971, 205, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if r == t {
		goto q
	}
	u = l + 4
	F = int32(uint32(s) >> 2)
r:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	if 0 < Z {
		goto s
	}
	Fn224(m, p)
	a = m.M
a:
	I = F + -1
	if I != 0 {
		u = u + 4
		F = I
		goto r
	}
q:
	if v != 0 {
		goto p
	}
	goto e
l:
	Fn189(m, b+16)
	a = m.M
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
}
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, q, aa, ab, ac, ad, ae, af, p, l, x, ag, ah, y, z int32
	var ai, r, aj, ak, al, A, am, B, s, n, an, ao, C, c, g, ap int32
	var d, D, aq, ar, E, t, o, as, at, F, e, h, au, f, G, av int32
	var aw, H, I, u, ax, i, J, K, ay, v, az, j, L, N, aA, w int32
	var aB, k, O, P, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, Q, R, S, T, U, V, aK, aL, aM, aN, W, aO int64
	var aP, aQ, aR, X, Y int64
	Z = m.G0
	b = Z - 128
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn447(m, b+48)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aa == ad {
		goto g
	}
	Fn447(m, b+48)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae == 1 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l + 1
	if l == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	Fn473(m, b+8, l2)
	a = m.M
	x = 1
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if ag != x {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	I = x
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 128
	return
j:
	aF = m.G1
	Fn167(m, aF+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G1
	Fn167(m, aE+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aD = m.G1
	Fn167(m, aD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = m.G1
	aB = m.G0
	k = aB - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	O = m.G2
	Y = 32
	P = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(O+28)<<(uint(Y)%64) | base.I64_extend_i32_u(k+P)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(O+P)<<(uint(Y)%64) | base.I64_extend_i32_u(k)
	aC = m.G1
	Fn217(m, aC+3518, k+16, w+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	v = m.G1
	az = m.G0
	j = az - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 205864
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v + 525444
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	L = m.G2
	X = 32
	N = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(L+28)<<(uint(X)%64) | base.I64_extend_i32_u(j+N)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(L+N)<<(uint(X)%64) | base.I64_extend_i32_u(j)
	aA = m.G1
	Fn217(m, aA+3518, j+16, v+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	u = m.G1
	ax = m.G0
	i = ax - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 205864
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u + 525444
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	J = m.G2
	W = 32
	K = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(J+28)<<(uint(W)%64) | base.I64_extend_i32_u(i+K)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(J+K)<<(uint(W)%64) | base.I64_extend_i32_u(i)
	ay = m.G1
	Fn217(m, ay+3518, i+16, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	switch l1 & 255 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	ak = Fn470(m, b+4, b+48)
	a = m.M
	if ak != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = m.Env.PyUnicode_FromStringAndSize(m, A, am)
	a = m.M
	if B == 0 {
		goto l
	}
	if al == 0 {
		goto p
	}
	m.Env.Free(m, A)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
e:
	I = 0
	goto i
g:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ah)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q)+13)))
	z = 8
	ai = y<<(uint(z)%32) | int32(uint32(y)>>(uint(z)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(ai)
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	t = b + 48
	o = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	as = base.I32_rem_u_s(o, int32(100))
	if as == 0 {
		goto q
	}
	F = o & 3
r:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	h = base.B2i32(F == 0)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	switch au + -1 {
	case 0:
		f = e
		goto a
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
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	default:
	}
	f = h + e + 334
a:
	T = base.I64_extend_i32_u(o)
	if o != 0 {
		goto C
	}
	V = 0
D:
	H = m.Env.PyFloat_FromDouble(m, base.F64_convert_i64_s(((T*365+base.I64_extend_i32_u(f+-1)&65535+V)*86400+-62167219200)*1000))
	a = m.M
	if H == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	s = b + 48
	n = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	an = base.I32_rem_u_s(n, int32(100))
	if an == 0 {
		goto E
	}
	C = n & 3
F:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	g = base.B2i32(C == 0)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	switch ap + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	default:
	}
	d = g + c + 334
b:
	Q = base.I64_extend_i32_u(n)
	if n != 0 {
		goto Q
	}
	S = 0
R:
	E = m.Env.PyFloat_FromDouble(m, base.F64_convert_i64_s((Q*365+base.I64_extend_i32_u(d+-1)&65535+S)*86400+-62167219200))
	a = m.M
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto e
E:
	ao = base.I32_rem_u_s(n, int32(400))
	C = ao
	goto F
P:
	d = g + c + 304
	goto b
O:
	d = g + c + 273
	goto b
N:
	d = g + c + 243
	goto b
M:
	d = g + c + 212
	goto b
L:
	d = g + c + 181
	goto b
K:
	d = g + c + 151
	goto b
J:
	d = g + c + 120
	goto b
I:
	d = g + c + 90
	goto b
H:
	d = g + c + 59
	goto b
G:
	d = c + 31
	goto b
Q:
	R = Q + -1
	D = base.I32_wrap_i64(R) & 65535
	aq = base.I32_div_u_s(D, int32(100))
	ar = base.I32_div_u_s(D, int32(400))
	S = int64(uint64(R)>>2) - base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(ar) + 1
	goto R
q:
	at = base.I32_rem_u_s(o, int32(400))
	F = at
	goto r
B:
	f = h + e + 304
	goto a
A:
	f = h + e + 273
	goto a
z:
	f = h + e + 243
	goto a
y:
	f = h + e + 212
	goto a
x:
	f = h + e + 181
	goto a
w:
	f = h + e + 151
	goto a
v:
	f = h + e + 120
	goto a
u:
	f = h + e + 90
	goto a
t:
	f = h + e + 59
	goto a
s:
	f = e + 31
	goto a
C:
	U = T + -1
	G = base.I32_wrap_i64(U) & 65535
	av = base.I32_div_u_s(G, int32(100))
	aw = base.I32_div_u_s(G, int32(400))
	V = int64(uint64(U)>>2) - base.I64_extend_i32_u(av) + base.I64_extend_i32_u(aw) + 1
	goto D
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, K, L, n, s, t, N, f, O, u, P, Q, R, g, v int32
	var w, j, S, T, U, V, W, k, x, X, y, c, Y, l, Z, z int32
	var aa, ab, o, A, B, ac, h, p, ad, ae, e, C, af, ag, ah, D int32
	var E, ai, aj, q, r, F, G, d, H, I, i int32
	var ak, al, am, an int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K != 1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if L != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if s != 0 {
		goto e
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
f:
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
g:
	w = m.Env.PyType_GetName(m, g)
	a = m.M
	if w != 0 {
		goto h
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto i
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	if U == 2 {
		goto j
	}
	Fn187(m, b+63)
	a = m.M
j:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	if T == W {
		goto k
	}
	k = b + 24
	x = 0
	X = m.G0
	y = 48
	c = X - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn3039(m, c+36, c+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = an
	m.G0 = c + y
l:
	ac = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l2, ac+205836, 20)
	a = m.M
	if ad == 0 {
		d = e
		goto a
	}
	if p == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == 0 {
		goto n
	}
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af == 0 {
		d = e
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	d = e
a:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		i = d
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
b:
	m.G0 = b + 64
	return i
k:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	ai = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(ai+41)<<32 | base.I64_extend_i32_u(b+12)
	aj = m.G1
	q = Fn421(m, l2, l3, aj+30804, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		d = q
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = q
	goto a
i:
	Fn189(m, b+24)
	a = m.M
	goto l
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn423(m, b+16, l)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	o = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l2, z, aa)
	a = m.M
	if Z < 1 {
		goto o
	}
	m.Env.Free(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		i = o
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = o
	goto b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(n+4)))
	R = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, s, Q, R)
	a = m.M
	goto f
d:
	t = m.G1
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 205095
	O = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(O+u)<<32 | base.I64_extend_i32_u(f)
	P = m.G1
	Fn217(m, P+3861, f+u, t+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	if !(0 < ah) {
		Fn224(m, h)
		a = m.M
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		d = e
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = e
	goto a
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, i, q, j, K, L, N, r, O, d, s, e, f, P, Q int32
	var R, S, T, g, t, U, u, c, V, k, l, v, w, x, h, y int32
	var z int32
	var W, X, Y, Z, aa, A, B, C, D, n, E, F, o, ab, G, ac int64
	var ad, p, H, ae, I, af, ag, ah, ai int64
	J = m.G0
	b = J - 96
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(i) {
		goto d
	}
	q = 0
e:
	switch q {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	k = i & 1
	if k != 0 {
		goto h
	}
	B = 0 - A
i:
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if k != 0 {
		goto j
	}
	D = 0 - C
k:
	n = B*86400 + D
	E = 0
	m.Env.X__multi3(m, b, n, n>>63, int64(1000000), E)
	a = m.M
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k != 0 {
		goto l
	}
	o = E - F
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	if ab != G>>63 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(G+o), float64(1e+06))
a:
	m.G0 = b + 96
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if e != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 56
	af = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	goto a
p:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn189(m, b+56)
	a = m.M
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	ad = int64(*(*int32)(unsafe.Add(a, uint32(l)+16)))
	p = ac*86400 + ad
	H = 63
	m.Env.X__multi3(m, b+16, p, p>>(uint(H)%64), int64(1000000), int64(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ae != I>>(uint(H)%64) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(I+base.I64_extend_i32_s(v)), float64(1e+06))
	goto a
g:
	j = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 95
	if K != 2 {
		goto s
	}
	r = j + 501956
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	e = m.Env.PyObject_VectorcallMethod(m, d, b+36, int32(-2147483647), int32(0))
	a = m.M
	if e != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto q
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if R == 2 {
		goto v
	}
	Fn187(m, b+95)
	a = m.M
v:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	if Q == T {
		goto p
	}
	g = b + 56
	t = 0
	U = m.G0
	u = 48
	c = U - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(V)
	Fn3039(m, c+36, c+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	m.G0 = c + u
	goto b
d:
	q = i + -1
	goto e
s:
	L = m.G1
	N = Fn272(m, L+501952, b+36)
	a = m.M
	r = N
	goto t
h:
	B = A
	goto i
j:
	D = C
	goto k
l:
	o = F
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i64_s(o), float64(1e+06)), base.F64_convert_i64_s(n))
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i32_s(v), float64(1e+06)), base.F64_convert_i64_s(p))
	goto a
o:
	Fn349(m, l0, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, c, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, d, f, U, g, h, i, b int32
	j = m.G0
	e = j - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch l3&255 + -1 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S != c {
		goto a
	}
	b = 0
b:
	m.G0 = e + 16
	return b
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if d != 0 {
		goto J
	}
	b = 2
	goto b
K:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if T != c {
		goto a
	}
	b = 1
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if R != c {
		goto a
	}
	b = 0
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q != c {
		goto a
	}
	b = 0
	goto b
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != c {
		goto a
	}
	b = 0
	goto b
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != c {
		goto a
	}
	b = 0
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != c {
		goto a
	}
	b = 0
	goto b
D:
	L = Fn326(m, l1)
	a = m.M
	if L == 0 {
		goto a
	}
	b = 0
	goto b
C:
	K = Fn325(m, l1)
	a = m.M
	if K == 0 {
		goto a
	}
	b = 0
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if J != c {
		goto a
	}
	b = 0
	goto b
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != c {
		goto a
	}
	b = 0
	goto b
z:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if H != c {
		goto a
	}
	b = 0
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != c {
		goto a
	}
	b = 0
	goto b
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F != c {
		goto a
	}
	b = 0
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if E != c {
		goto a
	}
	b = 0
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != c {
		goto a
	}
	b = 0
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != c {
		goto a
	}
	b = 0
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B != c {
		goto a
	}
	b = 0
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if A != c {
		goto a
	}
	b = 0
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != c {
		goto a
	}
	b = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y != c {
		goto a
	}
	b = 0
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if x != c {
		goto a
	}
	b = 0
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w != c {
		goto a
	}
	b = 0
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v != c {
		goto a
	}
	b = 0
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if u != c {
		goto a
	}
	b = 0
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t != c {
		goto a
	}
	b = 0
	goto b
k:
	if l1 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s != c {
		goto a
	}
	b = 0
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r != c {
		goto a
	}
	b = 0
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != c {
		goto a
	}
	b = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != c {
		goto a
	}
	b = 0
	goto b
g:
	if l1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != c {
		goto a
	}
	b = 0
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != c {
		goto K
	}
	b = 0
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l != c {
		goto a
	}
	b = 0
	goto b
d:
	if l1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != c {
		goto a
	}
	b = 0
	goto b
J:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	U = Fn532(m, l0, 0, e+12, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if U&255 == 2 {
		goto M
	}
	i = 1
N:
	b = i
	goto b
M:
	i = 2
	goto N
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, t, o, aV, d, u, ae, af, aW, ag, ah, v, w, aX, aY, aZ int32
	var a0, a1, x, ai, aj, a2, c, p, b, y, z, ak, A, a3, al, B int32
	var q, am, k, a4, l, a5, an, a6, e, C, ao, ap, a7, aq, ar, D int32
	var E, a8, a9, ba, bb, bc, bd, F, as, at, r, be, s, bf, f, G int32
	var au, av, bg, aw, ax, H, I, bh, bi, bj, bk, bl, J, bm, bn, bo int32
	var bp, bq, n, br, ay, bs, g, K, az, aA, bt, aB, aC, L, N, bu int32
	var bv, bw, bx, by, bz, O, P, aD, h, Q, R, bA, bB, aE, bC, bD int32
	var bE, aF, aG, bF, i, S, aH, aI, bG, aJ, aK, T, U, bH, bI, bJ int32
	var bK, bL, bM, V, W, X, aL, bN, aM, aN, bO, j, Y, aO, aP, bP int32
	var aQ, aR, Z, aa, bQ, bR, bS, bT, bU, bV, ab, ac, aS, bW, ad, aT int32
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU != t {
		x = t
		goto b
	}
	o = 1
	aV = m.G0
	d = aV - 16
	m.G0 = d
	u = o + t
	if uint32(o) <= uint32(u) {
		goto n
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = 34
	*(*uint8)(unsafe.Add(a, uint32(aj+x))) = uint8(a2)
	c = ai
	p = aj
	b = 0
	y = l2
o:
	z = 0
p:
	ak = y + z
	if ak == l2+l3 {
		goto q
	}
	A = z + 1
	a3 = m.G1
	al = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(a3+al+B))))
	if q == al {
		z = A
		goto p
	}
	am = b + A
	k = am + -1
	if uint32(k) <= uint32(b) {
		h = c
		Q = p
		goto c
	}
	if uint32(l3) < uint32(k) {
		goto a
	}
	if b != 0 {
		goto r
	}
s:
	if k == l3 {
		goto t
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(l2+k))))
	if bq <= -65 {
		goto a
	}
t:
	n = k - b
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) <= uint32(br-c) {
		O = c
		P = p
		goto d
	}
	ay = 1
	bs = m.G0
	g = bs - 16
	m.G0 = g
	K = n + c
	if uint32(n) <= uint32(K) {
		goto u
	}
	az = 0
	Fn257(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = a1
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(u) < uint32(ah) {
		goto w
	}
	v = u
x:
	if uint32(v) < uint32(ag) {
		goto y
	}
	w = v
z:
	Fn259(m, d+4, af, aW, w, o, o)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX != 1 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = ah
	goto x
y:
	w = ag
	goto z
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a0
	m.G0 = d + 16
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	c = ad
	p = aT
	b = am
	y = y + A
	goto o
f:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(bN-h) {
		ab = h
		ac = Q
		goto g
	}
	aM = 2
	aN = 1
	bO = m.G0
	j = bO - 16
	m.G0 = j
	Y = aM + h
	if uint32(aM) <= uint32(Y) {
		goto B
	}
	aO = 0
	Fn257(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if q == 34 {
		goto f
	}
	aL = m.G1
	Fn217(m, aL+211140, 81, aL+493816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if int32(1)<<(uint(R)%32)&21234753 != 0 {
		goto f
	}
	if R != 25 {
		goto h
	}
	bB = m.G1
	aE = bB + 477012
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE+B&15))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(B)>>4)))))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 5 < uint32(bE-h) {
		V = h
		W = Q
		goto i
	}
	aF = 6
	aG = 1
	bF = m.G0
	i = bF - 16
	m.G0 = i
	S = aF + h
	if uint32(aF) <= uint32(S) {
		goto D
	}
	aH = 0
	Fn257(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bA = m.G1
	Fn2784(m, l2, l3, b, k, bA+493800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = q + -92
	if uint32(R) <= 25 {
		goto C
	}
	goto h
j:
	bp = m.G1
	Fn2784(m, l2, l3, b, l3, bp+493832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if -65 < bo {
		goto s
	}
	goto a
q:
	if l3 == b {
		r = c
		goto k
	}
	if b == 0 {
		goto E
	}
	if uint32(l3) <= uint32(b) {
		goto j
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if a4 < -64 {
		goto j
	}
E:
	l = l3 - b
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a5-c) {
		F = c
		as = p
		goto l
	}
	an = 1
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	C = l + c
	if uint32(l) <= uint32(C) {
		goto F
	}
	ao = 0
	Fn257(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if be != r {
		J = r
		goto m
	}
	s = 1
	bf = m.G0
	f = bf - 16
	m.G0 = f
	G = s + r
	if uint32(s) <= uint32(G) {
		goto G
	}
	au = 0
	Fn257(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l == 0 {
		goto H
	}
	base.MemoryCopy(m, as+F, l2+b, l)
H:
	at = F + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	r = at
	goto k
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = bd
	as = bc
	goto l
F:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = 8
	ar = ap << 1
	if uint32(C) < uint32(ar) {
		goto J
	}
	D = C
K:
	if uint32(D) < uint32(aq) {
		goto L
	}
	E = D
M:
	Fn259(m, e+4, ap, a7, E, an, an)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 != 1 {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	D = ar
	goto K
L:
	E = aq
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	m.G0 = e + 16
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = 34
	*(*uint8)(unsafe.Add(a, uint32(bm+J))) = uint8(bn)
	return
O:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = bl
	goto m
G:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = 8
	ax = av << 1
	if uint32(G) < uint32(ax) {
		goto P
	}
	H = G
Q:
	if uint32(H) < uint32(aw) {
		goto R
	}
	I = H
S:
	Fn259(m, f+4, av, bg, I, s, s)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bh != 1 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	H = ax
	goto Q
R:
	I = aw
	goto S
T:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk
	m.G0 = f + 16
	goto O
d:
	if n == 0 {
		goto U
	}
	base.MemoryCopy(m, P+O, l2+b, n)
U:
	aD = O + n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	h = aD
	Q = P
	goto c
V:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bz
	P = by
	goto d
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 8
	aC = aA << 1
	if uint32(K) < uint32(aC) {
		goto W
	}
	L = K
X:
	if uint32(L) < uint32(aB) {
		goto Y
	}
	N = L
Z:
	Fn259(m, g+4, aA, bt, N, ay, ay)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bu != 1 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bv, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = aC
	goto X
Y:
	N = aB
	goto Z
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bx
	m.G0 = g + 16
	goto V
i:
	X = W + V
	*(*uint8)(unsafe.Add(a, uint32(X)+5)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(X))) = 808482140
	ad = V + 6
	aT = W
	goto e
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = bM
	W = bL
	goto i
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = 8
	aK = aI << 1
	if uint32(S) < uint32(aK) {
		goto ac
	}
	T = S
ad:
	if uint32(T) < uint32(aJ) {
		goto ae
	}
	U = T
af:
	Fn259(m, i+4, aI, bG, U, aG, aG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bH != 1 {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	T = aK
	goto ad
ae:
	U = aJ
	goto af
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bK
	m.G0 = i + 16
	goto ab
g:
	aS = ac + ab
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(q)
	bW = 92
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bW)
	ad = ab + 2
	aT = ac
	goto e
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = bV
	ac = bU
	goto g
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = 8
	aR = aP << 1
	if uint32(Y) < uint32(aR) {
		goto ai
	}
	Z = Y
aj:
	if uint32(Z) < uint32(aQ) {
		goto ak
	}
	aa = Z
al:
	Fn259(m, j+4, aP, bP, aa, aN, aN)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bQ != 1 {
		goto am
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Z = aR
	goto aj
ak:
	aa = aQ
	goto al
am:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bT
	m.G0 = j + 16
	goto ah
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, aA, E, aB, F, aC, aD, h, G int32
	var aE, d, aF, t, H, aG, u, aH, I, J, K, i, aI, o, L, aJ int32
	var p, aK, v, aL, w, N, aM, x, aN, O, P, aO, aP, aQ, aR, j int32
	var Q, aS, e, aT, y, R, aU, z, aV, S, T, U, k, aW, q, V int32
	var aX, r, aY, A, aZ, B, W, a0, C, a1, X, Y, a2, a3, D, a4 int32
	var c, Z, aa, a5, a6, a7, f, ab, ac, ad, ae, af, ag, g, ah, ai int32
	var aj, ak, al, am, s int32
	var a8, a9, ba, bb, bc, an, l, ao, n, ap, aq, bd, be, bf, bg, bh int64
	var bi, bj, bk int64
	var ar, as, bl, bm float64
	_, _ = aE, aS
	at = m.G0
	b = at - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn475(m, b+48, l2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aw)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	az = Fn476(m, b, b+48)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn644(m, l0, l3, E, aB)
	a = m.M
	if aA == 0 {
		goto c
	}
	m.Env.Free(m, E)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ah) {
		goto o
	}
	ai = 0
p:
	switch ai {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ab) {
		goto r
	}
	ac = 0
s:
	switch ac {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	s = f
	goto b
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn620(m, b, b+88)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto d
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn620(m, b, b+88)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto d
n:
	D = m.G1
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	Z = m.G2
	aq = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(aq)%64) | base.I64_extend_i32_u(c+aa)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(aq)%64) | base.I64_extend_i32_u(c)
	a5 = m.G1
	Fn217(m, a5+3518, c+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn478(m, b+48, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ != 0 {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aR = m.G0
	j = aR - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(as)
	ap = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ap != 9218868437227405312 {
		goto e
	}
	Q = m.G1
	aS = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aT-y) {
		z = y
		goto z
	}
	R = 1
	Fn255(m, l3, y, e, R, R)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aU
z:
	if e == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	S = Q + 41899
C:
	base.MemoryCopy(m, aV+z, S, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto c
k:
	Fn477(m, b+48, l2)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto u
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aD = m.G0
	h = aD - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ar)
	ao = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ao != 9218868437227405312 {
		goto g
	}
	G = m.G1
	aE = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(aF-t) {
		u = t
		goto G
	}
	H = 1
	Fn255(m, l3, t, d, H, H)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aG
G:
	if d == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	I = G + 41899
J:
	base.MemoryCopy(m, aH+u, I, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto c
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn620(m, b+32, b+88)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aL-w) {
		x = w
		goto L
	}
	N = 1
	Fn255(m, l3, w, 3, N, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = aN + x
	P = m.G1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aP)
	goto h
g:
	J = h + 8
	K = Fn820(m, ar, J)
	a = m.M
	i = K - J
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aI-o) {
		goto M
	}
	L = 1
	Fn255(m, l3, o, i, L, L)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aJ
N:
	if i == 0 {
		v = p
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aK+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ao == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	I = G + 41908
	goto J
M:
	if K == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aZ-B) {
		C = B
		goto P
	}
	W = 1
	Fn255(m, l3, B, 3, W, W)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = a0
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = a1 + C
	Y = m.G1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(a3)
	goto f
e:
	T = j + 8
	U = Fn820(m, as, T)
	a = m.M
	k = U - T
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aW-q) {
		goto Q
	}
	V = 1
	Fn255(m, l3, q, k, V, V)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aX
R:
	if k == 0 {
		A = r
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aY+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ap == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	S = Q + 41908
	goto C
Q:
	if U == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto a
	}
	s = f
	goto b
r:
	ac = ab + -1
	goto s
q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	s = g
	goto b
o:
	ai = ah + -1
	goto p
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ac, ba, K, ad, c, bb, ae, bc, bd, L, E, F, be int32
	var r, N, af, ag, bf, ah, ai, O, P, bg, bh, bi, bj, bk, Q, bl int32
	var bm, bn, aj, bo, bp, ak, bq, u, br, bs, al, d, l, bt, e, am int32
	var bu, bv, v, bw, bx, an, f, n, by, g, ao, bz, bA, bB, bC, w int32
	var ap, bD, s, bE, R, aq, bF, S, bG, ar, as, at, x, bH, G, au int32
	var bI, H, bJ, T, bK, U, av, bL, V, bM, aw, ax, bN, bO, y, bP int32
	var bQ, ay, h, o, bR, i, az, bS, bT, z, bU, bV, aA, j, p, bW int32
	var k, aB, bX, bY, bZ, b0, A, aC, b1, t, b2, W, aD, b3, X, b4 int32
	var aE, aF, aG, B, b5, I, aH, b6, J, b7, Y, b8, Z, aI, b9, aa int32
	var ca, aJ, aK, cb, cc, ab, cd, q, aL, aM, ce int32
	var cf, cg, ch, ci, aN, cj, ck, cl, aO, aP, aQ, cm, cn, co, cp, cq int64
	var aR, aS, aT, cr, cs, aU, C, aV, aW, aX, aY, ct, cu, cv, cw, cx int64
	var aZ, a0, a1, cy, cz, a2, D, a3, a4 int64
	var a5, a6, a7 float64
	_, _ = bD, b1
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	Fn469(m, b+40, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 1 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	Fn620(m, b+24, b+104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
e:
	m.G0 = b + 144
	return
f:
	ab = m.G1
	cd = m.G0
	q = cd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aL = m.G2
	a4 = 32
	aM = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(aL+28)<<(uint(a4)%64) | base.I64_extend_i32_u(q+aM)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(aL+aM)<<(uint(a4)%64) | base.I64_extend_i32_u(q)
	ce = m.G1
	Fn217(m, ce+3518, q+16, ab+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ck = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bb+48)<<32 | base.I64_extend_i32_u(b+120)
	ae = m.G1
	bc = Fn421(m, b+40, ae+517956, ae+3861, b+24)
	a = m.M
	if bc != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	be = m.G0
	r = be - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	af = 0
	Fn257(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bP = base.I32_rem_u_s(y, int32(100))
	if bP == 0 {
		goto s
	}
	ay = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(ay == 0)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bR + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aW = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aY = 0
F:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = (aW*365+base.I64_extend_i32_u(i+-1)&65535+aY)*86400 + -62167219200 - ct + cu*3600 + cv*60 + cw
G:
	a6 = float64(1000)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = base.F64_add(base.F64_mul(base.F64_convert_i64_s(a2), a6), base.F64_div(base.F64_convert_i32_u(bZ), a6))
	b0 = m.G0
	A = b0 - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(a7)
	a3 = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if a3 != 9218868437227405312 {
		goto h
	}
	aC = m.G1
	b1 = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(b2-W) {
		X = W
		goto K
	}
	aD = 1
	Fn255(m, l3, W, t, aD, aD)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = b3
K:
	if t == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	aE = aC + 41899
N:
	base.MemoryCopy(m, b4+X, aE, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	br = base.I32_rem_u_s(u, int32(100))
	if br == 0 {
		goto P
	}
	al = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(al == 0)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bt + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aO = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aQ = 0
ac:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = (aO*365+base.I64_extend_i32_u(e+-1)&65535+aQ)*86400 + -62167219200 - cm + cn*3600 + co*60 + cp
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = base.F64_add(base.F64_div(base.F64_convert_i32_u(bB), float64(1e+06)), base.F64_convert_i64_s(aU))
	bC = m.G0
	w = bC - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(a5)
	aV = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aV != 9218868437227405312 {
		goto j
	}
	ap = m.G1
	bD = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bE-R) {
		S = R
		goto ah
	}
	aq = 1
	Fn255(m, l3, R, s, aq, aq)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bF
ah:
	if s == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	ar = ap + 41899
ak:
	base.MemoryCopy(m, bG+S, ar, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = 84
	*(*uint8)(unsafe.Add(a, uint32(bl+Q))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	bn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bn+49)<<32 | base.I64_extend_i32_u(b+104)
	aj = m.G1
	bo = Fn421(m, b+40, aj+517956, aj+3861, b+24)
	a = m.M
	if bo != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn644(m, l0, l3, ak, bq)
	a = m.M
	if bp == 0 {
		goto e
	}
	m.Env.Free(m, ak)
	a = m.M
	goto e
al:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = bk
	goto g
q:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = 8
	ai = ag << 1
	if uint32(N) < uint32(ai) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(ah) {
		goto ao
	}
	P = O
ap:
	Fn259(m, r+4, ag, bf, P, F, F)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bg != 1 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ai
	goto an
ao:
	P = ah
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bj
	m.G0 = r + 16
	goto al
O:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bw = base.I32_rem_u_s(v, int32(100))
	if bw == 0 {
		goto ar
	}
	an = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(an == 0)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch by + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aR = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aT = 0
aE:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = cq*3600 + ((aR*365+base.I64_extend_i32_u(g+-1)&65535+aT)*86400 + -62167219200) + cr*60 + cs
	goto ad
P:
	bs = base.I32_rem_u_s(u, int32(400))
	al = bs
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aP = aO + -1
	am = base.I32_wrap_i64(aP) & 65535
	bu = base.I32_div_u_s(am, int32(100))
	bv = base.I32_div_u_s(am, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bu) + base.I64_extend_i32_u(bv) + 1
	goto ac
ar:
	bx = base.I32_rem_u_s(v, int32(400))
	an = bx
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aS = aR + -1
	ao = base.I32_wrap_i64(aS) & 65535
	bz = base.I32_div_u_s(ao, int32(100))
	bA = base.I32_div_u_s(ao, int32(400))
	aT = int64(uint64(aS)>>2) - base.I64_extend_i32_u(bz) + base.I64_extend_i32_u(bA) + 1
	goto aE
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bK-U) {
		V = U
		goto aG
	}
	av = 1
	Fn255(m, l3, U, 3, av, av)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bL
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = bM + V
	ax = m.G1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(bO)
	goto k
j:
	as = w + 8
	at = Fn820(m, a5, as)
	a = m.M
	x = at - as
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bH-G) {
		goto aH
	}
	au = 1
	Fn255(m, l3, G, x, au, au)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bI
aI:
	if x == 0 {
		T = H
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bJ+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aV == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	ar = ap + 41908
	goto ak
aH:
	if at == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = base.I32_rem_u_s(z, int32(100))
	if bU == 0 {
		goto aJ
	}
	aA = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(aA == 0)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bW + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aZ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	a1 = 0
aW:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = cx*3600 + ((aZ*365+base.I64_extend_i32_u(k+-1)&65535+a1)*86400 + -62167219200) + cy*60 + cz
	goto G
s:
	bQ = base.I32_rem_u_s(y, int32(400))
	ay = bQ
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aX = aW + -1
	az = base.I32_wrap_i64(aX) & 65535
	bS = base.I32_div_u_s(az, int32(100))
	bT = base.I32_div_u_s(az, int32(400))
	aY = int64(uint64(aX)>>2) - base.I64_extend_i32_u(bS) + base.I64_extend_i32_u(bT) + 1
	goto F
aJ:
	bV = base.I32_rem_u_s(z, int32(400))
	aA = bV
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	a0 = aZ + -1
	aB = base.I32_wrap_i64(a0) & 65535
	bX = base.I32_div_u_s(aB, int32(100))
	bY = base.I32_div_u_s(aB, int32(400))
	a1 = int64(uint64(a0)>>2) - base.I64_extend_i32_u(bX) + base.I64_extend_i32_u(bY) + 1
	goto aW
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(b8-Z) {
		aa = Z
		goto aY
	}
	aI = 1
	Fn255(m, l3, Z, 3, aI, aI)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = b9
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = ca + aa
	aK = m.G1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(cc)
	goto i
h:
	aF = A + 8
	aG = Fn820(m, a7, aF)
	a = m.M
	B = aG - aF
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(b5-I) {
		goto aZ
	}
	aH = 1
	Fn255(m, l3, I, B, aH, aH)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = b6
a0:
	if B == 0 {
		Y = J
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, b7+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if a3 == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	aE = aC + 41908
	goto N
aZ:
	if aG == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, aA, E, aB, F, aC, aD, h, G int32
	var aE, d, aF, t, H, aG, u, aH, I, J, K, i, aI, o, L, aJ int32
	var p, aK, v, aL, w, N, aM, x, aN, O, P, aO, aP, aQ, aR, j int32
	var Q, aS, e, aT, y, R, aU, z, aV, S, T, U, k, aW, q, V int32
	var aX, r, aY, A, aZ, B, W, a0, C, a1, X, Y, a2, a3, D, a4 int32
	var c, Z, aa, a5, a6, a7, f, ab, ac, ad, ae, af, ag, g, ah, ai int32
	var aj, ak, al, am, s int32
	var a8, a9, ba, bb, bc, an, l, ao, n, ap, aq, bd, be, bf, bg, bh int64
	var bi, bj, bk int64
	var ar, as, bl, bm float64
	_, _ = aE, aS
	at = m.G0
	b = at - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn475(m, b+48, l2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aw)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	az = Fn476(m, b, b+48)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn673(m, l0, l3, E, aB)
	a = m.M
	if aA == 0 {
		goto c
	}
	m.Env.Free(m, E)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ah) {
		goto o
	}
	ai = 0
p:
	switch ai {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ab) {
		goto r
	}
	ac = 0
s:
	switch ac {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	s = f
	goto b
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn620(m, b, b+88)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto d
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn620(m, b, b+88)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto d
n:
	D = m.G1
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	Z = m.G2
	aq = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(aq)%64) | base.I64_extend_i32_u(c+aa)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(aq)%64) | base.I64_extend_i32_u(c)
	a5 = m.G1
	Fn217(m, a5+3518, c+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn478(m, b+48, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ != 0 {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aR = m.G0
	j = aR - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(as)
	ap = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ap != 9218868437227405312 {
		goto e
	}
	Q = m.G1
	aS = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aT-y) {
		z = y
		goto z
	}
	R = 1
	Fn255(m, l3, y, e, R, R)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aU
z:
	if e == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	S = Q + 41899
C:
	base.MemoryCopy(m, aV+z, S, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto c
k:
	Fn477(m, b+48, l2)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto u
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aD = m.G0
	h = aD - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ar)
	ao = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ao != 9218868437227405312 {
		goto g
	}
	G = m.G1
	aE = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(aF-t) {
		u = t
		goto G
	}
	H = 1
	Fn255(m, l3, t, d, H, H)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aG
G:
	if d == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	I = G + 41899
J:
	base.MemoryCopy(m, aH+u, I, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto c
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn620(m, b+32, b+88)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aL-w) {
		x = w
		goto L
	}
	N = 1
	Fn255(m, l3, w, 3, N, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = aN + x
	P = m.G1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aP)
	goto h
g:
	J = h + 8
	K = Fn820(m, ar, J)
	a = m.M
	i = K - J
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aI-o) {
		goto M
	}
	L = 1
	Fn255(m, l3, o, i, L, L)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aJ
N:
	if i == 0 {
		v = p
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aK+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ao == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	I = G + 41908
	goto J
M:
	if K == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aZ-B) {
		C = B
		goto P
	}
	W = 1
	Fn255(m, l3, B, 3, W, W)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = a0
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = a1 + C
	Y = m.G1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(a3)
	goto f
e:
	T = j + 8
	U = Fn820(m, as, T)
	a = m.M
	k = U - T
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aW-q) {
		goto Q
	}
	V = 1
	Fn255(m, l3, q, k, V, V)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aX
R:
	if k == 0 {
		A = r
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aY+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ap == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	S = Q + 41908
	goto C
Q:
	if U == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto a
	}
	s = f
	goto b
r:
	ac = ab + -1
	goto s
q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	s = g
	goto b
o:
	ai = ah + -1
	goto p
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ac, ba, K, ad, c, bb, ae, bc, bd, L, E, F, be int32
	var r, N, af, ag, bf, ah, ai, O, P, bg, bh, bi, bj, bk, Q, bl int32
	var bm, bn, aj, bo, bp, ak, bq, u, br, bs, al, d, l, bt, e, am int32
	var bu, bv, v, bw, bx, an, f, n, by, g, ao, bz, bA, bB, bC, w int32
	var ap, bD, s, bE, R, aq, bF, S, bG, ar, as, at, x, bH, G, au int32
	var bI, H, bJ, T, bK, U, av, bL, V, bM, aw, ax, bN, bO, y, bP int32
	var bQ, ay, h, o, bR, i, az, bS, bT, z, bU, bV, aA, j, p, bW int32
	var k, aB, bX, bY, bZ, b0, A, aC, b1, t, b2, W, aD, b3, X, b4 int32
	var aE, aF, aG, B, b5, I, aH, b6, J, b7, Y, b8, Z, aI, b9, aa int32
	var ca, aJ, aK, cb, cc, ab, cd, q, aL, aM, ce int32
	var cf, cg, ch, ci, aN, cj, ck, cl, aO, aP, aQ, cm, cn, co, cp, cq int64
	var aR, aS, aT, cr, cs, aU, C, aV, aW, aX, aY, ct, cu, cv, cw, cx int64
	var aZ, a0, a1, cy, cz, a2, D, a3, a4 int64
	var a5, a6, a7 float64
	_, _ = bD, b1
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	Fn469(m, b+40, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 1 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	Fn620(m, b+24, b+104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
e:
	m.G0 = b + 144
	return
f:
	ab = m.G1
	cd = m.G0
	q = cd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aL = m.G2
	a4 = 32
	aM = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(aL+28)<<(uint(a4)%64) | base.I64_extend_i32_u(q+aM)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(aL+aM)<<(uint(a4)%64) | base.I64_extend_i32_u(q)
	ce = m.G1
	Fn217(m, ce+3518, q+16, ab+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ck = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bb+48)<<32 | base.I64_extend_i32_u(b+120)
	ae = m.G1
	bc = Fn421(m, b+40, ae+517956, ae+3861, b+24)
	a = m.M
	if bc != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	be = m.G0
	r = be - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	af = 0
	Fn257(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bP = base.I32_rem_u_s(y, int32(100))
	if bP == 0 {
		goto s
	}
	ay = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(ay == 0)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bR + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aW = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aY = 0
F:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = (aW*365+base.I64_extend_i32_u(i+-1)&65535+aY)*86400 + -62167219200 - ct + cu*3600 + cv*60 + cw
G:
	a6 = float64(1000)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = base.F64_add(base.F64_mul(base.F64_convert_i64_s(a2), a6), base.F64_div(base.F64_convert_i32_u(bZ), a6))
	b0 = m.G0
	A = b0 - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(a7)
	a3 = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if a3 != 9218868437227405312 {
		goto h
	}
	aC = m.G1
	b1 = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(b2-W) {
		X = W
		goto K
	}
	aD = 1
	Fn255(m, l3, W, t, aD, aD)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = b3
K:
	if t == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	aE = aC + 41899
N:
	base.MemoryCopy(m, b4+X, aE, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	br = base.I32_rem_u_s(u, int32(100))
	if br == 0 {
		goto P
	}
	al = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(al == 0)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bt + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aO = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aQ = 0
ac:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = (aO*365+base.I64_extend_i32_u(e+-1)&65535+aQ)*86400 + -62167219200 - cm + cn*3600 + co*60 + cp
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = base.F64_add(base.F64_div(base.F64_convert_i32_u(bB), float64(1e+06)), base.F64_convert_i64_s(aU))
	bC = m.G0
	w = bC - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(a5)
	aV = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aV != 9218868437227405312 {
		goto j
	}
	ap = m.G1
	bD = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bE-R) {
		S = R
		goto ah
	}
	aq = 1
	Fn255(m, l3, R, s, aq, aq)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bF
ah:
	if s == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	ar = ap + 41899
ak:
	base.MemoryCopy(m, bG+S, ar, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = 84
	*(*uint8)(unsafe.Add(a, uint32(bl+Q))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	bn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bn+49)<<32 | base.I64_extend_i32_u(b+104)
	aj = m.G1
	bo = Fn421(m, b+40, aj+517956, aj+3861, b+24)
	a = m.M
	if bo != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn673(m, l0, l3, ak, bq)
	a = m.M
	if bp == 0 {
		goto e
	}
	m.Env.Free(m, ak)
	a = m.M
	goto e
al:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = bk
	goto g
q:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = 8
	ai = ag << 1
	if uint32(N) < uint32(ai) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(ah) {
		goto ao
	}
	P = O
ap:
	Fn259(m, r+4, ag, bf, P, F, F)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bg != 1 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ai
	goto an
ao:
	P = ah
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bj
	m.G0 = r + 16
	goto al
O:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bw = base.I32_rem_u_s(v, int32(100))
	if bw == 0 {
		goto ar
	}
	an = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(an == 0)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch by + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aR = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aT = 0
aE:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = cq*3600 + ((aR*365+base.I64_extend_i32_u(g+-1)&65535+aT)*86400 + -62167219200) + cr*60 + cs
	goto ad
P:
	bs = base.I32_rem_u_s(u, int32(400))
	al = bs
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aP = aO + -1
	am = base.I32_wrap_i64(aP) & 65535
	bu = base.I32_div_u_s(am, int32(100))
	bv = base.I32_div_u_s(am, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bu) + base.I64_extend_i32_u(bv) + 1
	goto ac
ar:
	bx = base.I32_rem_u_s(v, int32(400))
	an = bx
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aS = aR + -1
	ao = base.I32_wrap_i64(aS) & 65535
	bz = base.I32_div_u_s(ao, int32(100))
	bA = base.I32_div_u_s(ao, int32(400))
	aT = int64(uint64(aS)>>2) - base.I64_extend_i32_u(bz) + base.I64_extend_i32_u(bA) + 1
	goto aE
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bK-U) {
		V = U
		goto aG
	}
	av = 1
	Fn255(m, l3, U, 3, av, av)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bL
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = bM + V
	ax = m.G1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(bO)
	goto k
j:
	as = w + 8
	at = Fn820(m, a5, as)
	a = m.M
	x = at - as
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bH-G) {
		goto aH
	}
	au = 1
	Fn255(m, l3, G, x, au, au)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bI
aI:
	if x == 0 {
		T = H
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bJ+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aV == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	ar = ap + 41908
	goto ak
aH:
	if at == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = base.I32_rem_u_s(z, int32(100))
	if bU == 0 {
		goto aJ
	}
	aA = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(aA == 0)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bW + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aZ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	a1 = 0
aW:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = cx*3600 + ((aZ*365+base.I64_extend_i32_u(k+-1)&65535+a1)*86400 + -62167219200) + cy*60 + cz
	goto G
s:
	bQ = base.I32_rem_u_s(y, int32(400))
	ay = bQ
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aX = aW + -1
	az = base.I32_wrap_i64(aX) & 65535
	bS = base.I32_div_u_s(az, int32(100))
	bT = base.I32_div_u_s(az, int32(400))
	aY = int64(uint64(aX)>>2) - base.I64_extend_i32_u(bS) + base.I64_extend_i32_u(bT) + 1
	goto F
aJ:
	bV = base.I32_rem_u_s(z, int32(400))
	aA = bV
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	a0 = aZ + -1
	aB = base.I32_wrap_i64(a0) & 65535
	bX = base.I32_div_u_s(aB, int32(100))
	bY = base.I32_div_u_s(aB, int32(400))
	a1 = int64(uint64(a0)>>2) - base.I64_extend_i32_u(bX) + base.I64_extend_i32_u(bY) + 1
	goto aW
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(b8-Z) {
		aa = Z
		goto aY
	}
	aI = 1
	Fn255(m, l3, Z, 3, aI, aI)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = b9
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = ca + aa
	aK = m.G1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(cc)
	goto i
h:
	aF = A + 8
	aG = Fn820(m, a7, aF)
	a = m.M
	B = aG - aF
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(b5-I) {
		goto aZ
	}
	aH = 1
	Fn255(m, l3, I, B, aH, aH)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = b6
a0:
	if B == 0 {
		Y = J
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, b7+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if a3 == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	aE = aC + 41908
	goto N
aZ:
	if aG == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, aA, E, aB, F, aC, aD, h, G int32
	var aE, d, aF, t, H, aG, u, aH, I, J, K, i, aI, o, L, aJ int32
	var p, aK, v, aL, w, N, aM, x, aN, O, P, aO, aP, aQ, aR, j int32
	var Q, aS, e, aT, y, R, aU, z, aV, S, T, U, k, aW, q, V int32
	var aX, r, aY, A, aZ, B, W, a0, C, a1, X, Y, a2, a3, D, a4 int32
	var c, Z, aa, a5, a6, a7, f, ab, ac, ad, ae, af, ag, g, ah, ai int32
	var aj, ak, al, am, s int32
	var a8, a9, ba, bb, bc, an, l, ao, n, ap, aq, bd, be, bf, bg, bh int64
	var bi, bj, bk int64
	var ar, as, bl, bm float64
	_, _ = aE, aS
	at = m.G0
	b = at - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn475(m, b+48, l2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aw)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	az = Fn476(m, b, b+48)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn715(m, l0, l3, E, aB)
	a = m.M
	if aA == 0 {
		goto c
	}
	m.Env.Free(m, E)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ah) {
		goto o
	}
	ai = 0
p:
	switch ai {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ab) {
		goto r
	}
	ac = 0
s:
	switch ac {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	s = f
	goto b
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn620(m, b, b+88)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto d
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn620(m, b, b+88)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto d
n:
	D = m.G1
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	Z = m.G2
	aq = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(aq)%64) | base.I64_extend_i32_u(c+aa)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(aq)%64) | base.I64_extend_i32_u(c)
	a5 = m.G1
	Fn217(m, a5+3518, c+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn478(m, b+48, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ != 0 {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aR = m.G0
	j = aR - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(as)
	ap = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ap != 9218868437227405312 {
		goto e
	}
	Q = m.G1
	aS = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aT-y) {
		z = y
		goto z
	}
	R = 1
	Fn255(m, l3, y, e, R, R)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aU
z:
	if e == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	S = Q + 41899
C:
	base.MemoryCopy(m, aV+z, S, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto c
k:
	Fn477(m, b+48, l2)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto u
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aD = m.G0
	h = aD - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ar)
	ao = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ao != 9218868437227405312 {
		goto g
	}
	G = m.G1
	aE = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(aF-t) {
		u = t
		goto G
	}
	H = 1
	Fn255(m, l3, t, d, H, H)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aG
G:
	if d == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	I = G + 41899
J:
	base.MemoryCopy(m, aH+u, I, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto c
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn620(m, b+32, b+88)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aL-w) {
		x = w
		goto L
	}
	N = 1
	Fn255(m, l3, w, 3, N, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = aN + x
	P = m.G1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aP)
	goto h
g:
	J = h + 8
	K = Fn820(m, ar, J)
	a = m.M
	i = K - J
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aI-o) {
		goto M
	}
	L = 1
	Fn255(m, l3, o, i, L, L)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aJ
N:
	if i == 0 {
		v = p
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aK+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ao == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	I = G + 41908
	goto J
M:
	if K == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aZ-B) {
		C = B
		goto P
	}
	W = 1
	Fn255(m, l3, B, 3, W, W)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = a0
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = a1 + C
	Y = m.G1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(a3)
	goto f
e:
	T = j + 8
	U = Fn820(m, as, T)
	a = m.M
	k = U - T
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aW-q) {
		goto Q
	}
	V = 1
	Fn255(m, l3, q, k, V, V)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aX
R:
	if k == 0 {
		A = r
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aY+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ap == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	S = Q + 41908
	goto C
Q:
	if U == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto a
	}
	s = f
	goto b
r:
	ac = ab + -1
	goto s
q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	s = g
	goto b
o:
	ai = ah + -1
	goto p
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ac, ba, K, ad, c, bb, ae, bc, bd, L, E, F, be int32
	var r, N, af, ag, bf, ah, ai, O, P, bg, bh, bi, bj, bk, Q, bl int32
	var bm, bn, aj, bo, bp, ak, bq, u, br, bs, al, d, l, bt, e, am int32
	var bu, bv, v, bw, bx, an, f, n, by, g, ao, bz, bA, bB, bC, w int32
	var ap, bD, s, bE, R, aq, bF, S, bG, ar, as, at, x, bH, G, au int32
	var bI, H, bJ, T, bK, U, av, bL, V, bM, aw, ax, bN, bO, y, bP int32
	var bQ, ay, h, o, bR, i, az, bS, bT, z, bU, bV, aA, j, p, bW int32
	var k, aB, bX, bY, bZ, b0, A, aC, b1, t, b2, W, aD, b3, X, b4 int32
	var aE, aF, aG, B, b5, I, aH, b6, J, b7, Y, b8, Z, aI, b9, aa int32
	var ca, aJ, aK, cb, cc, ab, cd, q, aL, aM, ce int32
	var cf, cg, ch, ci, aN, cj, ck, cl, aO, aP, aQ, cm, cn, co, cp, cq int64
	var aR, aS, aT, cr, cs, aU, C, aV, aW, aX, aY, ct, cu, cv, cw, cx int64
	var aZ, a0, a1, cy, cz, a2, D, a3, a4 int64
	var a5, a6, a7 float64
	_, _ = bD, b1
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	Fn469(m, b+40, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 1 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	Fn620(m, b+24, b+104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
e:
	m.G0 = b + 144
	return
f:
	ab = m.G1
	cd = m.G0
	q = cd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aL = m.G2
	a4 = 32
	aM = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(aL+28)<<(uint(a4)%64) | base.I64_extend_i32_u(q+aM)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(aL+aM)<<(uint(a4)%64) | base.I64_extend_i32_u(q)
	ce = m.G1
	Fn217(m, ce+3518, q+16, ab+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ck = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bb+48)<<32 | base.I64_extend_i32_u(b+120)
	ae = m.G1
	bc = Fn421(m, b+40, ae+517956, ae+3861, b+24)
	a = m.M
	if bc != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	be = m.G0
	r = be - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	af = 0
	Fn257(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bP = base.I32_rem_u_s(y, int32(100))
	if bP == 0 {
		goto s
	}
	ay = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(ay == 0)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bR + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aW = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aY = 0
F:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = (aW*365+base.I64_extend_i32_u(i+-1)&65535+aY)*86400 + -62167219200 - ct + cu*3600 + cv*60 + cw
G:
	a6 = float64(1000)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = base.F64_add(base.F64_mul(base.F64_convert_i64_s(a2), a6), base.F64_div(base.F64_convert_i32_u(bZ), a6))
	b0 = m.G0
	A = b0 - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(a7)
	a3 = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if a3 != 9218868437227405312 {
		goto h
	}
	aC = m.G1
	b1 = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(b2-W) {
		X = W
		goto K
	}
	aD = 1
	Fn255(m, l3, W, t, aD, aD)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = b3
K:
	if t == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	aE = aC + 41899
N:
	base.MemoryCopy(m, b4+X, aE, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	br = base.I32_rem_u_s(u, int32(100))
	if br == 0 {
		goto P
	}
	al = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(al == 0)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bt + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aO = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aQ = 0
ac:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = (aO*365+base.I64_extend_i32_u(e+-1)&65535+aQ)*86400 + -62167219200 - cm + cn*3600 + co*60 + cp
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = base.F64_add(base.F64_div(base.F64_convert_i32_u(bB), float64(1e+06)), base.F64_convert_i64_s(aU))
	bC = m.G0
	w = bC - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(a5)
	aV = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aV != 9218868437227405312 {
		goto j
	}
	ap = m.G1
	bD = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bE-R) {
		S = R
		goto ah
	}
	aq = 1
	Fn255(m, l3, R, s, aq, aq)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bF
ah:
	if s == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	ar = ap + 41899
ak:
	base.MemoryCopy(m, bG+S, ar, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = 84
	*(*uint8)(unsafe.Add(a, uint32(bl+Q))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	bn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bn+49)<<32 | base.I64_extend_i32_u(b+104)
	aj = m.G1
	bo = Fn421(m, b+40, aj+517956, aj+3861, b+24)
	a = m.M
	if bo != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn715(m, l0, l3, ak, bq)
	a = m.M
	if bp == 0 {
		goto e
	}
	m.Env.Free(m, ak)
	a = m.M
	goto e
al:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = bk
	goto g
q:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = 8
	ai = ag << 1
	if uint32(N) < uint32(ai) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(ah) {
		goto ao
	}
	P = O
ap:
	Fn259(m, r+4, ag, bf, P, F, F)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bg != 1 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ai
	goto an
ao:
	P = ah
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bj
	m.G0 = r + 16
	goto al
O:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bw = base.I32_rem_u_s(v, int32(100))
	if bw == 0 {
		goto ar
	}
	an = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(an == 0)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch by + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aR = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aT = 0
aE:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = cq*3600 + ((aR*365+base.I64_extend_i32_u(g+-1)&65535+aT)*86400 + -62167219200) + cr*60 + cs
	goto ad
P:
	bs = base.I32_rem_u_s(u, int32(400))
	al = bs
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aP = aO + -1
	am = base.I32_wrap_i64(aP) & 65535
	bu = base.I32_div_u_s(am, int32(100))
	bv = base.I32_div_u_s(am, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bu) + base.I64_extend_i32_u(bv) + 1
	goto ac
ar:
	bx = base.I32_rem_u_s(v, int32(400))
	an = bx
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aS = aR + -1
	ao = base.I32_wrap_i64(aS) & 65535
	bz = base.I32_div_u_s(ao, int32(100))
	bA = base.I32_div_u_s(ao, int32(400))
	aT = int64(uint64(aS)>>2) - base.I64_extend_i32_u(bz) + base.I64_extend_i32_u(bA) + 1
	goto aE
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bK-U) {
		V = U
		goto aG
	}
	av = 1
	Fn255(m, l3, U, 3, av, av)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bL
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = bM + V
	ax = m.G1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(bO)
	goto k
j:
	as = w + 8
	at = Fn820(m, a5, as)
	a = m.M
	x = at - as
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bH-G) {
		goto aH
	}
	au = 1
	Fn255(m, l3, G, x, au, au)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bI
aI:
	if x == 0 {
		T = H
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bJ+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aV == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	ar = ap + 41908
	goto ak
aH:
	if at == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = base.I32_rem_u_s(z, int32(100))
	if bU == 0 {
		goto aJ
	}
	aA = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(aA == 0)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bW + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aZ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	a1 = 0
aW:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = cx*3600 + ((aZ*365+base.I64_extend_i32_u(k+-1)&65535+a1)*86400 + -62167219200) + cy*60 + cz
	goto G
s:
	bQ = base.I32_rem_u_s(y, int32(400))
	ay = bQ
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aX = aW + -1
	az = base.I32_wrap_i64(aX) & 65535
	bS = base.I32_div_u_s(az, int32(100))
	bT = base.I32_div_u_s(az, int32(400))
	aY = int64(uint64(aX)>>2) - base.I64_extend_i32_u(bS) + base.I64_extend_i32_u(bT) + 1
	goto F
aJ:
	bV = base.I32_rem_u_s(z, int32(400))
	aA = bV
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	a0 = aZ + -1
	aB = base.I32_wrap_i64(a0) & 65535
	bX = base.I32_div_u_s(aB, int32(100))
	bY = base.I32_div_u_s(aB, int32(400))
	a1 = int64(uint64(a0)>>2) - base.I64_extend_i32_u(bX) + base.I64_extend_i32_u(bY) + 1
	goto aW
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(b8-Z) {
		aa = Z
		goto aY
	}
	aI = 1
	Fn255(m, l3, Z, 3, aI, aI)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = b9
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = ca + aa
	aK = m.G1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(cc)
	goto i
h:
	aF = A + 8
	aG = Fn820(m, a7, aF)
	a = m.M
	B = aG - aF
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(b5-I) {
		goto aZ
	}
	aH = 1
	Fn255(m, l3, I, B, aH, aH)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = b6
a0:
	if B == 0 {
		Y = J
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, b7+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if a3 == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	aE = aC + 41908
	goto N
aZ:
	if aG == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, t, o, aV, d, u, ae, af, aW, ag, ah, v, w, aX, aY, aZ int32
	var a0, a1, x, ai, aj, a2, c, p, b, y, z, ak, A, a3, al, B int32
	var q, am, k, a4, l, a5, an, a6, e, C, ao, ap, a7, aq, ar, D int32
	var E, a8, a9, ba, bb, bc, bd, F, as, at, r, be, s, bf, f, G int32
	var au, av, bg, aw, ax, H, I, bh, bi, bj, bk, bl, J, bm, bn, bo int32
	var bp, bq, n, br, ay, bs, g, K, az, aA, bt, aB, aC, L, N, bu int32
	var bv, bw, bx, by, bz, O, P, aD, h, Q, R, bA, bB, aE, bC, bD int32
	var bE, aF, aG, bF, i, S, aH, aI, bG, aJ, aK, T, U, bH, bI, bJ int32
	var bK, bL, bM, V, W, X, aL, bN, aM, aN, bO, j, Y, aO, aP, bP int32
	var aQ, aR, Z, aa, bQ, bR, bS, bT, bU, bV, ab, ac, aS, bW, ad, aT int32
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU != t {
		x = t
		goto b
	}
	o = 1
	aV = m.G0
	d = aV - 16
	m.G0 = d
	u = o + t
	if uint32(o) <= uint32(u) {
		goto n
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = 34
	*(*uint8)(unsafe.Add(a, uint32(aj+x))) = uint8(a2)
	c = ai
	p = aj
	b = 0
	y = l2
o:
	z = 0
p:
	ak = y + z
	if ak == l2+l3 {
		goto q
	}
	A = z + 1
	a3 = m.G1
	al = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(a3+al+B))))
	if q == al {
		z = A
		goto p
	}
	am = b + A
	k = am + -1
	if uint32(k) <= uint32(b) {
		h = c
		Q = p
		goto c
	}
	if uint32(l3) < uint32(k) {
		goto a
	}
	if b != 0 {
		goto r
	}
s:
	if k == l3 {
		goto t
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(l2+k))))
	if bq <= -65 {
		goto a
	}
t:
	n = k - b
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) <= uint32(br-c) {
		O = c
		P = p
		goto d
	}
	ay = 1
	bs = m.G0
	g = bs - 16
	m.G0 = g
	K = n + c
	if uint32(n) <= uint32(K) {
		goto u
	}
	az = 0
	Fn257(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = a1
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(u) < uint32(ah) {
		goto w
	}
	v = u
x:
	if uint32(v) < uint32(ag) {
		goto y
	}
	w = v
z:
	Fn259(m, d+4, af, aW, w, o, o)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX != 1 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = ah
	goto x
y:
	w = ag
	goto z
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a0
	m.G0 = d + 16
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	c = ad
	p = aT
	b = am
	y = y + A
	goto o
f:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(bN-h) {
		ab = h
		ac = Q
		goto g
	}
	aM = 2
	aN = 1
	bO = m.G0
	j = bO - 16
	m.G0 = j
	Y = aM + h
	if uint32(aM) <= uint32(Y) {
		goto B
	}
	aO = 0
	Fn257(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if q == 34 {
		goto f
	}
	aL = m.G1
	Fn217(m, aL+211140, 81, aL+493816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if int32(1)<<(uint(R)%32)&21234753 != 0 {
		goto f
	}
	if R != 25 {
		goto h
	}
	bB = m.G1
	aE = bB + 477012
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE+B&15))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(B)>>4)))))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 5 < uint32(bE-h) {
		V = h
		W = Q
		goto i
	}
	aF = 6
	aG = 1
	bF = m.G0
	i = bF - 16
	m.G0 = i
	S = aF + h
	if uint32(aF) <= uint32(S) {
		goto D
	}
	aH = 0
	Fn257(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bA = m.G1
	Fn2784(m, l2, l3, b, k, bA+493800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = q + -92
	if uint32(R) <= 25 {
		goto C
	}
	goto h
j:
	bp = m.G1
	Fn2784(m, l2, l3, b, l3, bp+493832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if -65 < bo {
		goto s
	}
	goto a
q:
	if l3 == b {
		r = c
		goto k
	}
	if b == 0 {
		goto E
	}
	if uint32(l3) <= uint32(b) {
		goto j
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if a4 < -64 {
		goto j
	}
E:
	l = l3 - b
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a5-c) {
		F = c
		as = p
		goto l
	}
	an = 1
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	C = l + c
	if uint32(l) <= uint32(C) {
		goto F
	}
	ao = 0
	Fn257(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if be != r {
		J = r
		goto m
	}
	s = 1
	bf = m.G0
	f = bf - 16
	m.G0 = f
	G = s + r
	if uint32(s) <= uint32(G) {
		goto G
	}
	au = 0
	Fn257(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l == 0 {
		goto H
	}
	base.MemoryCopy(m, as+F, l2+b, l)
H:
	at = F + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	r = at
	goto k
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = bd
	as = bc
	goto l
F:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = 8
	ar = ap << 1
	if uint32(C) < uint32(ar) {
		goto J
	}
	D = C
K:
	if uint32(D) < uint32(aq) {
		goto L
	}
	E = D
M:
	Fn259(m, e+4, ap, a7, E, an, an)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 != 1 {
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	D = ar
	goto K
L:
	E = aq
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	m.G0 = e + 16
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = 34
	*(*uint8)(unsafe.Add(a, uint32(bm+J))) = uint8(bn)
	return
O:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = bl
	goto m
G:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = 8
	ax = av << 1
	if uint32(G) < uint32(ax) {
		goto P
	}
	H = G
Q:
	if uint32(H) < uint32(aw) {
		goto R
	}
	I = H
S:
	Fn259(m, f+4, av, bg, I, s, s)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bh != 1 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	H = ax
	goto Q
R:
	I = aw
	goto S
T:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk
	m.G0 = f + 16
	goto O
d:
	if n == 0 {
		goto U
	}
	base.MemoryCopy(m, P+O, l2+b, n)
U:
	aD = O + n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	h = aD
	Q = P
	goto c
V:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bz
	P = by
	goto d
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 8
	aC = aA << 1
	if uint32(K) < uint32(aC) {
		goto W
	}
	L = K
X:
	if uint32(L) < uint32(aB) {
		goto Y
	}
	N = L
Z:
	Fn259(m, g+4, aA, bt, N, ay, ay)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bu != 1 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bv, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = aC
	goto X
Y:
	N = aB
	goto Z
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bx
	m.G0 = g + 16
	goto V
i:
	X = W + V
	*(*uint8)(unsafe.Add(a, uint32(X)+5)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(X))) = 808482140
	ad = V + 6
	aT = W
	goto e
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = bM
	W = bL
	goto i
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = 8
	aK = aI << 1
	if uint32(S) < uint32(aK) {
		goto ac
	}
	T = S
ad:
	if uint32(T) < uint32(aJ) {
		goto ae
	}
	U = T
af:
	Fn259(m, i+4, aI, bG, U, aG, aG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bH != 1 {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	T = aK
	goto ad
ae:
	U = aJ
	goto af
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bK
	m.G0 = i + 16
	goto ab
g:
	aS = ac + ab
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(q)
	bW = 92
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bW)
	ad = ab + 2
	aT = ac
	goto e
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = bV
	ac = bU
	goto g
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = 8
	aR = aP << 1
	if uint32(Y) < uint32(aR) {
		goto ai
	}
	Z = Y
aj:
	if uint32(Z) < uint32(aQ) {
		goto ak
	}
	aa = Z
al:
	Fn259(m, j+4, aP, bP, aa, aN, aN)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bQ != 1 {
		goto am
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Z = aR
	goto aj
ak:
	aa = aQ
	goto al
am:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bT
	m.G0 = j + 16
	goto ah
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, aA, E, aB, F, aC, aD, h, G int32
	var aE, d, aF, t, H, aG, u, aH, I, J, K, i, aI, o, L, aJ int32
	var p, aK, v, aL, w, N, aM, x, aN, O, P, aO, aP, aQ, aR, j int32
	var Q, aS, e, aT, y, R, aU, z, aV, S, T, U, k, aW, q, V int32
	var aX, r, aY, A, aZ, B, W, a0, C, a1, X, Y, a2, a3, D, a4 int32
	var c, Z, aa, a5, a6, a7, f, ab, ac, ad, ae, af, ag, g, ah, ai int32
	var aj, ak, al, am, s int32
	var a8, a9, ba, bb, bc, an, l, ao, n, ap, aq, bd, be, bf, bg, bh int64
	var bi, bj, bk int64
	var ar, as, bl, bm float64
	_, _ = aE, aS
	at = m.G0
	b = at - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn475(m, b+48, l2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au != 0 {
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aw)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	az = Fn476(m, b, b+48)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn742(m, l0, l3, E, aB)
	a = m.M
	if aA == 0 {
		goto c
	}
	m.Env.Free(m, E)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ah) {
		goto o
	}
	ai = 0
p:
	switch ai {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(ab) {
		goto r
	}
	ac = 0
s:
	switch ac {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	s = f
	goto b
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn620(m, b, b+88)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto d
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn620(m, b, b+88)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto d
n:
	D = m.G1
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	Z = m.G2
	aq = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(aq)%64) | base.I64_extend_i32_u(c+aa)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(aq)%64) | base.I64_extend_i32_u(c)
	a5 = m.G1
	Fn217(m, a5+3518, c+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn478(m, b+48, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ != 0 {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aR = m.G0
	j = aR - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(as)
	ap = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ap != 9218868437227405312 {
		goto e
	}
	Q = m.G1
	aS = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aT-y) {
		z = y
		goto z
	}
	R = 1
	Fn255(m, l3, y, e, R, R)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aU
z:
	if e == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	S = Q + 41899
C:
	base.MemoryCopy(m, aV+z, S, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto c
k:
	Fn477(m, b+48, l2)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto u
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aD = m.G0
	h = aD - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ar)
	ao = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ao != 9218868437227405312 {
		goto g
	}
	G = m.G1
	aE = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(aF-t) {
		u = t
		goto G
	}
	H = 1
	Fn255(m, l3, t, d, H, H)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aG
G:
	if d == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	I = G + 41899
J:
	base.MemoryCopy(m, aH+u, I, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto c
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn620(m, b+32, b+88)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aL-w) {
		x = w
		goto L
	}
	N = 1
	Fn255(m, l3, w, 3, N, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	O = aN + x
	P = m.G1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(aP)
	goto h
g:
	J = h + 8
	K = Fn820(m, ar, J)
	a = m.M
	i = K - J
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aI-o) {
		goto M
	}
	L = 1
	Fn255(m, l3, o, i, L, L)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aJ
N:
	if i == 0 {
		v = p
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aK+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ao == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	I = G + 41908
	goto J
M:
	if K == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aZ-B) {
		C = B
		goto P
	}
	W = 1
	Fn255(m, l3, B, 3, W, W)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = a0
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = a1 + C
	Y = m.G1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(a3)
	goto f
e:
	T = j + 8
	U = Fn820(m, as, T)
	a = m.M
	k = U - T
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aW-q) {
		goto Q
	}
	V = 1
	Fn255(m, l3, q, k, V, V)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aX
R:
	if k == 0 {
		A = r
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aY+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ap == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	S = Q + 41908
	goto C
Q:
	if U == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto a
	}
	s = f
	goto b
r:
	ac = ab + -1
	goto s
q:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	s = g
	goto b
o:
	ai = ah + -1
	goto p
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ac, ba, K, ad, c, bb, ae, bc, bd, L, E, F, be int32
	var r, N, af, ag, bf, ah, ai, O, P, bg, bh, bi, bj, bk, Q, bl int32
	var bm, bn, aj, bo, bp, ak, bq, u, br, bs, al, d, l, bt, e, am int32
	var bu, bv, v, bw, bx, an, f, n, by, g, ao, bz, bA, bB, bC, w int32
	var ap, bD, s, bE, R, aq, bF, S, bG, ar, as, at, x, bH, G, au int32
	var bI, H, bJ, T, bK, U, av, bL, V, bM, aw, ax, bN, bO, y, bP int32
	var bQ, ay, h, o, bR, i, az, bS, bT, z, bU, bV, aA, j, p, bW int32
	var k, aB, bX, bY, bZ, b0, A, aC, b1, t, b2, W, aD, b3, X, b4 int32
	var aE, aF, aG, B, b5, I, aH, b6, J, b7, Y, b8, Z, aI, b9, aa int32
	var ca, aJ, aK, cb, cc, ab, cd, q, aL, aM, ce int32
	var cf, cg, ch, ci, aN, cj, ck, cl, aO, aP, aQ, cm, cn, co, cp, cq int64
	var aR, aS, aT, cr, cs, aU, C, aV, aW, aX, aY, ct, cu, cv, cw, cx int64
	var aZ, a0, a1, cy, cz, a2, D, a3, a4 int64
	var a5, a6, a7 float64
	_, _ = bD, b1
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	Fn469(m, b+40, l2)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 1 {
		goto n
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	Fn620(m, b+24, b+104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
e:
	m.G0 = b + 144
	return
f:
	ab = m.G1
	cd = m.G0
	q = cd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aL = m.G2
	a4 = 32
	aM = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(aL+28)<<(uint(a4)%64) | base.I64_extend_i32_u(q+aM)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(aL+aM)<<(uint(a4)%64) | base.I64_extend_i32_u(q)
	ce = m.G1
	Fn217(m, ce+3518, q+16, ab+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ck = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bb+48)<<32 | base.I64_extend_i32_u(b+120)
	ae = m.G1
	bc = Fn421(m, b+40, ae+517956, ae+3861, b+24)
	a = m.M
	if bc != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	be = m.G0
	r = be - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	af = 0
	Fn257(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bP = base.I32_rem_u_s(y, int32(100))
	if bP == 0 {
		goto s
	}
	ay = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(ay == 0)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bR + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aW = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aY = 0
F:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = (aW*365+base.I64_extend_i32_u(i+-1)&65535+aY)*86400 + -62167219200 - ct + cu*3600 + cv*60 + cw
G:
	a6 = float64(1000)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = base.F64_add(base.F64_mul(base.F64_convert_i64_s(a2), a6), base.F64_div(base.F64_convert_i32_u(bZ), a6))
	b0 = m.G0
	A = b0 - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(a7)
	a3 = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if a3 != 9218868437227405312 {
		goto h
	}
	aC = m.G1
	b1 = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(b2-W) {
		X = W
		goto K
	}
	aD = 1
	Fn255(m, l3, W, t, aD, aD)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = b3
K:
	if t == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	aE = aC + 41899
N:
	base.MemoryCopy(m, b4+X, aE, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	br = base.I32_rem_u_s(u, int32(100))
	if br == 0 {
		goto P
	}
	al = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(al == 0)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bt + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aO = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aQ = 0
ac:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = (aO*365+base.I64_extend_i32_u(e+-1)&65535+aQ)*86400 + -62167219200 - cm + cn*3600 + co*60 + cp
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = base.F64_add(base.F64_div(base.F64_convert_i32_u(bB), float64(1e+06)), base.F64_convert_i64_s(aU))
	bC = m.G0
	w = bC - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(a5)
	aV = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aV != 9218868437227405312 {
		goto j
	}
	ap = m.G1
	bD = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bE-R) {
		S = R
		goto ah
	}
	aq = 1
	Fn255(m, l3, R, s, aq, aq)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bF
ah:
	if s == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	ar = ap + 41899
ak:
	base.MemoryCopy(m, bG+S, ar, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = 84
	*(*uint8)(unsafe.Add(a, uint32(bl+Q))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	bn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bn+49)<<32 | base.I64_extend_i32_u(b+104)
	aj = m.G1
	bo = Fn421(m, b+40, aj+517956, aj+3861, b+24)
	a = m.M
	if bo != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn742(m, l0, l3, ak, bq)
	a = m.M
	if bp == 0 {
		goto e
	}
	m.Env.Free(m, ak)
	a = m.M
	goto e
al:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = bk
	goto g
q:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = 8
	ai = ag << 1
	if uint32(N) < uint32(ai) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(ah) {
		goto ao
	}
	P = O
ap:
	Fn259(m, r+4, ag, bf, P, F, F)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bg != 1 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ai
	goto an
ao:
	P = ah
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bj
	m.G0 = r + 16
	goto al
O:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bw = base.I32_rem_u_s(v, int32(100))
	if bw == 0 {
		goto ar
	}
	an = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(an == 0)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch by + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aR = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aT = 0
aE:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aU = cq*3600 + ((aR*365+base.I64_extend_i32_u(g+-1)&65535+aT)*86400 + -62167219200) + cr*60 + cs
	goto ad
P:
	bs = base.I32_rem_u_s(u, int32(400))
	al = bs
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aP = aO + -1
	am = base.I32_wrap_i64(aP) & 65535
	bu = base.I32_div_u_s(am, int32(100))
	bv = base.I32_div_u_s(am, int32(400))
	aQ = int64(uint64(aP)>>2) - base.I64_extend_i32_u(bu) + base.I64_extend_i32_u(bv) + 1
	goto ac
ar:
	bx = base.I32_rem_u_s(v, int32(400))
	an = bx
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aS = aR + -1
	ao = base.I32_wrap_i64(aS) & 65535
	bz = base.I32_div_u_s(ao, int32(100))
	bA = base.I32_div_u_s(ao, int32(400))
	aT = int64(uint64(aS)>>2) - base.I64_extend_i32_u(bz) + base.I64_extend_i32_u(bA) + 1
	goto aE
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bK-U) {
		V = U
		goto aG
	}
	av = 1
	Fn255(m, l3, U, 3, av, av)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bL
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = bM + V
	ax = m.G1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(bO)
	goto k
j:
	as = w + 8
	at = Fn820(m, a5, as)
	a = m.M
	x = at - as
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bH-G) {
		goto aH
	}
	au = 1
	Fn255(m, l3, G, x, au, au)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bI
aI:
	if x == 0 {
		T = H
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bJ+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aV == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	ar = ap + 41908
	goto ak
aH:
	if at == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = base.I32_rem_u_s(z, int32(100))
	if bU == 0 {
		goto aJ
	}
	aA = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(aA == 0)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bW + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aZ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	a1 = 0
aW:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	a2 = cx*3600 + ((aZ*365+base.I64_extend_i32_u(k+-1)&65535+a1)*86400 + -62167219200) + cy*60 + cz
	goto G
s:
	bQ = base.I32_rem_u_s(y, int32(400))
	ay = bQ
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aX = aW + -1
	az = base.I32_wrap_i64(aX) & 65535
	bS = base.I32_div_u_s(az, int32(100))
	bT = base.I32_div_u_s(az, int32(400))
	aY = int64(uint64(aX)>>2) - base.I64_extend_i32_u(bS) + base.I64_extend_i32_u(bT) + 1
	goto F
aJ:
	bV = base.I32_rem_u_s(z, int32(400))
	aA = bV
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	a0 = aZ + -1
	aB = base.I32_wrap_i64(a0) & 65535
	bX = base.I32_div_u_s(aB, int32(100))
	bY = base.I32_div_u_s(aB, int32(400))
	a1 = int64(uint64(a0)>>2) - base.I64_extend_i32_u(bX) + base.I64_extend_i32_u(bY) + 1
	goto aW
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(b8-Z) {
		aa = Z
		goto aY
	}
	aI = 1
	Fn255(m, l3, Z, 3, aI, aI)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = b9
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = ca + aa
	aK = m.G1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(cc)
	goto i
h:
	aF = A + 8
	aG = Fn820(m, a7, aF)
	a = m.M
	B = aG - aF
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(b5-I) {
		goto aZ
	}
	aH = 1
	Fn255(m, l3, I, B, aH, aH)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = b6
a0:
	if B == 0 {
		Y = J
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, b7+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if a3 == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	aE = aC + 41908
	goto N
aZ:
	if aG == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, u, q, v, f, J, K, w, h, L, N, O, P, Q int32
	var i, x, R, y, c, S, z, T, A, j, U, V, W, X, Y, r int32
	var k, B, Z, d, aa, C, g, s, l, ab, ac, ad, ae, af, n, D int32
	var ag, E, e, ah, ai, F, G, o, t, p int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG int64
	H = m.G0
	b = H - 128
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch I {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	p = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 128
	return
g:
	f = b + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.Env.PyObject_CallNoArgs(m, K)
	a = m.M
	if w != 0 {
		t = w
		goto c
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto i
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if O == 2 {
		goto j
	}
	Fn187(m, b+127)
	a = m.M
j:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	if N == Q {
		goto k
	}
	i = b + 8
	x = 0
	R = m.G0
	y = 48
	c = R - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	Fn3039(m, c+36, c+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	m.G0 = c + y
a:
	aD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	p = 1
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	p = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	p = 0
	goto b
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if s != 0 {
		t = s
		goto c
	}
	o = b + 88
	az = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aC
	goto a
m:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+88)
	a = m.M
	goto d
o:
	ai = m.G1
	Fn167(m, ai+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = m.Env.PyObject_CallOneArg(m, z, T)
	a = m.M
	if A != 0 {
		t = A
		goto c
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto r
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	if W == 2 {
		goto s
	}
	Fn187(m, b+127)
	a = m.M
s:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	if V == Y {
		goto p
	}
	r = 48
	k = b + r
	B = 0
	Z = m.G0
	d = Z - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aa)
	Fn3039(m, d+36, d+47)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aq
	m.G0 = d + r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	goto a
i:
	Fn189(m, b+8)
	a = m.M
	goto a
q:
	C = 0
	g = m.Env.PyTuple_New(m, C)
	a = m.M
	if g == C {
		goto o
	}
	s = m.Env.PyObject_CallOneArg(m, z, g)
	a = m.M
	if s != 0 {
		goto d
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto n
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	if ad == 2 {
		goto t
	}
	Fn187(m, b+127)
	a = m.M
t:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	if ac == af {
		goto m
	}
	n = b + 88
	D = 0
	ag = m.G0
	E = 48
	e = ag - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(D)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ah)
	Fn3039(m, e+36, e+47)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = ay
	m.G0 = e + E
	goto d
r:
	Fn189(m, b+8)
	a = m.M
	goto a
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, h, x, r, O, y, z, b, s, n, t, o, e, u, A, i int32
	var P, B, v, Q, C, R, j, c, d, D, E, F, G, S, T, H int32
	var U, V, W, X, I, Y, k, J, w, K, L, f, g, Z, aa, ab int32
	var l, p, ac, ad, ae, q int32
	N = m.G0
	h = N - 16
	m.G0 = h
	x = 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	O = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	a = m.M
	if O != 0 {
		q = x
		goto c
	}
	if l1 != 0 {
		goto k
	}
	y = 0
	l = y
	p = y
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+l, p-l)
	a = m.M
	if ad != 0 {
		q = x
		goto c
	}
	ae = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	a = m.M
	q = ae
c:
	m.G0 = h + 16
	return q
k:
	z = 0
	b = z
	s = z
	n = l1
	t = l0
l:
	o = 0
m:
	e = t + o
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((u+-127)&255) < 161 {
		goto e
	}
	if u == 34 {
		goto e
	}
	if u == 92 {
		goto e
	}
	A = o + 1
	if n != A {
		o = A
		goto m
	}
	f = b
	g = s + n
n:
	if uint32(g) < uint32(f) {
		goto a
	}
	if uint32(l1) < uint32(g) {
		goto a
	}
	if f != l1 {
		goto o
	}
	l = l1
	p = g
	goto d
f:
	q = 1
	goto c
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if i <= -1 {
		goto p
	}
	j = e + 1
	c = i & 255
g:
	d = o + s
	D = 1
	Fn2786(m, h, c, 0, D)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	G = E - F
	if G&255 == D {
		k = b
		goto h
	}
	if uint32(d) < uint32(b) {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto b
	}
	if b == l1 {
		goto i
	}
	if b == 0 {
		goto q
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0+b))))
	if S <= -65 {
		goto b
	}
q:
	if d == l1 {
		goto i
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if T <= -65 {
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+b, d-b)
	a = m.M
	if U != 0 {
		goto f
	}
	if uint32(E) < 129 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, V)
	a = m.M
	if W != 0 {
		goto f
	}
s:
	if 128 <= uint32(c) {
		goto t
	}
	k = 1 + d
h:
	if 128 <= uint32(c) {
		goto u
	}
	w = 1
j:
	K = w + d
	L = t + n - j
	if L != 0 {
		b = k
		s = K
		n = L
		t = j
		goto l
	}
	f = k
	g = K
	goto n
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	B = P & 63
	v = i & 31
	if !(4294967263 < uint32(i)) {
		j = e + 2
		c = v<<6 | B
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	C = B<<6 | Q&63
	if !(4294967280 <= uint32(i)) {
		j = e + 3
		c = C | v<<12
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	j = e + 4
	c = C<<6 | R&63 | v<<18&1835008
	goto g
b:
	Y = m.G1
	Fn2784(m, l0, l1, b, d, Y+522792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l2, h+F, G)
	a = m.M
	if X != 0 {
		goto f
	}
	goto s
t:
	if !(2048 <= uint32(c)) {
		k = 2 + d
		goto h
	}
	if uint32(c) < 65536 {
		goto v
	}
	I = 4
w:
	k = I + d
	goto h
v:
	I = 3
	goto w
u:
	if !(2048 <= uint32(c)) {
		w = 2
		goto j
	}
	if uint32(c) < 65536 {
		goto x
	}
	J = 4
y:
	w = J
	goto j
x:
	J = 3
	goto y
a:
	ab = m.G1
	Fn2784(m, l0, l1, f, g, ab+522808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f == 0 {
		goto z
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
	if Z <= -65 {
		goto a
	}
z:
	if g == l1 {
		l = f
		p = l1
		goto d
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l0+g))))
	if -65 < aa {
		l = f
		p = g
		goto d
	}
	goto a
	goto a
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, s, t, f, g, h, i, G, H, I, u, J, K, L, j int32
	var N, n, O, P, k, Q, o, R, S, l, p, T, c, v, w, U int32
	var q, V, d, x, y, W, r, X, e, z, A, Y int32
	var Z, aa, ab, ac, ad, ae, B, C, D int64
	var E float64
	F = m.G0
	b = F - 80
	m.G0 = b
	Fn474(m, b+24, l2)
	a = m.M
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G != s {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aa
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	l = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 80
	return
c:
	r = m.G1
	X = m.G0
	e = X - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 461777
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r + 495332
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 79
	z = m.G2
	D = 32
	A = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(z+28)<<(uint(D)%64) | base.I64_extend_i32_u(e+A)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(z+A)<<(uint(D)%64) | base.I64_extend_i32_u(e)
	Y = m.G1
	Fn217(m, Y+3518, e+16, r+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = m.G1
	V = m.G0
	d = V - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	x = m.G2
	C = 32
	y = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(x+28)<<(uint(C)%64) | base.I64_extend_i32_u(d+y)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(x+y)<<(uint(C)%64) | base.I64_extend_i32_u(d)
	W = m.G1
	Fn217(m, W+3518, d+16, q+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = m.G1
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	v = m.G2
	B = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(B)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(B)%64) | base.I64_extend_i32_u(c)
	U = m.G1
	Fn217(m, U+3518, c+16, p+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	ab = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	switch l1 & 255 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	K = Fn471(m, b+8, b+24)
	a = m.M
	if K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	ac = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	l = u
	goto a
g:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	E = float64(1000)
	o = 255
	R = Fn806(m, b+24, base.F64_add(base.F64_div(base.F64_convert_i32_u(i), E), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(h&o), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(g&o), float64(60000))), base.F64_mul(base.F64_convert_i32_u(f&o), E))), k, k)
	a = m.M
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ae
	l = k
	goto a
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	n = 255
	O = Fn806(m, b+24, base.F64_add(base.F64_div(base.F64_convert_i32_u(i), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(h&n), float64(3600)), base.F64_mul(base.F64_convert_i32_u(g&n), float64(60))), base.F64_convert_i32_u(f&n))), j, j)
	a = m.M
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ad
	l = j
	goto a
}
func Fn806(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aj, b, w, C, ak, D, E, F, al, G, g, i, h, H, I int32
	var am, J, K, an, ao, L, N, O, ap, P, Q, s, t, aq, R, ar int32
	var S, T, u, f, U, c, as, at, x, j, au, V, W, av, X, Y int32
	var Z, aw, ax, aa, y, ay, z, az, k, ab, ac, aA, aB, aC, aD, ad int32
	var aE, aF, aG, ae, aH, l, n, o, p, aI int32
	var A, d, B, e, af, ag, ah, ai, q, r, aJ int64
	_, _, _ = al, am, ap
	v = 0
	A = 0
	aj = m.G0
	b = aj - 128
	m.G0 = b
	d = base.I64_reinterpret_f64(l1)
	B = d & 4503599627370495
	w = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if w != 0 {
		goto e
	}
	e = d << 1 & 9007199254740990
f:
	af = e & 1
	C = 2
	ak = base.B2i32(B == 0)
	if B == 0 {
		goto g
	}
	D = 3
h:
	ag = d & 9218868437227405312
	if ag == 0 {
		goto i
	}
	E = 4
j:
	if ag == 9218868437227405312 {
		goto k
	}
	F = E
l:
	switch F {
	default:
		q = e
		g = C
		i = v
		r = A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(g)
	if 1 < uint32(g&255) {
		goto q
	}
	h = l3 & 65535
	H = m.G1
	I = H + 473874
	am = base.B2i32(d < 0)
	if d < 0 {
		goto r
	}
	J = H + 75024
s:
	if d < 0 {
		goto t
	}
	K = 1
u:
	Fn2803(m, b+32, b+96, b+15)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if an == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
w:
	if l2 != 0 {
		goto x
	}
	S = K
y:
	if l2 != 0 {
		goto z
	}
	T = base.I32_wrap_i64(int64(uint64(d) >> 63))
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	c = b + 32
	if f == 0 {
		goto B
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(as) <= 48 {
		goto C
	}
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(at)
	x = base.I32_extend16_s(U)
	if x < 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	j = U & 65535
	if uint32(j) < uint32(f) {
		goto E
	}
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j - f
	if h != 0 {
		goto F
	}
	k = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = aA
	o = aB
	p = S
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aI = Fn2811(m, l0, b+80)
	a = m.M
	m.G0 = b + 128
	return aI
e:
	e = B | 4503599627370496
	goto f
p:
	al = base.B2i32(e == 4503599627370496)
	if e == 4503599627370496 {
		goto G
	}
	ah = e << 1
H:
	if e == 4503599627370496 {
		goto I
	}
	ai = 1
J:
	if e == 4503599627370496 {
		goto K
	}
	G = -1076
L:
	q = ah
	g = base.I32_wrap_i64(af) ^ 1
	i = G + w
	r = ai
	goto a
o:
	q = e
	g = base.I32_wrap_i64(af) ^ 1
	i = w + -1075
	r = 1
	goto a
n:
	q = e
	g = 4
	i = v
	r = A
	goto a
m:
	q = e
	g = 3
	i = v
	r = A
	goto a
g:
	D = C
	goto h
i:
	E = D
	goto j
k:
	F = ak
	goto l
G:
	ah = 18014398509481984
	goto H
I:
	ai = 2
	goto J
K:
	G = -1077
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(aG)
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 75032
	l = t
	n = ae
	o = b + 32
	p = s
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aE)
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 75028
	l = t
	n = 1
	o = b + 32
	p = s
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aC)
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 75025
	ad = 1
	l = 0
	n = ad
	o = b + 32
	p = ad
	goto c
v:
	Fn2804(m, b+80, b+96, b+15)
	a = m.M
	goto w
q:
	L = g + -2
	if L&255 == 0 {
		goto O
	}
	N = m.G1
	O = N + 473874
	ap = base.B2i32(d < 0)
	if d < 0 {
		goto P
	}
	P = N + 75024
Q:
	if d < 0 {
		goto R
	}
	Q = 1
S:
	if l2 != 0 {
		goto T
	}
	s = Q
U:
	if l2 != 0 {
		goto V
	}
	t = base.I32_wrap_i64(int64(uint64(d) >> 63))
W:
	if L&255 != 2 {
		goto N
	}
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aq)
	if l3&65535 != 0 {
		goto M
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 75031
	l = t
	n = R
	o = b + 32
	p = s
	goto c
r:
	J = I
	goto s
t:
	K = I
	goto u
P:
	P = O
	goto Q
R:
	Q = O
	goto S
T:
	s = P
	goto U
V:
	t = 1
	goto W
x:
	S = J
	goto y
z:
	T = 1
	goto A
C:
	ac = m.G1
	Fn296(m, ac+76596, 31, ac+522016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ab = m.G1
	Fn296(m, ab+76563, 33, ab+522000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(az)
	k = 4
	goto b
E:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	y = f - j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + j
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay + 76200
	if uint32(y) < uint32(h) {
		goto X
	}
	k = 3
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aw)
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax + 76200
	z = h
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(V)
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av + 75032
	X = W - x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = 3
	if uint32(h) <= uint32(f) {
		k = Y
		goto b
	}
	Z = h - f
	if uint32(Z) <= uint32(X) {
		k = Y
		goto b
	}
	z = Z + x
	goto d
X:
	z = h - y
	goto d
}
func Fn815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, i, B, C, f, D, E, F, G, g, H, I, J, K, h int32
	var L, N, O, j, l, n, o, e, p, d, P, k, Q, c, q, r int32
	var R, s, t, S, T, u, U, V, v, w, x, y, W int32
	var X, Y, Z, aa, z, ab, ac, ad, ae, af int64
	A = m.G0
	b = A - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if B&32 != 0 {
		goto g
	}
	C = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f {
		g = i
		goto b
	}
	D = m.G14
	*(*int32)(unsafe.Add(a, uint32(D))) = f + 1
	if f == 1073741823 {
		g = i
		goto b
	}
	E = m.G14
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	if f != 0 {
		g = i
		goto b
	}
	F = m.G14
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = G
b:
	H = m.G22
	if g == H {
		goto d
	}
	I = m.G22
	J = m.Env.PyType_IsSubtype(m, g, I)
	a = m.M
	if J != 0 {
		goto d
	}
	K = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= h {
		goto c
	}
	L = m.G22
	*(*int32)(unsafe.Add(a, uint32(L))) = h + 1
	if h == 1073741823 {
		goto c
	}
	N = m.G22
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	if h != 0 {
		goto c
	}
	O = m.G22
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
c:
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 99
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 54906
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o + 493472
a:
	m.G0 = b + 80
	return
i:
	W = m.G1
	Fn167(m, W+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
j:
	d = Fn361(m, l1)
	a = m.M
k:
	Fn297(m, b+8, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch P {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	k = m.G1
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 206143
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	q = m.G2
	z = 32
	r = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(q+28)<<(uint(z)%64) | base.I64_extend_i32_u(c+r)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(q+r)<<(uint(z)%64) | base.I64_extend_i32_u(c)
	R = m.G1
	Fn217(m, R+3518, c+16, k+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn817(m, l0, l1)
	a = m.M
	goto a
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
l:
	S = m.G28
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= u {
		goto o
	}
	U = m.G28
	*(*int32)(unsafe.Add(a, uint32(U))) = u + 1
o:
	V = m.G28
	Fn544(m, b+8, e, T, V)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ab != 1 {
		goto k
	}
	goto n
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn1021(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, aG, b, D, aH, aI, U, aJ, aK, E, aL, i, V, aM, aN, W int32
	var j, F, X, Y, r, aO, Z, aa, s, ab, ac, ad, ae, af, G, l int32
	var t, aP, ag, ah, ai, aQ, u, aR, aS, aT, aU, aV, v, aj, aW, ak int32
	var e, aX, aY, H, aZ, w, n, g, d, al, I, f, x, y, z, am int32
	var a0, a1, J, a2, a3, K, an, ao, a4, A, L, ap, a5, N, a6, O int32
	var a7, P, o, B, a8, aq, p, a9, ba, ar, bb, bc, bd, Q, be, bf int32
	var C, as, at, au, R, bg, av, aw, bh, k, S, ax, bi, bj, bk, ay int32
	var az, aA, aB, aC, aD, q, bl, bm int32
	var bn, bo, bp, bq, br, aE, aF, h, c int64
	T = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = T
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.Env.PyEval_RestoreThread(m, aI)
	a = m.M
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = aH
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[7]))))
	if aJ == T {
		goto o
	}
	Fn186(m)
	a = m.M
o:
	aK = m.G1
	Fn1022(m, b+8, aK+43186, 24)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == -1 {
		goto p
	}
	aL = m.G37
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = m.G1
	j = W + 29502
	F = 80
	X = (W + 29505) & -4
	if X == j {
		aa = 0
		goto r
	}
	Y = X - j
	r = 0
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	if aO == 0 {
		ah = r
		goto h
	}
	Z = r + 1
	if Y != Z {
		r = Z
		goto s
	}
	aa = Y
r:
	s = aa
t:
	ab = 16843008
	ac = j + s
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	af = -2139062144
	if (ab-ad|ad)&(ab-ae|ae)&af != af {
		l = s
		goto u
	}
	G = s + 8
	if uint32(G) <= 72 {
		s = G
		goto t
	}
	l = G
u:
	if F == l {
		goto i
	}
	t = 0
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j+l+t))))
	if aP == 0 {
		goto w
	}
	ag = t + 1
	if F-l != ag {
		t = ag
		goto v
	}
i:
	ai = m.G1
	Fn217(m, ai+206358, 51, ai+526500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(q)
	m.G0 = b + 96
	return 1
b:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aC = 0
	aD = base.B2i32(aM == aC)
	if E == aC {
		q = aD
		goto c
	}
	m.Env.Free(m, aN)
	a = m.M
	q = aD
	goto c
k:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == 0 {
		goto z
	}
	m.T0[ax].(func(*base.Module, int32))(m, S)
	a = m.M
z:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bi == 0 {
		goto b
	}
	m.Env.Free(m, S)
	a = m.M
	goto b
A:
	Fn189(m, b+56)
	a = m.M
	goto k
p:
	aY = m.G1
	Fn1022(m, b+36, aY+43210, 27)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == -1 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = b + 36
	aE = *(*int64)(unsafe.Add(a, uint32(b)+28))
	g = base.I32_wrap_i64(aE)
	aF = int64(uint64(aE) >> 32)
	d = base.I32_wrap_i64(aF)
	if d == 0 {
		goto l
	}
	al = d + -7
	if uint32(d) < uint32(al) {
		goto C
	}
	I = al
D:
	f = 0
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	y = base.I32_extend8_s(x)
	if y < 0 {
		goto F
	}
	if ((g+3)&-4-g-f)&3 != 0 {
		goto G
	}
	if uint32(I) <= uint32(f) {
		o = f
		goto m
	}
	z = f
H:
	am = g + z
	a0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if (a0|a1)&-2139062144 != 0 {
		o = z
		goto m
	}
	J = z + 8
	if uint32(J) < uint32(I) {
		z = J
		goto H
	}
	o = J
m:
	if uint32(d) <= uint32(o) {
		p = o
		goto d
	}
	B = o
I:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(g+B))))
	if a8 < 0 {
		p = B
		goto d
	}
	aq = B + 1
	if d != aq {
		B = aq
		goto I
	}
l:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a9 == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(br)
	as = d
	at = g
	au = b + 36
L:
	*(*int32)(unsafe.Add(a, uint32(au))) = as
	R = 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg < R {
		q = R
		goto c
	}
	av = R
	aw = at
M:
	m.Env.Free(m, aw)
	a = m.M
	q = av
	goto c
N:
	aQ = m.Env.PyErr_WarnEx(m, i, j, int32(1))
	a = m.M
	if -1 < aQ {
		goto b
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto A
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	if aT == 2 {
		goto O
	}
	Fn187(m, b+95)
	a = m.M
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	if aS == aV {
		goto x
	}
	v = b + 56
	aj = 0
	aW = m.G0
	ak = 48
	e = aW - ak
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aj)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aX)
	Fn3039(m, e+36, e+47)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bq
	m.G0 = e + ak
	goto k
h:
	if ah+1 != F {
		goto i
	}
	goto N
w:
	ah = t + l
	goto h
B:
	as = -1
	at = E
	au = b + 20
	goto L
C:
	I = 0
	goto D
d:
	if uint32(p) < uint32(d) {
		f = p
		goto E
	}
	goto l
G:
	p = f + 1
	goto d
F:
	h = 1103806595072
	a2 = m.G1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+76202+x))))
	switch a3 + -2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto J
f:
	p = P + 1
	goto d
e:
	O = f + 2
	if uint32(d) <= uint32(O) {
		c = 0
		goto a
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(g+O))))
	if a7 <= -65 {
		P = O
		goto f
	}
	c = 2203318222848
	goto a
S:
	L = int32(*(*int8)(unsafe.Add(a, uint32(g+ao))))
	switch x + -240 {
	case 0:
		goto T
	default:
	case 4:
		goto U
	}
	if 2 < uint32((y+15)&255) {
		c = h
		goto a
	}
	if L < -64 {
		goto g
	}
	c = h
	goto a
V:
	A = int32(*(*int8)(unsafe.Add(a, uint32(g+an))))
	switch x + -224 {
	case 0:
		goto W
	default:
	case 13:
		goto X
	}
	if uint32((y+31)&255) < 12 {
		goto Y
	}
	if y&-2 != -18 {
		c = h
		goto a
	}
	if A < -64 {
		goto e
	}
	c = h
	goto a
Z:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(g+K))))
	if -65 < a4 {
		c = h
		goto a
	}
	P = K
	goto f
R:
	ao = f + 1
	if uint32(ao) < uint32(d) {
		goto S
	}
	c = 0
	goto a
Q:
	an = f + 1
	if uint32(an) < uint32(d) {
		goto V
	}
	c = 0
	goto a
P:
	K = f + 1
	if uint32(K) < uint32(d) {
		goto Z
	}
	c = 0
	goto a
X:
	if -97 < A {
		c = h
		goto a
	}
	goto e
W:
	if A&-32 == -96 {
		goto e
	}
	c = h
	goto a
Y:
	if A < -64 {
		goto e
	}
	c = h
	goto a
g:
	ap = f + 2
	if uint32(ap) < uint32(d) {
		goto aa
	}
	c = 0
	goto a
U:
	if -113 < L {
		c = h
		goto a
	}
	goto g
T:
	if uint32((L+112)&255) < 48 {
		goto g
	}
	c = h
	goto a
aa:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(g+ap))))
	if !(a5 <= -65) {
		c = 2203318222848
		goto a
	}
	N = f + 3
	if uint32(d) <= uint32(N) {
		c = 0
		goto a
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	if a6 < -64 {
		P = N
		goto f
	}
	c = 3302829850624
	goto a
K:
	if aF != 1 {
		ar = d
		goto ab
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 49 {
		C = 1
		goto n
	}
	ar = 1
ab:
	Fn1024(m, b+36, w, ar)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb != 4 {
		Q = 0
		goto ac
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Q = base.B2i32(bd == 1702195828)
ac:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 0 {
		C = Q
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.Env.Free(m, bf)
	a = m.M
	C = Q
n:
	if H != 0 {
		av = C
		aw = w
		goto M
	}
	q = C
	goto c
y:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2])))
	if !(0 < bk) {
		Fn224(m, k)
		a = m.M
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, e, D, o, E, F, g, p, i, G, H, I, J, K, n int32
	var j, q, L, c, N, r, s, O, h, t, k, P, Q, R, S, T int32
	var l, u, U, v, d, V, w, x, f, y, z, W, X, Y, Z, A int32
	var B int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	C = m.G0
	b = C - 128
	m.G0 = b
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto i
	}
	Fn1033(m, b, l1, e)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D != 1 {
		goto j
	}
	f = b + 8
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ai = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 128
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Z = m.G1
	Fn167(m, Z+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Y = m.G1
	Fn167(m, Y+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = m.G1
	Fn167(m, X+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if o&1 != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == 0 {
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E != -2147483588 {
		goto p
	}
	if o&1 == 0 {
		goto c
	}
	F = m.G1
	g = m.Env.PyUnicode_FromStringAndSize(m, F+49693, int32(10))
	a = m.M
	if g == 0 {
		goto o
	}
	p = m.Env.PyDict_DelItem(m, e, g)
	a = m.M
	if -1 < p {
		goto e
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto r
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if I == 2 {
		goto s
	}
	Fn187(m, b+127)
	a = m.M
s:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	if H == K {
		goto n
	}
	n = 48
	j = b + n
	q = 0
	L = m.G0
	c = L - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	m.G0 = c + n
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if 0 <= p {
		goto t
	}
	f = b + 48
	goto b
r:
	Fn189(m, b+48)
	a = m.M
	goto e
t:
	O = m.G1
	h = m.Env.PyUnicode_FromStringAndSize(m, O+49703, int32(16))
	a = m.M
	if h == 0 {
		goto m
	}
	t = m.Env.PyDict_DelItem(m, e, h)
	a = m.M
	if -1 < t {
		goto g
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto u
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if R == 2 {
		goto v
	}
	Fn187(m, b+127)
	a = m.M
v:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	if Q == T {
		goto l
	}
	l = b + 88
	u = 0
	U = m.G0
	v = 48
	d = U - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(u)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(V)
	Fn3039(m, d+36, d+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ah
	m.G0 = d + v
g:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if 0 <= t {
		goto k
	}
	f = b + 88
	goto b
u:
	Fn189(m, b+88)
	a = m.M
	goto g
}
func Fn1119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a8, b, d, c, aD, aE, am, aF, aG, aH, a9, ba, af, n, aI, ag int32
	var aJ, aK, az, aL, bb, bc, bd, an, aM, aN, be, aO, ao, aP, bf, aQ int32
	var bg, aR, bh, bi, aS, aT, aU int32
	var bj, aV, bk, bl, aA, aW, aX, bm, bn, bo, bp, ap, aq, ah, ai, v int64
	var w, x, y, z, A, B, aj, ak, o, bq, br, bs, f, C, D, E int64
	var F, G, H, I, bt, bu, g, p, bv, aY, bw, h, J, K, L, N int64
	var O, P, Q, aZ, bx, i, q, a0, a1, by, j, R, S, T, U, V int64
	var W, X, bz, k, r, a2, u, al, ar, as, at, au, av, aw, ax, s int64
	var l, Y, Z, aa, ab, ac, ad, ae, e, t, a3, a4, aB, a5, a6, ay int64
	var a7, aC, bA, bB int64
	_ = ba
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = (aV + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto d
	}
	if 1 < uint32(c) {
		goto e
	}
	aW = 0
	if c != 1 {
		ap = aW
		aq = aW
		goto a
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = aX
	aq = aX
a:
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = ah ^ ap
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ak = aj ^ aq
	o = (ai<<(uint(v)%64) | ai&w<<(uint(x)%64) | (ai&y<<(uint(z)%64) | ai&A<<(uint(B)%64)) | (int64(uint64(ah)>>(uint(B)%64))&A | int64(uint64(ah)>>(uint(z)%64))&y | (int64(uint64(ah)>>(uint(x)%64))&w | int64(uint64(ah)>>(uint(v)%64))))) * (ak ^ -1)
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(o<<(uint(v)%64)|o&w<<(uint(x)%64)|(o&y<<(uint(z)%64)|o&A<<(uint(B)%64))|(int64(uint64(o)>>(uint(B)%64))&A|int64(uint64(o)>>(uint(z)%64))&y|(int64(uint64(o)>>(uint(x)%64))&w|int64(uint64(o)>>(uint(v)%64))))^(bq+aA)^(ak<<(uint(v)%64)|ak&w<<(uint(x)%64)|(ak&y<<(uint(z)%64)|ak&A<<(uint(B)%64))|(int64(uint64(aj)>>(uint(B)%64))&A|int64(uint64(aj)>>(uint(z)%64))&y|(int64(uint64(aj)>>(uint(x)%64))&w|int64(uint64(aj)>>(uint(v)%64)))))*ai, int64(23))
c:
	al = u ^ 255
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	s = (al<<(uint(ar)%64) | al&as<<(uint(at)%64) | (al&au<<(uint(av)%64) | al&aw<<(uint(ax)%64)) | (int64(uint64(u)>>(uint(ax)%64))&aw | int64(uint64(u)>>(uint(av)%64))&au | (int64(uint64(u)>>(uint(at)%64))&as | int64(uint64(u)>>(uint(ar)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s<<(uint(ar)%64) | s&as<<(uint(at)%64) | (s&au<<(uint(av)%64) | s&aw<<(uint(ax)%64)) | (int64(uint64(s)>>(uint(ax)%64))&aw | int64(uint64(s)>>(uint(av)%64))&au | (int64(uint64(s)>>(uint(at)%64))&as | int64(uint64(s)>>(uint(ar)%64)))) ^ al*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = (e<<(uint(Y)%64) | e&Z<<(uint(aa)%64) | (e&ab<<(uint(ac)%64) | e&ad<<(uint(ae)%64)) | (int64(uint64(e)>>(uint(ae)%64))&ad | int64(uint64(e)>>(uint(ac)%64))&ab | (int64(uint64(e)>>(uint(aa)%64))&Z | int64(uint64(e)>>(uint(Y)%64))))) * (l ^ -1)
	a3 = base.I64_rotl((l<<(uint(Y)%64)|l&Z<<(uint(aa)%64)|(l&ab<<(uint(ac)%64)|l&ad<<(uint(ae)%64))|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64))&ab|(int64(uint64(l)>>(uint(aa)%64))&Z|int64(uint64(l)>>(uint(Y)%64)))))*e^(t<<(uint(Y)%64)|t&Z<<(uint(aa)%64)|(t&ab<<(uint(ac)%64)|t&ad<<(uint(ae)%64))|(int64(uint64(t)>>(uint(ae)%64))&ad|int64(uint64(t)>>(uint(ac)%64))&ab|(int64(uint64(t)>>(uint(aa)%64))&Z|int64(uint64(t)>>(uint(Y)%64))))), e)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 != 0 {
		goto f
	}
	ba = Fn1144(m, l0, l0+16)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = int64(uint64(a3) >> 25)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = 0
	ag = af & base.I32_wrap_i64(a3)
	aJ = aI
	aK = aI
	az = 0
g:
	aB = *(*int64)(unsafe.Add(a, uint32(n+ag)))
	a5 = aB ^ a4&127*72340172838076673
	a6 = (a5 ^ -1) & (a5 + -72340172838076673) & -9187201950435737472
	if a6 == 0 {
		goto h
	}
	ay = a6
i:
	aL = n + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+ag)&af)*12
	bb = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	if c != bb {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	bd = m.Env.Memcmp(m, d, bc, c)
	a = m.M
	if bd == 0 {
		goto k
	}
j:
	a7 = (ay + -1) & ay
	if a7 != 0 {
		ay = a7
		goto i
	}
h:
	aC = aB & -9187201950435737472
	if aJ == 1 {
		an = az
		goto l
	}
	if aC == 0 {
		goto m
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aC)))>>3) + ag) & af
l:
	if aC&(aB<<1) != 0 {
		goto n
	}
	aS = 1
	aT = an
o:
	aU = aK + 8
	ag = (aU + ag) & af
	aJ = aS
	aK = aU
	az = aT
	goto g
d:
	if 16 < uint32(c) {
		goto p
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = *(*int64)(unsafe.Add(a, uint32(d)))
	f = br ^ bs
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	g = bt ^ bu
	p = (f<<(uint(C)%64) | f&D<<(uint(E)%64) | (f&F<<(uint(G)%64) | f&H<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))&F | (int64(uint64(f)>>(uint(E)%64))&D | int64(uint64(f)>>(uint(C)%64))))) * (g ^ -1)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(p<<(uint(C)%64)|p&D<<(uint(E)%64)|(p&F<<(uint(G)%64)|p&H<<(uint(I)%64))|(int64(uint64(p)>>(uint(I)%64))&H|int64(uint64(p)>>(uint(G)%64))&F|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))))^(bv+aA)^(g<<(uint(C)%64)|g&D<<(uint(E)%64)|(g&F<<(uint(G)%64)|g&H<<(uint(I)%64))|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64))&F|(int64(uint64(g)>>(uint(E)%64))&D|int64(uint64(g)>>(uint(C)%64)))))*f, int64(23))
	goto c
e:
	aD = d + c
	if !(3 < uint32(c)) {
		bm = int64(*(*uint8)(unsafe.Add(a, uint32(aD+-1))))
		bn = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		ap = bn
		aq = bm
		goto a
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(aD+-4))))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ap = bp
	aq = bo
	goto a
p:
	aY = *(*int64)(unsafe.Add(a, uint32(b)))
	aE = d + c + -16
	bw = *(*int64)(unsafe.Add(a, uint32(aE)))
	h = aY ^ bw
	J = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	i = aZ ^ bx
	q = (h<<(uint(J)%64) | h&K<<(uint(L)%64) | (h&N<<(uint(O)%64) | h&P<<(uint(Q)%64)) | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))&N | (int64(uint64(h)>>(uint(L)%64))&K | int64(uint64(h)>>(uint(J)%64))))) * (i ^ -1)
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = d
	aF = c
	a1 = base.I64_rotl(q<<(uint(J)%64)|q&K<<(uint(L)%64)|(q&N<<(uint(O)%64)|q&P<<(uint(Q)%64))|(int64(uint64(q)>>(uint(Q)%64))&P|int64(uint64(q)>>(uint(O)%64))&N|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))))^(a0+aA)^(i<<(uint(J)%64)|i&K<<(uint(L)%64)|(i&N<<(uint(O)%64)|i&P<<(uint(Q)%64))|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64))&N|(int64(uint64(i)>>(uint(L)%64))&K|int64(uint64(i)>>(uint(J)%64)))))*h, int64(23))
q:
	by = *(*int64)(unsafe.Add(a, uint32(am)))
	j = aY ^ by
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	bz = *(*int64)(unsafe.Add(a, uint32(am)+8))
	k = aZ ^ bz
	r = (j<<(uint(R)%64) | j&S<<(uint(T)%64) | (j&U<<(uint(V)%64) | j&W<<(uint(X)%64)) | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))&U | (int64(uint64(j)>>(uint(T)%64))&S | int64(uint64(j)>>(uint(R)%64))))) * (k ^ -1)
	a2 = base.I64_rotl(r<<(uint(R)%64)|r&S<<(uint(T)%64)|(r&U<<(uint(V)%64)|r&W<<(uint(X)%64))|(int64(uint64(r)>>(uint(X)%64))&W|int64(uint64(r)>>(uint(V)%64))&U|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))))^(a1+a0)^(k<<(uint(R)%64)|k&S<<(uint(T)%64)|(k&U<<(uint(V)%64)|k&W<<(uint(X)%64))|(int64(uint64(k)>>(uint(X)%64))&W|int64(uint64(k)>>(uint(V)%64))&U|(int64(uint64(k)>>(uint(T)%64))&S|int64(uint64(k)>>(uint(R)%64)))))*j, int64(23))
	aG = 16
	aH = aF + -16
	if uint32(aG) < uint32(aH) {
		am = am + aG
		aF = aH
		a1 = a2
		goto q
	}
	u = a2
	goto c
m:
	aS = 0
	aT = az
	goto o
b:
	m.G0 = b + 32
	return
k:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bi == 0 {
		goto b
	}
	m.Env.Free(m, d)
	a = m.M
	goto b
n:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if aM < 0 {
		aO = aM
		ao = an
		goto r
	}
	bA = *(*int64)(unsafe.Add(a, uint32(n)))
	aN = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bA&-9187201950435737472))) >> 3)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN))))
	aO = be
	ao = aN
r:
	aP = base.I32_wrap_i64(a4) & 127
	*(*uint8)(unsafe.Add(a, uint32(n+ao))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(n+(ao+-8)&af+8))) = uint8(aP)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf - aO&aQ
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + aQ
	aR = n + (0-ao)*12 + -12
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bh
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = bB
	goto b
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, b, J, k, K, L, e, N, O, P, Q, R, f, l, S int32
	var n, c, T, g, d, U, V, W, o, X, p, h, Y, Z, j, q int32
	var r, s, aa, ab, ac, ad, ae, t, u, v, w, x, y, z, A, B int32
	var C, D, af, ag, ah, E, F, G int32
	var ai, aj, ak, al, am, an, ao, ap, aq, H int64
	i = 0
	I = m.G0
	b = I - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	k = m.Env.PyDict_GetItemRef(m, l1, J, b+16)
	a = m.M
	if k < i {
		goto c
	}
	if k != 0 {
		goto d
	}
	K = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(K+123)<<32 | base.I64_extend_i32_u(b+12)
	L = m.G1
	Fn1055(m, l0+8, L+3861, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
e:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if V&16 != 0 {
		goto g
	}
	W = m.G6
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < o {
		goto h
	}
	X = m.G6
	*(*int32)(unsafe.Add(a, uint32(X))) = o + 1
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
i:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto e
	}
	Y = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Z = m.G1
	j = 0
	w = h
	x = j
	y = Z + 526372
	H = 0
	z = 1
	A = j
	B = j
	C = i
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	D = b + 101
	af = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B | x&255
	E = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto l
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	if P == 2 {
		goto m
	}
	Fn187(m, b+111)
	a = m.M
m:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	if O == R {
		goto f
	}
	f = b + 32
	l = 0
	S = m.G0
	n = 48
	c = S - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(l)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(T)
	Fn3039(m, c+36, c+47)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	m.G0 = c + n
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 32
	am = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	goto a
l:
	Fn189(m, b+32)
	a = m.M
	goto n
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	E = r
	goto k
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = m.Env.PyUnicode_AsUTF8AndSize(m, d, b+16)
	a = m.M
	if s != 0 {
		goto o
	}
	Fn239(m, b+72)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	w = ac
	x = t
	y = ab
	H = aq
	z = ad
	A = aa
	B = t & -256
	C = ae
	goto j
}
func Fn1334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, h, r, I, J, K, L, N, s, O, t, e, u, P int32
	var Q, f, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, i int32
	var j, k, g, l, ae, af, v, ag, d, ah, w, ai, x, n, y, aj int32
	var ak, o, al, z, p, A, q, am, c, B, C, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, D int64
	var E float64
	var F float32
	G = m.G0
	b = G - 160
	m.G0 = b
	H = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	if h <= -1 {
		goto c
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))) = h + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))))
	if I == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	J = m.G1
	Fn232(m, b+88, J+497600, l1, l2, b+4, 1)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ao != 1 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = N
	j = K
	k = L
a:
	if i != 1 {
		goto f
	}
	g = j
	l = k
g:
	if l != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
	n = 0
b:
	y = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = aj + -1
	m.G0 = b + 160
	return n
i:
	at = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	q = m.G1
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 128
	B = m.G2
	D = 32
	C = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+C)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(B+C)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	an = m.G1
	Fn217(m, an+3518, c+16, q+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if h != -1 {
		goto k
	}
	al = m.G2
	z = 8
	p = m.G1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(al+z)<<32 | base.I64_extend_i32_u(p+525684)
	Fn217(m, p+3861, o+z, p+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	n = x
	goto b
f:
	v = m.G1
	ag = m.G0
	d = ag - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 205095
	ah = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(ah+w)<<32 | base.I64_extend_i32_u(d)
	ai = m.G1
	Fn217(m, ai+3861, d+w, v+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto m
	}
	Fn349(m, b+88, s)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+96))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		goto n
	}
	F = base.F32_demote_f64(E)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = F
	e = base.I32_trunc_sat_f32_s(base.F32_trunc(F))
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	u = e >> 31
	if e^u-u < 86400 {
		goto p
	}
	P = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(P+65)<<32 | base.I64_extend_i32_u(b+128)
	Q = m.G1
	Fn214(m, b+88, Q+846, b+48)
	a = m.M
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	S = m.G1
	g = S + 493504
	l = f
	goto g
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = E
	aa = m.G1
	Fn265(m, b+16, aa+53504, 7, b+48)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = ad
	j = ab
	k = ac
	goto a
m:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = t
	goto o
p:
	Fn447(m, b+88)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 1 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	Fn222(m, b+48, V, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if W != 1 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = Z
	j = X
	k = Y
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, l, ae, af)
	a = m.M
	n = 0
	goto b
k:
	A = m.G1
	Fn217(m, A+205296, 125, A+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1410(m *base.Module, l0 int32) {
	a := m.M
	var b, s, i, t, e, j, u, k, l, v, w, n, x, y, o, z int32
	var A, X, Y, B, C, Z, c, aa, ab, D, E, F, G, H, p, I int32
	var ac, f, ad, J, K, L, d, ae, af, N, O, P, Q, q, R, ag int32
	var g, ah, S, T, U, ai int32
	var aj, r, ak, V, W, h int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if i == 0 {
		} else {
			t = i << 4
			if t+i == -25 {
			} else {
				m.Env.Free(m, s-t+-16)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if j == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if u == 0 {
			} else {
				aj = *(*int64)(unsafe.Add(a, uint32(e)))
				k = e
				l = e + 8
				v = u
				r = (aj ^ -1) & -9187201950435737472
				for {
					if r != 0 {
						o = k
						z = l
						h = r
					} else {
						w = k
						n = l
						for {
							x = n + 8
							y = w + -128
							ak = *(*int64)(unsafe.Add(a, uint32(n)))
							V = -9187201950435737472
							W = ak & V
							if W == V {
								w = y
								n = x
								continue
							}
							break
							break
						}
						o = y
						z = x
						h = W ^ -9187201950435737472
					}
					A = o - base.I32_wrap_i64(base.I64_ctz(h))<<1&240
					X = *(*int32)(unsafe.Add(a, uint32(A+-16)))
					if X == 0 {
					} else {
						Y = *(*int32)(unsafe.Add(a, uint32(A+-12)))
						m.Env.Free(m, Y)
						a = m.M
					}
					B = v + -1
					if B != 0 {
						k = o
						l = z
						v = B
						r = (h + -1) & h
						continue
					}
					break
					break
				}
			}
			C = j << 4
			if C+j == -25 {
			} else {
				Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
				m.Env.Free(m, Z-C+-16)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c == 0 {
	} else {
		aa = m.G1
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
		if 0 < ab {
			D = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < D {
			} else {
				E = D + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = E
				if E != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		} else {
			Fn224(m, c)
			a = m.M
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == -1 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(b)+128))
		H = *(*int32)(unsafe.Add(a, uint32(b)+132))
		if H == 0 {
		} else {
			p = G
			I = H
			for {
				ac = m.G1
				f = *(*int32)(unsafe.Add(a, uint32(p)))
				ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
				if 0 < ad {
					J = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < J {
					} else {
						K = J + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = K
						if K != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
						}
					}
				} else {
					Fn224(m, f)
					a = m.M
				}
				L = I + -1
				if L != 0 {
					p = p + 8
					I = L
					continue
				}
				break
				break
			}
		}
		if F == 0 {
		} else {
			m.Env.Free(m, G)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == 0 {
	} else {
		ae = m.G1
		af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
		if 0 < af {
			N = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < N {
			} else {
				O = N + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = O
				if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
	} else {
		q = P
		R = Q
		for {
			ag = m.G1
			g = *(*int32)(unsafe.Add(a, uint32(q)))
			ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
			if 0 < ah {
				S = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < S {
				} else {
					T = S + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = T
					if T != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, g)
						a = m.M
					}
				}
			} else {
				Fn224(m, g)
				a = m.M
			}
			U = R + -1
			if U != 0 {
				q = q + 4
				R = U
				continue
			}
			break
			break
		}
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
	} else {
		m.Env.Free(m, P)
		a = m.M
	}
	m.Env.Free(m, b)
	a = m.M
	return
}
func Fn1440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, k, t, h, u, i, v, w, j, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, d, l int32
	var n, R, S, T, U, V, W, X, Y, Z, aa, c, ab, ac, o, ad int32
	var p, q, r, e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f int32
	var ap, aq int64
	s = m.G0
	b = s - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, t+64543, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if v != 0 {
		c = k
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto d
	}
	j = 1
	x = m.G1
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, x+75093, 3)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+53549, 6)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+209296, 2)
	a = m.M
	if I != 0 {
		c = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 0 {
		goto e
	}
	K = m.G1
	L = Fn436(m, l1, K+85884, 5)
	a = m.M
	c = L
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ab = m.G2
	ac = m.G1
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
	ad = Fn302(m, b+8, ac+55679, 21, b+4, ab+89)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = p | q
	if p != o {
		f = r
		goto b
	}
	if q&1 != 0 {
		f = r
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ae&128 != 0 {
		goto f
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75274, 2)
	a = m.M
	f = aj
b:
	m.G0 = b + 48
	return f & 1
d:
	P = m.G1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, P+75096, 3)
	a = m.M
	if Q != 0 {
		c = 1
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 521756
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	R = Fn838(m, n, l+53549, 6)
	a = m.M
	if R != 0 {
		c = d
		goto a
	}
	S = m.G1
	T = Fn838(m, b+16, S+209296, 2)
	a = m.M
	if T != 0 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U != 1 {
		goto g
	}
	V = m.G1
	W = Fn436(m, b+32, V+85889, 4)
	a = m.M
	if W == 0 {
		goto c
	}
	c = d
	goto a
e:
	N = m.G1
	O = Fn436(m, l1, N+85889, 4)
	a = m.M
	c = O
	goto a
c:
	Z = m.G1
	aa = Fn838(m, b+16, Z+75099, 2)
	a = m.M
	c = aa
	goto a
g:
	X = m.G1
	Y = Fn436(m, b+32, X+85884, 5)
	a = m.M
	if Y != 0 {
		c = d
		goto a
	}
	goto c
f:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208578, 1)
	a = m.M
	f = ao
	goto b
}
func Fn1445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, k, t, h, u, i, v, w, j, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, d, l int32
	var n, R, S, T, U, V, W, X, Y, Z, aa, c, ab, ac, o, ad int32
	var p, q, r, e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f int32
	var ap, aq int64
	s = m.G0
	b = s - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, t+64303, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if v != 0 {
		c = k
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto d
	}
	j = 1
	x = m.G1
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, x+75093, 3)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+53549, 6)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+209296, 2)
	a = m.M
	if I != 0 {
		c = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 0 {
		goto e
	}
	K = m.G1
	L = Fn436(m, l1, K+85884, 5)
	a = m.M
	c = L
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ab = m.G2
	ac = m.G1
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
	ad = Fn302(m, b+8, ac+43365, 13, b+4, ab+89)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = p | q
	if p != o {
		f = r
		goto b
	}
	if q&1 != 0 {
		f = r
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ae&128 != 0 {
		goto f
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75274, 2)
	a = m.M
	f = aj
b:
	m.G0 = b + 48
	return f & 1
d:
	P = m.G1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, P+75096, 3)
	a = m.M
	if Q != 0 {
		c = 1
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 521756
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	R = Fn838(m, n, l+53549, 6)
	a = m.M
	if R != 0 {
		c = d
		goto a
	}
	S = m.G1
	T = Fn838(m, b+16, S+209296, 2)
	a = m.M
	if T != 0 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U != 1 {
		goto g
	}
	V = m.G1
	W = Fn436(m, b+32, V+85889, 4)
	a = m.M
	if W == 0 {
		goto c
	}
	c = d
	goto a
e:
	N = m.G1
	O = Fn436(m, l1, N+85889, 4)
	a = m.M
	c = O
	goto a
c:
	Z = m.G1
	aa = Fn838(m, b+16, Z+75099, 2)
	a = m.M
	c = aa
	goto a
g:
	X = m.G1
	Y = Fn436(m, b+32, X+85884, 5)
	a = m.M
	if Y != 0 {
		c = d
		goto a
	}
	goto c
f:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208578, 1)
	a = m.M
	f = ao
	goto b
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, k, t, h, u, i, v, w, j, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, d, l int32
	var n, R, S, T, U, V, W, X, Y, Z, aa, c, ab, ac, o, ad int32
	var p, q, r, e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f int32
	var ap, aq int64
	s = m.G0
	b = s - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + k
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, t+63826, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if v != 0 {
		c = k
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto d
	}
	j = 1
	x = m.G1
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, x+75093, 3)
	a = m.M
	if y != 0 {
		c = j
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+53549, 6)
	a = m.M
	if D != 0 {
		c = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+209296, 2)
	a = m.M
	if I != 0 {
		c = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 0 {
		goto e
	}
	K = m.G1
	L = Fn436(m, l1, K+85884, 5)
	a = m.M
	c = L
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	ab = m.G2
	ac = m.G1
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
	ad = Fn302(m, b+8, ac+54016, 10, b+4, ab+241)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = p | q
	if p != o {
		f = r
		goto b
	}
	if q&1 != 0 {
		f = r
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ae&128 != 0 {
		goto f
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75274, 2)
	a = m.M
	f = aj
b:
	m.G0 = b + 48
	return f & 1
d:
	P = m.G1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, P+75096, 3)
	a = m.M
	if Q != 0 {
		c = 1
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 521756
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	R = Fn838(m, n, l+53549, 6)
	a = m.M
	if R != 0 {
		c = d
		goto a
	}
	S = m.G1
	T = Fn838(m, b+16, S+209296, 2)
	a = m.M
	if T != 0 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U != 1 {
		goto g
	}
	V = m.G1
	W = Fn436(m, b+32, V+85889, 4)
	a = m.M
	if W == 0 {
		goto c
	}
	c = d
	goto a
e:
	N = m.G1
	O = Fn436(m, l1, N+85889, 4)
	a = m.M
	c = O
	goto a
c:
	Z = m.G1
	aa = Fn838(m, b+16, Z+75099, 2)
	a = m.M
	c = aa
	goto a
g:
	X = m.G1
	Y = Fn436(m, b+32, X+85884, 5)
	a = m.M
	if Y != 0 {
		c = d
		goto a
	}
	goto c
f:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+208578, 1)
	a = m.M
	f = ao
	goto b
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, i, u, v, j, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, d, k, l int32
	var Q, R, S, T, U, V, W, X, Y, Z, c, aa, ab, n, ac, o int32
	var p, q, e, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, f int32
	var ao, ap int64
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	s = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, s+65276, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if u != 0 {
		c = 1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto d
	}
	j = 1
	w = m.G1
	x = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, w+75093, 3)
	a = m.M
	if x != 0 {
		c = j
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+53549, 6)
	a = m.M
	if C != 0 {
		c = j
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+209296, 2)
	a = m.M
	if H != 0 {
		c = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if I != 0 {
		goto e
	}
	J = m.G1
	K = Fn436(m, l1, J+85884, 5)
	a = m.M
	c = K
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	aa = m.G2
	ab = m.G1
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	ac = Fn302(m, b+8, ab+56878, 7, b+4, aa+243)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = o | p
	if o != n {
		f = q
		goto b
	}
	if p&1 != 0 {
		f = q
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ad&128 != 0 {
		goto f
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+75274, 2)
	a = m.M
	f = ai
b:
	m.G0 = b + 48
	return f & 1
d:
	O = m.G1
	P = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, O+75096, 3)
	a = m.M
	if P != 0 {
		c = 1
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 521756
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Q = Fn838(m, l, k+53549, 6)
	a = m.M
	if Q != 0 {
		c = d
		goto a
	}
	R = m.G1
	S = Fn838(m, b+16, R+209296, 2)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T != 1 {
		goto g
	}
	U = m.G1
	V = Fn436(m, b+32, U+85889, 4)
	a = m.M
	if V == 0 {
		goto c
	}
	c = d
	goto a
e:
	L = m.G1
	N = Fn436(m, l1, L+85889, 4)
	a = m.M
	c = N
	goto a
c:
	Y = m.G1
	Z = Fn838(m, b+16, Y+75099, 2)
	a = m.M
	c = Z
	goto a
g:
	W = m.G1
	X = Fn436(m, b+32, W+85884, 5)
	a = m.M
	if X != 0 {
		c = d
		goto a
	}
	goto c
f:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+208578, 1)
	a = m.M
	f = an
	goto b
}
func Fn1618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, f, I, k, J, K, L, l, N, e, h, O, P, Q, R int32
	var S, i, n, T, o, c, U, g, V, p, q, r, s, d, W, t int32
	var u, v, w, X, Y, x, y, z, A, B, C, j, D, E, F, G int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah int64
	H = m.G0
	b = H - 112
	m.G0 = b
	Fn1687(m, b+8, l1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		goto i
	}
	d = f
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)+60))
	t = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 2 < t {
		goto j
	}
	u = 44
k:
	switch u + -28 {
	case 0, 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 67
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w == 0 {
		goto e
	}
b:
	m.G0 = b + 112
	return
e:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if G != 0 {
		goto b
	}
	goto e
m:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = b + 72
	ae = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn437(m, b+8)
	a = m.M
	goto c
n:
	Fn189(m, b+72)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
i:
	k = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if J != 2 {
		goto p
	}
	l = k + 499048
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	e = m.Env.PyObject_GetAttr(m, l1, N)
	a = m.M
	if e != 0 {
		goto r
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto n
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	if Q == 2 {
		goto s
	}
	Fn187(m, b+111)
	a = m.M
s:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	if P == S {
		goto m
	}
	i = b + 72
	n = 0
	T = m.G0
	o = 48
	c = T - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	m.G0 = c + o
	goto f
p:
	K = m.G1
	L = Fn272(m, K+499044, b+52)
	a = m.M
	l = L
	goto q
r:
	Fn1687(m, b+52, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto h
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		d = g
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		d = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if 0 < Y {
		goto t
	}
	Fn224(m, d)
	a = m.M
	goto a
j:
	u = t + -3
	goto k
t:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, d, c, aE, aF, am, aG, aH, aI, ba, bb, af, n, aJ, ag int32
	var aK, aL, az, aA, bc, bd, be, an, aM, aN, bf, aO, ao, aP, bg, aQ int32
	var bh, aR, aS, bi, bj, aT, aU, aV int32
	var bk, aW, bl, bm, aB, aX, aY, bn, bo, bp, bq, ap, aq, ah, ai, v int64
	var w, x, y, z, A, B, aj, ak, o, br, bs, bt, f, C, D, E int64
	var F, G, H, I, bu, bv, g, p, bw, aZ, bx, h, J, K, L, N int64
	var O, P, Q, a0, by, i, q, a1, a2, bz, j, R, S, T, U, V int64
	var W, X, bA, k, r, a3, u, al, ar, as, at, au, av, aw, ax, s int64
	var l, Y, Z, aa, ab, ac, ad, ae, e, t, a4, a5, aC, a6, a7, ay int64
	var a8, aD, bB, bC int64
	_ = bb
	a9 = m.G0
	b = a9 - 32
	m.G0 = b
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = (aW + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto d
	}
	if 1 < uint32(c) {
		goto e
	}
	aX = 0
	if c != 1 {
		ap = aX
		aq = aX
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = aY
	aq = aY
a:
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = ah ^ ap
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ak = aj ^ aq
	o = (ai<<(uint(v)%64) | ai&w<<(uint(x)%64) | (ai&y<<(uint(z)%64) | ai&A<<(uint(B)%64)) | (int64(uint64(ah)>>(uint(B)%64))&A | int64(uint64(ah)>>(uint(z)%64))&y | (int64(uint64(ah)>>(uint(x)%64))&w | int64(uint64(ah)>>(uint(v)%64))))) * (ak ^ -1)
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(o<<(uint(v)%64)|o&w<<(uint(x)%64)|(o&y<<(uint(z)%64)|o&A<<(uint(B)%64))|(int64(uint64(o)>>(uint(B)%64))&A|int64(uint64(o)>>(uint(z)%64))&y|(int64(uint64(o)>>(uint(x)%64))&w|int64(uint64(o)>>(uint(v)%64))))^(br+aB)^(ak<<(uint(v)%64)|ak&w<<(uint(x)%64)|(ak&y<<(uint(z)%64)|ak&A<<(uint(B)%64))|(int64(uint64(aj)>>(uint(B)%64))&A|int64(uint64(aj)>>(uint(z)%64))&y|(int64(uint64(aj)>>(uint(x)%64))&w|int64(uint64(aj)>>(uint(v)%64)))))*ai, int64(23))
c:
	al = u ^ 255
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	s = (al<<(uint(ar)%64) | al&as<<(uint(at)%64) | (al&au<<(uint(av)%64) | al&aw<<(uint(ax)%64)) | (int64(uint64(u)>>(uint(ax)%64))&aw | int64(uint64(u)>>(uint(av)%64))&au | (int64(uint64(u)>>(uint(at)%64))&as | int64(uint64(u)>>(uint(ar)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s<<(uint(ar)%64) | s&as<<(uint(at)%64) | (s&au<<(uint(av)%64) | s&aw<<(uint(ax)%64)) | (int64(uint64(s)>>(uint(ax)%64))&aw | int64(uint64(s)>>(uint(av)%64))&au | (int64(uint64(s)>>(uint(at)%64))&as | int64(uint64(s)>>(uint(ar)%64)))) ^ al*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = (e<<(uint(Y)%64) | e&Z<<(uint(aa)%64) | (e&ab<<(uint(ac)%64) | e&ad<<(uint(ae)%64)) | (int64(uint64(e)>>(uint(ae)%64))&ad | int64(uint64(e)>>(uint(ac)%64))&ab | (int64(uint64(e)>>(uint(aa)%64))&Z | int64(uint64(e)>>(uint(Y)%64))))) * (l ^ -1)
	a4 = base.I64_rotl((l<<(uint(Y)%64)|l&Z<<(uint(aa)%64)|(l&ab<<(uint(ac)%64)|l&ad<<(uint(ae)%64))|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64))&ab|(int64(uint64(l)>>(uint(aa)%64))&Z|int64(uint64(l)>>(uint(Y)%64)))))*e^(t<<(uint(Y)%64)|t&Z<<(uint(aa)%64)|(t&ab<<(uint(ac)%64)|t&ad<<(uint(ae)%64))|(int64(uint64(t)>>(uint(ae)%64))&ad|int64(uint64(t)>>(uint(ac)%64))&ab|(int64(uint64(t)>>(uint(aa)%64))&Z|int64(uint64(t)>>(uint(Y)%64))))), e)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ba != 0 {
		goto f
	}
	bb = Fn1137(m, l0, l0+16)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = int64(uint64(a4) >> 25)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = 0
	ag = af & base.I32_wrap_i64(a4)
	aK = aJ
	aL = aJ
	az = 0
g:
	aC = *(*int64)(unsafe.Add(a, uint32(n+ag)))
	a6 = aC ^ a5&127*72340172838076673
	a7 = (a6 ^ -1) & (a6 + -72340172838076673) & -9187201950435737472
	if a7 == 0 {
		goto h
	}
	ay = a7
i:
	aA = n - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+ag)&af<<4
	bc = *(*int32)(unsafe.Add(a, uint32(aA+-8)))
	if c != bc {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aA+-12)))
	be = m.Env.Memcmp(m, d, bd, c)
	a = m.M
	if be == 0 {
		goto k
	}
j:
	a8 = (ay + -1) & ay
	if a8 != 0 {
		ay = a8
		goto i
	}
h:
	aD = aC & -9187201950435737472
	if aK == 1 {
		an = az
		goto l
	}
	if aD == 0 {
		goto m
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aD)))>>3) + ag) & af
l:
	if aD&(aC<<1) != 0 {
		goto n
	}
	aT = 1
	aU = an
o:
	aV = aL + 8
	ag = (aV + ag) & af
	aK = aT
	aL = aV
	az = aU
	goto g
d:
	if 16 < uint32(c) {
		goto p
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	f = bs ^ bt
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	g = bu ^ bv
	p = (f<<(uint(C)%64) | f&D<<(uint(E)%64) | (f&F<<(uint(G)%64) | f&H<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))&F | (int64(uint64(f)>>(uint(E)%64))&D | int64(uint64(f)>>(uint(C)%64))))) * (g ^ -1)
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(p<<(uint(C)%64)|p&D<<(uint(E)%64)|(p&F<<(uint(G)%64)|p&H<<(uint(I)%64))|(int64(uint64(p)>>(uint(I)%64))&H|int64(uint64(p)>>(uint(G)%64))&F|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))))^(bw+aB)^(g<<(uint(C)%64)|g&D<<(uint(E)%64)|(g&F<<(uint(G)%64)|g&H<<(uint(I)%64))|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64))&F|(int64(uint64(g)>>(uint(E)%64))&D|int64(uint64(g)>>(uint(C)%64)))))*f, int64(23))
	goto c
e:
	aE = d + c
	if !(3 < uint32(c)) {
		bn = int64(*(*uint8)(unsafe.Add(a, uint32(aE+-1))))
		bo = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		ap = bo
		aq = bn
		goto a
	}
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(aE+-4))))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ap = bq
	aq = bp
	goto a
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	aF = d + c + -16
	bx = *(*int64)(unsafe.Add(a, uint32(aF)))
	h = aZ ^ bx
	J = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	by = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	i = a0 ^ by
	q = (h<<(uint(J)%64) | h&K<<(uint(L)%64) | (h&N<<(uint(O)%64) | h&P<<(uint(Q)%64)) | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))&N | (int64(uint64(h)>>(uint(L)%64))&K | int64(uint64(h)>>(uint(J)%64))))) * (i ^ -1)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = d
	aG = c
	a2 = base.I64_rotl(q<<(uint(J)%64)|q&K<<(uint(L)%64)|(q&N<<(uint(O)%64)|q&P<<(uint(Q)%64))|(int64(uint64(q)>>(uint(Q)%64))&P|int64(uint64(q)>>(uint(O)%64))&N|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))))^(a1+aB)^(i<<(uint(J)%64)|i&K<<(uint(L)%64)|(i&N<<(uint(O)%64)|i&P<<(uint(Q)%64))|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64))&N|(int64(uint64(i)>>(uint(L)%64))&K|int64(uint64(i)>>(uint(J)%64)))))*h, int64(23))
q:
	bz = *(*int64)(unsafe.Add(a, uint32(am)))
	j = aZ ^ bz
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	bA = *(*int64)(unsafe.Add(a, uint32(am)+8))
	k = a0 ^ bA
	r = (j<<(uint(R)%64) | j&S<<(uint(T)%64) | (j&U<<(uint(V)%64) | j&W<<(uint(X)%64)) | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))&U | (int64(uint64(j)>>(uint(T)%64))&S | int64(uint64(j)>>(uint(R)%64))))) * (k ^ -1)
	a3 = base.I64_rotl(r<<(uint(R)%64)|r&S<<(uint(T)%64)|(r&U<<(uint(V)%64)|r&W<<(uint(X)%64))|(int64(uint64(r)>>(uint(X)%64))&W|int64(uint64(r)>>(uint(V)%64))&U|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))))^(a2+a1)^(k<<(uint(R)%64)|k&S<<(uint(T)%64)|(k&U<<(uint(V)%64)|k&W<<(uint(X)%64))|(int64(uint64(k)>>(uint(X)%64))&W|int64(uint64(k)>>(uint(V)%64))&U|(int64(uint64(k)>>(uint(T)%64))&S|int64(uint64(k)>>(uint(R)%64)))))*j, int64(23))
	aH = 16
	aI = aG + -16
	if uint32(aH) < uint32(aI) {
		am = am + aH
		aG = aI
		a2 = a3
		goto q
	}
	u = a3
	goto c
m:
	aT = 0
	aU = az
	goto o
b:
	m.G0 = b + 32
	return
k:
	*(*int32)(unsafe.Add(a, uint32(aA+-4))) = l2
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == 0 {
		goto b
	}
	m.Env.Free(m, d)
	a = m.M
	goto b
n:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if aM < 0 {
		aO = aM
		ao = an
		goto r
	}
	bB = *(*int64)(unsafe.Add(a, uint32(n)))
	aN = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB&-9187201950435737472))) >> 3)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN))))
	aO = bf
	ao = aN
r:
	aP = base.I32_wrap_i64(a5) & 127
	*(*uint8)(unsafe.Add(a, uint32(n+ao))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(n+(ao+-8)&af+8))) = uint8(aP)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg - aO&aQ
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh + aQ
	aR = n - ao<<4
	*(*int32)(unsafe.Add(a, uint32(aR+-4))) = l2
	aS = aR + -16
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bi
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = bC
	goto b
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, x, b, y, n, d, z, A, B, e, f, C, D, E, F, G int32
	var g, o, H, p, c, I, h, i, k, J, K, L, j, N, q, O int32
	var r, s, t, P, u, Q, v, w int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	l = 0
	x = m.G0
	b = x - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	n = m.Env.PyDict_GetItemRef(m, l1, y, b+48)
	a = m.M
	if n < l {
		goto d
	}
	if n == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	Fn1812(m, b+8, b+4, 0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == -1 {
		goto f
	}
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(A+123)<<32 | base.I64_extend_i32_u(b)
	B = m.G1
	Fn214(m, b+48, B+28250, b+96)
	a = m.M
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e != 0 {
		goto g
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return
a:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(u)
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Fn1259(m, b+8)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1813(m, b+48, b+16)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == -1 {
		goto i
	}
	K = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(K+123)<<32 | base.I64_extend_i32_u(b)
	L = m.G1
	Fn214(m, b+96, L+28250, b+88)
	a = m.M
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j != 0 {
		goto j
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2
	goto b
d:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto k
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if E == 2 {
		goto l
	}
	Fn187(m, b+159)
	a = m.M
l:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	if D == G {
		goto h
	}
	g = b + 120
	o = 0
	H = m.G0
	p = 48
	c = H - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(o)
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(I)
	Fn3039(m, c+36, c+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	m.G0 = c + p
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 120
	V = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	goto b
k:
	Fn189(m, b+120)
	a = m.M
	goto m
c:
	if k < 0 {
		goto n
	}
	r = 2
o:
	switch r {
	case 0, 1:
		goto a
	case 2:
		goto p
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(j))) = ab
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Fn1259(m, b+48)
	a = m.M
	goto c
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
p:
	if k == 0 {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
	goto a
n:
	r = k ^ -2147483648
	goto o
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, A, b, B, l, d, C, D, E, f, g, F, G, H, I, J int32
	var h, n, K, o, c, L, N, i, e, p, O, P, q, r, s, t int32
	var Q, u, v, R, w, S, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, j, ab, ac, ad, ae, af int64
	k = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, B, b+8)
	a = m.M
	if l < k {
		goto e
	}
	if l == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1790(m, b+8, d, 0, 2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == -1 {
		goto g
	}
	D = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(D+123)<<32 | base.I64_extend_i32_u(b+4)
	E = m.G1
	Fn214(m, b+96, E+29177, b+48)
	a = m.M
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f != 0 {
		goto h
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
d:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	goto d
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(f))) = af
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	Fn1259(m, b+8)
	a = m.M
	goto b
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	Fn1791(m, b+56, b+96)
	a = m.M
	e = base.I32_wrap_i64(int64(uint64(j) >> 32))
	p = base.I32_wrap_i64(j)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if O != 1 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(P)
	if p&65535 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto d
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto k
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H == 2 {
		goto l
	}
	Fn187(m, b+159)
	a = m.M
l:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if G == J {
		goto i
	}
	h = b + 120
	n = 0
	K = m.G0
	o = 48
	c = K - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	m.G0 = c + o
m:
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(N)
	i = b + 120
	X = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	goto a
k:
	Fn189(m, b+120)
	a = m.M
	goto m
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+58))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65536
	if p&65535 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, B, b, C, l, d, D, E, F, e, f, G, H, I, J, K int32
	var g, n, L, o, c, N, h, O, i, p, q, r, s, t, j, u int32
	var v, P, w, Q, x, y, z int32
	var R, S, T, U, V, W, X, Y, Z, A, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai int64
	k = 0
	B = m.G0
	b = B - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, C, b+8)
	a = m.M
	if l < k {
		goto e
	}
	if l == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1785(m, b+8, d, 0, 1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == -1 {
		goto g
	}
	E = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(E+123)<<32 | base.I64_extend_i32_u(b+4)
	F = m.G1
	Fn214(m, b+48, F+29267, b+64)
	a = m.M
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e != 0 {
		goto h
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	Fn1259(m, b+8)
	a = m.M
	goto b
g:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	if base.I32_wrap_i64(A) != 2 {
		goto j
	}
	Fn474(m, b+72, b+48|4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 1 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		goto c
	}
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
e:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto l
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if I == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	if H == K {
		goto i
	}
	g = b + 120
	n = 0
	L = m.G0
	o = 48
	c = L - o
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	m.G0 = c + o
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 120
	V = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	goto a
l:
	Fn189(m, b+120)
	a = m.M
	goto n
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	t = b + 8 | 4
	ae = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	goto b
}
func Fn1750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, z, i, o, A, B, c, p, U, V, q, C, W, e, D int32
	var E, r, X, F, Y, Z, d, aa, g, ab, s, j, h, G, t, H int32
	var I, k, J, u, v, l, w, x, n, K, L, ac, f, y, N, ad int32
	var ae, af, O, P, Q, R, S int32
	var ag, ah, ai, aj, ak, al, am int64
	T = m.G0
	b = T - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(i) < uint32(A) {
		goto f
	}
	B = A
g:
	if uint32(B) <= uint32(z) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = b + 56
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = z
	C = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = *(*int32)(unsafe.Add(a, uint32(W+q<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
i:
	E = 1
	r = q + E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn1426(m, b+40, b+32, X, U)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != E {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = Y
	x = Z
	n = C
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if F == 0 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	if aj == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ac == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == 0 {
		goto n
	}
	m.T0[N].(func(*base.Module, int32))(m, y)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad == 0 {
		goto a
	}
	m.Env.Free(m, y)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
o:
	m.G0 = b + 80
	return
p:
	S = 4
	Fn2746(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto o
f:
	B = i
	goto g
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa != 56 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if g != 0 {
		goto u
	}
	k = 4
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + -1
	if J != 1 {
		v = k
		l = g
		goto e
	}
	Fn1372(m, b+36)
	a = m.M
	v = k
	l = g
e:
	w = l
	x = v
	n = l
	goto k
t:
	u = m.Env.Malloc(m, int32(4))
	a = m.M
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	v = u
	l = 1
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	s = g << 2
	j = m.Env.Malloc(m, s)
	a = m.M
	if j == 0 {
		goto r
	}
	h = 0
	G = g
v:
	if s == h {
		k = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(ab+h)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	if H <= -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j+h))) = t
	I = G + -1
	if I != 0 {
		h = h + 4
		G = I
		goto v
	}
	k = j
	goto d
l:
	if uint32(n) < 4294967294 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(i) < uint32(Q) {
		goto w
	}
	R = Q
x:
	if uint32(r) < uint32(R) {
		q = r
		C = n
		goto h
	}
	goto b
m:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	if !(0 < af) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
w:
	R = i
	goto x
}
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var E, b, c, i, j, f, d, k, l, g, e, n, o, h int32
	var F, p, q, r, s, t, G, u, v, w, x, y, H, z, A, B int64
	var C, D int64
	E = m.G0
	b = E - 48
	m.G0 = b
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto b
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	j = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	f = m.G1
	p = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 48
	return
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if base.F64_ne(base.F64_sub(l2, base.F64_trunc(l2)), float64(0)) != 0 {
		goto g
	}
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_trunc_sat_f64_s(l2)
		goto a
	}
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	o = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	h = m.G1
	z = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	l = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	g = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn1813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, w, x, T, g, U, h, i, n, y, z, A, V, B, j int32
	var o, C, p, k, W, d, q, D, X, E, r, Y, Z, aa, ab, ac int32
	var ad, s, F, ae, af, l, ag, e, t, ah, c, G, H, f, I, ai int32
	var aj, ak, J, K int32
	var al, u, am, v, L, an, ao, ap, aq, N, O, P, Q, R int64
	S = m.G0
	b = S - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < 0 {
		goto e
	}
	x = 2
f:
	switch x {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	y = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
b:
	m.G0 = b + 96
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	H = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	f = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	if ah == 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == 0 {
		goto n
	}
	m.T0[I].(func(*base.Module, int32))(m, t)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	Fn194(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn342(m, b+8, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag != 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
g:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u < 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto b
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto q
	}
	n = 4
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
e:
	x = w ^ -2147483648
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = g << 2
	i = m.Env.Malloc(m, h)
	a = m.M
	if i == 0 {
		goto o
	}
	if h == 0 {
		n = i
		goto c
	}
	base.MemoryCopy(m, i, U, h)
	n = i
	goto c
p:
	A = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	am = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	B = 0
	j = 1
	o = B
	C = 4
	p = B
	v = u
r:
	if j+-1 != p {
		s = C
		F = p
		goto d
	}
	k = b + 48
	W = m.G0
	d = W - 16
	m.G0 = d
	q = 4
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = D << 1
	if uint32(q) < uint32(E) {
		goto s
	}
	r = q
t:
	Fn2826(m, d+q, D, X, r)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y != 1 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(af)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(s+o))) = base.I32_wrap_i64(v)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	L = int64(uint64(v) >> 32)
	if L != 0 {
		j = j + 1
		o = o + 4
		C = s
		p = F
		v = L
		goto r
	}
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = ac
	F = ad
	goto d
s:
	r = E
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	m.G0 = d + 16
	goto w
k:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if !(0 < ak) {
		Fn224(m, e)
		a = m.M
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, d, r, D, E, l, g, F, G, H, I, J, h, s int32
	var K, t, c, L, i, u, N, e, O, P, v, f, n, w, o, p int32
	var x, Q, R, S, q, j, y, T, U, V, z, A, k, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1889(m, b, C+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 128
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = m.Env.PyObject_CallOneArg(m, E, d)
	a = m.M
	if l != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if G == J {
		goto l
	}
	h = b + 88
	s = 0
	K = m.G0
	t = 48
	c = K - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	m.G0 = c + t
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if l != 0 {
		goto m
	}
	k = b + 88
	ag = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
n:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2039(m, l0, b, W)
	a = m.M
	goto c
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto f
b:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b+40, U, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		goto n
	}
	goto f
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = m.G1
	S = m.G1
	Fn217(m, S+206009, 145, R+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if i == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	N = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	f = N
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o != 0 {
		goto r
	}
	q = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		f = 0
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	f = e
	goto a
r:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= x {
		q = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Q
	goto b
}
func Fn1930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, v, w, Q, j, k, d, f, x, R, y, z, g, S int32
	var T, U, V, W, h, A, X, B, c, Y, i, Z, l, aa, n, ab int32
	var o, p, C, D, q, r, s, E, F, ac, G, H, I, J, e, t int32
	var u, K, L, N int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	O = m.G0
	b = O - 96
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if v == 2 {
		goto h
	}
	w = v
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn1258(m, b+8, l2, w&3, Q)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == -1 {
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
a:
	m.G0 = b + 96
	return
h:
	w = P
	goto i
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch R {
	default:
	case 1:
		goto k
	case 2:
		y = j
		goto c
	}
d:
	if f != -2 {
		l = k
		goto e
	}
	z = m.Env.PyObject_Size(m, d)
	a = m.M
	if -1 < z {
		l = z
		goto e
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto l
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	if U == 2 {
		goto m
	}
	Fn187(m, b+95)
	a = m.M
m:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	if T == W {
		goto n
	}
	h = b + 56
	A = 0
	X = m.G0
	B = 48
	c = X - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn3039(m, c+36, c+47)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aj
	m.G0 = c + B
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 56
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ar
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(y)
	goto d
k:
	if j&255 != 0 {
		goto d
	}
	y = 0
	goto c
b:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f == -2 {
		goto p
	}
	if f < 1 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
	e = G
	t = H
	u = I
	goto b
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = m.G1
	Fn167(m, ac+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < uint32(n) {
		goto u
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab == 0 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(o) < uint32(l) {
		goto w
	}
v:
	if f != -2 {
		goto x
	}
	r = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
l:
	Fn189(m, b+56)
	a = m.M
	goto o
w:
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto q
	}
	E = -2147483592
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < 1073741824 {
		G = s
		H = E
		I = o
		J = F
		goto f
	}
	e = s
	t = E
	u = o
	goto b
x:
	q = m.Env.PyBytes_FromStringAndSize(m, d, k)
	a = m.M
	if q == 0 {
		goto r
	}
	if f < 1 {
		r = q
		goto g
	}
	m.Env.Free(m, d)
	a = m.M
	r = q
	goto g
u:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto s
	}
	C = -2147483593
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		e = p
		t = C
		u = n
		goto b
	}
	G = p
	H = C
	I = n
	J = D
	goto f
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, b, aB, aC, ak, aD, aE, aF, a9, ba, ad, k, aG, ae, aH, aI int32
	var ax, aJ, aK, bb, bc, bd, al, aL, aM, be, aN, am, aO, aP, bf, aQ int32
	var bg, aR, aS, aT, aU int32
	var bh, aV, bi, bj, ay, aW, aX, bk, bl, bm, bn, an, ao, af, ag, t int64
	var u, v, w, x, y, z, ah, ai, l, bo, bp, bq, d, A, B, C int64
	var D, E, F, G, br, bs, e, n, bt, aY, bu, f, H, I, J, K int64
	var L, N, O, aZ, bv, g, o, a0, a1, bw, h, P, Q, R, S, T int64
	var U, V, bx, i, p, a2, s, aj, ap, aq, ar, as, at, au, av, q int64
	var j, W, X, Y, Z, aa, ab, ac, c, r, a3, a4, az, a5, a6, aw int64
	var a7, aA, by int64
	_ = ba
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	ay = (aV + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto d
	}
	if 1 < uint32(l2) {
		goto e
	}
	aW = 0
	if l2 != 1 {
		an = aW
		ao = aW
		goto a
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	an = aX
	ao = aX
a:
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = af ^ an
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ai = ah ^ ao
	l = (ag<<(uint(t)%64) | ag&u<<(uint(v)%64) | (ag&w<<(uint(x)%64) | ag&y<<(uint(z)%64)) | (int64(uint64(af)>>(uint(z)%64))&y | int64(uint64(af)>>(uint(x)%64))&w | (int64(uint64(af)>>(uint(v)%64))&u | int64(uint64(af)>>(uint(t)%64))))) * (ai ^ -1)
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = base.I64_rotl(l<<(uint(t)%64)|l&u<<(uint(v)%64)|(l&w<<(uint(x)%64)|l&y<<(uint(z)%64))|(int64(uint64(l)>>(uint(z)%64))&y|int64(uint64(l)>>(uint(x)%64))&w|(int64(uint64(l)>>(uint(v)%64))&u|int64(uint64(l)>>(uint(t)%64))))^(bo+ay)^(ai<<(uint(t)%64)|ai&u<<(uint(v)%64)|(ai&w<<(uint(x)%64)|ai&y<<(uint(z)%64))|(int64(uint64(ah)>>(uint(z)%64))&y|int64(uint64(ah)>>(uint(x)%64))&w|(int64(uint64(ah)>>(uint(v)%64))&u|int64(uint64(ah)>>(uint(t)%64)))))*ag, int64(23))
b:
	aj = s ^ 255
	ap = 56
	aq = 65280
	ar = 40
	as = 16711680
	at = 24
	au = 4278190080
	av = 8
	q = (aj<<(uint(ap)%64) | aj&aq<<(uint(ar)%64) | (aj&as<<(uint(at)%64) | aj&au<<(uint(av)%64)) | (int64(uint64(s)>>(uint(av)%64))&au | int64(uint64(s)>>(uint(at)%64))&as | (int64(uint64(s)>>(uint(ar)%64))&aq | int64(uint64(s)>>(uint(ap)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(ap)%64) | q&aq<<(uint(ar)%64) | (q&as<<(uint(at)%64) | q&au<<(uint(av)%64)) | (int64(uint64(q)>>(uint(av)%64))&au | int64(uint64(q)>>(uint(at)%64))&as | (int64(uint64(q)>>(uint(ar)%64))&aq | int64(uint64(q)>>(uint(ap)%64)))) ^ aj*3278503208170049880
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = (c<<(uint(W)%64) | c&X<<(uint(Y)%64) | (c&Z<<(uint(aa)%64) | c&ab<<(uint(ac)%64)) | (int64(uint64(c)>>(uint(ac)%64))&ab | int64(uint64(c)>>(uint(aa)%64))&Z | (int64(uint64(c)>>(uint(Y)%64))&X | int64(uint64(c)>>(uint(W)%64))))) * (j ^ -1)
	a3 = base.I64_rotl((j<<(uint(W)%64)|j&X<<(uint(Y)%64)|(j&Z<<(uint(aa)%64)|j&ab<<(uint(ac)%64))|(int64(uint64(j)>>(uint(ac)%64))&ab|int64(uint64(j)>>(uint(aa)%64))&Z|(int64(uint64(j)>>(uint(Y)%64))&X|int64(uint64(j)>>(uint(W)%64)))))*c^(r<<(uint(W)%64)|r&X<<(uint(Y)%64)|(r&Z<<(uint(aa)%64)|r&ab<<(uint(ac)%64))|(int64(uint64(r)>>(uint(ac)%64))&ab|int64(uint64(r)>>(uint(aa)%64))&Z|(int64(uint64(r)>>(uint(Y)%64))&X|int64(uint64(r)>>(uint(W)%64))))), c)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 != 0 {
		goto f
	}
	ba = Fn1967(m, l0, 1, l0+16)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = int64(uint64(a3) >> 25)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 0
	ae = ad & base.I32_wrap_i64(a3)
	aH = aG
	aI = aG
	ax = 0
g:
	az = *(*int64)(unsafe.Add(a, uint32(k+ae)))
	a5 = az ^ a4&127*72340172838076673
	a6 = (a5 ^ -1) & (a5 + -72340172838076673) & -9187201950435737472
	if a6 == 0 {
		goto h
	}
	aw = a6
i:
	aJ = 3
	aK = k - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aw)))>>(uint(aJ)%32))+ae)&ad<<(uint(aJ)%32)
	bb = *(*int32)(unsafe.Add(a, uint32(aK+-4)))
	if l2 != bb {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aK+-8)))
	bd = m.Env.Memcmp(m, l1, bc, l2)
	a = m.M
	if bd == 0 {
		goto c
	}
j:
	a7 = (aw + -1) & aw
	if a7 != 0 {
		aw = a7
		goto i
	}
h:
	aA = az & -9187201950435737472
	if aH == 1 {
		al = ax
		goto k
	}
	if aA == 0 {
		goto l
	}
	al = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aA)))>>3) + ae) & ad
k:
	if aA&(az<<1) != 0 {
		goto m
	}
	aS = 1
	aT = al
n:
	aU = aI + 8
	ae = (aU + ae) & ad
	aH = aS
	aI = aU
	ax = aT
	goto g
d:
	if 16 < uint32(l2) {
		goto o
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = bp ^ bq
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = br ^ bs
	n = (d<<(uint(A)%64) | d&B<<(uint(C)%64) | (d&D<<(uint(E)%64) | d&F<<(uint(G)%64)) | (int64(uint64(d)>>(uint(G)%64))&F | int64(uint64(d)>>(uint(E)%64))&D | (int64(uint64(d)>>(uint(C)%64))&B | int64(uint64(d)>>(uint(A)%64))))) * (e ^ -1)
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = base.I64_rotl(n<<(uint(A)%64)|n&B<<(uint(C)%64)|(n&D<<(uint(E)%64)|n&F<<(uint(G)%64))|(int64(uint64(n)>>(uint(G)%64))&F|int64(uint64(n)>>(uint(E)%64))&D|(int64(uint64(n)>>(uint(C)%64))&B|int64(uint64(n)>>(uint(A)%64))))^(bt+ay)^(e<<(uint(A)%64)|e&B<<(uint(C)%64)|(e&D<<(uint(E)%64)|e&F<<(uint(G)%64))|(int64(uint64(e)>>(uint(G)%64))&F|int64(uint64(e)>>(uint(E)%64))&D|(int64(uint64(e)>>(uint(C)%64))&B|int64(uint64(e)>>(uint(A)%64)))))*d, int64(23))
	goto b
e:
	aB = l1 + l2
	if !(3 < uint32(l2)) {
		bk = int64(*(*uint8)(unsafe.Add(a, uint32(aB+-1))))
		bl = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		an = bl
		ao = bk
		goto a
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(aB+-4))))
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	an = bn
	ao = bm
	goto a
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)))
	aC = l1 + l2 + -16
	bu = *(*int64)(unsafe.Add(a, uint32(aC)))
	f = aY ^ bu
	H = 56
	I = 65280
	J = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	g = aZ ^ bv
	o = (f<<(uint(H)%64) | f&I<<(uint(J)%64) | (f&K<<(uint(L)%64) | f&N<<(uint(O)%64)) | (int64(uint64(f)>>(uint(O)%64))&N | int64(uint64(f)>>(uint(L)%64))&K | (int64(uint64(f)>>(uint(J)%64))&I | int64(uint64(f)>>(uint(H)%64))))) * (g ^ -1)
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ak = l1
	aD = l2
	a1 = base.I64_rotl(o<<(uint(H)%64)|o&I<<(uint(J)%64)|(o&K<<(uint(L)%64)|o&N<<(uint(O)%64))|(int64(uint64(o)>>(uint(O)%64))&N|int64(uint64(o)>>(uint(L)%64))&K|(int64(uint64(o)>>(uint(J)%64))&I|int64(uint64(o)>>(uint(H)%64))))^(a0+ay)^(g<<(uint(H)%64)|g&I<<(uint(J)%64)|(g&K<<(uint(L)%64)|g&N<<(uint(O)%64))|(int64(uint64(g)>>(uint(O)%64))&N|int64(uint64(g)>>(uint(L)%64))&K|(int64(uint64(g)>>(uint(J)%64))&I|int64(uint64(g)>>(uint(H)%64)))))*f, int64(23))
p:
	bw = *(*int64)(unsafe.Add(a, uint32(ak)))
	h = aY ^ bw
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	bx = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	i = aZ ^ bx
	p = (h<<(uint(P)%64) | h&Q<<(uint(R)%64) | (h&S<<(uint(T)%64) | h&U<<(uint(V)%64)) | (int64(uint64(h)>>(uint(V)%64))&U | int64(uint64(h)>>(uint(T)%64))&S | (int64(uint64(h)>>(uint(R)%64))&Q | int64(uint64(h)>>(uint(P)%64))))) * (i ^ -1)
	a2 = base.I64_rotl(p<<(uint(P)%64)|p&Q<<(uint(R)%64)|(p&S<<(uint(T)%64)|p&U<<(uint(V)%64))|(int64(uint64(p)>>(uint(V)%64))&U|int64(uint64(p)>>(uint(T)%64))&S|(int64(uint64(p)>>(uint(R)%64))&Q|int64(uint64(p)>>(uint(P)%64))))^(a1+a0)^(i<<(uint(P)%64)|i&Q<<(uint(R)%64)|(i&S<<(uint(T)%64)|i&U<<(uint(V)%64))|(int64(uint64(i)>>(uint(V)%64))&U|int64(uint64(i)>>(uint(T)%64))&S|(int64(uint64(i)>>(uint(R)%64))&Q|int64(uint64(i)>>(uint(P)%64)))))*h, int64(23))
	aE = 16
	aF = aD + -16
	if uint32(aE) < uint32(aF) {
		ak = ak + aE
		aD = aF
		a1 = a2
		goto p
	}
	s = a2
	goto b
l:
	aS = 0
	aT = ax
	goto n
c:
	m.G0 = b + 32
	return
m:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(k+al))))
	if aL < 0 {
		aN = aL
		am = al
		goto q
	}
	by = *(*int64)(unsafe.Add(a, uint32(k)))
	aM = int32(uint32(base.I32_wrap_i64(base.I64_ctz(by&-9187201950435737472))) >> 3)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k+aM))))
	aN = be
	am = aM
q:
	aO = base.I32_wrap_i64(a4) & 127
	*(*uint8)(unsafe.Add(a, uint32(k+am))) = uint8(aO)
	aP = -8
	*(*uint8)(unsafe.Add(a, uint32(k+(am+aP)&ad+8))) = uint8(aO)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf - aN&aQ
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + aQ
	aR = k - am<<3
	*(*int32)(unsafe.Add(a, uint32(aR+aP))) = l1
	*(*int32)(unsafe.Add(a, uint32(aR+-4))) = l2
	goto c
}
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, r, G, H, s, k, d, I, J, K, L, N, e, t int32
	var O, u, c, P, f, v, g, Q, R, w, l, x, h, n, y, o int32
	var p, z, S, T, U, q, i, A, V, B, W, X, C, D, j, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	E = m.G0
	b = E - 128
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if F != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	k = m.Env.PyObject_Vectorcall(m, G, b+52, int32(-2147483646), s)
	a = m.M
	if k != 0 {
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto j
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	if K == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	if J == N {
		goto l
	}
	e = b + 88
	t = 0
	O = m.G0
	u = 48
	c = O - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(P)
	Fn3039(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	m.G0 = c + u
c:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
d:
	if k != 0 {
		goto m
	}
	j = b + 88
	ad = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
n:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn2039(m, l0, b+48, l3)
	a = m.M
o:
	m.G0 = b + 128
	return
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto e
a:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + 1
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, b+8, W, b+48)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto e
	}
	goto n
l:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	q = U
	goto a
r:
	S = m.G1
	T = m.G1
	Fn217(m, T+206009, 145, S+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v < 1073741824 {
		l = f
		x = v
		goto g
	}
	h = f
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
t:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o != 0 {
		goto u
	}
	q = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	h = l
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto b
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	if R <= 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		h = g
		goto b
	}
	l = g
	x = w
	goto g
u:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z < 1073741824 {
		goto q
	}
	q = p
	goto a
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, d, r, D, E, l, g, F, G, H, I, J, h, s int32
	var K, t, c, L, i, u, N, e, O, P, v, f, n, w, o, p int32
	var x, Q, R, S, q, j, y, T, U, V, z, A, k, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1871(m, b, C+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 128
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = m.Env.PyObject_CallOneArg(m, E, d)
	a = m.M
	if l != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if G == J {
		goto l
	}
	h = b + 88
	s = 0
	K = m.G0
	t = 48
	c = K - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ae
	m.G0 = c + t
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if l != 0 {
		goto m
	}
	k = b + 88
	af = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn2192(m, l0, b, l3)
	a = m.M
	goto c
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto f
b:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b+40, U, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		goto n
	}
	goto f
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = m.G1
	S = m.G1
	Fn217(m, S+206009, 145, R+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if i == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	N = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	f = N
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o != 0 {
		goto r
	}
	q = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		f = 0
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	f = e
	goto a
r:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= x {
		q = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Q
	goto b
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, h, B, C, D, E, F, G, H, d, i, j, I, k int32
	var e, l, J, K, n, o, c, p, L, N, q, r, O, P, s, Q int32
	var R, S, T, U, t, u, V, f, g, v, w, x, y, W int32
	var X, Y int64
	z = m.G0
	b = z - 128
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if A != 0 {
		goto f
	}
	h = 0
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+189)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+188)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+191)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+187)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+186)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+190)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(j)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if I != 0 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(J)
	X = *(*int64)(unsafe.Add(a, uint32(l1)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	K = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	n = 8
	Fn1889(m, b+80, K+n, l2, b+n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == -1 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = l1 + 185
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	r = l1 + 184
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1 + 152
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 127
	O = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	s = m.Env.PyUnicode_FromStringAndSize(m, O, P)
	a = m.M
	if s == 0 {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Fn1865(m, l0+8, s, 0, b+80, b+48, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+193)) = uint8(V)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = Y
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	m.G0 = b + 128
	return
f:
	h = l1 + 172
	goto g
h:
	k = l1 + 180
	goto i
k:
	W = m.G1
	Fn167(m, W+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch p {
	case 0:
		goto l
	case 1:
	default:
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	if 0 < U {
		goto m
	}
	Fn224(m, c)
	a = m.M
	goto a
l:
	if c == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, d, r, D, E, l, g, F, G, H, I, J, h, s int32
	var K, t, c, L, i, u, N, e, O, P, v, f, n, w, o, p int32
	var x, Q, R, S, q, j, y, T, U, V, z, A, k, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn2214(m, b, C+8, l3, l4, l5)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 128
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = m.Env.PyObject_CallOneArg(m, E, d)
	a = m.M
	if l != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if G == J {
		goto l
	}
	h = b + 88
	s = 0
	K = m.G0
	t = 48
	c = K - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ae
	m.G0 = c + t
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if l != 0 {
		goto m
	}
	k = b + 88
	af = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn2349(m, l0, b, l3, l4)
	a = m.M
	goto c
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto f
b:
	j = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b+40, U, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		goto n
	}
	goto f
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = m.G1
	S = m.G1
	Fn217(m, S+206009, 145, R+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if i == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	f = N
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if o != 0 {
		goto r
	}
	q = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		f = 0
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	f = e
	goto a
r:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= x {
		q = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Q
	goto b
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, e, s, d, F, l, f, G, H, I, J, K, g, t int32
	var L, u, c, N, h, O, P, v, n, w, i, o, x, p, q, y int32
	var Q, R, S, T, r, j, z, U, A, V, W, X, B, C, k, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	D = m.G0
	b = D - 128
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E != 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if e == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < 1073741824 {
		n = e
		w = s
		goto c
	}
	i = e
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
j:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if p != 0 {
		goto k
	}
	r = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	A = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if A == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2038(m, b+8, V, b+48)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto f
	}
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn2349(m, l0, b+48, l2, l3)
	a = m.M
n:
	m.G0 = b + 128
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	goto f
b:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if l != 0 {
		goto o
	}
	k = b + 88
	ad = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	goto m
p:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	r = T
	goto d
r:
	R = m.G1
	S = m.G1
	Fn217(m, S+206009, 145, R+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn189(m, b+88)
	a = m.M
	goto b
t:
	Q = m.G1
	Fn167(m, Q+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	i = n
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto u
	}
	i = 0
	goto a
h:
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = m.Env.PyObject_CallOneArg(m, F, d)
	a = m.M
	if l != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto s
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	if I == 2 {
		goto v
	}
	Fn187(m, b+127)
	a = m.M
v:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	if H == K {
		goto p
	}
	g = b + 88
	t = 0
	L = m.G0
	u = 48
	c = L - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	Fn3039(m, c+36, c+47)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
	m.G0 = c + u
	goto b
u:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		i = h
		goto a
	}
	n = h
	w = v
	goto c
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y < 1073741824 {
		goto q
	}
	r = q
	goto d
l:
	X = m.G1
	Fn167(m, X+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, v, N, i, p, f, j, k, c, w, x, q, O, P int32
	var y, g, d, z, A, r, Q, e, s, B, R, C, t, S, T, U int32
	var V, D, W, u, h, E, X, Y, Z, l, aa, F, G, ab, ac, ad int32
	var ae, af, ag, n, ah, H, I int32
	var J, o, ai, aj, ak, al, am int64
	K = m.G0
	b = K - 16
	m.G0 = b
	Fn1312(m, b, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = int64(uint64(J) >> 32)
	f = base.I32_wrap_i64(o)
	j = base.I32_wrap_i64(J)
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = v + 56
	w = p * 72
	x = 0
g:
	switch i {
	default:
	case 1:
		goto h
	case 2:
		g = j
		d = x
		goto b
	}
	if base.B2i32(o == 0) == 0 {
		goto i
	}
	g = 1
	d = f
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == -1 {
		goto j
	}
	A = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if r != z {
		goto d
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = 4
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = B << 1
	if uint32(s) < uint32(C) {
		goto k
	}
	t = s
l:
	Fn259(m, e+s, B, R, t, 8, 16)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
f:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ad {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, ac)
	a = m.M
	goto a
q:
	Z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	if 0 < aa {
		goto r
	}
	Fn224(m, l)
	a = m.M
	goto a
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = m.G1
	Y = m.G1
	Fn217(m, Y+206009, 145, X+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch i {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
v:
	goto c
h:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		g = j
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	g = j
	d = k
	goto b
i:
	q = m.Env.Malloc(m, f)
	a = m.M
	if q == 0 {
		goto u
	}
	if f == 0 {
		goto w
	}
	base.MemoryCopy(m, q, j, f)
w:
	g = q
	d = f
	goto b
e:
	E = w + -72
	if E != 0 {
		c = c + 72
		w = E
		x = d
		goto g
	}
	goto v
j:
	h = m.Env.Malloc(m, int32(48))
	a = m.M
	if h == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = o<<32 | base.I64_extend_i32_u(g)
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = r + 1
	D = 4
	W = *(*int32)(unsafe.Add(a, uint32(c+D)))
	u = W + r<<(uint(D)%32)
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = o<<32 | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto e
k:
	t = C
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	m.G0 = e + 16
	goto d
r:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	if 0 < ah {
		goto x
	}
	Fn224(m, n)
	a = m.M
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, af)
	a = m.M
	goto a
x:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, K, j, an, k, L, N, l, ao, n, O, P, o, ap, p int64
	var Q, c, q int64
	var aq, b, ar, R, S, T, U, V, r, W, X, Y, Z, s, aa, ab int32
	var ac, as, ad, t, ae, af, at, d, au, e, av, f, g, u, aw, h int32
	var i, v, ag, ah, w, x, y, z, ai, A, B, aj, ak, al, am, C int32
	var D, E, F, G, H int32
	I = 0
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	switch ar {
	default:
	case 1:
		q = I
		goto b
	case 2:
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		Q = 0
		goto h
	}
	ac = ab << 2
	if uint32(ac+-9) < 4294967291 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = 3
	O = 0
	P = O
	t = as
	ae = (int32(uint32(ac+-4)>>2) + 1) & ad << (uint(ad) % 32)
	o = O
i:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	p = ap<<(uint(o)%64) + P
	af = ae + -8
	if af != 0 {
		P = p
		t = t + 4
		ae = af
		o = o + 32
		goto i
	}
	if p < 0 {
		goto a
	}
	Q = p
h:
	c = 0 - Q
j:
	if 4294967296 <= uint64(c+2147483648) {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto k
	}
	v = 4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(at)
	ag = base.I32_wrap_i64(c)
	if c < 0 {
		goto l
	}
	ah = ag
m:
	Fn2362(m, l0, b+8, ah)
	a = m.M
c:
	m.G0 = b + 32
	return
a:
	Fn2363(m, b+8, l1, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ai != 1 {
		goto n
	}
	if uint32(z) < 4 {
		A = y
		B = z
		goto o
	}
	m.Env.Free(m, y)
	a = m.M
	A = 4
	B = 0
o:
	aj = 1
	if uint32(x) < 4 {
		C = 0
		D = A
		E = B
		F = aj
		G = x
		H = w
		goto e
	}
	m.Env.Free(m, w)
	a = m.M
	ak = 0
	C = ak
	D = A
	E = B
	F = aj
	G = ak
	H = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if E == 0 {
		goto c
	}
	m.Env.Free(m, D)
	a = m.M
	goto c
p:
	Fn194(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = d << 2
	i = m.Env.Malloc(m, h)
	a = m.M
	if i == 0 {
		goto p
	}
	if h == 0 {
		v = i
		goto d
	}
	base.MemoryCopy(m, i, aw, h)
	v = i
	goto d
b:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto r
	}
	u = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(au)
	Fn2362(m, l0, b+8, base.I32_wrap_i64(q))
	a = m.M
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		q = I
		goto b
	}
	S = R << 2
	if uint32(S+-9) < 4294967291 {
		goto a
	}
	T = int32(uint32(S+-4)>>2) + 1
	U = 3
	J = 0
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = J
	r = V
	W = T & U << (uint(U) % 32)
	j = J
s:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	k = an<<(uint(j)%64) + K
	X = W + -8
	if X != 0 {
		K = k
		r = r + 4
		W = X
		j = j + 32
		goto s
	}
	if uint64(k) < 4294967296 {
		q = k
		goto b
	}
	Y = 3
	L = 0
	N = L
	Z = T & Y << (uint(Y) % 32)
	l = L
	s = V
t:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	n = ao<<(uint(l)%64) + N
	aa = Z + -8
	if aa != 0 {
		N = n
		Z = aa
		l = l + 32
		s = s + 4
		goto t
	}
	if -1 < n {
		c = n
		goto j
	}
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = m.Env.Malloc(m, f)
	a = m.M
	if g == 0 {
		goto q
	}
	if f == 0 {
		u = g
		goto f
	}
	base.MemoryCopy(m, g, av, f)
	u = g
	goto f
l:
	ah = 0 - ag
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al != 0 {
		goto u
	}
	am = 1
v:
	C = al
	D = y
	E = z
	F = am
	G = x
	H = w
	goto e
u:
	am = ai
	goto v
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, p, ak, j, al, am, an, e, q, ao, ap, f, r, G int32
	var aq, H, s, I, ar, as, at, au, av, J, aw, t, ax, ay, K, i int32
	var d, az, k, aA, g, u, L, v, N, aB, O, w, x, aC, aD, aE int32
	var aF, aG, y, P, aH, l, z, A, Q, R, S, B, aI, h, C, T int32
	var aJ, U, D, aK, aL, aM, aN, aO, V, n, W, o, X, E, aP, aQ int32
	var aR, Y, Z, aa, ab, ac, ad, F, aS, c, ae, af, aT int32
	var aU, ag, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ah int64
	ai = m.G0
	b = ai - 192
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1889(m, b, ak+8, b+44, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	switch am + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = a1 + 1
a:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	m.G0 = b + 192
	return
k:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	F = m.G1
	aS = m.G0
	c = aS - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 492608
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 120
	ae = m.G2
	ah = 32
	af = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ae+28)<<(uint(ah)%64) | base.I64_extend_i32_u(c+af)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ae+af)<<(uint(ah)%64) | base.I64_extend_i32_u(c)
	aT = m.G1
	Fn217(m, aT+3518, c+16, F+494368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(i) <= uint32(az-k) {
		goto l
	}
	aA = m.G0
	g = aA - 16
	m.G0 = g
	u = i + k
	if uint32(i) <= uint32(u) {
		goto m
	}
	L = 0
	Fn257(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != ao {
		goto c
	}
	ap = m.G0
	f = ap - 16
	m.G0 = f
	r = 4
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = G << 1
	if uint32(r) < uint32(H) {
		goto n
	}
	s = r
o:
	I = 4
	Fn3040(m, f+r, G, aq, s, I, I)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar != 1 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(av+q<<2))) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aU + 1
	goto a
n:
	s = H
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	m.G0 = f + 16
	goto c
d:
	if ay == 0 {
		goto q
	}
	m.Env.Free(m, K)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aV = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aV + 1
	goto a
e:
	P = 72
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = b + 176
	z = K
	A = aH + y*P
	Q = y
	R = i * P
r:
	base.MemoryCopy(m, b+120, z, int32(72))
	ag = *(*int64)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if S == -1 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if B != S {
		goto f
	}
	aI = m.G0
	h = aI - 16
	m.G0 = h
	C = 4
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = T << 1
	if uint32(C) < uint32(U) {
		goto t
	}
	D = C
u:
	Fn259(m, h+C, T, aJ, D, 8, 16)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aK != 1 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, aL, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		aa = k
		goto d
	}
	y = k
	goto e
w:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = aG
	goto e
m:
	v = 4
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = N << 1
	if uint32(u) < uint32(O) {
		goto x
	}
	w = u
y:
	if uint32(w) < uint32(v) {
		goto z
	}
	x = w
A:
	Fn259(m, g+v, N, aB, x, 8, 72)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aC != 1 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	w = O
	goto y
z:
	x = v
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	m.G0 = g + 16
	goto w
C:
	aa = Y
	goto d
g:
	o = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	X = b + 48
	E = b + 120
	base.MemoryCopy(m, X, E, o)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn1961(m, E, ax, X, aP, aQ, aR)
	a = m.M
	base.MemoryCopy(m, A, E, o)
	Y = Q + 1
	Z = R + -72
	if Z != 0 {
		z = z + o
		A = A + o
		Q = Y
		R = Z
		goto r
	}
	goto C
s:
	n = m.Env.Malloc(m, int32(48))
	a = m.M
	if n == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	W = 1
	goto g
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	V = aO + B<<4
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	W = B + 1
	goto g
t:
	D = U
	goto u
v:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN
	m.G0 = h + 16
	goto f
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, R, b, w, x, S, T, U, i, l, n, y, z, A, B, o int32
	var g, C, D, V, W, X, Y, j, E, F, Z, c, p, G, q, H int32
	var aa, I, r, s, ab, ac, ad, ae, af, t, J, u, K, L, ag, ah int32
	var e, f, h, ai, v, N, aj, k, ak, O, P, Q int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av int64
	d = 0
	R = m.G0
	b = R - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 159
	x = Fn2397(m, b+84)
	a = m.M
	if x == d {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != -1 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn467(m, b+120, U)
	a = m.M
g:
	i = m.Env.Malloc(m, int32(16))
	a = m.M
	if i != 0 {
		goto h
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == -1 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	if e == 0 {
		goto j
	}
	v = f
	N = e
k:
	aj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if 0 < ak {
		goto l
	}
	Fn224(m, k)
	a = m.M
b:
	Q = N + -1
	if Q != 0 {
		v = v + 4
		N = Q
		goto k
	}
j:
	if h == 0 {
		goto c
	}
	m.Env.Free(m, f)
	a = m.M
c:
	m.G0 = b + 160
	return
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	B = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	o = B
	g = A
	C = i
m:
	D = Fn2397(m, b+120)
	a = m.M
	if D == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g != V {
		t = C
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != -1 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn467(m, b+144, Y)
	a = m.M
o:
	j = b + 108
	E = 1
	F = 4
	Z = m.G0
	c = Z - 16
	m.G0 = c
	p = E + g
	if uint32(E) <= uint32(p) {
		goto p
	}
	G = 0
	Fn257(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 4
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(y <= 1073741823) {
		e = d
		f = l
		h = 0
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if z != 0 {
		e = d
		f = l
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = d
	f = l
	h = 0
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = g
	f = ah
	h = ag
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(t+o))) = D
	J = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	o = o + 4
	g = J
	C = t
	goto m
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t = af
	goto d
p:
	q = 4
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = H << 1
	if uint32(p) < uint32(I) {
		goto r
	}
	r = p
s:
	if uint32(r) < uint32(q) {
		goto t
	}
	s = r
u:
	Fn259(m, c+q, H, aa, s, F, F)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 1 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	r = I
	goto s
t:
	s = q
	goto u
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ae
	m.G0 = c + 16
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn2440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, F, h, G, i, e, H, j, k, I, l, b, J, K, L int32
	var n, N, o, f, O, p, q, P, r, d, s, c, t, Q, R, S int32
	var T, u, U, v, g, V, w, x, W, y, z, A, B, C int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if E&4 != 0 {
		goto d
	}
	F = m.G16
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h {
		goto e
	}
	G = m.G16
	*(*int32)(unsafe.Add(a, uint32(G))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
f:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto g
	}
	H = m.G16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I + 526372
	return
h:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 3 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if K&32 != 0 {
		goto k
	}
	L = m.G14
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < n {
		goto l
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = n + 1
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
m:
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto i
	}
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P + 526372
	return
a:
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	Fn586(m, l0+8, l, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
p:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = m.G22
	if t == Q {
		goto b
	}
	R = m.G22
	S = m.Env.PyType_IsSubtype(m, t, R)
	a = m.M
	if S != 0 {
		goto b
	}
	T = m.G22
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < u {
		goto q
	}
	U = m.G22
	*(*int32)(unsafe.Add(a, uint32(U))) = u + 1
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
r:
	g = m.Env.Malloc(m, int32(8))
	a = m.M
	if g == 0 {
		goto h
	}
	V = m.G22
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W + 526372
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, d, r, D, E, l, g, F, G, H, I, J, h, s int32
	var K, t, c, L, i, u, N, e, O, P, v, f, n, w, o, p int32
	var x, Q, R, S, q, j, y, T, U, V, z, A, k, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1874(m, b, C+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 128
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = m.Env.PyObject_CallOneArg(m, E, d)
	a = m.M
	if l != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if G == J {
		goto l
	}
	h = b + 88
	s = 0
	K = m.G0
	t = 48
	c = K - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	m.G0 = c + t
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if l != 0 {
		goto m
	}
	k = b + 88
	ag = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
n:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn2039(m, l0, b, W)
	a = m.M
	goto c
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto f
b:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b+40, U, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		goto n
	}
	goto f
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = m.G1
	S = m.G1
	Fn217(m, S+206009, 145, R+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+88)
	a = m.M
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if i == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	N = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	f = N
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o != 0 {
		goto r
	}
	q = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		f = 0
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if P <= 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	f = e
	goto a
r:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= x {
		q = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Q
	goto b
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, j, k, d, f, v, O, w, x, g, P, Q, R, S int32
	var T, h, y, U, z, c, V, i, W, l, X, n, Y, o, p, A int32
	var B, q, r, s, C, D, Z, E, F, G, H, e, t, u, I, J int32
	var K int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	L = m.G0
	b = L - 96
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn2532(m, b+8, l2, l3, N)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == -1 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
a:
	m.G0 = b + 96
	return
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch O {
	default:
	case 1:
		goto i
	case 2:
		w = j
		goto c
	}
d:
	if f != -2 {
		l = k
		goto e
	}
	x = m.Env.PyObject_Size(m, d)
	a = m.M
	if -1 < x {
		l = x
		goto e
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto j
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if R == 2 {
		goto k
	}
	Fn187(m, b+95)
	a = m.M
k:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	if Q == T {
		goto l
	}
	h = b + 56
	y = 0
	U = m.G0
	z = 48
	c = U - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(V)
	Fn3039(m, c+36, c+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ag
	m.G0 = c + z
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 56
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ao
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(w)
	goto d
i:
	if j&255 != 0 {
		goto d
	}
	w = 0
	goto c
b:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if f == -2 {
		goto n
	}
	if f < 1 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 1
	e = E
	t = G
	u = H
	goto b
o:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G1
	Fn167(m, Z+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < uint32(n) {
		goto s
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(o) < uint32(l) {
		goto u
	}
t:
	if f != -2 {
		goto v
	}
	r = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
j:
	Fn189(m, b+56)
	a = m.M
	goto m
u:
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto o
	}
	C = -2147483592
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D < 1073741824 {
		E = s
		F = D
		G = C
		H = o
		goto f
	}
	e = s
	t = C
	u = o
	goto b
v:
	q = m.Env.PyBytes_FromStringAndSize(m, d, k)
	a = m.M
	if q == 0 {
		goto p
	}
	if f < 1 {
		r = q
		goto g
	}
	m.Env.Free(m, d)
	a = m.M
	r = q
	goto g
s:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto q
	}
	A = -2147483593
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < B {
		e = p
		t = A
		u = n
		goto b
	}
	E = p
	F = B
	G = A
	H = n
	goto f
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, d, D, E, q, u, o, F, ap, G, H, w, g, k, r int32
	var aq, I, x, ar, J, as, c, e, n, K, at, au, av, aw, L, h int32
	var i, j, p, N, O, y, P, Q, R, S, T, U, V, ax, W, X int32
	var Y, Z, z, l, aa, ay, az, aA, aB, v, s, aC, aD, aE, A, B int32
	var aF, aG, aH, f, ab, ac, t int32
	var aI, ad, ae, af, ag, ah, aJ, aK, aL, aM, ai, aj, ak, al, am int64
	var an, aN, C float64
	ao = m.G0
	b = ao - 96
	m.G0 = b
	if l1 != 1 {
		goto j
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	E = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aI
	q = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 96
	return
m:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ab {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab + 1
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	ac = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aM
	t = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
k:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1263(m, b+48, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F != -1 {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+60))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aL
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = F
		goto e
	}
	G = b + 8
	H = 0
	w = o + u
	if u != 0 {
		goto o
	}
	h = o
	i = H
	j = 0
a:
	if h == w {
		v = i
		s = j
		goto g
	}
	p = w
p:
	N = -1
	O = p + N
	y = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if N < y {
		z = O
		l = y
		goto q
	}
	P = p + -2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = base.I32_extend8_s(Q)
	if R < -64 {
		goto r
	}
	Y = P
	Z = Q & 31
s:
	z = Y
	l = Z<<6 | y&63
q:
	if uint32(l+-9) < 5 {
		goto c
	}
	if l == 32 {
		goto c
	}
	if uint32(l) < 133 {
		goto b
	}
	aa = int32(uint32(l) >> 8)
	switch aa + -22 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto u
	case 26:
		goto v
	default:
	}
	if aa != 0 {
		goto b
	}
	aA = m.G1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+462138+l&255))))
	if aB&1 == 0 {
		goto b
	}
c:
	if h != z {
		p = z
		goto p
	}
	v = i
	s = j
g:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v - s
	*(*int32)(unsafe.Add(a, uint32(G))) = o + s
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2255(m, b+16, aC, aD)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aE != 1 {
		goto w
	}
	Fn1823(m, b+36, o, u)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A == -1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2255(m, b+48, B, aF)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aG == 0 {
		goto x
	}
	if A == 0 {
		goto f
	}
	m.Env.Free(m, B)
	a = m.M
	goto f
o:
	g = o
	k = H
y:
	r = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if r <= -1 {
		goto z
	}
	c = g + 1
	e = r & 255
h:
	n = c - g + k
	if uint32(e+-9) < 5 {
		goto d
	}
	if e == 32 {
		goto d
	}
	if uint32(e) < 133 {
		h = c
		i = n
		j = k
		goto a
	}
	K = int32(uint32(e) >> 8)
	switch K + -22 {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = c
		i = n
		j = k
		goto a
	case 10:
		goto B
	case 26:
		goto C
	default:
	}
	if K != 0 {
		h = c
		i = n
		j = k
		goto a
	}
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+462138+e&255))))
	if au&1 == 0 {
		h = c
		i = n
		j = k
		goto a
	}
d:
	if c != w {
		g = c
		k = n
		goto y
	}
	L = 0
	v = L
	s = L
	goto g
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	I = aq & 63
	x = r & 31
	if !(4294967263 < uint32(r)) {
		c = g + 2
		e = x<<6 | I
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	J = I<<6 | ar&63
	if !(4294967280 <= uint32(r)) {
		c = g + 3
		e = J | x<<12
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	c = g + 4
	e = J<<6 | as&63 | x<<18&1835008
	goto h
B:
	av = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+462138+e&255))))
	if aw&2 == 0 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
C:
	if e != 12288 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
A:
	if e != 5760 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
D:
	v = i - h + p
	s = j
	goto g
r:
	S = p + -3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	U = base.I32_extend8_s(T)
	if U < -64 {
		goto E
	}
	W = S
	X = T & 15
F:
	Y = W
	Z = X<<6 | R&63
	goto s
E:
	V = p + -4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = V
	X = ax&7<<6 | U&63
	goto F
b:
	goto D
u:
	ay = m.G1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+462138+l&255))))
	if az&2 != 0 {
		goto c
	}
	goto b
v:
	if l == 12288 {
		goto c
	}
	goto b
t:
	if l == 5760 {
		goto c
	}
	goto b
i:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
w:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+24))
	C = aN
	goto i
x:
	an = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		C = an
		goto i
	}
	m.Env.Free(m, B)
	a = m.M
	C = an
	goto i
}
func Fn2598(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, b, N, l, s, O, P, f, g, Q, t, R, u, h, S, T int32
	var U, V, W, i, v, X, w, c, Y, x, Z, aa, j, ab, ac, ad int32
	var ae, n, y, z, af, A, ag, B, ah, ai, aj, ak, al, o, k, C int32
	var am, e, an, D, ao, ap, aq, E, F, ar, as, p, at, G, q, H int32
	var r, au, d, I, J, av, aw int32
	var ax, ay, az, aA, aB, aC, K int64
	L = m.G0
	b = L - 80
	m.G0 = b
	N = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if l <= -1 {
		goto b
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = l + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))))
	if O == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = P
d:
	if f == -1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = base.B2i32(g == f)
	if g == f {
		goto f
	}
	t = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	if Q == 0 {
		f = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = m.Env.PyObject_Repr(m, R)
	a = m.M
	if u != 0 {
		goto h
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto i
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	if U == 2 {
		goto j
	}
	Fn187(m, b+79)
	a = m.M
j:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	if T == W {
		goto k
	}
	i = b + 40
	v = 0
	X = m.G0
	w = 48
	c = X - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn3039(m, c+36, c+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aA
	m.G0 = c + w
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al + -1
	if ak != 1 {
		goto m
	}
	o = aj
	k = ai
n:
	if o != 0 {
		goto o
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
p:
	E = 0
q:
	F = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = ar + -1
	m.G0 = b + 80
	return E
r:
	aw = m.G1
	Fn167(m, aw+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	r = m.G1
	au = m.G0
	d = au - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	I = m.G2
	K = 32
	J = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(I+28)<<(uint(K)%64) | base.I64_extend_i32_u(d+J)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(I+J)<<(uint(K)%64) | base.I64_extend_i32_u(d)
	av = m.G1
	Fn217(m, av+3518, d+16, r+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G0
	p = as - 16
	m.G0 = p
	if l != -1 {
		goto u
	}
	at = m.G2
	G = 8
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(at+G)<<32 | base.I64_extend_i32_u(q+525684)
	Fn217(m, q+3861, p+G, q+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, o, ap, aq)
	a = m.M
	goto p
m:
	C = m.G1
	am = m.G0
	e = am - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 205095
	an = m.G2
	D = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(an+D)<<32 | base.I64_extend_i32_u(e)
	ao = m.G1
	Fn217(m, ao+3861, e+D, C+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn189(m, b+40)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ad = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(ad+44)<<32 | base.I64_extend_i32_u(b+8)
	ae = m.G1
	Fn214(m, b+20, ae+32731, b+32)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = m.Env.PyUnicode_FromStringAndSize(m, A, ag)
	a = m.M
	if B == 0 {
		goto r
	}
	if af == 0 {
		goto v
	}
	m.Env.Free(m, A)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + -1
	E = B
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	Z = Fn436(m, b+32, x+206318, 24)
	a = m.M
	if Z != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	aB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	j = m.Env.Malloc(m, int32(12))
	a = m.M
	if j == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aC
	ac = m.G1
	o = j
	k = ac + 526028
	goto n
f:
	t = f + 1
	goto g
u:
	H = m.G1
	Fn217(m, H+205296, 125, H+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2609(m *base.Module, l0 int32) int32 {
	a := m.M
	var gb, b, gc, a5, b5, gd, c, k, l, ge, ah, S, gf, ai, C, aj int32
	var T, b6, ak, b7, a6, a7, al, b8, D, am, gg, d, n, o, gh, an int32
	var U, gi, ao, E, ap, V, b9, aq, ca, a8, a9, ar, cb, F, as, cc int32
	var gj, j, gk, gl, W, ba, p, gm, gn, cd, at, au, G, q, gp, gq int32
	var ce, cf, gr, gs, gt, gu, bb, e, r, s, gv, av, X, gw, aw, H int32
	var ax, Y, cg, ay, ch, bc, bd, az, ci, I, aA, cj, f, t, u, gx int32
	var aB, Z, gy, aC, J, aD, aa, ck, aE, cl, be, bf, aF, cm, K, aG int32
	var gz, bg, g, v, w, gA, aH, ab, gB, aI, L, aJ, ac, cn, aK, co int32
	var bh, bi, aL, cp, N, aM, aN, cq, h, x, y, gC, aO, ad, gD, aP int32
	var O, aQ, ae, cr, aR, cs, bj, bk, aS, ct, P, aT, gE, i, z, A int32
	var gF, aU, af, gG, aV, Q, aW, ag, cu, aX, cv, bl, bm, aY, cw, R int32
	var aZ, cx, cy, gH, cz, cA, cB, gI, bn, gJ, cC, bo, cD int32
	var a0, gK, bp, gL, bq, gM, cE, gN, br, gO, gP, cF, cG, cH, gQ, cI int64
	var cJ, cK, cL, cM, cN, gR, gS, gT, gU, bs, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, gV, bt, gW, bu, gX, c4 int64
	var gY, bv, gZ, bw, g0, c5, g1, bx, g2, g3, c6, c7, c8, g4, c9, da int64
	var db, dc, dd, de, g5, g6, g7, g8, by, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, g9, bz, ha, bA, hb, dv, hc int64
	var bB, hd, bC, he, dw, hf, bD, hg, hh, dx, dy, dz, hi, dA, dB, dC int64
	var dD, dE, dF, hj, hk, hl, hm, bE, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, hn, bF, ho, bG, hp, dW, hq, bH int64
	var hr, bI, hs, dX, ht, bJ, hu, hv, dY, dZ, d0, hw, d1, d2, d3, d4 int64
	var d5, d6, hx, hy, hz, hA, bK, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, hB, bL, hC, bM, hD, en, hE, bN, hF int64
	var bO, hG, eo, hH, bP, hI, hJ, ep, eq, er, hK, es, et, eu, ev, ew int64
	var ex, hL, hM, hN, hO, bQ, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, hP, bR, hQ, bS, hR, eO, hS, bT, hT, bU int64
	var hU, eP, hV, bV, hW, hX, eQ, eR, eS, hY, eT, eU, eV, eW, eX, eY int64
	var hZ, h0, h1, h2, bW, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, h3, bX, h4, bY, h5, ff, h6, bZ, h7, b0, h8 int64
	var fg, h9, b1, ia, ib, fh, fi, fj, ic, fk, fl, fm, fn, fo, fp, id int64
	var ie, ig, ih, b2, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, ii, b3, ij, b4, ik, fG, il, fH, im, in, io, ip int64
	var fI, fJ, a1, fK, fL, a2, fM, B, fN, fO, a3, fP, fQ, fR, fS, a4 int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga int64
	_, _, _, _, _, _, _ = gf, gi, gw, gy, gB, gD, gG
	gb = m.G0
	b = gb - 80
	m.G0 = b
	gc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[2])))
	if a5 <= -1 {
		goto f
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2]))) = a5 + 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[7]))))
	if gd == 0 {
		goto g
	}
	Fn186(m)
	a = m.M
g:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	c = b + 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ge + l
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ah != 0 {
		goto h
	}
	T = 0
i:
	b6 = l - T
	ak = b6 & 7
	b7 = b6 & -8
	if uint32(b7) <= uint32(T) {
		al = T
		goto j
	}
	gR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	gU = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = T
	bs = gS
	cO = gR
	cP = gT
	cQ = gU
k:
	cR = *(*int64)(unsafe.Add(a, uint32(k+a6)))
	cS = cP ^ cR
	cT = cO + cS
	cU = bs + cQ
	cV = base.I64_rotl(bs, int64(13)) ^ cU
	cW = cT + cV
	cX = cW ^ base.I64_rotl(cV, int64(17))
	cY = cT ^ base.I64_rotl(cS, int64(16))
	cZ = 32
	c0 = cY + base.I64_rotl(cU, cZ)
	c1 = base.I64_rotl(cY, int64(21)) ^ c0
	c2 = base.I64_rotl(cW, cZ)
	c3 = c0 ^ cR
	a7 = a6 + 8
	if uint32(a7) < uint32(b7) {
		a6 = a7
		bs = cX
		cO = c2
		cP = c1
		cQ = c3
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	al = a7
j:
	b8 = 4
	if uint32(b8) <= uint32(ak) {
		goto l
	}
	D = 0
	bt = 0
m:
	if uint32(ak) <= uint32(D|1) {
		am = D
		bu = bt
		goto n
	}
	gW = int64(*(*uint16)(unsafe.Add(a, uint32(k+al+D))))
	am = D | 2
	bu = gW<<(uint(base.I64_extend_i32_u(D<<3))%64) | bt
n:
	if uint32(ak) <= uint32(am) {
		c4 = bu
		goto o
	}
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(k+(am+al)))))
	c4 = gX<<(uint(base.I64_extend_i32_u(am<<3))%64) | bu
o:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ak
p:
	gg = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(gg)
	d = b + 8
	n = b + 76
	o = 1
	gh = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gh + o
	an = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if an != 0 {
		goto q
	}
	V = 0
r:
	b9 = o - V
	aq = b9 & 7
	ca = b9 & -8
	if uint32(ca) <= uint32(V) {
		ar = V
		goto s
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	g8 = *(*int64)(unsafe.Add(a, uint32(d)))
	a8 = V
	by = g6
	df = g5
	dg = g7
	dh = g8
t:
	di = *(*int64)(unsafe.Add(a, uint32(n+a8)))
	dj = dg ^ di
	dk = df + dj
	dl = by + dh
	dm = base.I64_rotl(by, int64(13)) ^ dl
	dn = dk + dm
	do = dn ^ base.I64_rotl(dm, int64(17))
	dp = dk ^ base.I64_rotl(dj, int64(16))
	dq = 32
	dr = dp + base.I64_rotl(dl, dq)
	ds = base.I64_rotl(dp, int64(21)) ^ dr
	dt = base.I64_rotl(dn, dq)
	du = dr ^ di
	a9 = a8 + 8
	if uint32(a9) < uint32(ca) {
		a8 = a9
		by = do
		df = dt
		dg = ds
		dh = du
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ds
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(d))) = du
	ar = a9
s:
	cb = 4
	if uint32(cb) <= uint32(aq) {
		goto u
	}
	F = 0
	bz = 0
v:
	if uint32(aq) <= uint32(F|1) {
		as = F
		bA = bz
		goto w
	}
	ha = int64(*(*uint16)(unsafe.Add(a, uint32(n+ar+F))))
	as = F | 2
	bA = ha<<(uint(base.I64_extend_i32_u(F<<3))%64) | bz
w:
	if uint32(aq) <= uint32(as) {
		dv = bA
		goto x
	}
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(n+(as+ar)))))
	dv = hb<<(uint(base.I64_extend_i32_u(as<<3))%64) | bA
x:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dv
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aq
y:
	cc = 0
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if gj != 1 {
		bb = cc
		goto c
	}
	j = l0 + 8
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	if gk != 1 {
		goto z
	}
	cd = l0 + 12
A:
	at = *(*int32)(unsafe.Add(a, uint32(j)+24))
	au = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cd)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if uint32(G) < uint32(q) {
		goto a
	}
	if uint32(at) < uint32(G) {
		goto a
	}
	if q == at {
		goto d
	}
	if q == 0 {
		goto B
	}
	gp = int32(*(*int8)(unsafe.Add(a, uint32(au+q))))
	if gp <= -65 {
		goto a
	}
B:
	if G == at {
		goto d
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(au+G))))
	if gq <= -65 {
		goto a
	}
d:
	ce = G - q
	cf = au + q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gs != 1 {
		bb = cc
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	bb = base.B2i32(gu == 47)
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bb)
	e = b + 8
	r = b + 76
	s = 1
	gv = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gv + s
	av = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if av != 0 {
		goto D
	}
	Y = 0
E:
	cg = s - Y
	ay = cg & 7
	ch = cg & -8
	if uint32(ch) <= uint32(Y) {
		az = Y
		goto F
	}
	hj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	hk = *(*int64)(unsafe.Add(a, uint32(e)+16))
	hl = *(*int64)(unsafe.Add(a, uint32(e)+24))
	hm = *(*int64)(unsafe.Add(a, uint32(e)))
	bc = Y
	bE = hk
	dG = hj
	dH = hl
	dI = hm
G:
	dJ = *(*int64)(unsafe.Add(a, uint32(r+bc)))
	dK = dH ^ dJ
	dL = dG + dK
	dM = bE + dI
	dN = base.I64_rotl(bE, int64(13)) ^ dM
	dO = dL + dN
	dP = dO ^ base.I64_rotl(dN, int64(17))
	dQ = dL ^ base.I64_rotl(dK, int64(16))
	dR = 32
	dS = dQ + base.I64_rotl(dM, dR)
	dT = base.I64_rotl(dQ, int64(21)) ^ dS
	dU = base.I64_rotl(dO, dR)
	dV = dS ^ dJ
	bd = bc + 8
	if uint32(bd) < uint32(ch) {
		bc = bd
		bE = dP
		dG = dU
		dH = dT
		dI = dV
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dU
	*(*int64)(unsafe.Add(a, uint32(e))) = dV
	az = bd
F:
	ci = 4
	if uint32(ci) <= uint32(ay) {
		goto H
	}
	I = 0
	bF = 0
I:
	if uint32(ay) <= uint32(I|1) {
		aA = I
		bG = bF
		goto J
	}
	ho = int64(*(*uint16)(unsafe.Add(a, uint32(r+az+I))))
	aA = I | 2
	bG = ho<<(uint(base.I64_extend_i32_u(I<<3))%64) | bF
J:
	if uint32(ay) <= uint32(aA) {
		dW = bG
		goto K
	}
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(r+(aA+az)))))
	dW = hp<<(uint(base.I64_extend_i32_u(aA<<3))%64) | bG
K:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = dW
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ay
L:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = base.B2i32(cj != -1)
	f = b + 8
	t = b + 76
	u = 4
	gx = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = gx + u
	aB = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aB != 0 {
		goto M
	}
	aa = 0
N:
	ck = u - aa
	aE = ck & 7
	cl = ck & -8
	if uint32(cl) <= uint32(aa) {
		aF = aa
		goto O
	}
	hx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	hz = *(*int64)(unsafe.Add(a, uint32(f)+24))
	hA = *(*int64)(unsafe.Add(a, uint32(f)))
	be = aa
	bK = hy
	d7 = hx
	d8 = hz
	d9 = hA
P:
	ea = *(*int64)(unsafe.Add(a, uint32(t+be)))
	eb = d8 ^ ea
	ec = d7 + eb
	ed = bK + d9
	ee = base.I64_rotl(bK, int64(13)) ^ ed
	ef = ec + ee
	eg = ef ^ base.I64_rotl(ee, int64(17))
	eh = ec ^ base.I64_rotl(eb, int64(16))
	ei = 32
	ej = eh + base.I64_rotl(ed, ei)
	ek = base.I64_rotl(eh, int64(21)) ^ ej
	el = base.I64_rotl(ef, ei)
	em = ej ^ ea
	bf = be + 8
	if uint32(bf) < uint32(cl) {
		be = bf
		bK = eg
		d7 = el
		d8 = ek
		d9 = em
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eg
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ek
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(f))) = em
	aF = bf
O:
	cm = 4
	if uint32(cm) <= uint32(aE) {
		goto Q
	}
	K = 0
	bL = 0
R:
	if uint32(aE) <= uint32(K|1) {
		aG = K
		bM = bL
		goto S
	}
	hC = int64(*(*uint16)(unsafe.Add(a, uint32(t+aF+K))))
	aG = K | 2
	bM = hC<<(uint(base.I64_extend_i32_u(K<<3))%64) | bL
S:
	if uint32(aE) <= uint32(aG) {
		en = bM
		goto T
	}
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(t+(aG+aF)))))
	en = hD<<(uint(base.I64_extend_i32_u(aG<<3))%64) | bM
T:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = en
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aE
U:
	if cj == -1 {
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	g = b + 8
	v = b + 76
	w = 4
	gA = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gA + w
	aH = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if aH != 0 {
		goto V
	}
	ac = 0
W:
	cn = w - ac
	aK = cn & 7
	co = cn & -8
	if uint32(co) <= uint32(ac) {
		aL = ac
		goto X
	}
	hL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	hN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	hO = *(*int64)(unsafe.Add(a, uint32(g)))
	bh = ac
	bQ = hM
	ey = hL
	ez = hN
	eA = hO
Y:
	eB = *(*int64)(unsafe.Add(a, uint32(v+bh)))
	eC = ez ^ eB
	eD = ey + eC
	eE = bQ + eA
	eF = base.I64_rotl(bQ, int64(13)) ^ eE
	eG = eD + eF
	eH = eG ^ base.I64_rotl(eF, int64(17))
	eI = eD ^ base.I64_rotl(eC, int64(16))
	eJ = 32
	eK = eI + base.I64_rotl(eE, eJ)
	eL = base.I64_rotl(eI, int64(21)) ^ eK
	eM = base.I64_rotl(eG, eJ)
	eN = eK ^ eB
	bi = bh + 8
	if uint32(bi) < uint32(co) {
		bh = bi
		bQ = eH
		ey = eM
		ez = eL
		eA = eN
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eH
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eL
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eM
	*(*int64)(unsafe.Add(a, uint32(g))) = eN
	aL = bi
X:
	cp = 4
	if uint32(cp) <= uint32(aK) {
		goto Z
	}
	N = 0
	bR = 0
aa:
	if uint32(aK) <= uint32(N|1) {
		aM = N
		bS = bR
		goto ab
	}
	hQ = int64(*(*uint16)(unsafe.Add(a, uint32(v+aL+N))))
	aM = N | 2
	bS = hQ<<(uint(base.I64_extend_i32_u(N<<3))%64) | bR
ab:
	if uint32(aK) <= uint32(aM) {
		eO = bS
		goto ac
	}
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(v+(aM+aL)))))
	eO = hR<<(uint(base.I64_extend_i32_u(aM<<3))%64) | bS
ac:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eO
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aK
ad:
	if bg == 0 {
		goto e
	}
	aN = gz + 24
	cq = bg * 72
ae:
	h = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(aN+-4)))
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	gC = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = gC + y
	aO = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if aO != 0 {
		goto af
	}
	ae = 0
ag:
	cr = y - ae
	aR = cr & 7
	cs = cr & -8
	if uint32(cs) <= uint32(ae) {
		aS = ae
		goto ah
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	h1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	h2 = *(*int64)(unsafe.Add(a, uint32(h)))
	bj = ae
	bW = h0
	eZ = hZ
	e0 = h1
	e1 = h2
ai:
	e2 = *(*int64)(unsafe.Add(a, uint32(x+bj)))
	e3 = e0 ^ e2
	e4 = eZ + e3
	e5 = bW + e1
	e6 = base.I64_rotl(bW, int64(13)) ^ e5
	e7 = e4 + e6
	e8 = e7 ^ base.I64_rotl(e6, int64(17))
	e9 = e4 ^ base.I64_rotl(e3, int64(16))
	fa = 32
	fb = e9 + base.I64_rotl(e5, fa)
	fc = base.I64_rotl(e9, int64(21)) ^ fb
	fd = base.I64_rotl(e7, fa)
	fe = fb ^ e2
	bk = bj + 8
	if uint32(bk) < uint32(cs) {
		bj = bk
		bW = e8
		eZ = fd
		e0 = fc
		e1 = fe
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fd
	*(*int64)(unsafe.Add(a, uint32(h))) = fe
	aS = bk
ah:
	ct = 4
	if uint32(ct) <= uint32(aR) {
		goto aj
	}
	P = 0
	bX = 0
ak:
	if uint32(aR) <= uint32(P|1) {
		aT = P
		bY = bX
		goto al
	}
	h4 = int64(*(*uint16)(unsafe.Add(a, uint32(x+aS+P))))
	aT = P | 2
	bY = h4<<(uint(base.I64_extend_i32_u(P<<3))%64) | bX
al:
	if uint32(aR) <= uint32(aT) {
		ff = bY
		goto am
	}
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(x+(aT+aS)))))
	ff = h5<<(uint(base.I64_extend_i32_u(aT<<3))%64) | bY
am:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ff
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aR
an:
	gE = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(gE)
	i = b + 8
	z = b + 76
	A = 1
	gF = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = gF + A
	aU = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if aU != 0 {
		goto ao
	}
	ag = 0
ap:
	cu = A - ag
	aX = cu & 7
	cv = cu & -8
	if uint32(cv) <= uint32(ag) {
		aY = ag
		goto aq
	}
	id = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ig = *(*int64)(unsafe.Add(a, uint32(i)+24))
	ih = *(*int64)(unsafe.Add(a, uint32(i)))
	bl = ag
	b2 = ie
	fq = id
	fr = ig
	fs = ih
ar:
	ft = *(*int64)(unsafe.Add(a, uint32(z+bl)))
	fu = fr ^ ft
	fv = fq + fu
	fw = b2 + fs
	fx = base.I64_rotl(b2, int64(13)) ^ fw
	fy = fv + fx
	fz = fy ^ base.I64_rotl(fx, int64(17))
	fA = fv ^ base.I64_rotl(fu, int64(16))
	fB = 32
	fC = fA + base.I64_rotl(fw, fB)
	fD = base.I64_rotl(fA, int64(21)) ^ fC
	fE = base.I64_rotl(fy, fB)
	fF = fC ^ ft
	bm = bl + 8
	if uint32(bm) < uint32(cv) {
		bl = bm
		b2 = fz
		fq = fE
		fr = fD
		fs = fF
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fz
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fD
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(i))) = fF
	aY = bm
aq:
	cw = 4
	if uint32(cw) <= uint32(aX) {
		goto as
	}
	R = 0
	b3 = 0
at:
	if uint32(aX) <= uint32(R|1) {
		aZ = R
		b4 = b3
		goto au
	}
	ij = int64(*(*uint16)(unsafe.Add(a, uint32(z+aY+R))))
	aZ = R | 2
	b4 = ij<<(uint(base.I64_extend_i32_u(R<<3))%64) | b3
au:
	if uint32(aX) <= uint32(aZ) {
		fG = b4
		goto av
	}
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(z+(aZ+aY)))))
	fG = ik<<(uint(base.I64_extend_i32_u(aZ<<3))%64) | b4
av:
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = fG
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aX
aw:
	cx = cq + -72
	if cx != 0 {
		aN = aN + 72
		cq = cx
		goto ae
	}
e:
	cy = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2]))) = gH + -1
	il = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	in = *(*int64)(unsafe.Add(a, uint32(b)+56))
	io = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 80
	fI = in | im<<56
	fJ = io ^ fI
	a1 = 16
	fK = fJ + ip
	fL = base.I64_rotl(fJ, a1) ^ fK
	a2 = 21
	fM = fH + il
	B = 32
	fN = fL + base.I64_rotl(fM, B)
	fO = base.I64_rotl(fL, a2) ^ fN
	a3 = 13
	fP = base.I64_rotl(fH, a3) ^ fM
	fQ = fK + fP
	fR = fO + (base.I64_rotl(fQ, B) ^ 255)
	fS = base.I64_rotl(fO, a1) ^ fR
	a4 = 17
	fT = fQ ^ base.I64_rotl(fP, a4)
	fU = fN ^ fI + fT
	fV = fS + base.I64_rotl(fU, B)
	fW = base.I64_rotl(fS, a2) ^ fV
	fX = fU ^ base.I64_rotl(fT, a3)
	fY = fX + fR
	fZ = fW + base.I64_rotl(fY, B)
	f0 = base.I64_rotl(fW, a1) ^ fZ
	f1 = fY ^ base.I64_rotl(fX, a4)
	f2 = f1 + fV
	f3 = f0 + base.I64_rotl(f2, B)
	f4 = base.I64_rotl(f0, a2) ^ f3
	f5 = base.I64_rotl(f1, a3) ^ f2
	f6 = f5 + fZ
	f7 = f4 + base.I64_rotl(f6, B)
	f8 = base.I64_rotl(f5, a4) ^ f6
	f9 = base.I64_rotl(f8, a3) ^ (f8 + f3)
	ga = f9 + f7
	cz = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(f4, a1)^f7, a2) ^ base.I64_rotl(f9, a4) ^ int64(uint64(ga)>>(uint(B)%64)) ^ ga)
	cA = -2
	if uint32(cz) < uint32(cA) {
		goto ax
	}
	cB = cA
ay:
	return cB
f:
	gI = m.G0
	bn = gI - 16
	m.G0 = bn
	if a5 != -1 {
		goto az
	}
	gJ = m.G2
	cC = 8
	bo = m.G1
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = base.I64_extend_i32_u(gJ+cC)<<32 | base.I64_extend_i32_u(bo+525684)
	Fn217(m, bo+3861, bn+cC, bo+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = 8 - ah
	gf = base.B2i32(uint32(l) < uint32(S))
	if uint32(l) < uint32(S) {
		goto aA
	}
	ai = S
aB:
	if 4 <= uint32(ai) {
		goto aC
	}
	C = 0
	bp = 0
aD:
	if uint32(ai) <= uint32(C|1) {
		aj = C
		bq = bp
		goto aE
	}
	gL = int64(*(*uint16)(unsafe.Add(a, uint32(k+C))))
	aj = C | 2
	bq = gL<<(uint(base.I64_extend_i32_u(C<<3))%64) | bp
aE:
	if uint32(ai) <= uint32(aj) {
		cE = bq
		goto aF
	}
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(k+aj))))
	cE = gM<<(uint(base.I64_extend_i32_u(aj<<3))%64) | bq
aF:
	gN = *(*int64)(unsafe.Add(a, uint32(c)+48))
	br = gN | cE<<(uint(base.I64_extend_i32_u(ah<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = br
	if uint32(l) < uint32(S) {
		goto aG
	}
	gO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cF = gP ^ br
	cG = gO + cF
	cH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gQ = *(*int64)(unsafe.Add(a, uint32(c)))
	cI = cH + gQ
	cJ = base.I64_rotl(cH, int64(13)) ^ cI
	cK = cG + cJ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cK ^ base.I64_rotl(cJ, int64(17))
	cL = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(cK, cL)
	cM = cG ^ base.I64_rotl(cF, int64(16))
	cN = cM + base.I64_rotl(cI, cL)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(cM, int64(21)) ^ cN
	*(*int64)(unsafe.Add(a, uint32(c))) = cN ^ br
	T = S
	goto i
aC:
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	C = 4
	bp = gK
	goto aD
aA:
	ai = l
	goto aB
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah + l
	goto p
l:
	gV = int64(*(*uint32)(unsafe.Add(a, uint32(k+al))))
	D = b8
	bt = gV
	goto m
q:
	U = 8 - an
	gi = base.B2i32(uint32(o) < uint32(U))
	if uint32(o) < uint32(U) {
		goto aH
	}
	ao = U
aI:
	if 4 <= uint32(ao) {
		goto aJ
	}
	E = 0
	bv = 0
aK:
	if uint32(ao) <= uint32(E|1) {
		ap = E
		bw = bv
		goto aL
	}
	gZ = int64(*(*uint16)(unsafe.Add(a, uint32(n+E))))
	ap = E | 2
	bw = gZ<<(uint(base.I64_extend_i32_u(E<<3))%64) | bv
aL:
	if uint32(ao) <= uint32(ap) {
		c5 = bw
		goto aM
	}
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(n+ap))))
	c5 = g0<<(uint(base.I64_extend_i32_u(ap<<3))%64) | bw
aM:
	g1 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	bx = g1 | c5<<(uint(base.I64_extend_i32_u(an<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bx
	if uint32(o) < uint32(U) {
		goto aN
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	c6 = g3 ^ bx
	c7 = g2 + c6
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g4 = *(*int64)(unsafe.Add(a, uint32(d)))
	c9 = c8 + g4
	da = base.I64_rotl(c8, int64(13)) ^ c9
	db = c7 + da
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = db ^ base.I64_rotl(da, int64(17))
	dc = 32
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_rotl(db, dc)
	dd = c7 ^ base.I64_rotl(c6, int64(16))
	de = dd + base.I64_rotl(c9, dc)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(dd, int64(21)) ^ de
	*(*int64)(unsafe.Add(a, uint32(d))) = de ^ bx
	V = U
	goto r
aJ:
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	E = 4
	bv = gY
	goto aK
aH:
	ao = o
	goto aI
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = an + o
	goto y
u:
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(n+ar))))
	F = cb
	bz = g9
	goto v
a:
	gr = m.G1
	Fn258(m, au, at, q, G, gr+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gl != 0 {
		cd = l0 + 20
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if p == 0 {
		goto b
	}
	if uint32(p) < uint32(W) {
		goto aO
	}
	if W == p {
		goto b
	}
aP:
	gn = m.G1
	Fn258(m, ba, W, p, W, gn+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ce = W - p
	cf = ba + p
	goto C
aO:
	gm = int32(*(*int8)(unsafe.Add(a, uint32(ba+p))))
	if gm < -64 {
		goto aP
	}
	goto b
D:
	X = 8 - av
	gw = base.B2i32(uint32(s) < uint32(X))
	if uint32(s) < uint32(X) {
		goto aQ
	}
	aw = X
aR:
	if 4 <= uint32(aw) {
		goto aS
	}
	H = 0
	bB = 0
aT:
	if uint32(aw) <= uint32(H|1) {
		ax = H
		bC = bB
		goto aU
	}
	hd = int64(*(*uint16)(unsafe.Add(a, uint32(r+H))))
	ax = H | 2
	bC = hd<<(uint(base.I64_extend_i32_u(H<<3))%64) | bB
aU:
	if uint32(aw) <= uint32(ax) {
		dw = bC
		goto aV
	}
	he = int64(*(*uint8)(unsafe.Add(a, uint32(r+ax))))
	dw = he<<(uint(base.I64_extend_i32_u(ax<<3))%64) | bC
aV:
	hf = *(*int64)(unsafe.Add(a, uint32(e)+48))
	bD = hf | dw<<(uint(base.I64_extend_i32_u(av<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bD
	if uint32(s) < uint32(X) {
		goto aW
	}
	hg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	hh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dx = hh ^ bD
	dy = hg + dx
	dz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	hi = *(*int64)(unsafe.Add(a, uint32(e)))
	dA = dz + hi
	dB = base.I64_rotl(dz, int64(13)) ^ dA
	dC = dy + dB
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dC ^ base.I64_rotl(dB, int64(17))
	dD = 32
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_rotl(dC, dD)
	dE = dy ^ base.I64_rotl(dx, int64(16))
	dF = dE + base.I64_rotl(dA, dD)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_rotl(dE, int64(21)) ^ dF
	*(*int64)(unsafe.Add(a, uint32(e))) = dF ^ bD
	Y = X
	goto E
aS:
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	H = 4
	bB = hc
	goto aT
aQ:
	aw = s
	goto aR
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = av + s
	goto L
H:
	hn = int64(*(*uint32)(unsafe.Add(a, uint32(r+az))))
	I = ci
	bF = hn
	goto I
M:
	Z = 8 - aB
	gy = base.B2i32(uint32(u) < uint32(Z))
	if uint32(u) < uint32(Z) {
		goto aX
	}
	aC = Z
aY:
	if 4 <= uint32(aC) {
		goto aZ
	}
	J = 0
	bH = 0
a0:
	if uint32(aC) <= uint32(J|1) {
		aD = J
		bI = bH
		goto a1
	}
	hr = int64(*(*uint16)(unsafe.Add(a, uint32(t+J))))
	aD = J | 2
	bI = hr<<(uint(base.I64_extend_i32_u(J<<3))%64) | bH
a1:
	if uint32(aC) <= uint32(aD) {
		dX = bI
		goto a2
	}
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(t+aD))))
	dX = hs<<(uint(base.I64_extend_i32_u(aD<<3))%64) | bI
a2:
	ht = *(*int64)(unsafe.Add(a, uint32(f)+48))
	bJ = ht | dX<<(uint(base.I64_extend_i32_u(aB<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bJ
	if uint32(u) < uint32(Z) {
		goto a3
	}
	hu = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	dY = hv ^ bJ
	dZ = hu + dY
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	hw = *(*int64)(unsafe.Add(a, uint32(f)))
	d1 = d0 + hw
	d2 = base.I64_rotl(d0, int64(13)) ^ d1
	d3 = dZ + d2
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d3 ^ base.I64_rotl(d2, int64(17))
	d4 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_rotl(d3, d4)
	d5 = dZ ^ base.I64_rotl(dY, int64(16))
	d6 = d5 + base.I64_rotl(d1, d4)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_rotl(d5, int64(21)) ^ d6
	*(*int64)(unsafe.Add(a, uint32(f))) = d6 ^ bJ
	aa = Z
	goto N
aZ:
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	J = 4
	bH = hq
	goto a0
aX:
	aC = u
	goto aY
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aB + u
	goto U
Q:
	hB = int64(*(*uint32)(unsafe.Add(a, uint32(t+aF))))
	K = cm
	bL = hB
	goto R
V:
	ab = 8 - aH
	gB = base.B2i32(uint32(w) < uint32(ab))
	if uint32(w) < uint32(ab) {
		goto a4
	}
	aI = ab
a5:
	if 4 <= uint32(aI) {
		goto a6
	}
	L = 0
	bN = 0
a7:
	if uint32(aI) <= uint32(L|1) {
		aJ = L
		bO = bN
		goto a8
	}
	hF = int64(*(*uint16)(unsafe.Add(a, uint32(v+L))))
	aJ = L | 2
	bO = hF<<(uint(base.I64_extend_i32_u(L<<3))%64) | bN
a8:
	if uint32(aI) <= uint32(aJ) {
		eo = bO
		goto a9
	}
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	eo = hG<<(uint(base.I64_extend_i32_u(aJ<<3))%64) | bO
a9:
	hH = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bP = hH | eo<<(uint(base.I64_extend_i32_u(aH<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bP
	if uint32(w) < uint32(ab) {
		goto ba
	}
	hI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ep = hJ ^ bP
	eq = hI + ep
	er = *(*int64)(unsafe.Add(a, uint32(g)+16))
	hK = *(*int64)(unsafe.Add(a, uint32(g)))
	es = er + hK
	et = base.I64_rotl(er, int64(13)) ^ es
	eu = eq + et
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eu ^ base.I64_rotl(et, int64(17))
	ev = 32
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_rotl(eu, ev)
	ew = eq ^ base.I64_rotl(ep, int64(16))
	ex = ew + base.I64_rotl(es, ev)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_rotl(ew, int64(21)) ^ ex
	*(*int64)(unsafe.Add(a, uint32(g))) = ex ^ bP
	ac = ab
	goto W
a6:
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	L = 4
	bN = hE
	goto a7
a4:
	aI = w
	goto a5
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aH + w
	goto ad
Z:
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(v+aL))))
	N = cp
	bR = hP
	goto aa
af:
	ad = 8 - aO
	gD = base.B2i32(uint32(y) < uint32(ad))
	if uint32(y) < uint32(ad) {
		goto bb
	}
	aP = ad
bc:
	if 4 <= uint32(aP) {
		goto bd
	}
	O = 0
	bT = 0
be:
	if uint32(aP) <= uint32(O|1) {
		aQ = O
		bU = bT
		goto bf
	}
	hT = int64(*(*uint16)(unsafe.Add(a, uint32(x+O))))
	aQ = O | 2
	bU = hT<<(uint(base.I64_extend_i32_u(O<<3))%64) | bT
bf:
	if uint32(aP) <= uint32(aQ) {
		eP = bU
		goto bg
	}
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(x+aQ))))
	eP = hU<<(uint(base.I64_extend_i32_u(aQ<<3))%64) | bU
bg:
	hV = *(*int64)(unsafe.Add(a, uint32(h)+48))
	bV = hV | eP<<(uint(base.I64_extend_i32_u(aO<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bV
	if uint32(y) < uint32(ad) {
		goto bh
	}
	hW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	hX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	eQ = hX ^ bV
	eR = hW + eQ
	eS = *(*int64)(unsafe.Add(a, uint32(h)+16))
	hY = *(*int64)(unsafe.Add(a, uint32(h)))
	eT = eS + hY
	eU = base.I64_rotl(eS, int64(13)) ^ eT
	eV = eR + eU
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eV ^ base.I64_rotl(eU, int64(17))
	eW = 32
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_rotl(eV, eW)
	eX = eR ^ base.I64_rotl(eQ, int64(16))
	eY = eX + base.I64_rotl(eT, eW)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_rotl(eX, int64(21)) ^ eY
	*(*int64)(unsafe.Add(a, uint32(h))) = eY ^ bV
	ae = ad
	goto ag
bd:
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	O = 4
	bT = hS
	goto be
bb:
	aP = y
	goto bc
bh:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aO + y
	goto an
aj:
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(x+aS))))
	P = ct
	bX = h3
	goto ak
ao:
	af = 8 - aU
	gG = base.B2i32(uint32(A) < uint32(af))
	if uint32(A) < uint32(af) {
		goto bi
	}
	aV = af
bj:
	if 4 <= uint32(aV) {
		goto bk
	}
	Q = 0
	bZ = 0
bl:
	if uint32(aV) <= uint32(Q|1) {
		aW = Q
		b0 = bZ
		goto bm
	}
	h7 = int64(*(*uint16)(unsafe.Add(a, uint32(z+Q))))
	aW = Q | 2
	b0 = h7<<(uint(base.I64_extend_i32_u(Q<<3))%64) | bZ
bm:
	if uint32(aV) <= uint32(aW) {
		fg = b0
		goto bn
	}
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(z+aW))))
	fg = h8<<(uint(base.I64_extend_i32_u(aW<<3))%64) | b0
bn:
	h9 = *(*int64)(unsafe.Add(a, uint32(i)+48))
	b1 = h9 | fg<<(uint(base.I64_extend_i32_u(aU<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = b1
	if uint32(A) < uint32(af) {
		goto bo
	}
	ia = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ib = *(*int64)(unsafe.Add(a, uint32(i)+24))
	fh = ib ^ b1
	fi = ia + fh
	fj = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ic = *(*int64)(unsafe.Add(a, uint32(i)))
	fk = fj + ic
	fl = base.I64_rotl(fj, int64(13)) ^ fk
	fm = fi + fl
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fm ^ base.I64_rotl(fl, int64(17))
	fn = 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_rotl(fm, fn)
	fo = fi ^ base.I64_rotl(fh, int64(16))
	fp = fo + base.I64_rotl(fk, fn)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_rotl(fo, int64(21)) ^ fp
	*(*int64)(unsafe.Add(a, uint32(i))) = fp ^ b1
	ag = af
	goto ap
bk:
	h6 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	Q = 4
	bZ = h6
	goto bl
bi:
	aV = A
	goto bj
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aU + A
	goto aw
as:
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(z+aY))))
	R = cw
	b3 = ii
	goto at
ax:
	cB = cz
	goto ay
az:
	cD = m.G1
	Fn217(m, cD+205296, 125, cD+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, G, k, p, H, I, J, K, L, f, N, O, P, q, Q int32
	var r, h, R, s, t, S, T, U, u, V, c, W, v, X, Y, w int32
	var d, i, Z, aa, ab, x, ac, ad, ae, y, af, ag, ah, l, j, g int32
	var z, ai, e, aj, A, ak, al, am, B, C, an, ao, n, ap, D, o int32
	var E, aq int32
	var ar int64
	F = m.G0
	b = F - 192
	m.G0 = b
	G = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	if k <= -1 {
		goto b
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = k + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[7]))))
	if H == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	I = m.G1
	Fn249(m, b+48, I+498852, l1, l2, l3, b+4, 1)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if ar != 1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = L
	j = K
	g = J
a:
	if l != 1 {
		goto e
	}
	if j != 0 {
		goto f
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
g:
	B = 0
h:
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2]))) = an + -1
	m.G0 = b + 192
	return B
i:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = m.G1
	Fn225(m, b+160, aq+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G0
	n = ao - 16
	m.G0 = n
	if k != -1 {
		goto k
	}
	ap = m.G2
	D = 8
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(ap+D)<<32 | base.I64_extend_i32_u(o+525684)
	Fn217(m, o+3861, n+D, o+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if O&32 != 0 {
		goto m
	}
	P = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < q {
		goto n
	}
	Q = m.G14
	*(*int32)(unsafe.Add(a, uint32(Q))) = q + 1
n:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
o:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto i
	}
	R = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t + 526372
	Fn265(m, b+16, t+53228, 5, b+48)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = U
	j = T
	g = S
	goto a
m:
	Fn2113(m, b+48, l0+8)
	a = m.M
	v = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	if X != 3 {
		goto p
	}
	x = v + 513064
q:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = m.G8
	Fn222(m, b+152, ad, ac)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ae != 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	base.MemoryCopy(m, y+8, b+48, int32(104))
	B = y
	goto h
l:
	u = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 202213
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = m.G0
	w = 16
	d = Y - w
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i + 514036
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i + 67804
	Z = m.G2
	Fn196(m, b+152, i+513024, Z+2, i+40634, 12, d+4)
	a = m.M
	m.G0 = d + w
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aa != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+156))
	x = ab
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2095(m, b+48)
	a = m.M
	l = ah
	j = ag
	g = af
	goto a
f:
	al = *(*int32)(unsafe.Add(a, uint32(g+4)))
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, j, al, am)
	a = m.M
	goto g
e:
	z = m.G1
	ai = m.G0
	e = ai - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 205095
	aj = m.G2
	A = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aj+A)<<32 | base.I64_extend_i32_u(e)
	ak = m.G1
	Fn217(m, ak+3861, e+A, z+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	E = m.G1
	Fn217(m, E+205296, 125, E+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, V, W, H, I, aX, X, J, j, Y, K, k, l, aY, Z, d int32
	var e, aZ, n, L, aa, o, N, b, a0, ab, a1, ac, a2, ad, ae, f int32
	var p, af, ag, ah, O, P, a3, ai, Q, q, aj, R, r, s, a4, ak int32
	var g, h, a5, t, S, al, u, T, am, c, a6, an, a7, ao, a8, ap int32
	var aq, i, a9, ar, as, at, au, v, av, w, ba, aw, ax, ay, x, az int32
	var aA, y, aB, aC, aD, z, aE, A, bb, aF, aG, aH, B, aI, aJ, C int32
	var aK, aL, aM, D, aN, E, bc, aO, aP, aQ, F, aR, aS, G, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _, _, _ = aX, aY, aZ, a0, a3, a4, a5, a6
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = l0 + base.B2i32(uint32(U) < uint32(V))<<2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto a
	}
	X = 8
b:
	J = l0 + X
	j = l0 + base.B2i32(uint32(V) <= uint32(U))<<2
	if uint32(H) < uint32(I) {
		goto c
	}
	Y = 12
d:
	K = l0 + Y
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = base.B2i32(uint32(k) < uint32(l))
	if uint32(k) < uint32(l) {
		goto e
	}
	Z = j
f:
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aZ = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto g
	}
	n = Z
h:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(d) < uint32(e) {
		goto i
	}
	aa = J
j:
	if uint32(k) < uint32(l) {
		goto k
	}
	o = aa
l:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(d) < uint32(e) {
		goto m
	}
	b = e
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	a0 = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto o
	}
	ab = n
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a1
	if uint32(N) < uint32(L) {
		goto q
	}
	ac = o
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a2
	ad = l2 + 12
	if uint32(k) < uint32(l) {
		goto s
	}
	ae = K
t:
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	p = l0 + 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = p + base.B2i32(uint32(af) < uint32(ag))<<2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a3 = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto u
	}
	ai = 8
v:
	Q = p + ai
	q = p + base.B2i32(uint32(ag) <= uint32(af))<<2
	if uint32(O) < uint32(P) {
		goto w
	}
	aj = 12
x:
	R = p + aj
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto y
	}
	ak = q
z:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	a5 = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto A
	}
	t = ak
B:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(g) < uint32(h) {
		goto C
	}
	al = Q
D:
	if uint32(r) < uint32(s) {
		goto E
	}
	u = al
F:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	am = l2 + 16
	if uint32(g) < uint32(h) {
		goto G
	}
	c = h
H:
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	a6 = base.B2i32(uint32(T) < uint32(S))
	if uint32(T) < uint32(S) {
		goto I
	}
	an = t
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = a7
	if uint32(T) < uint32(S) {
		goto K
	}
	ao = u
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = a8
	ap = l2 + 28
	if uint32(r) < uint32(s) {
		goto M
	}
	aq = R
N:
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = i
	a9 = base.B2i32(uint32(c) < uint32(b))
	if uint32(c) < uint32(b) {
		goto O
	}
	ar = b
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if uint32(f) < uint32(i) {
		goto Q
	}
	as = f
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = as
	at = 2
	au = am + a9<<(uint(at)%32)
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = l2 + base.B2i32(uint32(b) <= uint32(c))<<(uint(at)%32)
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto S
	}
	aw = w
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	if uint32(f) <= uint32(i) {
		goto U
	}
	ax = 0
V:
	ay = ap + ax
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(i) < uint32(f) {
		goto W
	}
	az = 0
X:
	aA = ad + az
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(y) < uint32(x) {
		goto Y
	}
	aB = y
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aB
	aC = 2
	aD = au + ba<<(uint(aC)%32)
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = av + base.B2i32(uint32(w) <= uint32(v))<<(uint(aC)%32)
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	bb = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto aa
	}
	aF = A
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	if uint32(y) <= uint32(x) {
		goto ac
	}
	aG = 0
ad:
	aH = ay + aG
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(x) < uint32(y) {
		goto ae
	}
	aI = 0
af:
	aJ = aA + aI
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(C) < uint32(B) {
		goto ag
	}
	aK = C
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aK
	aL = 2
	aM = aD + bb<<(uint(aL)%32)
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aE + base.B2i32(uint32(A) <= uint32(z))<<(uint(aL)%32)
	E = *(*int32)(unsafe.Add(a, uint32(aN)))
	bc = base.B2i32(uint32(D) < uint32(E))
	if uint32(D) < uint32(E) {
		goto ai
	}
	aO = E
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO
	if uint32(C) <= uint32(B) {
		goto ak
	}
	aP = 0
al:
	aQ = aH + aP
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(B) < uint32(C) {
		goto am
	}
	aR = 0
an:
	aS = aJ + aR
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(G) < uint32(F) {
		goto ao
	}
	aT = G
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aT
	if uint32(F) < uint32(G) {
		goto aq
	}
	aU = 0
ar:
	if aN+base.B2i32(uint32(E) <= uint32(D))<<2 != aS+aU+4 {
		goto as
	}
	if uint32(G) <= uint32(F) {
		goto at
	}
	aV = 0
au:
	if aM+bc<<2 == aQ+aV+4 {
		goto av
	}
as:
	aW = m.G1
	Fn217(m, aW+83910, 153, aW+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = 12
	goto b
c:
	Y = 8
	goto d
e:
	Z = J
	goto f
g:
	n = W
	goto h
i:
	aa = j
	goto j
k:
	o = K
	goto l
m:
	b = d
	goto n
o:
	ab = o
	goto p
q:
	ac = n
	goto r
s:
	ae = j
	goto t
u:
	ai = 12
	goto v
w:
	aj = 8
	goto x
y:
	ak = Q
	goto z
A:
	t = ah
	goto B
C:
	al = q
	goto D
E:
	u = R
	goto F
G:
	c = g
	goto H
I:
	an = u
	goto J
K:
	ao = t
	goto L
M:
	aq = q
	goto N
O:
	ar = c
	goto P
Q:
	as = i
	goto R
S:
	aw = v
	goto T
U:
	ax = -4
	goto V
W:
	az = -4
	goto X
Y:
	aB = x
	goto Z
aa:
	aF = z
	goto ab
ac:
	aG = -4
	goto ad
ae:
	aI = -4
	goto af
ag:
	aK = B
	goto ah
ai:
	aO = D
	goto aj
ak:
	aP = -4
	goto al
am:
	aR = -4
	goto an
ao:
	aT = F
	goto ap
av:
	return
aq:
	aU = -4
	goto ar
at:
	aV = -4
	goto au
}
func Fn2691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, g, j, x, h, y, z, i, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, k, O, P, Q, R, S, e, l, n int32
	var T, U, V, W, o, X, Y, Z, aa, ab, ac, ad, ae, c, p, q int32
	var r, af, ag, s, t, u, d, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, f int32
	var as, at int64
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	w = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 8
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, w+209253, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if y != 0 {
		c = 1
	} else {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if z&128 != 0 {
			R = m.G1
			S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, R+75096, 3)
			a = m.M
			if S != 0 {
				c = 1
			} else {
				as = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
				l = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 521756
				at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				n = b + 16
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
				T = Fn838(m, n, l+209261, 3)
				a = m.M
				if T != 0 {
					c = e
				} else {
					U = m.G1
					V = Fn838(m, b+16, U+209296, 2)
					a = m.M
					if V != 0 {
						c = e
					} else {
						W = *(*int32)(unsafe.Add(a, uint32(l0)))
						o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						X = *(*int32)(unsafe.Add(a, uint32(o)+8))
						Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
						Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, W+(X+-1)&-8+8, b+32)
						a = m.M
						if Z != 0 {
							c = e
						} else {
							aa = m.G1
							ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
							ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
							ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
							ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75099, 2)
							a = m.M
							c = ae
						}
					}
				}
			}
		} else {
			i = 1
			A = m.G1
			B = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, A+75093, 3)
			a = m.M
			if B != 0 {
				c = i
			} else {
				C = m.G1
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+209261, 3)
				a = m.M
				if G != 0 {
					c = i
				} else {
					H = m.G1
					I = *(*int32)(unsafe.Add(a, uint32(l1)))
					J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					K = *(*int32)(unsafe.Add(a, uint32(J)+12))
					L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+209296, 2)
					a = m.M
					if L != 0 {
						c = i
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(l0)))
						k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						O = *(*int32)(unsafe.Add(a, uint32(k)+8))
						P = *(*int32)(unsafe.Add(a, uint32(k)+12))
						Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, N+(O+-1)&-8+8, l1)
						a = m.M
						c = Q
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	p = m.G2
	q = m.G1
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
	af = Fn302(m, b+8, q+209264, 12, l0+j, p+39)
	a = m.M
	ag = Fn302(m, af, q+208665, 11, b+4, p+112)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	u = s | t
	if s != r {
		f = u
	} else {
		if t&1 != 0 {
			f = u
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(ag)))
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if ah&128 != 0 {
				an = m.G1
				ao = *(*int32)(unsafe.Add(a, uint32(d)))
				ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
				ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, an+208578, 1)
				a = m.M
				f = ar
			} else {
				ai = m.G1
				aj = *(*int32)(unsafe.Add(a, uint32(d)))
				ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
				al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
				am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75274, 2)
				a = m.M
				f = am
			}
		}
	}
	m.G0 = b + 48
	return f & 1
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, an, B, C, D, a3, ao, b, c, ap, E, d, e, a4, aq, f int32
	var g, a5, h, F, ar, i, G, as, a6, at, au, av, aw, j, ax, ay int32
	var H, I, J, a7, az, k, l, aA, K, n, o, a8, aB, p, q, a9 int32
	var r, L, aC, s, N, aD, aE, ba, aF, aG, aH, aI, O, P, bb, t int32
	var u, bc, aJ, Q, R, S, T, bd, aK, aL, U, aM, V, v, w, be int32
	var aN, aO, W, X, Y, Z, bf, aP, aQ, aa, aR, ab, x, y, bg, aS int32
	var aT, ac, ad, ae, af, bh, aU, aV, ag, aW, ah, z, A, bi, aX, aY int32
	var aZ, a0 int32
	var ai, bj, bk, aj, ak, bl, bm, al, a1, a2, bn, bo, bp, bq, br, bs int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a3, a4, a5, a6, a7, a8, a9, ba, bc, be, bg, bi
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = l0 + base.B2i32(uint32(am) < uint32(an))<<3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = base.B2i32(uint32(C) < uint32(D))
	if uint32(C) < uint32(D) {
		goto a
	}
	ao = 16
b:
	b = l0 + ao
	c = l0 + base.B2i32(uint32(an) <= uint32(am))<<3
	if uint32(C) < uint32(D) {
		goto c
	}
	ap = 24
d:
	E = l0 + ap
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto e
	}
	aq = c
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto g
	}
	h = aq
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(g) {
		goto i
	}
	ar = b
j:
	if uint32(d) < uint32(e) {
		goto k
	}
	i = ar
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(g) {
		goto m
	}
	as = B
n:
	ai = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ai
	a6 = base.B2i32(uint32(G) < uint32(F))
	if uint32(G) < uint32(F) {
		goto o
	}
	at = h
p:
	bj = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bj
	if uint32(G) < uint32(F) {
		goto q
	}
	au = i
r:
	bk = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bk
	av = l2 + 24
	if uint32(d) < uint32(e) {
		goto s
	}
	aw = E
t:
	aj = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = aj
	j = l0 + 32
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = j + base.B2i32(uint32(ax) < uint32(ay))<<3
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = base.B2i32(uint32(I) < uint32(J))
	if uint32(I) < uint32(J) {
		goto u
	}
	az = 16
v:
	k = j + az
	l = j + base.B2i32(uint32(ay) <= uint32(ax))<<3
	if uint32(I) < uint32(J) {
		goto w
	}
	aA = 24
x:
	K = j + aA
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = base.B2i32(uint32(n) < uint32(o))
	if uint32(n) < uint32(o) {
		goto y
	}
	aB = l
z:
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = base.B2i32(uint32(p) < uint32(q))
	if uint32(p) < uint32(q) {
		goto A
	}
	r = aB
B:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(p) < uint32(q) {
		goto C
	}
	aC = k
D:
	if uint32(n) < uint32(o) {
		goto E
	}
	s = aC
F:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = l2 + 32
	if uint32(p) < uint32(q) {
		goto G
	}
	aE = H
H:
	ak = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ak
	ba = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto I
	}
	aF = r
J:
	bl = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = bl
	if uint32(N) < uint32(L) {
		goto K
	}
	aG = s
L:
	bm = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = bm
	aH = l2 + 56
	if uint32(n) < uint32(o) {
		goto M
	}
	aI = K
N:
	al = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = al
	O = base.I32_wrap_i64(ak)
	P = base.I32_wrap_i64(ai)
	bb = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto O
	}
	a1 = ai
P:
	*(*int64)(unsafe.Add(a, uint32(l1))) = a1
	t = base.I32_wrap_i64(al)
	u = base.I32_wrap_i64(aj)
	bc = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto Q
	}
	a2 = al
R:
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a2
	aJ = 3
	Q = aD + bb<<(uint(aJ)%32)
	R = l2 + base.B2i32(uint32(P) <= uint32(O))<<(uint(aJ)%32)
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	bd = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		goto S
	}
	aK = R
T:
	bn = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bn
	if uint32(t) < uint32(u) {
		goto U
	}
	aL = 0
V:
	U = av + aL
	if uint32(u) <= uint32(t) {
		goto W
	}
	aM = 0
X:
	V = aH + aM
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	be = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto Y
	}
	aN = V
Z:
	bo = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = bo
	aO = 3
	W = Q + bd<<(uint(aO)%32)
	X = R + base.B2i32(uint32(T) <= uint32(S))<<(uint(aO)%32)
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto aa
	}
	aP = X
ab:
	bp = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bp
	if uint32(v) < uint32(w) {
		goto ac
	}
	aQ = 0
ad:
	aa = U + aQ
	if uint32(w) <= uint32(v) {
		goto ae
	}
	aR = 0
af:
	ab = V + aR
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto ag
	}
	aS = ab
ah:
	bq = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bq
	aT = 3
	ac = W + bf<<(uint(aT)%32)
	ad = X + base.B2i32(uint32(Z) <= uint32(Y))<<(uint(aT)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	bh = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto ai
	}
	aU = ad
aj:
	br = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = br
	if uint32(x) < uint32(y) {
		goto ak
	}
	aV = 0
al:
	ag = aa + aV
	if uint32(y) <= uint32(x) {
		goto am
	}
	aW = 0
an:
	ah = ab + aW
	z = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = *(*int32)(unsafe.Add(a, uint32(ag)))
	bi = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto ao
	}
	aX = ah
ap:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bs
	if uint32(z) < uint32(A) {
		goto aq
	}
	aY = 0
ar:
	if ad+base.B2i32(uint32(af) <= uint32(ae))<<3 != ag+aY+8 {
		goto as
	}
	if uint32(A) <= uint32(z) {
		goto at
	}
	aZ = 0
au:
	if ac+bh<<3 == ah+aZ+8 {
		goto av
	}
as:
	a0 = m.G1
	Fn217(m, a0+83910, 153, a0+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = 24
	goto b
c:
	ap = 16
	goto d
e:
	aq = b
	goto f
g:
	h = B
	goto h
i:
	ar = c
	goto j
k:
	i = E
	goto l
m:
	as = b
	goto n
o:
	at = i
	goto p
q:
	au = h
	goto r
s:
	aw = c
	goto t
u:
	az = 24
	goto v
w:
	aA = 16
	goto x
y:
	aB = k
	goto z
A:
	r = H
	goto B
C:
	aC = l
	goto D
E:
	s = K
	goto F
G:
	aE = k
	goto H
I:
	aF = s
	goto J
K:
	aG = r
	goto L
M:
	aI = l
	goto N
O:
	a1 = ak
	goto P
Q:
	a2 = aj
	goto R
S:
	aK = Q
	goto T
U:
	aL = -8
	goto V
W:
	aM = -8
	goto X
Y:
	aN = U
	goto Z
aa:
	aP = W
	goto ab
ac:
	aQ = -8
	goto ad
ae:
	aR = -8
	goto af
ag:
	aS = aa
	goto ah
ai:
	aU = ac
	goto aj
ak:
	aV = -8
	goto al
am:
	aW = -8
	goto an
ao:
	aX = ag
	goto ap
av:
	return
aq:
	aY = -8
	goto ar
at:
	aZ = -8
	goto au
}
func Fn2876(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, b, J, h, o, K, L, e, f, N, p, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, q, aa, ab, g, ac, ad, r, s, ae int32
	var af, i, ag, t, j, u, k, ah, c, v, w, ai, aj, x, l, y int32
	var z, A, ak, al, am, an, n, B, C, ao, d, ap, D, aq, ar, as int32
	var E, F, at int32
	var au, av, aw, ax, G, H int64
	var ay float64
	I = m.G0
	b = I - 112
	m.G0 = b
	J = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	if h <= -1 {
		goto a
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))) = h + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))))
	if K == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = L
c:
	if e == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = base.B2i32(f == e)
	if f == e {
		goto e
	}
	p = f
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if N == 0 {
		e = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn2875(m, b+8, O, P)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if au != 1 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+59)) = R
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + -1
	x = W
	l = V
	y = U
	H = av
	z = X
	A = Y
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+59))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+45)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l != 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B != 0 {
		goto j
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
k:
	E = 0
l:
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = at + -1
	m.G0 = b + 112
	return E
m:
	aj = m.G1
	Fn167(m, aj+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = m.G1
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	v = m.G2
	G = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(G)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(G)%64) | base.I64_extend_i32_u(c)
	ai = m.G1
	Fn217(m, ai+3518, c+16, k+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G0
	i = af - 16
	m.G0 = i
	if h != -1 {
		goto p
	}
	ag = m.G2
	t = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ag+t)<<32 | base.I64_extend_i32_u(j+525684)
	Fn217(m, j+3861, i+t, j+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = *(*float64)(unsafe.Add(a, uint32(b)+16))
	s = m.Env.PyFloat_FromDouble(m, ay)
	a = m.M
	if s == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae + -1
	E = s
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 80
	aa = Fn436(m, b+92, q+206318, 24)
	a = m.M
	if aa != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
	ad = m.G1
	r = 0
	x = g
	l = 1
	y = r
	H = 0
	z = ad + 526028
	A = r
	goto h
e:
	p = e + 1
	goto f
p:
	u = m.G1
	Fn217(m, u+205296, 125, u+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(n+4)))
	as = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, B, ar, as)
	a = m.M
	goto k
i:
	C = m.G1
	ao = m.G0
	d = ao - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 205095
	ap = m.G2
	D = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(ap+D)<<32 | base.I64_extend_i32_u(d)
	aq = m.G1
	Fn217(m, aq+3861, d+D, C+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, f, d, g, h, c, J, x, e, l, n, y, K, L, N int32
	var z, A, B, O, C, P, Q, D, R, S, E, o, T, U, p, q int32
	var r, F, G, H, s, t, u, v, i, V, j, k, w, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	I = m.G0
	b = I - 48
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
a:
	m.G0 = b + 48
	return
i:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch d {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	if f == 0 {
		goto c
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3006(m, b+24, b+8, L, N)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	if z != 0 {
		goto m
	}
	A = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(A)
	goto a
o:
	Fn194(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, Y)
	a = m.M
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto p
	}
	w = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	W = 2 - f
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	goto d
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn3007(m, b+8, g, c)
	a = m.M
	p = 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == p {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 0 {
		goto s
	}
	G = 1
t:
	s = G
	t = r
	u = q
	v = F
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(o)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn3008(m, b+36, g, c, b+8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S != 0 {
		goto u
	}
	E = 1
v:
	o = E
	goto b
w:
	D = 0
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn3008(m, b+36, g, c, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C = 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(P) < 4 {
		o = C
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.Env.Free(m, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
	o = C
	goto b
h:
	B = m.G1
	ad = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
y:
	switch d {
	default:
		D = 2
		goto g
	case 1:
		goto x
	case 2:
		goto w
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == c {
		goto z
	}
	y = base.B2i32(uint32(c) < uint32(h)) - base.B2i32(uint32(h) < uint32(c))
A:
	switch y & 255 {
	case 0:
		goto h
	case 1:
		goto q
	default:
		goto y
	}
k:
	if f == 0 {
		goto l
	}
	goto c
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = -4
	e = h << 2
B:
	if e == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(J+x+e)))
	n = *(*int32)(unsafe.Add(a, uint32(g+x+e)))
	if l == n {
		e = e + -4
		goto B
	}
	y = base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
	goto A
m:
	A = d
	goto n
u:
	E = D
	goto v
r:
	if uint32(r) < 4 {
		s = p
		t = r
		u = q
		v = 0
		goto f
	}
	m.Env.Free(m, q)
	a = m.M
	H = 0
	s = p
	t = H
	u = 4
	v = H
	goto f
s:
	G = d
	goto t
p:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i << 2
	k = m.Env.Malloc(m, j)
	a = m.M
	if k == 0 {
		goto o
	}
	if j == 0 {
		w = k
		goto e
	}
	base.MemoryCopy(m, k, V, j)
	w = k
	goto e
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, B, n, g, C, D, E, F, h, o, p, x, y, q, z, f int32
	var b, c, i, G, j, H, I, J, K, L, N, k, O, P, Q, R int32
	var S, T, U, V, W, r, X, Y, Z, aa, ab, s, ac, ad, ae, af int32
	var ag, ah, am, t, u, an, ai, d, A, aj, ak, v, w, al, ao, e int32
	var ap int32
	var aq int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == -1 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(B) <= uint32(l2) {
		goto j
	}
	n = B - l2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	C = n << 2
	if C == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	base.MemoryCopy(m, g, g+4, C)
	f = l
	b = n
	c = g
a:
	if l3&255 != 0 {
		goto k
	}
	if b != 0 {
		goto b
	}
d:
	d = 0
e:
	if uint32(d) < uint32(int32(uint32(f)>>2)) {
		goto l
	}
	v = f
	w = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
b:
	ah = b << 2
	am = *(*int32)(unsafe.Add(a, uint32(c+ah+-4)))
	if am != 0 {
		d = b
		goto e
	}
	t = ah
	u = b
m:
	if t == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+-4+t)))
	if an == 0 {
		t = t + -4
		u = u + -1
		goto m
	}
	if uint32(u) < uint32(b) {
		goto n
	}
	ai = b
o:
	d = ai
	goto e
f:
	s = aa + -4
	ac = N << 2
	ad = ab
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32(ae)>>(uint(i)%32)) | ad
	af = -4
	ag = ac + af
	if ag != 0 {
		s = s + af
		ac = ag
		ad = ae << (uint(j) % 32)
		goto p
	}
	goto b
q:
	if N == 0 {
		goto b
	}
	aa = r
	ab = Y
	goto f
r:
	Fn194(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
j:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
i:
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+D)))
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(l2) < uint32(h) {
		goto t
	}
	if h == 0 {
		x = D
		goto h
	}
	o = h << 2
	p = m.Env.Malloc(m, o)
	a = m.M
	if p == 0 {
		goto s
	}
	if o == 0 {
		x = p
		goto h
	}
	base.MemoryCopy(m, p, F, o)
	x = p
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto g
t:
	y = h - l2
	q = y << 2
	z = m.Env.Malloc(m, q)
	a = m.M
	if z == 0 {
		goto r
	}
	if q == 0 {
		goto u
	}
	base.MemoryCopy(m, z, F+l2<<2, q)
u:
	f = y
	b = y
	c = z
	goto a
k:
	if b == 0 {
		goto d
	}
	i = l3 & 255
	G = 0
	j = (G - l3) & 31
	H = 2
	I = b << (uint(H) % 32)
	J = c + I
	K = I + -4
	L = int32(uint32(K)>>(uint(H)%32)) + 1
	N = L & 3
	if uint32(K) < 12 {
		aa = J
		ab = G
		goto f
	}
	k = J
	O = L & 2147483644
	P = 0
v:
	Q = -4
	R = k + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(uint32(S)>>(uint(i)%32)) | P
	T = k + -8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(int64(int32(uint32(U)>>(uint(i)%32))) | int64(S<<(uint(j)%32)))
	V = k + -12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = int32(int64(int32(uint32(W)>>(uint(i)%32))) | int64(U<<(uint(j)%32)))
	r = k + -16
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(int32(uint32(X)>>(uint(i)%32))) | int64(W<<(uint(j)%32)))
	Y = X << (uint(j) % 32)
	Z = O + Q
	if Z != 0 {
		k = r
		O = Z
		P = Y
		goto v
	}
	goto q
n:
	ai = u
	goto o
w:
	Fn194(m, 4, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = m.G1
	ao = m.G0
	e = ao - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 207800
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al + 530584
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(f) < uint32(d) {
		goto x
	}
	A = 0
	if f == A {
		v = A
		w = c
		goto c
	}
	if d == 0 {
		m.Env.Free(m, c)
		a = m.M
		v = A
		w = 4
		goto c
	}
	aj = d << 2
	ak = m.Env.Realloc(m, c, aj)
	a = m.M
	if ak == 0 {
		goto w
	}
	v = d
	w = ak
	goto c
}
func Fn3090(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, G, d, i, H, I, J, K, s, L, f, N, O, g, P, k int32
	var Q, R, S, T, U, l, t, V, u, b, W, n, X, Y, Z, aa int32
	var ab, v, w, o, x, ac, y, c, ad, p, e, ae, h, q, z, af int32
	var ag, ah, A, B, C, ai, j, aj, ak, D, E, al, F int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC int64
	r = 0
	G = m.G0
	d = G - 96
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.Env.PyEval_RestoreThread(m, K)
	a = m.M
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = J
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))))
	if L == r {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	f = d + 56
	N = *(*int32)(unsafe.Add(a, uint32(H)+24))
	O = *(*int32)(unsafe.Add(a, uint32(I)))
	g = m.Env.PyModule_FromSlotsAndSpec(m, N, O)
	a = m.M
	if g == 0 {
		goto f
	}
	P = m.Env.PyModule_Exec(m, g)
	a = m.M
	if -1 < P {
		goto g
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto h
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	if S == 2 {
		goto i
	}
	Fn187(m, d+95)
	a = m.M
i:
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	if R == U {
		goto j
	}
	l = d + 56
	t = 0
	V = m.G0
	u = 48
	b = V - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(W)
	Fn3039(m, b+36, b+47)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	m.G0 = b + u
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ae == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if q == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		goto m
	}
	m.T0[z].(func(*base.Module, int32))(m, q)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af == 0 {
		goto a
	}
	m.Env.Free(m, q)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aC
	F = 0
n:
	m.G0 = d + 96
	return F
j:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	if j == 0 {
		goto b
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if 0 < ak {
		goto o
	}
	Fn224(m, j)
	a = m.M
b:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(al))) = g
	F = 1
	goto n
d:
	p = d + 16
	au = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ax
	goto c
p:
	Fn189(m, d+16)
	a = m.M
	goto d
q:
	o = d + 16
	x = 0
	ac = m.G0
	y = 48
	c = ac - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ad)
	Fn3039(m, c+36, c+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = at
	m.G0 = c + y
	goto d
h:
	Fn189(m, d+56)
	a = m.M
	goto k
f:
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto p
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	if Z == 2 {
		goto r
	}
	Fn187(m, d+95)
	a = m.M
r:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	if Y != ab {
		goto q
	}
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	if !(0 < ah) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, e, B, aS, F, X, aq, z, bF, bG, aT, x, bH, bI, bJ, t int32
	var o, G, aU, ar, aV, i, H, aW, as, j, Y, Z, aa, aX, bK, bL int32
	var at, bM, bN, au, aY, aZ, bO, ab, av, a0, bP, aw, bQ, ax, bR, ay int32
	var I, ac, bS, a1, J, bT, a2, bU, a3, C, u, bV, K, L, bW, a4 int32
	var az, bX, a5, bY, N, O, bZ, A, b0, v, p, D, b1, ad, b2, b int32
	var b3, b4, b5, b6, b7, b8, b9, a6, aA, a7, k, P, a8, aB, l, ae int32
	var af, ag, a9, ca, cb, aC, cc, cd, aD, ba, bb, ce, ah, aE, bc, cf int32
	var aF, cg, aG, ch, aH, Q, ai, ci, bd, R, be, cj, bf, ck, bg, E int32
	var w, cl, S, T, cm, bh, aI, cn, bi, co, U, V, cp, cq, h, aj int32
	var cr, s, aJ, bj, cs, aK, bk, ct, aL, bl, cu, aM, bm, cv, aN, bn int32
	var cw, aO, bo, cx, aP, bp, bq, cy, aQ, br, cz, aR, bs, cA, bt, bu int32
	var cB, cC, W, n, cD, cE, cF, cG, bv, y, cH, cI, cJ, cK, cL, ak int32
	var cM, c, cN, cO, cP, cQ, cR, cS, cT, al, cU, am, cV, d, cW, cX int32
	var cY, cZ, c0, c1, c2 int32
	var bw, q, f, an, bx, by, r, g, bz, ao, bA, bB, ap, bC, bD int64
	bE = m.G0
	e = bE - 48
	m.G0 = e
	B = 1
	if l2 == 0 {
		n = B
		goto c
	}
	if uint32(l1) < uint32(l2) {
		goto w
	}
	aS = l2 + -4
	if uint32(l2) < uint32(aS) {
		goto x
	}
	F = aS
y:
	X = l2 + -1
	if uint32(F) < uint32(X) {
		goto z
	}
	aq = X
A:
	z = X
B:
	if uint32(F) < uint32(z) {
		goto C
	}
	t = aq
D:
	if uint32(l2) < uint32(t) {
		goto E
	}
	if l2 != t {
		goto F
	}
	n = 0
c:
	m.G0 = e + 48
	return n
w:
	al = 0
	cU = m.G1
	am = cU + 529160
	cV = m.G0
	d = cV - 32
	m.G0 = d
	if uint32(l1) < uint32(al) {
		goto G
	}
	if uint32(l1) < uint32(l2) {
		goto H
	}
	cW = m.G2
	ap = base.I64_extend_i32_u(cW+32) << 32
	if uint32(al) <= uint32(l2) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap | base.I64_extend_i32_u(d+8)
	cX = m.G1
	Fn217(m, cX+1206, d+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cL = m.G1
	ak = cL + 532544
	cM = m.G0
	c = cM - 32
	m.G0 = c
	if uint32(l2) < uint32(v) {
		goto K
	}
	if uint32(l2) < uint32(l2) {
		goto L
	}
	cN = m.G2
	ao = base.I64_extend_i32_u(cN+32) << 32
	if uint32(v) <= uint32(l2) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao | base.I64_extend_i32_u(c+8)
	cO = m.G1
	Fn217(m, cO+1206, c+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cJ = m.G1
	cK = m.G1
	Fn296(m, cK+76155, 43, cJ+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cF = m.G1
	cG = m.G0
	bv = 32
	y = cG - bv
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = A
	cH = m.G2
	bz = base.I64_extend_i32_u(cH+bv) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bz | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bz | base.I64_extend_i32_u(y+12)
	cI = m.G1
	Fn217(m, cI+1375, y+16, cF+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cD = m.G1
	cE = m.G1
	Fn296(m, cE+76155, 43, cD+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = 0
	goto y
z:
	aq = F
	goto A
Q:
	t = z + 0
	goto D
C:
	if uint32(z) < uint32(l2) {
		goto R
	}
	bF = m.G1
	bG = m.G0
	aT = 32
	x = bG - aT
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	bH = m.G2
	bw = base.I64_extend_i32_u(bH+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bw | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bw | base.I64_extend_i32_u(x+12)
	bI = m.G1
	Fn217(m, bI+1375, x+16, bF+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+z))))
	if bJ < -64 {
		z = z + -1
		goto B
	}
	goto Q
o:
	if 255 < uint32(h) {
		goto S
	}
	aj = 1
	if uint32((h+-97)&255) < 26 {
		W = aj
		goto d
	}
	if h == 95 {
		W = aj
		goto d
	}
	if uint32((h+-48)&255) < 10 {
		W = aj
		goto d
	}
	if uint32(h+-65) < 26 {
		W = aj
		goto d
	}
S:
	cr = m.G1
	s = cr + 341732
	if uint32(h) < 63744 {
		goto T
	}
	aJ = 398
U:
	bj = aJ + 199
	cs = *(*int32)(unsafe.Add(a, uint32(s+bj<<3)))
	if uint32(h) < uint32(cs) {
		goto V
	}
	aK = bj
W:
	bk = aK + 99
	ct = *(*int32)(unsafe.Add(a, uint32(s+bk<<3)))
	if uint32(h) < uint32(ct) {
		goto X
	}
	aL = bk
Y:
	bl = aL + 50
	cu = *(*int32)(unsafe.Add(a, uint32(s+bl<<3)))
	if uint32(h) < uint32(cu) {
		goto Z
	}
	aM = bl
aa:
	bm = aM + 25
	cv = *(*int32)(unsafe.Add(a, uint32(s+bm<<3)))
	if uint32(h) < uint32(cv) {
		goto ab
	}
	aN = bm
ac:
	bn = aN + 12
	cw = *(*int32)(unsafe.Add(a, uint32(s+bn<<3)))
	if uint32(h) < uint32(cw) {
		goto ad
	}
	aO = bn
ae:
	bo = aO + 6
	cx = *(*int32)(unsafe.Add(a, uint32(s+bo<<3)))
	if uint32(h) < uint32(cx) {
		goto af
	}
	aP = bo
ag:
	bp = 3
	bq = aP + bp
	cy = *(*int32)(unsafe.Add(a, uint32(s+bq<<(uint(bp)%32))))
	if uint32(h) < uint32(cy) {
		goto ah
	}
	aQ = bq
ai:
	br = aQ + 2
	cz = *(*int32)(unsafe.Add(a, uint32(s+br<<3)))
	if uint32(h) < uint32(cz) {
		goto aj
	}
	aR = br
ak:
	bs = aR + 1
	cA = *(*int32)(unsafe.Add(a, uint32(s+bs<<3)))
	if uint32(h) < uint32(cA) {
		goto al
	}
	bt = bs
am:
	bu = s + bt<<3
	cB = *(*int32)(unsafe.Add(a, uint32(bu)))
	cC = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	W = base.B2i32(uint32(cB) <= uint32(h)) & base.B2i32(uint32(h) <= uint32(cC))
d:
	n = W&255 ^ 1
	goto c
an:
	if uint32(D) < 4294967232 {
		n = B
		goto c
	}
	a6 = l2 - v
	if 4294967264 <= uint32(D) {
		goto ao
	}
	aA = 2
ap:
	if uint32(aA) <= uint32(a6) {
		k = aA
		goto p
	}
	n = B
	goto c
E:
	b1 = m.G1
	ad = b1 + 532544
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	if uint32(l2) < uint32(t) {
		goto aq
	}
	if uint32(l2) < uint32(l2) {
		goto ar
	}
	b3 = m.G2
	an = base.I64_extend_i32_u(b3+32) << 32
	if uint32(t) <= uint32(l2) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an | base.I64_extend_i32_u(b+8)
	b4 = m.G1
	Fn217(m, b4+1206, b+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	o = l0 + t
	G = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -1 < G {
		goto q
	}
	if 4294967232 <= uint32(G) {
		goto at
	}
	n = 0
	goto c
q:
	A = X
au:
	if uint32(A) <= uint32(F) {
		v = aq
		goto av
	}
	if uint32(l2) <= uint32(A) {
		goto O
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l0+A))))
	if b0 < -64 {
		A = A + -1
		goto au
	}
	v = A + 0
av:
	if uint32(l2) < uint32(v) {
		goto J
	}
	if l2 == v {
		n = B
		goto c
	}
	p = l0 + v
	D = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if D <= -1 {
		goto an
	}
	h = D & 255
	goto o
at:
	aU = l2 - t
	if 4294967264 <= uint32(G) {
		goto aw
	}
	ar = 2
ax:
	if uint32(ar) <= uint32(aU) {
		i = ar
		goto r
	}
	n = 0
	goto c
r:
	H = e + 28
	if i == 0 {
		goto s
	}
	aW = i + -7
	if uint32(i) < uint32(aW) {
		goto ay
	}
	as = aW
az:
	j = 0
aA:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	Z = base.I32_extend8_s(Y)
	if Z < 0 {
		goto aB
	}
	if ((o+3)&-4-o-j)&3 != 0 {
		goto aC
	}
	if uint32(as) <= uint32(j) {
		I = j
		goto t
	}
	aa = j
aD:
	aX = o + aa
	bK = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if (bK|bL)&-2139062144 != 0 {
		I = aa
		goto t
	}
	at = aa + 8
	if uint32(at) < uint32(as) {
		aa = at
		goto aD
	}
	I = at
t:
	if uint32(i) <= uint32(I) {
		J = I
		goto e
	}
	ac = I
aE:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(o+ac))))
	if bS < 0 {
		J = ac
		goto e
	}
	a1 = ac + 1
	if i != a1 {
		ac = a1
		goto aE
	}
s:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bT != 1 {
		goto aG
	}
	n = 0
	goto c
aH:
	aV = 4
	if uint32(aV) <= uint32(aU) {
		goto aI
	}
	n = 0
	goto c
aw:
	if 4294967280 <= uint32(G) {
		goto aH
	}
	ar = 3
	goto ax
aI:
	if uint32(G) <= 4294967287 {
		i = aV
		goto r
	}
	n = 0
	goto c
ay:
	as = 0
	goto az
e:
	if uint32(J) < uint32(i) {
		j = J
		goto aA
	}
	goto s
aC:
	J = j + 1
	goto e
aB:
	q = 1103806595072
	bM = m.G1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+76202+Y))))
	switch bN + -2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
		f = q
	}
a:
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = f | base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto aF
k:
	J = ay + 1
	goto e
f:
	ax = j + 2
	if uint32(i) <= uint32(ax) {
		f = 0
		goto a
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(o+ax))))
	if bR <= -65 {
		ay = ax
		goto k
	}
	f = 2203318222848
	goto a
aM:
	av = int32(*(*int8)(unsafe.Add(a, uint32(o+aZ))))
	switch Y + -240 {
	case 0:
		goto aN
	default:
	case 4:
		goto aO
	}
	if 2 < uint32((Z+15)&255) {
		f = q
		goto a
	}
	if av < -64 {
		goto l
	}
	f = q
	goto a
aP:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o+aY))))
	switch Y + -224 {
	case 0:
		goto aQ
	default:
	case 13:
		goto aR
	}
	if uint32((Z+31)&255) < 12 {
		goto aS
	}
	if Z&-2 != -18 {
		f = q
		goto a
	}
	if ab < -64 {
		goto f
	}
	f = q
	goto a
aT:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(o+au))))
	if -65 < bO {
		f = q
		goto a
	}
	ay = au
	goto k
aL:
	aZ = j + 1
	if uint32(aZ) < uint32(i) {
		goto aM
	}
	f = 0
	goto a
aK:
	aY = j + 1
	if uint32(aY) < uint32(i) {
		goto aP
	}
	f = 0
	goto a
aJ:
	au = j + 1
	if uint32(au) < uint32(i) {
		goto aT
	}
	f = 0
	goto a
aR:
	if -97 < ab {
		f = q
		goto a
	}
	goto f
aQ:
	if ab&-32 == -96 {
		goto f
	}
	f = q
	goto a
aS:
	if ab < -64 {
		goto f
	}
	f = q
	goto a
l:
	a0 = j + 2
	if uint32(a0) < uint32(i) {
		goto aU
	}
	f = 0
	goto a
aO:
	if -113 < av {
		f = q
		goto a
	}
	goto l
aN:
	if uint32((av+112)&255) < 48 {
		goto l
	}
	f = q
	goto a
aU:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(o+a0))))
	if !(bP <= -65) {
		f = 2203318222848
		goto a
	}
	aw = j + 3
	if uint32(i) <= uint32(aw) {
		f = 0
		goto a
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(o+aw))))
	if bQ < -64 {
		ay = aw
		goto k
	}
	f = 3302829850624
	goto a
aG:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a2 + bU
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a2
	a3 = e + 16
	C = e + 40
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if u != bV {
		goto aV
	}
	N = 0
	O = 0
g:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a3))) = N
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bZ&1 == 0 {
		goto P
	}
	goto q
aV:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = u + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if -1 < base.I32_extend8_s(L) {
		N = K
		O = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = u + 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a4 = bW & 63
	az = L & 31
	if !(223 < uint32(L)) {
		N = K
		O = az<<6 | a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = u + 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	a5 = a4<<6 | bX&63
	if !(240 <= uint32(L)) {
		N = K
		O = a5 | az<<12
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = u + 4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	N = K
	O = a5<<6 | bY&63 | az<<18&1835008
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an | base.I64_extend_i32_u(b+8)
	b9 = m.G1
	Fn217(m, b9+1881, b+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b7 = m.G2
	by = base.I64_extend_i32_u(b7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by | base.I64_extend_i32_u(b+8)
	b8 = m.G1
	Fn217(m, b8+1881, b+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	b5 = m.G2
	bx = base.I64_extend_i32_u(b5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx | base.I64_extend_i32_u(b+8)
	b6 = m.G1
	Fn217(m, b6+1824, b+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	P = e + 28
	if k == 0 {
		goto u
	}
	a8 = k + -7
	if uint32(k) < uint32(a8) {
		goto aW
	}
	aB = a8
aX:
	l = 0
aY:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+l))))
	af = base.I32_extend8_s(ae)
	if af < 0 {
		goto aZ
	}
	if ((p+3)&-4-p-l)&3 != 0 {
		goto a0
	}
	if uint32(aB) <= uint32(l) {
		Q = l
		goto v
	}
	ag = l
a1:
	a9 = p + ag
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if (ca|cb)&-2139062144 != 0 {
		Q = ag
		goto v
	}
	aC = ag + 8
	if uint32(aC) < uint32(aB) {
		ag = aC
		goto a1
	}
	Q = aC
v:
	if uint32(k) <= uint32(Q) {
		R = Q
		goto h
	}
	ai = Q
a2:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(p+ai))))
	if ci < 0 {
		R = ai
		goto h
	}
	bd = ai + 1
	if k != bd {
		ai = bd
		goto a2
	}
u:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
a3:
	be = 1
	cj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cj == be {
		n = be
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bf + ck
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bf
	bg = e + 8
	E = e + 40
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if w != cl {
		goto a4
	}
	U = 0
	V = 0
i:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bg))) = U
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cp&1 == 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = cq
	goto o
a5:
	a7 = 4
	if uint32(a6) < uint32(a7) {
		n = B
		goto c
	}
	if 4294967287 < uint32(D) {
		n = B
		goto c
	}
	k = a7
	goto p
ao:
	if 4294967280 <= uint32(D) {
		goto a5
	}
	aA = 3
	goto ap
aW:
	aB = 0
	goto aX
h:
	if uint32(R) < uint32(k) {
		l = R
		goto aY
	}
	goto u
a0:
	R = l + 1
	goto h
aZ:
	r = 1103806595072
	cc = m.G1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+76202+ae))))
	switch cd + -2 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
		g = r
	}
b:
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = g | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto a3
m:
	R = aH + 1
	goto h
j:
	aG = l + 2
	if uint32(k) <= uint32(aG) {
		g = 0
		goto b
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(p+aG))))
	if ch <= -65 {
		aH = aG
		goto m
	}
	g = 2203318222848
	goto b
a9:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(p+bb))))
	switch ae + -240 {
	case 0:
		goto ba
	default:
	case 4:
		goto bb
	}
	if 2 < uint32((af+15)&255) {
		g = r
		goto b
	}
	if aE < -64 {
		goto n
	}
	g = r
	goto b
bc:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p+ba))))
	switch ae + -224 {
	case 0:
		goto bd
	default:
	case 13:
		goto be
	}
	if uint32((af+31)&255) < 12 {
		goto bf
	}
	if af&-2 != -18 {
		g = r
		goto b
	}
	if ah < -64 {
		goto j
	}
	g = r
	goto b
bg:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(p+aD))))
	if -65 < ce {
		g = r
		goto b
	}
	aH = aD
	goto m
a8:
	bb = l + 1
	if uint32(bb) < uint32(k) {
		goto a9
	}
	g = 0
	goto b
a7:
	ba = l + 1
	if uint32(ba) < uint32(k) {
		goto bc
	}
	g = 0
	goto b
a6:
	aD = l + 1
	if uint32(aD) < uint32(k) {
		goto bg
	}
	g = 0
	goto b
be:
	if -97 < ah {
		g = r
		goto b
	}
	goto j
bd:
	if ah&-32 == -96 {
		goto j
	}
	g = r
	goto b
bf:
	if ah < -64 {
		goto j
	}
	g = r
	goto b
n:
	bc = l + 2
	if uint32(bc) < uint32(k) {
		goto bh
	}
	g = 0
	goto b
bb:
	if -113 < aE {
		g = r
		goto b
	}
	goto n
ba:
	if uint32((aE+112)&255) < 48 {
		goto n
	}
	g = r
	goto b
bh:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(p+bc))))
	if !(cf <= -65) {
		g = 2203318222848
		goto b
	}
	aF = l + 3
	if uint32(k) <= uint32(aF) {
		g = 0
		goto b
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(p+aF))))
	if cg < -64 {
		aH = aF
		goto m
	}
	g = 3302829850624
	goto b
a4:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = w + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if -1 < base.I32_extend8_s(T) {
		U = S
		V = T
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = w + 2
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bh = cm & 63
	aI = T & 31
	if !(223 < uint32(T)) {
		U = S
		V = aI<<6 | bh
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = w + 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bi = bh<<6 | cn&63
	if !(240 <= uint32(T)) {
		U = S
		V = bi | aI<<12
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = w + 4
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	U = S
	V = bi<<6 | co&63 | aI<<18&1835008
	goto i
T:
	aJ = 0
	goto U
V:
	aK = aJ
	goto W
X:
	aL = aK
	goto Y
Z:
	aM = aL
	goto aa
ab:
	aN = aM
	goto ac
ad:
	aO = aN
	goto ae
af:
	aP = aO
	goto ag
ah:
	aQ = aP
	goto ai
aj:
	aR = aQ
	goto ak
al:
	bt = aR
	goto am
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao | base.I64_extend_i32_u(c+8)
	cT = m.G1
	Fn217(m, cT+1881, c+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	cR = m.G2
	bB = base.I64_extend_i32_u(cR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB | base.I64_extend_i32_u(c+8)
	cS = m.G1
	Fn217(m, cS+1881, c+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	cP = m.G2
	bA = base.I64_extend_i32_u(cP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA | base.I64_extend_i32_u(c+8)
	cQ = m.G1
	Fn217(m, cQ+1824, c+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap | base.I64_extend_i32_u(d+8)
	c2 = m.G1
	Fn217(m, c2+1881, d+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c0 = m.G2
	bD = base.I64_extend_i32_u(c0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bD | base.I64_extend_i32_u(d+8)
	c1 = m.G1
	Fn217(m, c1+1881, d+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	cY = m.G2
	bC = base.I64_extend_i32_u(cY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bC | base.I64_extend_i32_u(d+8)
	cZ = m.G1
	Fn217(m, cZ+1824, d+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3255(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, b, O, P, Q, R, S, o, T, U, V, p, q, h int32
	var i, r, s, t, c, j, u, W, X, v, Y, w, Z, x, y, z int32
	var d, aa, ab, A, ac, B, C, D, e, ad, ae, E, af, F, G, H int32
	var f, ag, ah, I, ai, J, K, L, g, aj, ak, N, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == 0 {
		goto d
	}
	n = l
	b = k
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	switch O + -2 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
a:
	o = n + -1
	if o != 0 {
		n = o
		b = b + 16
		goto e
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if T == 0 {
		goto i
	}
	m.Env.Free(m, k)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.Env.Free(m, V)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q == 0 {
		goto k
	}
	h = 0
l:
	i = p + h*12
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto m
	}
	t = s
	c = r
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
	if u != 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn1414(m, W, X)
	a = m.M
c:
	v = t + -1
	if v != 0 {
		t = v
		c = c + 8
		goto n
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 0 {
		goto o
	}
	m.Env.Free(m, r)
	a = m.M
o:
	w = h + 1
	if w != q {
		h = w
		goto l
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Z == 0 {
		goto p
	}
	m.Env.Free(m, p)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y == 0 {
		goto q
	}
	z = y
	d = x
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.Env.Free(m, ab)
	a = m.M
s:
	A = z + -1
	if A != 0 {
		z = A
		d = d + 20
		goto r
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ac == 0 {
		goto t
	}
	m.Env.Free(m, x)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if C == 0 {
		goto u
	}
	D = C
	e = B
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.Env.Free(m, ae)
	a = m.M
w:
	E = D + -1
	if E != 0 {
		D = E
		e = e + 16
		goto v
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if af == 0 {
		goto x
	}
	m.Env.Free(m, B)
	a = m.M
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if G == 0 {
		goto y
	}
	H = G
	f = F
z:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.Env.Free(m, ah)
	a = m.M
A:
	I = H + -1
	if I != 0 {
		H = I
		f = f + 12
		goto z
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ai == 0 {
		goto B
	}
	m.Env.Free(m, F)
	a = m.M
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if K == 0 {
		goto C
	}
	L = K
	g = J
D:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.Env.Free(m, ak)
	a = m.M
E:
	N = L + -1
	if N != 0 {
		L = N
		g = g + 12
		goto D
	}
C:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if al == 0 {
		goto F
	}
	m.Env.Free(m, J)
	a = m.M
F:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if am == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	m.Env.Free(m, an)
	a = m.M
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if ao == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	m.Env.Free(m, ap)
	a = m.M
H:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aq == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.Env.Free(m, ar)
	a = m.M
I:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if as == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.Env.Free(m, at)
	a = m.M
J:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if au == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	m.Env.Free(m, av)
	a = m.M
K:
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	m.Env.Free(m, S)
	a = m.M
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if R == 0 {
		goto a
	}
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Q != 0 {
		goto b
	}
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if P != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, O, b, P, n, o, Q, R, S, T, U, c, h, p, V, W int32
	var i, j, k, l, d, X, q, Y, r, Z, s, t, u, aa, e, ab int32
	var v, ac, f, ad, w, ae, af, ag, ah, x, ai, aj, y, z, A, B int32
	var ak, al, am, an, C, D, E, F, G, H, I, J int32
	var ao, ap, aq, ar, K, as, at, au, av, aw, ax, ay, L, N, az, aA int64
	var aB, aC int64
	_, _ = ab, ad
	g = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if o == 255 {
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+61)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+63)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = o
	j = S
	k = T
	l = U
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I32_wrap_i64(K)&1 != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	L = at
	N = as
f:
	d = l0 + 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if t != 0 {
		goto g
	}
	u = l0
h:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+68))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ab = base.B2i32(e == 2)
	if e == 2 {
		goto i
	}
	v = l1
j:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+84))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ad = base.B2i32(f == 2)
	if f == 2 {
		goto k
	}
	w = l1
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+76))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if z == 255 {
		goto a
	}
	if z == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
	if B != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3133(m, ak, al)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+61)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ai | t
	if f == 2 {
		goto m
	}
	C = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C
	if e == 2 {
		goto o
	}
	D = e
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = D
	if n&255 == 2 {
		goto q
	}
	E = n
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(E)
	if s&255 == 2 {
		goto s
	}
	F = s
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(F)
	if r&255 == 2 {
		goto u
	}
	G = r
v:
	*(*uint8)(unsafe.Add(a, uint32(l0)+90)) = uint8(G)
	if q&255 == 2 {
		goto w
	}
	H = q
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(H)
	if y&255 == 2 {
		goto y
	}
	I = y
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(I)
	if x&255 == 2 {
		goto A
	}
	J = x
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(J)
	m.G0 = b + 48
	return l0
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if c == 2 {
		goto c
	}
	if c == 255 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	if p < 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = c
	j = h
	k = W
	l = V
	goto b
c:
	i = c
	j = g
	k = g
	l = g
	goto b
C:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	L = K
	N = au
	goto f
g:
	u = l1
	goto h
i:
	v = l0
	goto j
k:
	w = l0
	goto l
m:
	C = ag
	goto n
o:
	D = af
	goto p
q:
	E = P
	goto r
s:
	F = Z
	goto t
u:
	G = Y
	goto v
w:
	H = X
	goto x
y:
	I = aj
	goto z
A:
	J = ah
	goto B
}
func Fn3321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, v, w, x, h, y, aa, ab, d, f, z, g, A, i, B int32
	var C, ac, ad, D, j, k, E, ae, l, F, G, c, H, af, e, n int32
	var I, o, J, ag, K, p, q, ah, ai, aj, ak, L, r, N, O, P int32
	var Q, R, S, al, s, t, u, T, U, am, V, an, W, ao, X, ap int32
	var aq, Y int32
	var ar, as, at, au, av, aw, ax int64
	Z = m.G0
	b = Z - 592
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if ac == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	U = 2
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar^2|as == 0 {
		V = U
		goto n
	}
	Fn3322(m, b+16, l1)
	a = m.M
	Fn3322(m, b+208, l1+656)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V = am
n:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+1712))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+1720))
	if at^2|au == 0 {
		W = U
		goto o
	}
	Fn3322(m, b+400, l1+1712)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+576))
	W = an
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	base.MemoryCopy(m, l0+24, b+400, int32(176))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = W
	av = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = av
	ao = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = ao
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	X = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = X
	aw = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = aw
	ap = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = ap
	ax = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ax
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = aq
	m.G0 = b + 592
	return
p:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Y = m.G1
	Fn217(m, Y+201954, 35, Y+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+y<<3+-4)))
	d = ab
	goto e
f:
	z = m.Env.Malloc(m, f)
	a = m.M
	if z == 0 {
		goto p
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ae = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ae+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto q
	}
	c = G
r:
	if uint32(F) < uint32(l) {
		goto s
	}
	s = E
	t = 0
	u = c
	goto b
q:
	c = E
	goto r
s:
	H = 4
	af = m.G0
	e = af - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto t
	}
	I = 0
	Fn257(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto v
	}
	P = c<<2 + -4
	if P == 0 {
		goto w
	}
	base.MemoryFill(m, O, int32(0), P)
w:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	s = al
	t = R + 1
	u = c
	goto b
t:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto x
	}
	p = n
y:
	if uint32(p) < uint32(o) {
		goto z
	}
	q = p
A:
	Fn3157(m, e+o, J, ag, q, H, H)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah != 1 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p = K
	goto y
z:
	q = o
	goto A
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	m.G0 = e + 16
	goto u
}
func Fn3332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, i, Q, R, r, k, s, l, t, u, v, S, j, c, g int32
	var T, U, V, n, W, w, o, x, X, d, Y, y, z, A, B, C int32
	var D, Z, aa, E, F, G, p, H, ab, I, ac, q, J, ad, h, ae int32
	var K, af, L, ag, e, ah, N, ai, f, aj int32
	var O int64
	P = m.G0
	b = P - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+354)))
	if Q != 1 {
		r = 0
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+355)))
	r = R
g:
	Fn3162(m, b+4, l1, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 2 {
		v = k
		goto h
	}
	if s != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r&1 == 0 {
		j = k
		c = l
		goto b
	}
	Fn3161(m, b+48, l3, k, l, l, l1, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 2 {
		goto j
	}
	v = t
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
a:
	m.G0 = b + 64
	return
k:
	N = m.G1
	ai = m.G0
	f = ai - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N + 206488
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N + 527360
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = m.G1
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L + 206488
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L + 527360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c:
	J = m.G1
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 48
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 206915
	ae = m.G2
	K = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ae+K)<<32 | base.I64_extend_i32_u(h)
	af = m.G1
	Fn217(m, af+3861, h+K, J+528664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(c) < uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	if H != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = ac
	goto d
e:
	if uint32(c) < uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	z = l2 + 192
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	B = l1 + 656
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+354)))
	if Z != C {
		E = A
		goto p
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+355)))
	E = aa
p:
	Fn3186(m, b+48, B, z, b+4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if G == 2 {
		I = F
		goto q
	}
	if G != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E&1 == 0 {
		q = p
		goto d
	}
	Fn3185(m, b+32, b+4, F, p, p, B, z)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if H != 2 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = ab
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto a
i:
	y = 0
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if g == c {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+304))
	V = *(*int32)(unsafe.Add(a, uint32(i)+308))
	if U == V {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if uint32(c+1) < uint32(g) {
		goto r
	}
	if uint32(c) <= uint32(n) {
		goto o
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	w = m.G2
	o = 32
	O = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(w+o)<<(uint(O)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(w+358)<<(uint(O)%64) | base.I64_extend_i32_u(b+o)
	x = m.G1
	X = m.G0
	d = X - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 1606
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x + 526604
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if u != 1 {
		y = 0
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = t
	c = S
	goto b
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, j, f, k, g, s, t, h, u, v, d, l, w, x int32
	var y, z, A, B, i, c, n, C, D, E, F, G, H, o, p, I int32
	var J, e int32
	var K int64
	q = m.G0
	b = q - 96
	m.G0 = b
	r = m.G1
	j = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, r+209585, 19)
	a = m.M
	if s != 0 {
		e = j
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto b
	}
	h = 1
	u = m.G1
	v = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, u+75101, h)
	a = m.M
	if v != 0 {
		e = h
		goto a
	}
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d + 533124
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 533628
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 533612
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 533596
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + 533108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 533580
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 533564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 608
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 644
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 648
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 20
	l = 7
	w = Fn945(m, l1, d+209858, 3, d+533644, l, b+36, l)
	a = m.M
	if w != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	o = z
	p = x
c:
	I = m.G1
	J = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, p, I+209096, 1)
	a = m.M
	e = J
a:
	m.G0 = b + 96
	return e
b:
	A = m.G1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, A+75102, 2)
	a = m.M
	if B != 0 {
		e = j
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + 521756
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c + 533124
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 533628
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 533612
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 533596
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 533108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 533580
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 533564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 608
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 644
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 640
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 648
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 92
	n = 7
	C = Fn945(m, b+20, c+209858, 3, c+533644, n, b+36, n)
	a = m.M
	if C != 0 {
		e = i
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+75099, 2)
	a = m.M
	if H != 0 {
		e = i
		goto a
	}
	o = g
	p = f
	goto c
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, I, J, k, l, K, L, n, o, i, p, q, N, f int32
	var O, P, r, Q, s, R, S, t, u, v, T, U, w, x, j, y int32
	var z, V, g, W, X, A, B, Y, Z, C, D, aa, c, ab, ac, ad int32
	var ae, E, af, d, ag, ah, F, ai, e, aj, h int32
	var ak, al, am, an, ao, ap int64
	G = m.G0
	b = G - 64
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if I == 1 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ak^2|al == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if J == 2 {
		goto g
	}
	k = l1 + 216
	l = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+354)))
	if K != 1 {
		n = 0
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+355)))
	n = L
h:
	Fn3162(m, b+8, l0, k, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 2 {
		f = o
		goto i
	}
	if i&n&1 == 0 {
		r = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3161(m, b+48, l2, o, p, p, l0, k)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 2 {
		r = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = N
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(O) {
		goto j
	}
	m.Env.Free(m, f)
	a = m.M
f:
	P = Fn3338(m, l0, l1, l2)
	a = m.M
	h = P
a:
	m.G0 = b + 64
	return h
k:
	ah = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(ah+369)<<32 | base.I64_extend_i32_u(b+60)
	F = m.G1
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + 3000
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F + 533916
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ae = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(ae+369)<<32 | base.I64_extend_i32_u(b+36)
	E = m.G1
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E + 3000
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E + 533916
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = m.G1
	ad = m.G1
	Fn296(m, ad+76155, 43, ac+531112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = m.G1
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 207268
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D + 529912
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = m.G1
	Fn217(m, C+211140, 81, C+529928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = m.G1
	Z = m.G1
	Fn296(m, Z+76155, 43, Y+531096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = m.G1
	Fn217(m, B+211140, 81, B+530600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(Q)
	am = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if R == s {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ao^2|ap == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if S == 2 {
		goto l
	}
	t = l1 + 408
	u = l0 + 656
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+354)))
	if T != 1 {
		w = 0
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+355)))
	w = U
o:
	Fn3186(m, b+48, u, t, b+8)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j == 2 {
		g = x
		goto p
	}
	if j&w&1 == 0 {
		A = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3185(m, b+36, b+8, x, y, y, u, t)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 2 {
		A = z
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = V
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(W) {
		goto k
	}
	m.Env.Free(m, g)
	a = m.M
	X = Fn3338(m, l0, l1, l2)
	a = m.M
	h = X
	goto a
b:
	h = base.B2i32(r == 1)
	goto a
c:
	h = base.B2i32(A != 0)
	goto a
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, A, i, t, c, B, C, D, n, V, o, p, W, X, Y int32
	var Z, E, j, k, F, aa, ab, G, ac, ad, ae, af, H, I, q, u int32
	var ag, l, ah, J, r, ai, e, v, K, aj, L, w, ak, al, am, an int32
	var N, O, ao, s, ap, aq, P, ar, as, Q, at, au, g, av, aw, ax int32
	var ay, az, aA, aB, R, d, aC, aD int32
	var S, aE, h, aF, aG, aH, aI, aJ, x, T, aK, y, aL, aM, z, aN int64
	var aO, U int64
	b = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = b << 3
	A = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != 0 {
		goto i
	}
	z = -3750763034362895579
b:
	if A == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aN = base.I64_rem_u_s(z, base.I64_extend_i32_u(A))
	o = base.I32_wrap_i64(aN)
	p = V + o*20
	W = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if W != X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if Y != b {
		goto a
	}
	if b == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = b
	j = Z
	k = i
k:
	F = 4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
	if aa != ab {
		goto a
	}
	G = 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+G))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+G))))
	if ac != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae != af {
		goto a
	}
	H = 8
	I = E + -1
	if I == 0 {
		goto c
	}
	E = I
	j = j + H
	k = k + H
	goto k
i:
	t = f + -8
	if t != 0 {
		goto l
	}
	T = -3750763034362895579
	n = i
m:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	y = 1099511628211
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	z = (((T^aK)*y^aL)*y ^ aM) * y
	goto b
l:
	S = -3750763034362895579
	c = i
	B = (int32(uint32(t)>>3) + 1) & 1073741822
n:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	h = 1099511628211
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	x = ((((((S^aE)*h^aF)*h^aG)*h^aH)*h^aI)*h ^ aJ) * h
	C = c + 16
	D = B + -2
	if D != 0 {
		S = x
		c = C
		B = D
		goto n
	}
	if t&8 != 0 {
		z = x
		goto b
	}
	T = x
	n = C
	goto m
o:
	aA = m.G1
	aB = m.G0
	R = 32
	d = aB - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	aC = m.G2
	U = base.I64_extend_i32_u(aC+R) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+12)
	aD = m.G1
	Fn217(m, aD+1375, d+16, aA+528376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ay = m.G1
	az = m.G1
	Fn217(m, az+76458, 115, ay+528392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if uint32(Q) <= uint32(o) {
		goto o
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = au + o*20
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.Env.Free(m, aw)
	a = m.M
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aO
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	if as == 0 {
		goto d
	}
	m.Env.Free(m, i)
	a = m.M
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	goto f
a:
	if b != 0 {
		goto r
	}
	u = 4
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = ag + f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != ah {
		goto h
	}
	J = 16
	r = l1 + J
	ai = m.G0
	e = ai - J
	m.G0 = e
	v = 4
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	L = K << 1
	if uint32(v) < uint32(L) {
		goto s
	}
	w = v
t:
	Fn3157(m, e+v, K, aj, w, 4, 16)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak != 1 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	q = m.Env.Malloc(m, f)
	a = m.M
	if q == 0 {
		goto p
	}
	if f == 0 {
		u = q
		goto g
	}
	base.MemoryCopy(m, q, i, f)
	u = q
	goto g
h:
	N = 1
	O = l + N
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = ao + l<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap != N {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aq+O<<4) <= uint32(P) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto f
s:
	w = L
	goto t
u:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = an
	m.G0 = e + 16
	goto h
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, g, v, h, w, j, x, i, y, z, A, B, C, D int32
	var E, F, G, H, I, J, k, K, L, N, O, e, l, n, P, Q int32
	var R, o, S, T, U, V, W, X, Y, c, Z, aa, p, ab, q, r int32
	var s, d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, f int32
	var an, ao int64
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	u = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, u+209792, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if w != 0 {
		c = 1
	} else {
		j = l0 + 4
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if x&128 != 0 {
			N = m.G1
			O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, N+75096, 3)
			a = m.M
			if O != 0 {
				c = 1
			} else {
				an = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+12)) = an
				l = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 521756
				ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+36)) = ao
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
				n = b + 12
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
				P = Fn838(m, n, l+209131, 3)
				a = m.M
				if P != 0 {
					c = e
				} else {
					Q = m.G1
					R = Fn838(m, b+12, Q+209296, 2)
					a = m.M
					if R != 0 {
						c = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 5
						o = m.G2
						S = m.G1
						T = Fn931(m, b+28, S+209466, 7, j, o+270, b+44, o+271)
						a = m.M
						if T != 0 {
							c = e
						} else {
							U = m.G1
							V = *(*int32)(unsafe.Add(a, uint32(b)+28))
							W = *(*int32)(unsafe.Add(a, uint32(b)+32))
							X = *(*int32)(unsafe.Add(a, uint32(W)+12))
							Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, U+75099, 2)
							a = m.M
							c = Y
						}
					}
				}
			}
		} else {
			i = 1
			y = m.G1
			z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, y+75093, 3)
			a = m.M
			if z != 0 {
				c = i
			} else {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(l1)))
				C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+209131, 3)
				a = m.M
				if E != 0 {
					c = i
				} else {
					F = m.G1
					G = *(*int32)(unsafe.Add(a, uint32(l1)))
					H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					I = *(*int32)(unsafe.Add(a, uint32(H)+12))
					J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+209296, 2)
					a = m.M
					if J != 0 {
						c = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 5
						k = m.G2
						K = m.G1
						L = Fn931(m, l1, K+209466, 7, j, k+270, b+28, k+271)
						a = m.M
						c = L
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	Z = m.G2
	aa = m.G1
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(p)
	ab = Fn302(m, b+4, aa+209795, 10, b, Z+406)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	s = q | r
	if q != p {
		f = s
	} else {
		if r&1 != 0 {
			f = s
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(ab)))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if ac&128 != 0 {
				ai = m.G1
				aj = *(*int32)(unsafe.Add(a, uint32(d)))
				ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
				al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
				am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+208578, 1)
				a = m.M
				f = am
			} else {
				ad = m.G1
				ae = *(*int32)(unsafe.Add(a, uint32(d)))
				af = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
				ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, ad+75274, 2)
				a = m.M
				f = ah
			}
		}
	}
	m.G0 = b + 48
	return f & 1
}
func Fn3773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, b, aJ, j, r, O, aK, c, aL, C, s, aM, af, P, aN, ag int32
	var aO, ah, aP, D, aQ, aR, k, t, Q, aS, d, aT, E, u, aU, ai int32
	var R, aV, aj, aW, ak, aX, F, aY, aZ, l, v, S, a0, e, a1, G int32
	var w, a2, al, T, a3, am, a4, an, a5, H, a6, ao, a7, n, x, U int32
	var a8, f, a9, I, y, ba, ap, V, bb, aq, bc, ar, bd, z, be, as int32
	var o, at, p, au, W, bf, av, bg, bh, aw, ax, X, ay, Y, g, Z int32
	var bi, az, bj, J, bk, bl, bm, aA, aB, bn, h, aa, aC, bo, K, ab int32
	var aD, ac, bp, q, A, ad, bq, i, br, L, B, bs, aE, ae, bt, aF int32
	var bu, aG, bv, N, bw int32
	var aH, bx, by, bz int64
	aI = m.G0
	b = aI - 32
	m.G0 = b
	aJ = m.G0
	j = aJ - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(aK)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(r) {
		goto r
	}
	if c == r {
		goto b
	}
s:
	aQ = m.G1
	Fn258(m, O, r, c, r, aQ+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G0
	n = a7 - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(a8)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	if f == 0 {
		goto d
	}
	if uint32(f) < uint32(x) {
		goto t
	}
	if f == x {
		goto d
	}
u:
	be = m.G1
	Fn258(m, U, x, f, x, be+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if D == 120 {
		goto c
	}
	aR = m.G0
	k = aR - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	if d == 0 {
		goto e
	}
	if uint32(d) < uint32(t) {
		goto w
	}
	if d == t {
		goto e
	}
x:
	aY = m.G1
	Fn258(m, Q, t, d, t, aY+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if c == r {
		goto y
	}
	C = O + c
	s = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if s <= -1 {
		goto z
	}
	D = s & 255
f:
	m.G0 = j + 16
	goto v
r:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(O+c))))
	if aL < -64 {
		goto s
	}
	goto b
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	D = ag<<6 | aP&63 | P<<18&1835008
	goto f
y:
	aO = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aO+32)<<32 | base.I64_extend_i32_u(j+4)
	ah = m.G1
	Fn217(m, ah+1099, j+8, ah+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	af = aM & 63
	P = s & 31
	if !(4294967263 < uint32(s)) {
		D = P<<6 | af
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	ag = af<<6 | aN&63
	if 4294967280 <= uint32(s) {
		goto A
	}
	D = ag | P<<12
	goto f
B:
	if F == 117 {
		goto c
	}
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	if e == 0 {
		goto g
	}
	if uint32(e) < uint32(v) {
		goto C
	}
	if e == v {
		goto g
	}
D:
	a6 = m.G1
	Fn258(m, S, v, e, v, a6+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == t {
		goto E
	}
	E = Q + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if u <= -1 {
		goto F
	}
	F = u & 255
h:
	m.G0 = k + 16
	goto B
w:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(Q+d))))
	if aT < -64 {
		goto x
	}
	goto e
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	F = aj<<6 | aX&63 | R<<18&1835008
	goto h
E:
	aW = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aW+32)<<32 | base.I64_extend_i32_u(k+4)
	ak = m.G1
	Fn217(m, ak+1099, k+8, ak+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	ai = aU & 63
	R = u & 31
	if !(4294967263 < uint32(u)) {
		F = R<<6 | ai
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	aj = ai<<6 | aV&63
	if 4294967280 <= uint32(u) {
		goto G
	}
	F = aj | R<<12
	goto h
H:
	if H == 85 {
		goto c
	}
	ao = m.G1
	Fn217(m, ao+212076, 161, ao+536012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == v {
		goto I
	}
	G = S + e
	w = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if w <= -1 {
		goto J
	}
	H = w & 255
i:
	m.G0 = l + 16
	goto H
C:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(S+e))))
	if a1 < -64 {
		goto D
	}
	goto g
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	H = am<<6 | a5&63 | T<<18&1835008
	goto i
I:
	a4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(a4+32)<<32 | base.I64_extend_i32_u(l+4)
	an = m.G1
	Fn217(m, an+1099, l+8, an+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	al = a2 & 63
	T = w & 31
	if !(4294967263 < uint32(w)) {
		H = T<<6 | al
		goto i
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	am = al<<6 | a3&63
	if 4294967280 <= uint32(w) {
		goto K
	}
	H = am | T<<12
	goto i
L:
	as = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at == p {
		J = as
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+88))
	W = *(*int32)(unsafe.Add(a, uint32(o)+84))
	bf = Fn3196(m, l1)
	a = m.M
	if bf != 10 {
		goto M
	}
	if W == -1 {
		goto N
	}
	av = 1
	aw = av
	ax = W + av
O:
	X = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(X) {
		goto P
	}
	Y = 1
o:
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = ax
	g = Y + at
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = g
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto j
	}
	if uint32(g) < uint32(p) {
		goto Q
	}
	if g == p {
		goto j
	}
R:
	bk = m.G1
	Fn258(m, Z, p, g, p, bk+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == x {
		goto S
	}
	I = U + f
	y = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if y <= -1 {
		goto T
	}
	z = y & 255
k:
	m.G0 = n + 16
	goto L
t:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(U+f))))
	if a9 < -64 {
		goto u
	}
	goto d
U:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	z = aq<<6 | bd&63 | V<<18&1835008
	goto k
S:
	bc = m.G2
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(bc+32)<<32 | base.I64_extend_i32_u(n+4)
	ar = m.G1
	Fn217(m, ar+1099, n+8, ar+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	ap = ba & 63
	V = y & 31
	if !(4294967263 < uint32(y)) {
		z = V<<6 | ap
		goto k
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	aq = ap<<6 | bb&63
	if 4294967280 <= uint32(y) {
		goto U
	}
	z = aq | V<<12
	goto k
l:
	m.G0 = b + 32
	return
V:
	Fn3809(m, l0, l1, ac)
	a = m.M
	goto l
W:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if z == 117 {
		goto Y
	}
	aD = 2
Z:
	if z == 120 {
		goto aa
	}
	ac = aD
ab:
	bp = m.G0
	q = bp - 16
	m.G0 = q
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	if i == 0 {
		goto m
	}
	if uint32(i) < uint32(A) {
		goto ac
	}
	if i == A {
		goto m
	}
ad:
	bw = m.G1
	Fn258(m, ad, A, i, A, bw+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	aH = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	if h != 0 {
		goto ae
	}
	ab = 1
q:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto l
af:
	Fn3195(m, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB != bn {
		goto X
	}
	h = aB
	aa = aA
	goto p
ag:
	if J != 0 {
		goto af
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bl
	aa = bm
	goto p
a:
	goto ag
N:
	bh = m.G1
	Fn247(m, bh+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if au != -1 {
		aw = au + 1
		ax = W
		goto O
	}
	bg = m.G1
	Fn247(m, bg+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if !(2048 <= uint32(X)) {
		Y = 2
		goto o
	}
	if uint32(X) < 65536 {
		goto ah
	}
	ay = 4
ai:
	Y = ay
	goto o
ah:
	ay = 3
	goto ai
j:
	if g == p {
		J = as
		goto a
	}
	az = 1
	bj = int32(*(*int8)(unsafe.Add(a, uint32(Z+g))))
	if -1 < bj {
		J = az
		goto a
	}
	J = az
	goto a
Q:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(Z+g))))
	if bi < -64 {
		goto R
	}
	goto j
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.Env.Malloc(m, h)
	a = m.M
	if K == 0 {
		goto W
	}
	if h == 0 {
		ab = K
		goto q
	}
	base.MemoryCopy(m, K, bo, h)
	ab = K
	goto q
Y:
	aD = 1
	goto Z
aa:
	ac = 0
	goto ab
aj:
	if N == 123 {
		goto V
	}
	Fn3808(m, l0, l1, ac)
	a = m.M
	goto l
m:
	if i == A {
		goto ak
	}
	L = ad + i
	B = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if B <= -1 {
		goto al
	}
	N = B & 255
n:
	m.G0 = q + 16
	goto aj
ac:
	br = int32(*(*int8)(unsafe.Add(a, uint32(ad+i))))
	if br < -64 {
		goto ad
	}
	goto m
am:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	N = aF<<6 | bv&63 | ae<<18&1835008
	goto n
ak:
	bu = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bu+32)<<32 | base.I64_extend_i32_u(q+4)
	aG = m.G1
	Fn217(m, aG+1099, q+8, aG+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	aE = bs & 63
	ae = B & 31
	if !(4294967263 < uint32(B)) {
		N = ae<<6 | aE
		goto n
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	aF = aE<<6 | bt&63
	if 4294967280 <= uint32(B) {
		goto am
	}
	N = aF | ae<<12
	goto n
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, g, i, q, N, e, O, n, j, P, w, r, Q, x int32
	var R, y, S, k, T, z, A, B, C, s, D, U, d, V, l, t int32
	var W, o, X, f, u, E, Y, F, v, Z, aa, ab, ac, ad, c, ae int32
	var G, af, ag, H, I, ah, h, ai, J, aj, ak, p, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	K = m.G0
	b = K - 368
	m.G0 = b
	L = m.G0
	g = L - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	if e == 0 {
		goto a
	}
	if uint32(e) < uint32(i) {
		goto e
	}
	if e == i {
		goto a
	}
f:
	T = m.G1
	Fn258(m, q, i, e, i, T+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	if k != 91 {
		goto h
	}
	Fn3801(m, b+64, l1)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z != -2 {
		goto i
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto j
	}
	C = B
	s = A
k:
	Fn3767(m, s)
	a = m.M
	D = C + -1
	if D != 0 {
		C = D
		s = s + 88
		goto k
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		goto c
	}
	m.Env.Free(m, A)
	a = m.M
c:
	m.G0 = b + 368
	return
a:
	if e == i {
		goto l
	}
	n = q + e
	j = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if j <= -1 {
		goto m
	}
	k = j & 255
b:
	m.G0 = g + 16
	goto g
e:
	O = int32(*(*int8)(unsafe.Add(a, uint32(q+e))))
	if O < -64 {
		goto f
	}
	goto a
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	k = x<<6 | S&63 | r<<18&1835008
	goto b
l:
	R = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(R+32)<<32 | base.I64_extend_i32_u(g+4)
	y = m.G1
	Fn217(m, y+1099, g+8, y+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	w = P & 63
	r = j & 31
	if !(4294967263 < uint32(j)) {
		k = r<<6 | w
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	x = w<<6 | Q&63
	if 4294967280 <= uint32(j) {
		goto n
	}
	k = x | r<<12
	goto b
o:
	aj = m.G1
	ak = m.G0
	p = ak - 16
	m.G0 = p
	al = m.G2
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(al+68)<<32 | base.I64_extend_i32_u(p+15)
	am = m.G1
	Fn217(m, am+3861, p, aj+534956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = m.G1
	I = 0
	ah = m.G0
	h = ah - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 211184
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 64
	ai = m.G1
	J = ai + 534316
	Fn781(m, I, h+8, J, h+12, J, I, h, H+534972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.MemoryCopy(m, b+284, b+132, int32(84))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if V != 0 {
		goto o
	}
	l = b + 332
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if t != W {
		goto d
	}
	o = d + 36
	X = m.G0
	f = X - 16
	m.G0 = f
	u = 4
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = E << 1
	if uint32(u) < uint32(F) {
		goto p
	}
	v = u
q:
	Fn3691(m, f+u, E, Y, v, 4, 152)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z != 1 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aa, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c = ad + t*152
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aS
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ae
	aT = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = a2
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t + G
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = af + G
	ag = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	a3 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
p:
	v = F
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ac
	m.G0 = f + 16
	goto d
}
func Fn3797(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, ai, L, aj, N, k, x, y, O, z, h, ak, t, o, al, P int32
	var A, am, Q, an, B, ao, u, R, c, ap, l, p, C, aq, g, ar int32
	var v, q, as, S, D, at, T, au, U, av, n, aw, V, E, i, e int32
	var ax, W, X, F, Y, G, d, H, r, ay, Z, I, az, aa, aA, j int32
	var b, ab, ac, aB, aC, aD, aE, ad, ae, af, f, aF, aG, w, s, aH int32
	var ag, J, aI, ah, aJ, aK int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+100)))
	if ai != 0 {
		goto p
	}
	L = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == k {
		B = L
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(y) {
		goto q
	}
	z = 1
k:
	h = z + N
	if h == 0 {
		goto e
	}
	if uint32(h) < uint32(k) {
		goto r
	}
	if h == k {
		goto e
	}
s:
	ao = m.G1
	Fn258(m, x, k, h, k, ao+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(K)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == c {
		goto l
	}
	ap = m.G0
	l = ap - 16
	m.G0 = l
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	if g == 0 {
		goto f
	}
	if uint32(g) < uint32(p) {
		goto t
	}
	if g == p {
		goto f
	}
u:
	aw = m.G1
	Fn258(m, C, p, g, p, aw+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return u
d:
	u = B
	goto c
q:
	if !(2048 <= uint32(y)) {
		z = 2
		goto k
	}
	if uint32(y) < 65536 {
		goto v
	}
	O = 4
w:
	z = O
	goto k
v:
	O = 3
	goto w
e:
	if h == k {
		B = L
		goto d
	}
	t = x + h
	o = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if o <= -1 {
		goto x
	}
	u = o & 255
	goto c
r:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(x+h))))
	if ak < -64 {
		goto s
	}
	goto e
x:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	P = al & 63
	A = o & 31
	if !(4294967263 < uint32(o)) {
		u = A<<6 | P
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	Q = P<<6 | am&63
	if !(4294967280 <= uint32(o)) {
		u = Q | A<<12
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	B = Q<<6 | an&63 | A<<18&1835008
	goto d
l:
	return -1
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = E + R
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(c) {
		goto y
	}
	if e == c {
		goto h
	}
z:
	aK = m.G1
	Fn2784(m, i, c, e, c, aK+534796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if 2048 <= uint32(n) {
		goto B
	}
	E = 2
	goto g
C:
	if 128 <= uint32(n) {
		goto A
	}
	E = 1
	goto g
f:
	if g == p {
		goto D
	}
	v = C + g
	q = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if q <= -1 {
		goto E
	}
	n = q & 255
i:
	m.G0 = l + 16
	goto C
t:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(C+g))))
	if ar < -64 {
		goto u
	}
	goto f
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	n = T<<6 | av&63 | D<<18&1835008
	goto i
D:
	au = m.G2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(au+32)<<32 | base.I64_extend_i32_u(l+4)
	U = m.G1
	Fn217(m, U+1099, l+8, U+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	S = as & 63
	D = q & 31
	if !(4294967263 < uint32(q)) {
		n = D<<6 | S
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	T = S<<6 | at&63
	if 4294967280 <= uint32(q) {
		goto F
	}
	n = T | D<<12
	goto i
B:
	if uint32(n) < 65536 {
		goto G
	}
	V = 4
H:
	E = V
	goto g
G:
	V = 3
	goto H
h:
	W = i + c
	X = 0
	F = i + e
	Y = X
	G = X
I:
	if F == W {
		f = e
		goto m
	}
	d = F
	H = Y
J:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto K
	}
	j = d + 1
	b = r & 255
j:
	ab = H - d + j
	if uint32(b+-9) < 5 {
		goto a
	}
	if b == 32 {
		goto a
	}
	if uint32(b) < 133 {
		goto b
	}
	ac = int32(uint32(b) >> 8)
	switch ac + -22 {
	case 0:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto M
	case 26:
		goto N
	default:
	}
	if ac != 0 {
		goto b
	}
	aD = m.G1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+462138+b&255))))
	if aE&1 != 0 {
		goto a
	}
b:
	ad = 35
	ae = 1
	if G&ae != 0 {
		goto O
	}
	af = ad
P:
	if b == af {
		F = j
		Y = ab
		G = base.B2i32(b == ad) & (G ^ ae)
		goto I
	}
	f = H + e
m:
	if f == 0 {
		goto n
	}
	if uint32(f) < uint32(c) {
		goto Q
	}
	if f != c {
		goto o
	}
n:
	if f == c {
		goto l
	}
	w = i + f
	s = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if s <= -1 {
		goto R
	}
	return s & 255
y:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(i+e))))
	if ax < -64 {
		goto z
	}
	goto h
S:
	f = e
	goto m
K:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Z = ay & 63
	I = r & 31
	if !(4294967263 < uint32(r)) {
		j = d + 2
		b = I<<6 | Z
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aa = Z<<6 | az&63
	if !(4294967280 <= uint32(r)) {
		j = d + 3
		b = aa | I<<12
		goto j
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	j = d + 4
	b = aa<<6 | aA&63 | I<<18&1835008
	goto j
a:
	if j != W {
		d = j
		H = ab
		goto J
	}
	goto S
M:
	aB = m.G1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+462138+b&255))))
	if aC&2 != 0 {
		goto a
	}
	goto b
N:
	if b == 12288 {
		goto a
	}
	goto b
L:
	if b == 5760 {
		goto a
	}
	goto b
O:
	af = 10
	goto P
o:
	aG = m.G1
	Fn2784(m, i, c, f, c, aG+534812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(i+f))))
	if -65 < aF {
		goto n
	}
	goto o
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ag = aH & 63
	J = s & 31
	if !(4294967263 < uint32(s)) {
		return J<<6 | ag
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	ah = ag<<6 | aI&63
	if !(4294967280 <= uint32(s)) {
		return ah | J<<12
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	return ah<<6 | aJ&63 | J<<18&1835008
}
func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, l, Q, B, q, R, C, S, d, c, D, g, r, T, U int32
	var V, E, W, X, k, h, p, Y, Z, F, i, G, s, H, aa, ab int32
	var I, ac, e, ad, J, ae, t, u, f, v, af, w, K, ag, j, x int32
	var L, N, ah, O, P, y, z, ai, aj, ak, al, am, A, an, n, ao int32
	if l2 != l3 {
		goto k
	}
	n = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
d:
	ao = m.G1
	Fn2784(m, b, r, 0, g, ao+595976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = l2
l:
	b = o
m:
	l = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if l <= -1 {
		goto n
	}
	d = b + 1
	c = l & 255
b:
	if 13 < uint32(c) {
		goto o
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto p
	}
o:
	if 128 <= uint32(c) {
		goto q
	}
	g = 1
e:
	r = l3 - b
	if uint32(g) < uint32(r) {
		goto r
	}
	if g == r {
		goto f
	}
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	X = *(*int32)(unsafe.Add(a, uint32(W+20)))
	Fn3920(m, E, X, c, d, l3)
	a = m.M
s:
	k = b
	h = g
t:
	if h == 0 {
		goto u
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_extend8_s(p) <= -1 {
		goto g
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y+475992+int32(uint32(p)>>3)&28)))
	if int32(uint32(Z)>>(uint(p)%32))&1 != 0 {
		goto g
	}
	F = 1
	i = F
v:
	if h != i {
		goto w
	}
	t = 0
	u = k
	f = h
	v = F
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(af-w) {
		A = w
		goto i
	}
	K = 1
	ag = m.G0
	j = ag - 16
	m.G0 = j
	x = f + w
	if uint32(f) <= uint32(x) {
		goto x
	}
	L = 0
	Fn257(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if V == 0 {
		n = o
		goto a
	}
	goto c
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if U != 0 {
		goto c
	}
	n = o
	goto a
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = Q & 63
	q = l & 31
	if !(4294967263 < uint32(l)) {
		d = b + 2
		c = q<<6 | B
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	C = B<<6 | R&63
	if !(4294967280 <= uint32(l)) {
		d = b + 3
		c = C | q<<12
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	d = b + 4
	c = C<<6 | S&63 | q<<18&1835008
	goto b
p:
	if d != l3 {
		b = d
		goto m
	}
	n = d
	goto a
q:
	if !(2048 <= uint32(c)) {
		g = 2
		goto e
	}
	if uint32(c) < 65536 {
		goto A
	}
	D = 4
B:
	g = D
	goto e
A:
	D = 3
	goto B
f:
	if c == 35 {
		goto y
	}
	if c == 63 {
		goto z
	}
	goto c
r:
	T = int32(*(*int8)(unsafe.Add(a, uint32(b+g))))
	if T <= -65 {
		goto d
	}
	goto f
g:
	J = 3
	ae = m.G1
	t = h + -1
	u = ae + 203516 + p*J
	f = J
	v = k + 1
	goto h
j:
	if uint32(h) <= uint32(i+-1) {
		goto C
	}
	t = h - i
	u = k
	f = i
	v = G
	goto h
u:
	if d != l3 {
		o = d
		goto l
	}
	n = d
	goto a
w:
	G = k + i
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if s <= -1 {
		goto j
	}
	H = 1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+475992+int32(uint32(s)>>3)&536870908)))
	if int32(uint32(ab)>>(uint(s)%32))&H == 0 {
		i = i + H
		goto v
	}
	goto j
C:
	I = m.G1
	ac = m.G0
	e = ac - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I + 210882
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I + 525196
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, an+A, u, f)
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + f
	k = v
	h = t
	goto t
E:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = am
	goto i
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 8
	P = N << 1
	if uint32(x) < uint32(P) {
		goto F
	}
	y = x
G:
	if uint32(y) < uint32(O) {
		goto H
	}
	z = y
I:
	Fn3910(m, j+4, N, ah, z, K, K)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ai != 1 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	y = P
	goto G
H:
	z = O
	goto I
J:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	m.G0 = j + 16
	goto E
}
