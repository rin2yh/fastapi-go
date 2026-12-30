//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33"
	"unsafe"
)

func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, b, ao, h, ap, aq, ar, J, K, t, as, u, i, L, at, N int32
	var c, O, v, au, av, P, aw, Q, R, n, w, ax, j, ay, az, aA int32
	var S, T, x, aB, y, k, U, aC, V, d, W, z, aD, aE, X, aF int32
	var Y, Z, o, A, aG, l, aH, aI, aJ, aa, ab, B, aK, C, p, D int32
	var ac, aL, e, ad, E, aM, aN, ae, aO, af, ag, q, F, aP, G, r int32
	var aQ, ah, f, ai, H, aR, aS, aj, aT, ak, al, s, I, am, g int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd int64
	an = m.G0
	b = an - 64
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	h = Fn3916(m, ao, 20198636, 1)
	a = m.M
	if h != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		aq = *(*int32)(unsafe.Add(a, uint32(ap+728)))
		ar = Fn3914(m, aq, h)
		a = m.M
		J = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = K
			if K != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
		t = ar
	} else {
		t = -1
	}
	if 0 <= t {
		as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		u = *(*int32)(unsafe.Add(a, uint32(as+28)))
		aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
		i = -1
		L = b + 48
		at = m.G0
		N = 16
		c = at - N
		m.G0 = c
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
		O = u + 8
		aW = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(c))) = aW
		v = u + N
		au = *(*int32)(unsafe.Add(a, uint32(v)))
		av = Fn3828(m, c, au+1)
		a = m.M
		if av == i {
			w = i
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(O))) = P
			aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(u+12))) = aw
			Q = *(*int32)(unsafe.Add(a, uint32(v)))
			R = Q + 1
			*(*int32)(unsafe.Add(a, uint32(v))) = R
			if R == 0 {
				w = i
			} else {
				n = P + Q*44
				*(*int32)(unsafe.Add(a, uint32(n))) = 81
				*(*int32)(unsafe.Add(a, uint32(n+4))) = t
				aX = *(*int64)(unsafe.Add(a, uint32(L)))
				*(*int64)(unsafe.Add(a, uint32(n+8))) = aX
				aY = *(*int64)(unsafe.Add(a, uint32(L)+8))
				*(*int64)(unsafe.Add(a, uint32(n+16))) = aY
				w = 0
			}
		}
		m.G0 = c + 16
		if w == -1 {
			g = i
		} else {
			ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			j = Fn3916(m, ax, 20198636, 1)
			a = m.M
			if j != 0 {
				ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				az = *(*int32)(unsafe.Add(a, uint32(ay+728)))
				aA = Fn3914(m, az, j)
				a = m.M
				S = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < S {
				} else {
					T = S + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = T
					if T != 0 {
					} else {
						Fn2144(m, j)
						a = m.M
					}
				}
				x = aA
			} else {
				x = -1
			}
			if x < 0 {
				g = i
			} else {
				aB = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				y = *(*int32)(unsafe.Add(a, uint32(aB+28)))
				aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
				a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
				k = -1
				U = b + 32
				aC = m.G0
				V = 16
				d = aC - V
				m.G0 = d
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
				W = y + 8
				a1 = *(*int64)(unsafe.Add(a, uint32(W)))
				*(*int64)(unsafe.Add(a, uint32(d))) = a1
				z = y + V
				aD = *(*int32)(unsafe.Add(a, uint32(z)))
				aE = Fn3828(m, d, aD+1)
				a = m.M
				if aE == k {
					A = k
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(W))) = X
					aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(y+12))) = aF
					Y = *(*int32)(unsafe.Add(a, uint32(z)))
					Z = Y + 1
					*(*int32)(unsafe.Add(a, uint32(z))) = Z
					if Z == 0 {
						A = k
					} else {
						o = X + Y*44
						*(*int32)(unsafe.Add(a, uint32(o))) = 81
						*(*int32)(unsafe.Add(a, uint32(o+4))) = x
						a2 = *(*int64)(unsafe.Add(a, uint32(U)))
						*(*int64)(unsafe.Add(a, uint32(o+8))) = a2
						a3 = *(*int64)(unsafe.Add(a, uint32(U)+8))
						*(*int64)(unsafe.Add(a, uint32(o+16))) = a3
						A = 0
					}
				}
				m.G0 = d + 16
				if A == -1 {
					g = k
				} else {
					aG = *(*int32)(unsafe.Add(a, uint32(l0+44)))
					l = Fn3916(m, aG, 20198636, 1)
					a = m.M
					if l != 0 {
						aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						aI = *(*int32)(unsafe.Add(a, uint32(aH+728)))
						aJ = Fn3914(m, aI, l)
						a = m.M
						aa = *(*int32)(unsafe.Add(a, uint32(l)))
						if 1073741823 < aa {
						} else {
							ab = aa + -1
							*(*int32)(unsafe.Add(a, uint32(l))) = ab
							if ab != 0 {
							} else {
								Fn2144(m, l)
								a = m.M
							}
						}
						B = aJ
					} else {
						B = -1
					}
					if B < 0 {
						g = k
					} else {
						aK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						C = *(*int32)(unsafe.Add(a, uint32(aK+28)))
						a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
						a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
						p = -1
						D = 16
						ac = b + D
						aL = m.G0
						e = aL - D
						m.G0 = e
						*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
						ad = C + 8
						a6 = *(*int64)(unsafe.Add(a, uint32(ad)))
						*(*int64)(unsafe.Add(a, uint32(e))) = a6
						E = C + D
						aM = *(*int32)(unsafe.Add(a, uint32(E)))
						aN = Fn3828(m, e, aM+1)
						a = m.M
						if aN == p {
							F = p
						} else {
							ae = *(*int32)(unsafe.Add(a, uint32(e)))
							*(*int32)(unsafe.Add(a, uint32(ad))) = ae
							aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
							*(*int32)(unsafe.Add(a, uint32(C+12))) = aO
							af = *(*int32)(unsafe.Add(a, uint32(E)))
							ag = af + 1
							*(*int32)(unsafe.Add(a, uint32(E))) = ag
							if ag == 0 {
								F = p
							} else {
								q = ae + af*44
								*(*int32)(unsafe.Add(a, uint32(q))) = 81
								*(*int32)(unsafe.Add(a, uint32(q+4))) = B
								a7 = *(*int64)(unsafe.Add(a, uint32(ac)))
								*(*int64)(unsafe.Add(a, uint32(q+8))) = a7
								a8 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
								*(*int64)(unsafe.Add(a, uint32(q+16))) = a8
								F = 0
							}
						}
						m.G0 = e + 16
						if F == -1 {
							g = p
						} else {
							aP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							G = *(*int32)(unsafe.Add(a, uint32(aP+28)))
							a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
							*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
							ba = *(*int64)(unsafe.Add(a, uint32(l1)))
							*(*int64)(unsafe.Add(a, uint32(b))) = ba
							r = -1
							aQ = m.G0
							ah = 16
							f = aQ - ah
							m.G0 = f
							*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
							ai = G + 8
							bb = *(*int64)(unsafe.Add(a, uint32(ai)))
							*(*int64)(unsafe.Add(a, uint32(f))) = bb
							H = G + ah
							aR = *(*int32)(unsafe.Add(a, uint32(H)))
							aS = Fn3828(m, f, aR+1)
							a = m.M
							if aS == r {
								I = r
							} else {
								aj = *(*int32)(unsafe.Add(a, uint32(f)))
								*(*int32)(unsafe.Add(a, uint32(ai))) = aj
								aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
								*(*int32)(unsafe.Add(a, uint32(G+12))) = aT
								ak = *(*int32)(unsafe.Add(a, uint32(H)))
								al = ak + 1
								*(*int32)(unsafe.Add(a, uint32(H))) = al
								if al == 0 {
									I = r
								} else {
									s = aj + ak*44
									*(*int32)(unsafe.Add(a, uint32(s))) = 50
									*(*int32)(unsafe.Add(a, uint32(s+4))) = 3
									bc = *(*int64)(unsafe.Add(a, uint32(b)))
									*(*int64)(unsafe.Add(a, uint32(s+8))) = bc
									bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
									*(*int64)(unsafe.Add(a, uint32(s+16))) = bd
									I = 0
								}
							}
							m.G0 = f + 16
							if I == -1 {
								am = r
							} else {
								am = 0
							}
							g = am
						}
					}
				}
			}
		}
	} else {
		g = -1
	}
	m.G0 = b + 64
	return g
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h8, b, cs, o, d, aj, ct, h9, ia, ak, p, h, g, j, v, r int32
	var w, al, s, am, cu, cv, ib, cw, ic, bq, aD, cx, cy, br, bs, cz int32
	var cA, cB, bt, cC, id, cD, bu, bv, ie, ig, cE, cF, ih, aE, ii, ij int32
	var ik, il, cG, cH, im, bw, an, bx, in, cI, cJ, aF, cK, cL, aa, cM int32
	var cN, aG, cO, cP, io, aH, ip, iq, ir, cQ, l, cR, is, aI, it, iu int32
	var iv, cS, cT, by, bz, iw, ao, cU, cV, cW, ix, cX, cY, cZ, iy, ab int32
	var iz, iA, iB, c0, iC, aJ, iD, iE, iF, c1, iG, c2, iH, x, iI, iJ int32
	var iK, iL, c3, iM, c4, iN, c5, iO, c6, aK, c7, c8, c9, iP, y, iQ int32
	var iR, iS, iT, da, iU, db, dc, dd, iV, de, iW, ac, z, iX, df, bA int32
	var bB, dg, dh, di, bC, dj, iY, dk, bD, bE, bF, iZ, A, i0, i1, i2 int32
	var i3, dl, i4, dm, dn, do, dp, dq, dr, i5, ds, dt, i6, B, i7, i8 int32
	var i9, ja, du, jb, dv, dw, jc, jd, dx, je, C, jf, jg, jh, ji, dy int32
	var jj, jk, dz, dA, jl, bG, dB, bH, bI, dC, dD, dE, bJ, dF, jm, dG int32
	var bK, bL, dH, jn, D, jo, jp, jq, jr, dI, js, dJ, dK, jt, ju, dL int32
	var jv, E, jw, jx, jy, jz, dM, jA, jB, dN, dO, dP, bM, dQ, jC, F int32
	var jD, jE, jF, jG, dR, jH, dS, G, dT, jI, H, jJ, jK, jL, jM, dU int32
	var jN, aL, jO, dV, bN, bO, dW, dX, dY, bP, dZ, jP, d0, bQ, bR, d1 int32
	var jQ, jR, jS, jT, bS, d2, jU, I, jV, jW, jX, jY, d3, jZ, d4, d5 int32
	var aM, j0, J, j1, j2, j3, j4, d6, j5, j6, d7, f, k, ap, bT, j7 int32
	var d8, aN, d9, ea, eb, j8, K, j9, ka, kb, kc, ec, kd, aq, ed, bU int32
	var ee, ef, ke, kf, kg, eg, eh, kh, ki, kj, ei, ej, ek, kk, el, em int32
	var kl, aO, km, aP, kn, en, aQ, ko, bV, ad, eo, ep, eq, er, bW, es int32
	var et, eu, bX, ev, ew, kp, ar, ex, ey, ez, eA, kq, L, kr, ks, kt int32
	var ku, eB, kv, aR, bY, eC, eD, kw, kx, eE, eF, eG, ky, eH, as, eI int32
	var eJ, kz, aS, e, bZ, kA, eK, eL, eM, kB, kC, eN, eO, kD, N, kE int32
	var kF, kG, kH, eP, kI, eQ, kJ, eR, kK, O, kL, kM, kN, kO, eS, kP int32
	var kQ, kR, eT, eU, eV, eW, eX, eY, eZ, kS, e0, b0, e1, kT, kU, e2 int32
	var e3, kV, P, kW, kX, kY, kZ, e4, k0, b1, b2, k1, ae, k2, e5, k3 int32
	var e6, k4, k5, k6, aT, b3, k7, Q, k8, k9, la, lb, e7, lc, ld, le int32
	var lf, n, e8, lg, R, lh, li, lj, lk, e9, ll, lm, aU, ln, aV, lo int32
	var fa, aW, lp, b4, af, fb, fc, fd, fe, b5, ff, fg, fh, b6, fi, fj int32
	var lq, at, fk, lr, ls, aX, lt, S, lu, lv, lw, lx, fl, ly, fm, fn int32
	var au, lz, fo, lA, fp, lB, T, lC, lD, lE, lF, fq, lG, b7, b8, lH int32
	var ag, lI, fr, lJ, fs, lK, lL, lM, av, b9, lN, U, lO, lP, lQ, lR int32
	var ft, lS, lT, fu, lU, q, lV, aY, lW, aZ, lX, fv, a0, lY, ca, ah int32
	var fw, fx, fy, fz, cb, fA, fB, fC, cc, fD, fE, lZ, aw, fF, l7, fG int32
	var fH, fI, l8, fJ, fK, l9, fL, fM, fN, fO, ma, mb, fP, mc, V, md int32
	var me, mf, mg, fQ, mh, fR, mi, a1, mj, mk, ml, cd, fS, mm, a2, ce int32
	var mn, mo, mp, fT, fU, mq, a3, mr, fV, ms, a4, mt, mu, mv, fW, cf int32
	var cg, fX, fY, fZ, ch, f0, mw, f1, ci, cj, f2, mx, a5, my, mz, mA int32
	var mB, f3, mC, W, mD, mE, mF, mG, f4, mH, f5, mI, f6, f7, f8, u int32
	var f9, mJ, ai, ga, gb, mK, gc, mL, gd, mM, ge, gf, mN, gg, mO, gh int32
	var mP, gi, gj, mQ, gk, mR, gl, mS, gm, gn, gp, mT, mU, gq, mV, gr int32
	var gs, mW, X, mX, mY, mZ, m0, gt, m1, gu, gv, ax, ck, m2, gw, gx int32
	var a6, gy, gz, a7, gA, gB, gC, gD, m3, m4, ay, m5, m6, gE, gF, Y int32
	var gG, m7, gH, cl, m8, gI, gJ, gK, gL, m9, gM, na, gN, gO, gP, nb int32
	var nc, gQ, nd, gR, gS, ne, Z, nf, ng, nh, ni, gT, nj, gU, gV, az int32
	var cm, nk, gW, gX, a8, gY, gZ, a9, g0, g1, g2, g3, nl, nm, ba, g4 int32
	var nn, no, g5, np, g6, nq, g7, g8, nr, t, ns, nt, nu, bb, nv, g9 int32
	var ha, hb, hc, nw, cn, co, hd, nx, bc, he, hf, ny, hg, bd, hh, hi int32
	var hj, nz, hk, nA, hl, hm, hn, ho, nB, hp, hq, aA, cp, nC, hr, hs int32
	var be, ht, hu, bf, hv, hw, hx, hy, nD, nE, bg, hz, nF, nG, hA, nH int32
	var hB, nI, hC, hD, nJ, hE, hF, aB, cq, nK, hG, hH, bh, hI, hJ, bi int32
	var hK, hL, hM, hN, nL, nM, bj, bk, nN, nO, hO, nP, hP, nQ, hQ, nR int32
	var nS, hR, nT, hS, hT, aC, cr, nU, hU, hV, bl, hW, hX, bm, hY, hZ int32
	var h0, h1, nV, nW, bn, bo, nX, nY, h2, nZ, h3, n0, h4, n1, n2, c int32
	var i int32
	var n3, n4, n5, n6, n7, h5, bp int64
	var n8, n9, oa, h6, h7 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ij, iq, iu, iE, iJ, iM, iR, iU, i1, i4, i8, jb, jg, jj, jp, js
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jx, jA, jE, jH, jK, jN, jW, jZ, j2, j5, ka, kd, kf, kj, ks, kv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kx, kF, kI, kM, kP, kX, k0, k9, lc, li, ll, lv, ly, lD, lG, lP
	_, _, _, _, _, _, _, _, _, _, _, _ = lS, me, mh, mk, mu, mz, mE, mH, mY, m1, ng, nj
	h8 = m.G0
	b = h8 - 160
	m.G0 = b
	cs = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = o + cs
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aj + -40 {
	case 0:
		goto av
	default:
	case 26:
		goto aw
	case 27:
		goto ax
	case 28:
		goto ay
	case 32:
		goto az
	case 33:
		goto aA
	case 35:
		goto aB
	case 36:
		goto aC
	case 39:
		goto aD
	case 43:
		goto aE
	case 45:
		goto aF
	case 49:
		goto aG
	case 58:
		goto aH
	case 59:
		goto aI
	case 60:
		goto aJ
	case 61:
		goto aK
	case 62:
		goto aL
	case 64:
		goto aM
	case 65:
		goto aN
	case 67:
		goto aO
	case 68:
		goto aP
	case 70:
		goto aQ
	case 72:
		goto aR
	case 75, 82:
		goto aS
	case 79:
		goto aT
	case 81:
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038059
	iC = m.G0
	aJ = iC - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = b
	if 2147483646 < uint32(l5) {
		goto aV
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	iE = Fn12661(m, l4, l5, 16856490, iD)
	a = m.M
	if l5 == 0 {
		goto aW
	}
aV:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(iF)
aW:
	m.G0 = aJ + 16
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = l4
c:
	m.G0 = b + 160
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	goto c
aX:
	*(*uint8)(unsafe.Add(a, uint32(nV))) = uint8(bo)
	c = d
	goto b
aH:
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h1 + 4
	nV = *(*int32)(unsafe.Add(a, uint32(h1)))
	nW = m.G0
	bn = nW - 16
	m.G0 = bn
	bo = Fn1653(m, l0, bn+12)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if nX == 0 {
		goto aY
	}
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, nY, 16900847)
	a = m.M
aY:
	m.G0 = bn + 16
	if bo != -1 {
		goto aZ
	}
	h2 = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[1]))
	h3 = *(*int32)(unsafe.Add(a, uint32(nZ+88)))
	if h3 == h2 {
		h4 = h2
		goto a0
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	h4 = n0
a0:
	if h4 == 0 {
		goto l
	}
	goto a
aw:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hR + 4
	nT = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = Fn1665(m, l0, nT, 1, 23)
	a = m.M
	if hS < 0 {
		goto a
	}
	if uint32(hS) < 2 {
		c = d
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn3052(m, 16929885)
	a = m.M
	if aC != 0 {
		goto a1
	}
	h0 = -1
a2:
	if h0 < 0 {
		goto a
	}
	c = d
	goto b
aM:
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hN + 4
	nL = *(*int32)(unsafe.Add(a, uint32(hN)))
	nM = m.G0
	bj = nM - 16
	m.G0 = bj
	bk = Fn1653(m, l0, bj+12)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if nN == 0 {
		goto a3
	}
	nO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, nO, 16900847)
	a = m.M
a3:
	m.G0 = bj + 16
	if bk != -1 {
		goto a4
	}
	hO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[1]))
	hP = *(*int32)(unsafe.Add(a, uint32(nP+88)))
	if hP == hO {
		hQ = hO
		goto a5
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(hP+4)))
	hQ = nQ
a5:
	if hQ != 0 {
		goto a
	}
a6:
	*(*uint16)(unsafe.Add(a, uint32(nL))) = uint16(bk)
	c = d
	goto b
az:
	hD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hD + 4
	nJ = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = Fn1665(m, l0, nJ, 2, 23)
	a = m.M
	if hE < 0 {
		goto a
	}
	if uint32(hE) < 3 {
		c = d
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = Fn3052(m, 16929885)
	a = m.M
	if aB != 0 {
		goto a7
	}
	hM = -1
a8:
	if hM < 0 {
		goto a
	}
	c = d
	goto b
aN:
	hy = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hy + 4
	nD = *(*int32)(unsafe.Add(a, uint32(hy)))
	nE = m.G0
	bg = nE - 16
	m.G0 = bg
	hz = Fn1653(m, l0, bg+12)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if nF == 0 {
		goto a9
	}
	nG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, nG, 16900847)
	a = m.M
a9:
	m.G0 = bg + 16
	if hz != -1 {
		goto ba
	}
	hA = 0
	nH = *(*int32)(unsafe.Add(a, _consts[1]))
	hB = *(*int32)(unsafe.Add(a, uint32(nH+88)))
	if hB == hA {
		hC = hA
		goto bb
	}
	nI = *(*int32)(unsafe.Add(a, uint32(hB+4)))
	hC = nI
bb:
	if hC != 0 {
		goto a
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(nD))) = hz
	c = d
	goto b
aA:
	hn = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = hn + ho
	nB = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn1665(m, l0, nB, ho, 23)
	a = m.M
	if hp < 0 {
		goto a
	}
	if uint32(hp) < 5 {
		c = d
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn3052(m, 16929885)
	a = m.M
	if aA != 0 {
		goto bc
	}
	hx = -1
bd:
	if hx < 0 {
		goto a
	}
	c = d
	goto b
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g8 + 4
	nr = *(*int32)(unsafe.Add(a, uint32(g8)))
	t = Fn507(m, l0)
	a = m.M
	if t == 0 {
		goto be
	}
	if t != 0 {
		goto bf
	}
	Fn4147(m, 16960771, 714)
	a = m.M
F:
	hg = -1
bg:
	bd = hg
G:
	hh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hh {
		goto H
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hi
	if hi != 0 {
		goto H
	}
	Fn2144(m, t)
	a = m.M
H:
	if bd != -1 {
		hm = bd
		goto bh
	}
be:
	hj = 0
	nz = *(*int32)(unsafe.Add(a, _consts[1]))
	hk = *(*int32)(unsafe.Add(a, uint32(nz+88)))
	if hk == hj {
		hl = hj
		goto bi
	}
	nA = *(*int32)(unsafe.Add(a, uint32(hk+4)))
	hl = nA
bi:
	if hl != 0 {
		goto a
	}
	hm = -1
bh:
	*(*int32)(unsafe.Add(a, uint32(nr))) = hm
	c = d
	goto b
aP:
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g3 + 4
	nl = *(*int32)(unsafe.Add(a, uint32(g3)))
	nm = m.G0
	ba = nm - 16
	m.G0 = ba
	g4 = Fn1653(m, l0, ba+12)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if nn == 0 {
		goto bj
	}
	no = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, no, 16900847)
	a = m.M
bj:
	m.G0 = ba + 16
	if g4 != -1 {
		goto bk
	}
	g5 = 0
	np = *(*int32)(unsafe.Add(a, _consts[1]))
	g6 = *(*int32)(unsafe.Add(a, uint32(np+88)))
	if g6 == g5 {
		g7 = g5
		goto bl
	}
	nq = *(*int32)(unsafe.Add(a, uint32(g6+4)))
	g7 = nq
bl:
	if g7 != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(nl))) = g4
	c = d
	goto b
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(l2)))
	gP = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = gO + gP
	nb = *(*int32)(unsafe.Add(a, uint32(gO)))
	nc = *(*int32)(unsafe.Add(a, uint32(l0+gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(nc+48)))
	if gQ != 0 {
		goto bm
	}
	gR = 0
bn:
	if gR != 0 {
		goto bo
	}
	gS = 16791339
	ne = m.G0
	Z = ne - 32
	m.G0 = Z
	nf = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if nf != 40 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gS
	ng = Fn4663(m, l4, l5, 16856490, Z)
	a = m.M
bq:
	m.G0 = Z + 32
	goto a
aC:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gD + 4
	m3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	m4 = m.G0
	ay = m4 - 16
	m.G0 = ay
	if l0 != 0 {
		goto br
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	bp = -1
I:
	m.G0 = ay + 16
	if bp != -1 {
		goto bs
	}
	gL = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[1]))
	gM = *(*int32)(unsafe.Add(a, uint32(m9+88)))
	if gM == gL {
		gN = gL
		goto bt
	}
	na = *(*int32)(unsafe.Add(a, uint32(gM+4)))
	gN = na
bt:
	if gN != 0 {
		goto a
	}
bs:
	*(*int64)(unsafe.Add(a, uint32(m3))) = bp
	c = d
	goto b
aB:
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	gp = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn + gp
	mT = *(*int32)(unsafe.Add(a, uint32(gn)))
	mU = *(*int32)(unsafe.Add(a, uint32(l0+gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(mU+48)))
	if gq != 0 {
		goto bu
	}
	gr = 0
bv:
	if gr != 0 {
		goto bw
	}
	gs = 16791339
	mW = m.G0
	X = mW - 32
	m.G0 = X
	mX = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if mX != 40 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	mY = Fn4663(m, l4, l5, 16856490, X)
	a = m.M
by:
	m.G0 = X + 32
	goto a
aL:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gj + 4
	mQ = *(*int32)(unsafe.Add(a, uint32(gj)))
	h7 = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(h7, float64(-1)) != 0 {
		goto bz
	}
	gk = 0
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	gl = *(*int32)(unsafe.Add(a, uint32(mR+88)))
	if gl == gk {
		gm = gk
		goto bA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(gl+4)))
	gm = mS
bA:
	if gm != 0 {
		goto a
	}
bz:
	*(*float32)(unsafe.Add(a, uint32(mQ))) = base.F32_demote_f64(h7)
	c = d
	goto b
aJ:
	gf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gf + 4
	mN = *(*int32)(unsafe.Add(a, uint32(gf)))
	h6 = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(h6, float64(-1)) != 0 {
		goto bB
	}
	gg = 0
	mO = *(*int32)(unsafe.Add(a, _consts[1]))
	gh = *(*int32)(unsafe.Add(a, uint32(mO+88)))
	if gh == gg {
		gi = gg
		goto bC
	}
	mP = *(*int32)(unsafe.Add(a, uint32(gh+4)))
	gi = mP
bC:
	if gi != 0 {
		goto a
	}
bB:
	*(*float64)(unsafe.Add(a, uint32(mN))) = h6
	c = d
	goto b
ay:
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f7 = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = f6 + f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f6)))
	u = b + 144
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+f7)))
	if f9 == 20158236 {
		goto bD
	}
	mJ = Fn2627(m, f9, 20158236)
	a = m.M
	if mJ == 0 {
		goto bE
	}
bD:
	n3 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(u))) = n4
m:
	gc = 0
	mL = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*int32)(unsafe.Add(a, uint32(mL+88)))
	if gd == gc {
		ge = gc
		goto bF
	}
	mM = *(*int32)(unsafe.Add(a, uint32(gd+4)))
	ge = mM
bF:
	if ge != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(f8))) = n6
	c = d
	goto b
aI:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)))
	fU = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = fT + fU
	mq = *(*int32)(unsafe.Add(a, uint32(fT)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+fU)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if mr&8 == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if fV == 1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 16799351
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 17002421
	ms = m.G0
	a4 = ms - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b + 96
	if 2147483646 < uint32(l5) {
		goto bI
	}
	mt = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	mu = Fn12661(m, l4, l5, 16940320, mt)
	a = m.M
	if l5 == 0 {
		goto bJ
	}
bI:
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(mv)
bJ:
	m.G0 = a4 + 16
	goto a
ax:
	fN = *(*int32)(unsafe.Add(a, uint32(l2)))
	fO = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = fN + fO
	ma = *(*int32)(unsafe.Add(a, uint32(l0+fO)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma+87))))
	if mb&16 != 0 {
		goto bK
	}
	fP = 16867139
	mc = m.G0
	V = mc - 32
	m.G0 = V
	md = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if md != 40 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	me = Fn4663(m, l4, l5, 16856490, V)
	a = m.M
bM:
	m.G0 = V + 32
	goto a
aR:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fK + 4
	l9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = Fn2163(m, l0)
	a = m.M
	if 0 < fL {
		fM = cs
		goto bN
	}
	if fL != 0 {
		goto a
	}
	fM = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(l9))) = fM
	c = d
	goto b
aU:
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn + 4
	au = *(*int32)(unsafe.Add(a, uint32(fn)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if lz != 42 {
		goto bO
	}
	fo = 0
	lA = Fn516(m, l0, au, fo)
	a = m.M
	if lA == fo {
		goto bP
	}
	fp = 16800679
	lB = m.G0
	T = lB - 32
	m.G0 = T
	lC = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if lC != 40 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fp
	lD = Fn4663(m, l4, l5, 16856490, T)
	a = m.M
bR:
	m.G0 = T + 32
	goto a
aS:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aS + 4
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	switch kz + -35 {
	case 0:
		goto bS
	default:
	case 7:
		goto bT
	}
	if l0 != 20198636 {
		goto bU
	}
	if aj == 122 {
		fm = 0
		goto J
	}
bU:
	le = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+87))))
	if lf&16 == 0 {
		goto bV
	}
	n = Fn3114(m, l0, b+144)
	a = m.M
	if n != 0 {
		goto bW
	}
	e8 = 17027663
	lg = m.G0
	R = lg - 32
	m.G0 = R
	lh = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if lh != 40 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e8
	li = Fn4663(m, l4, l5, 16856490, R)
	a = m.M
bY:
	m.G0 = R + 32
	goto a
aK:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dN + 4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if dO != 0 {
		dP = dO
		goto bZ
	}
	dP = 16999566
bZ:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((bM+-115)&255) < 2 {
		goto b0
	}
	dQ = 17029360
	jC = m.G0
	F = jC - 32
	m.G0 = F
	jD = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if jD != 40 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	jE = Fn4663(m, l4, l5, 16856490, F)
	a = m.M
b2:
	m.G0 = F + 32
	goto a
aE:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	dK = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = dJ + dK
	jt = *(*int32)(unsafe.Add(a, uint32(l0+dK)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt+87))))
	if ju&8 != 0 {
		goto b3
	}
	dL = 16841824
	jv = m.G0
	E = jv - 32
	m.G0 = E
	jw = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if jw != 40 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	jx = Fn4663(m, l4, l5, 16856490, E)
	a = m.M
b5:
	m.G0 = E + 32
	goto a
aG:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = dz + dA
	jl = *(*int32)(unsafe.Add(a, uint32(dz)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+dA)))
	if bG == 20152128 {
		goto K
	}
	dB = 20152128
	bH = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if bH != 0 {
		goto b6
	}
	bI = bG
b7:
	if bI != dB {
		goto b8
	}
	bL = 1
L:
	if bL != 0 {
		goto K
	}
	dH = 16784489
	jn = m.G0
	D = jn - 32
	m.G0 = D
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if jo != 40 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	jp = Fn4663(m, l4, l5, 16856490, D)
	a = m.M
ca:
	m.G0 = D + 32
	goto a
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv + dw
	jc = *(*int32)(unsafe.Add(a, uint32(l0+dw)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc+87))))
	if jd&16 != 0 {
		goto cb
	}
	dx = 16859831
	je = m.G0
	C = je - 32
	m.G0 = C
	jf = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jf != 40 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	jg = Fn4663(m, l4, l5, 16856490, C)
	a = m.M
cd:
	m.G0 = C + 32
	goto a
aD:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac + 4
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch iW + -33 {
	case 0:
		goto ce
	default:
	case 5:
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = l0
	c = d
	goto b
aT:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1 + 4
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iG == 42 {
		goto cg
	}
	c2 = 17027690
	iH = m.G0
	x = iH - 32
	m.G0 = x
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if iI != 40 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	iJ = Fn4663(m, l4, l5, 16856490, x)
	a = m.M
ci:
	m.G0 = x + 32
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	ct = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+84)))
	ak = int32(uint32(ia)>>26) & 1
	h = d
	j = ct
	r = ak
	al = ct
	p = h
	g = j
	v = r
	w = al
d:
	s = p + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch am + -40 {
	case 0:
		goto cj
	case 1:
		goto ck
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto M
	case 18, 19:
		goto N
	default:
	}
	if am != 0 {
		goto M
	}
N:
	if ak != 0 {
		l = l0
		goto O
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if ib&32 != 0 {
		bq = cu
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv+52)))
	if cw == 0 {
		bq = cu
		goto P
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	bq = base.B2i32(ic != 0)
P:
	if bq == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if cx&268435456 != 0 {
		goto k
	}
	if aD == 20152128 {
		goto k
	}
	if cx&134217728 != 0 {
		goto k
	}
	cy = 20152128
	br = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if br != 0 {
		goto cl
	}
	bs = aD
cm:
	if bs != cy {
		goto cn
	}
	bv = 1
Q:
	if bv == 0 {
		goto co
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	if l0 != 20198636 {
		goto cp
	}
	cE = 16920033
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	cF = 16
	ih = m.G0
	aE = ih - cF
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = b + cF
	if 2147483646 < uint32(l5) {
		goto cr
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ij = Fn12661(m, l4, l5, 16848118, ii)
	a = m.M
	if l5 == 0 {
		goto cs
	}
cr:
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(ik)
cs:
	m.G0 = aE + 16
	i = l4
	goto c
M:
	if w != 0 {
		ab = g
		goto ct
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[12]))))
	ab = g + base.B2i32(iy&3 != 0)
ct:
	if am != 101 {
		goto R
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 1 < uint32((iz+-115)&255) {
		goto R
	}
	h = p + 2
	j = ab
	p = h
	g = j
	goto d
ck:
	if w != 0 {
		h = s
		al = w + -1
		p = h
		w = al
		goto d
	}
	goto N
cj:
	h = s
	j = g + base.B2i32(w == 0)
	al = w + 1
	p = h
	g = j
	w = al
	goto d
O:
	cR = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cR == g {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	is = m.G0
	aI = is - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = b + 32
	if 2147483646 < uint32(l5) {
		goto cv
	}
	it = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	iu = Fn12661(m, l4, l5, 16937278, it)
	a = m.M
	if l5 == 0 {
		goto cw
	}
cv:
	iv = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(iv)
cw:
	m.G0 = aI + 16
	if ak != 0 {
		i = l4
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		i = l4
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		i = l4
		goto c
	}
	Fn2144(m, l)
	a = m.M
	i = l4
	goto c
co:
	if v == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	il = 0
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = b + 64
	im = m.G0
	bw = im - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cH
	an = Fn3064(m, 16976065, cH)
	a = m.M
	if an != 0 {
		goto cy
	}
	aG = -1
n:
	m.G0 = bw + 16
	if aG != 0 {
		i = l4
		goto c
	}
cx:
	cO = Fn565(m, l0)
	a = m.M
	if cO == g {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	if v != 0 {
		goto cA
	}
	cP = 16935636
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	io = m.G0
	aH = io - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b + 48
	if 2147483646 < uint32(l5) {
		goto cC
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	iq = Fn12661(m, l4, l5, 16937203, ip)
	a = m.M
	if l5 == 0 {
		goto cD
	}
cC:
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(ir)
cD:
	m.G0 = aH + 16
	i = l4
	goto c
o:
	bv = bu
	goto Q
cl:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(br+8)))
	if cB < 1 {
		bu = cA
		goto o
	}
	bt = br + 16
	cC = cB
cE:
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if id == cy {
		goto cF
	}
	cD = cC + -1
	if cD == 0 {
		bu = cA
		goto o
	}
	bt = bt + 4
	cC = cD
	goto cE
cG:
	bu = 0
	goto o
cn:
	cz = *(*int32)(unsafe.Add(a, uint32(bs+128)))
	if cz != 0 {
		bs = cz
		goto cm
	}
	goto cG
cF:
	bv = 1
	goto Q
cp:
	ie = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+12)))
	cE = ig
	goto cq
cy:
	bx = 0
	in = *(*int32)(unsafe.Add(a, _consts[13]))
	if cG != 0 {
		goto cH
	}
	cI = in
cI:
	cJ = 0
	aF = Fn3416(m, an, cI, il, cJ, cJ)
	a = m.M
	if aF != 0 {
		goto cJ
	}
	aa = -1
p:
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cM {
		aG = aa
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cN
	if cN != 0 {
		aG = aa
		goto n
	}
	Fn2144(m, an)
	a = m.M
	aG = aa
	goto n
cJ:
	cK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cK {
		aa = bx
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cL
	if cL != 0 {
		aa = bx
		goto p
	}
	Fn2144(m, aF)
	a = m.M
	aa = bx
	goto p
cH:
	cI = cG
	goto cI
cz:
	cQ = Fn570(m, l0)
	a = m.M
	if cQ == 0 {
		i = l4
		goto c
	}
	l = cQ
	goto O
cA:
	cP = 16924954
	goto cB
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	if g < 1 {
		cX = d
		goto S
	}
	by = l + 16
	bz = 0
cK:
	iw = *(*int32)(unsafe.Add(a, uint32(by)))
	ao = Fn4232(m, iw, b+144, l2, l3+4, l4, l5, l6)
	a = m.M
	if ao == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bz + 1
	if ak == 0 {
		goto cM
	}
	i = ao
	goto c
cN:
	Fn2144(m, l)
	a = m.M
	i = ao
	goto c
S:
	if ak != 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ != 0 {
		goto q
	}
	Fn2144(m, l)
	a = m.M
q:
	c = cX + 1
	goto b
cO:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cX = ix
	goto S
cL:
	cW = bz + 1
	if g != cW {
		by = by + 4
		bz = cW
		goto cK
	}
	goto cO
cM:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cU <= 1073741823) {
		i = ao
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV == 0 {
		goto cN
	}
	i = ao
	goto c
R:
	if v != 0 {
		h = s
		j = ab
		r = 1
		p = h
		g = j
		v = r
		goto d
	}
	switch am + -79 {
	case 0:
		goto cP
	default:
		h = s
		j = ab
		r = 0
		p = h
		g = j
		v = r
		goto d
	case 4, 6, 10:
		goto cQ
	case 36, 42, 43:
		goto cR
	}
T:
	h = s
	j = ab
	r = c0
	p = h
	g = j
	v = r
	goto d
cP:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c0 = base.B2i32(iB != 38)
	goto T
cQ:
	h = s
	j = ab
	r = 1
	p = h
	g = j
	v = r
	goto d
cR:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c0 = base.B2i32(iA != 42)
	goto T
cg:
	c4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	iN = Fn516(m, l0, c4, 1)
	a = m.M
	if -1 < iN {
		goto cS
	}
	c5 = 0
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = iO + 88
	aK = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	if aK == c5 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c8
	if c8 != 0 {
		goto r
	}
	Fn2144(m, aK)
	a = m.M
r:
	c9 = 16800617
	iP = m.G0
	y = iP - 32
	m.G0 = y
	iQ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if iQ != 40 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	iR = Fn4663(m, l4, l5, 16856490, y)
	a = m.M
cU:
	m.G0 = y + 32
	goto a
ch:
	if l0 != 20198636 {
		goto cV
	}
	c3 = 16920033
cW:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c2
	iM = Fn4663(m, l4, l5, 16847997, x+16)
	a = m.M
	goto ci
cV:
	iK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+12)))
	c3 = iL
	goto cW
cS:
	db = 4
	dc = l6 + db
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd + 1
	iV = *(*int32)(unsafe.Add(a, uint32(l6)))
	de = iV + dd<<3
	*(*int32)(unsafe.Add(a, uint32(de))) = c4
	*(*int32)(unsafe.Add(a, uint32(de+db))) = 1782
	c = o + 2
	goto b
cT:
	if l0 != 20198636 {
		goto cX
	}
	da = 16920033
cY:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c9
	iU = Fn4663(m, l4, l5, 16847997, y+16)
	a = m.M
	goto cU
cX:
	iS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS+12)))
	da = iT
	goto cY
cZ:
	dt = 17035120
	i6 = m.G0
	B = i6 - 32
	m.G0 = B
	i7 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if i7 != 40 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	i8 = Fn4663(m, l4, l5, 16856490, B)
	a = m.M
c1:
	m.G0 = B + 32
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac + 8
	dm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dn = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, dm)
	a = m.M
	if dn == 0 {
		goto cZ
	}
	do = o + 2
	if dn != 131072 {
		c = do
		goto b
	}
	dp = 4
	dq = l6 + dp
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	ds = i5 + dr<<3
	*(*int32)(unsafe.Add(a, uint32(ds))) = dm
	*(*int32)(unsafe.Add(a, uint32(ds+dp))) = z
	c = do
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac + 8
	iX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(df+172)))
	if bA != 0 {
		goto c2
	}
	bB = df
c3:
	if bB != z {
		goto c4
	}
	bE = 1
U:
	if bE != 0 {
		*(*int32)(unsafe.Add(a, uint32(iX))) = l0
		c = o + 2
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z+12)))
	iZ = m.G0
	A = iZ - 32
	m.G0 = A
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if i0 != 40 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	i1 = Fn4663(m, l4, l5, 16856490, A)
	a = m.M
c6:
	m.G0 = A + 32
	goto a
s:
	bE = bD
	goto U
c2:
	dh = 0
	di = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	if di < 1 {
		bD = dh
		goto s
	}
	bC = bA + 16
	dj = di
c7:
	iY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if iY == z {
		goto c8
	}
	dk = dj + -1
	if dk == 0 {
		bD = dh
		goto s
	}
	bC = bC + 4
	dj = dk
	goto c7
c9:
	bD = base.B2i32(z == 20217688)
	goto s
c4:
	dg = *(*int32)(unsafe.Add(a, uint32(bB+128)))
	if dg != 0 {
		bB = dg
		goto c3
	}
	goto c9
c8:
	bE = 1
	goto U
c5:
	if l0 != 20198636 {
		goto da
	}
	dl = 16920033
db:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dl
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bF
	i4 = Fn4663(m, l4, l5, 16847997, A+16)
	a = m.M
	goto c6
da:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2+12)))
	dl = i3
	goto db
c0:
	if l0 != 20198636 {
		goto dc
	}
	du = 16920033
dd:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dt
	jb = Fn4663(m, l4, l5, 16847997, B+16)
	a = m.M
	goto c1
dc:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+12)))
	du = ja
	goto dd
cb:
	jk = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = l0
	c = d
	goto b
cc:
	if l0 != 20198636 {
		goto de
	}
	dy = 16920033
df:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dx
	jj = Fn4663(m, l4, l5, 16847997, C+16)
	a = m.M
	goto cd
de:
	jh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh+12)))
	dy = ji
	goto df
K:
	*(*int32)(unsafe.Add(a, uint32(jl))) = l0
	c = d
	goto b
t:
	bL = bK
	goto L
b6:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if dE < 1 {
		bK = dD
		goto t
	}
	bJ = bH + 16
	dF = dE
dg:
	jm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if jm == dB {
		goto dh
	}
	dG = dF + -1
	if dG == 0 {
		bK = dD
		goto t
	}
	bJ = bJ + 4
	dF = dG
	goto dg
di:
	bK = 0
	goto t
b8:
	dC = *(*int32)(unsafe.Add(a, uint32(bI+128)))
	if dC != 0 {
		bI = dC
		goto b7
	}
	goto di
dh:
	bL = 1
	goto L
b9:
	if l0 != 20198636 {
		goto dj
	}
	dI = 16920033
dk:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dH
	js = Fn4663(m, l4, l5, 16847997, D+16)
	a = m.M
	goto ca
dj:
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+12)))
	dI = jr
	goto dk
b3:
	jB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = l0
	c = d
	goto b
b4:
	if l0 != 20198636 {
		goto dl
	}
	dM = 16920033
dm:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = dM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dL
	jA = Fn4663(m, l4, l5, 16847997, E+16)
	a = m.M
	goto b5
dl:
	jy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+12)))
	dM = jz
	goto dm
b0:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS + 4
	G = *(*int32)(unsafe.Add(a, uint32(dS)))
	if G != 0 {
		goto dn
	}
	dT = 17037781
	jI = m.G0
	H = jI - 32
	m.G0 = H
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if jJ != 40 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	jK = Fn4663(m, l4, l5, 16856490, H)
	a = m.M
dp:
	m.G0 = H + 32
	goto a
b1:
	if l0 != 20198636 {
		goto dq
	}
	dR = 16920033
dr:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dQ
	jH = Fn4663(m, l4, l5, 16847997, F+16)
	a = m.M
	goto b2
dq:
	jF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+12)))
	dR = jG
	goto dr
dn:
	if bM&255 == 115 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aL == 20152128 {
		goto W
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aL+84)))
	if jO&134217728 != 0 {
		goto W
	}
	dV = 20152128
	bN = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	if bN != 0 {
		goto ds
	}
	bO = aL
dt:
	if bO != dV {
		goto du
	}
	bR = 1
X:
	if bR == 0 {
		goto V
	}
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1 + 1
dv:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+87))))
	if jR&8 == 0 {
		goto dw
	}
	d7 = l0 + 16
dx:
	f = l0
	k = d7
dy:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bT = o + 2
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if j7 != 35 {
		goto dz
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d8 + 4
	aN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if aN != 0 {
		goto dA
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		goto Y
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		goto Y
	}
	Fn2144(m, f)
	a = m.M
Y:
	eb = 17037798
	j8 = m.G0
	K = j8 - 32
	m.G0 = K
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if j9 != 40 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	ka = Fn4663(m, l4, l5, 16856490, K)
	a = m.M
dC:
	m.G0 = K + 32
	goto a
do:
	if l0 != 20198636 {
		goto dD
	}
	dU = 16920033
dE:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dT
	jN = Fn4663(m, l4, l5, 16847997, H+16)
	a = m.M
	goto dp
dD:
	jL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+12)))
	dU = jM
	goto dE
dw:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d7 = j6
	goto dx
V:
	jS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS+87))))
	if jT&16 == 0 {
		goto dF
	}
	bS = Fn3093(m, l0, dP, 0)
	a = m.M
	if bS != 0 {
		goto dG
	}
	d2 = 17035102
	jU = m.G0
	I = jU - 32
	m.G0 = I
	jV = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if jV != 40 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d2
	jW = Fn4663(m, l4, l5, 16856490, I)
	a = m.M
dI:
	m.G0 = I + 32
	goto a
u:
	bR = bQ
	goto X
ds:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	if dY < 1 {
		bQ = dX
		goto u
	}
	bP = bN + 16
	dZ = dY
dJ:
	jP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if jP == dV {
		goto dK
	}
	d0 = dZ + -1
	if d0 == 0 {
		bQ = dX
		goto u
	}
	bP = bP + 4
	dZ = d0
	goto dJ
dL:
	bQ = 0
	goto u
du:
	dW = *(*int32)(unsafe.Add(a, uint32(bO+128)))
	if dW != 0 {
		bO = dW
		goto dt
	}
	goto dL
dK:
	bR = 1
	goto X
dF:
	if bM&255 == 115 {
		goto dM
	}
	aM = 16784402
dN:
	j0 = m.G0
	J = j0 - 32
	m.G0 = J
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if j1 != 40 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	j2 = Fn4663(m, l4, l5, 16856490, J)
	a = m.M
dP:
	m.G0 = J + 32
	goto a
dG:
	d4 = bS + 16
	if d4 != 0 {
		goto dQ
	}
	d5 = 17063712
dR:
	f = bS
	k = d5
	goto dy
dH:
	if l0 != 20198636 {
		goto dS
	}
	d3 = 16920033
dT:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d2
	jZ = Fn4663(m, l4, l5, 16847997, I+16)
	a = m.M
	goto dI
dS:
	jX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX+12)))
	d3 = jY
	goto dT
dQ:
	d5 = d4
	goto dR
dM:
	aM = 16859831
	goto dN
dO:
	if l0 != 20198636 {
		goto dU
	}
	d6 = 16920033
dV:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = d6
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aM
	j5 = Fn4663(m, l4, l5, 16847997, J+16)
	a = m.M
	goto dP
dU:
	j3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+12)))
	d6 = j4
	goto dV
v:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		c = as
		goto b
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		c = as
		goto b
	}
	Fn2144(m, f)
	a = m.M
	c = as
	goto b
dz:
	if k&3 == 0 {
		ad = k
		goto e
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if kl != 0 {
		goto dW
	}
	ex = k - k
dX:
	if ex == ap {
		goto dY
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	if ez != 0 {
		goto Z
	}
	Fn2144(m, f)
	a = m.M
Z:
	eA = 16841270
	kq = m.G0
	L = kq - 32
	m.G0 = L
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if kr != 40 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eA
	ks = Fn4663(m, l4, l5, 16856490, L)
	a = m.M
d0:
	m.G0 = L + 32
	goto a
dA:
	aq = ap + 1
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if ed != 0 {
		goto d1
	}
	if aq < 0 {
		goto d2
	}
	bU = Fn2362(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto d3
	}
d2:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto aa
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		goto aa
	}
	Fn2144(m, f)
	a = m.M
aa:
	ke = *(*int32)(unsafe.Add(a, _consts[1]))
	kf = Fn1132(m, ke)
	a = m.M
	goto a
dB:
	if l0 != 20198636 {
		goto d4
	}
	ec = 16920033
d5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eb
	kd = Fn4663(m, l4, l5, 16847997, K+16)
	a = m.M
	goto dC
d4:
	kb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+12)))
	ec = kc
	goto d5
ab:
	if aq == 0 {
		goto d6
	}
	base.MemoryCopy(m, em, k, aq)
d6:
	*(*int32)(unsafe.Add(a, uint32(aN))) = ap
	as = o + 3
	goto v
d3:
	ei = 4
	ej = l6 + ei
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek + 1
	kk = *(*int32)(unsafe.Add(a, uint32(l6)))
	el = kk + ek<<3
	*(*int32)(unsafe.Add(a, uint32(el))) = G
	*(*int32)(unsafe.Add(a, uint32(el+ei))) = 1783
	em = bU
	goto ab
d1:
	kg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aq <= kg {
		em = ed
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		goto ac
	}
	Fn2144(m, f)
	a = m.M
ac:
	kh = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kh + -1
	ki = *(*int32)(unsafe.Add(a, _consts[20]))
	kj = Fn4103(m, ki, 17034142, b+128)
	a = m.M
	goto a
dY:
	aR = ap + 1
	if -1 < aR {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
d8:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto ad
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto ad
	}
	Fn2144(m, f)
	a = m.M
ad:
	kw = *(*int32)(unsafe.Add(a, _consts[1]))
	kx = Fn1132(m, kw)
	a = m.M
	goto a
f:
	ex = ar - k
	goto dX
e:
	eo = ad + -5
	ep = ad + -4
d9:
	eq = 4
	er = eo + eq
	bW = ep + eq
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	et = -2139062144
	if (16843008-es|es)&et == et {
		eo = er
		ep = bW
		goto d9
	}
	eu = er
	bX = bW
ea:
	ev = 1
	ew = eu + ev
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if kp != 0 {
		eu = ew
		bX = bX + ev
		goto ea
	}
	ar = ew
	goto f
dW:
	aO = k + 1
	if aO&3 == 0 {
		ad = aO
		goto e
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if km == 0 {
		ar = aO
		goto f
	}
	aP = k + 2
	if aP&3 == 0 {
		ad = aP
		goto e
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if kn == 0 {
		ar = aP
		goto f
	}
	en = 3
	aQ = k + en
	if aQ&en == 0 {
		ad = aQ
		goto e
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ko == 0 {
		ar = aQ
		goto f
	}
	bV = k + 4
	if bV&3 != 0 {
		ar = bV
		goto f
	}
	ad = bV
	goto e
dZ:
	if l0 != 20198636 {
		goto eb
	}
	eB = 16920033
ec:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = eB
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = eA
	kv = Fn4663(m, l4, l5, 16847997, L+16)
	a = m.M
	goto d0
eb:
	kt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt+12)))
	eB = ku
	goto ec
ed:
	eE = 4
	eF = l6 + eE
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG + 1
	ky = *(*int32)(unsafe.Add(a, uint32(l6)))
	eH = ky + eG<<3
	*(*int32)(unsafe.Add(a, uint32(eH))) = G
	*(*int32)(unsafe.Add(a, uint32(eH+eE))) = 1783
	if aR == 0 {
		as = bT
		goto v
	}
	base.MemoryCopy(m, bY, k, aR)
	as = bT
	goto v
d7:
	bY = Fn2362(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		goto ed
	}
	goto d8
bS:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aS + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if l0 != 20198636 {
		goto ae
	}
	if aj != 122 {
		goto ae
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = e1
	*(*int32)(unsafe.Add(a, uint32(e))) = e1
af:
	c = o + 2
	goto b
bT:
	if l0 != 20198636 {
		goto ag
	}
	if aj != 122 {
		goto ag
	}
	bZ = 0
	if e != 0 {
		goto ee
	}
	kA = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, kA, 16913812)
	a = m.M
w:
	eX = 4
	eY = l6 + eX
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ + 1
	kS = *(*int32)(unsafe.Add(a, uint32(l6)))
	e0 = kS + eZ<<3
	*(*int32)(unsafe.Add(a, uint32(e0))) = e
	*(*int32)(unsafe.Add(a, uint32(e0+eX))) = 1782
	c = o + 2
	goto b
ag:
	kB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB+87))))
	if kC&16 == 0 {
		goto ef
	}
	eN = Fn3114(m, l0, b+144)
	a = m.M
	if eN != 0 {
		goto eg
	}
	eO = 17027663
	kD = m.G0
	N = kD - 32
	m.G0 = N
	kE = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if kE != 40 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	kF = Fn4663(m, l4, l5, 16856490, N)
	a = m.M
ei:
	m.G0 = N + 32
	goto a
ee:
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 1
	eK = e + 8
	*(*int32)(unsafe.Add(a, uint32(eK))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bZ
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eL
	*(*int64)(unsafe.Add(a, uint32(e+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = eL
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = eM
	*(*int32)(unsafe.Add(a, uint32(e+32))) = eM
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0 & eK
	goto w
eg:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if e != 0 {
		goto ej
	}
	kR = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, kR, 16913812)
	a = m.M
ek:
	goto w
ef:
	eQ = 0
	kJ = Fn516(m, l0, e, eQ)
	a = m.M
	if kJ == eQ {
		goto w
	}
	eR = 16800679
	kK = m.G0
	O = kK - 32
	m.G0 = O
	kL = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if kL != 40 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	kM = Fn4663(m, l4, l5, 16856490, O)
	a = m.M
em:
	m.G0 = O + 32
	goto a
eh:
	if l0 != 20198636 {
		goto en
	}
	eP = 16920033
eo:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = eP
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eO
	kI = Fn4663(m, l4, l5, 16847997, N+16)
	a = m.M
	goto ei
en:
	kG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+12)))
	eP = kH
	goto eo
el:
	if l0 != 20198636 {
		goto ep
	}
	eS = 16920033
eq:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = eR
	kP = Fn4663(m, l4, l5, 16847997, O+16)
	a = m.M
	goto em
ep:
	kN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+12)))
	eS = kO
	goto eq
ej:
	if l0 == 0 {
		goto ah
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eT + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 1
	eU = e + 8
	*(*int32)(unsafe.Add(a, uint32(eU))) = kQ
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l0
	eV = 1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eV
	*(*int64)(unsafe.Add(a, uint32(e+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = eV
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = eW
	*(*int32)(unsafe.Add(a, uint32(e+32))) = eW
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0 & eU
	goto ek
ae:
	kT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT+87))))
	if kU&16 == 0 {
		goto er
	}
	e2 = Fn3114(m, l0, b+144)
	a = m.M
	if e2 != 0 {
		goto es
	}
	e3 = 17027663
	kV = m.G0
	P = kV - 32
	m.G0 = P
	kW = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if kW != 40 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = e3
	kX = Fn4663(m, l4, l5, 16856490, P)
	a = m.M
eu:
	m.G0 = P + 32
	goto a
es:
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	ld = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ld
	goto af
er:
	b1 = b + 144
	b2 = 0
	k1 = m.G0
	ae = k1 - 48
	m.G0 = ae
	k2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(k2+80)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if e5 == b2 {
		goto ai
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	if k3 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = 16800589
	aT = -1
aj:
	m.G0 = ae + 48
	if aT < 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = aT
	goto af
et:
	if l0 != 20198636 {
		goto ew
	}
	e4 = 16920033
ex:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = e3
	k0 = Fn4663(m, l4, l5, 16847997, P+16)
	a = m.M
	goto eu
ew:
	kY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+12)))
	e4 = kZ
	goto ex
ev:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k7 = m.G0
	Q = k7 - 32
	m.G0 = Q
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if k8 != 40 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	k9 = Fn4663(m, l4, l5, 16856490, Q)
	a = m.M
ez:
	m.G0 = Q + 32
	goto a
ai:
	e6 = 0
	k4 = Fn516(m, l0, ae+4, e6)
	a = m.M
	if k4 != e6 {
		*(*int32)(unsafe.Add(a, uint32(b1))) = 16800679
		aT = -1
		goto aj
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn515(m, ae+4)
	a = m.M
	aT = k6
	goto aj
ey:
	if l0 != 20198636 {
		goto eA
	}
	e7 = 16920033
eB:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e7
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = b3
	lc = Fn4663(m, l4, l5, 16847997, Q+16)
	a = m.M
	goto ez
eA:
	la = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lb = *(*int32)(unsafe.Add(a, uint32(la+12)))
	e7 = lb
	goto eB
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	c = d
	goto b
bV:
	if aj == 122 {
		goto eC
	}
	aX = 16859831
eD:
	lt = m.G0
	S = lt - 32
	m.G0 = S
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if lu != 40 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	lv = Fn4663(m, l4, l5, 16856490, S)
	a = m.M
eF:
	m.G0 = S + 32
	goto a
bW:
	if n&3 == 0 {
		af = n
		goto g
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if lm != 0 {
		goto eG
	}
	fk = n - n
eH:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fk == lr {
		fm = n
		goto J
	}
	ls = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, ls, 16867040)
	a = m.M
	goto a
bX:
	if l0 != 20198636 {
		goto eI
	}
	e9 = 16920033
eJ:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e9
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = e8
	ll = Fn4663(m, l4, l5, 16847997, R+16)
	a = m.M
	goto bY
eI:
	lj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj+12)))
	e9 = lk
	goto eJ
h:
	fk = at - n
	goto eH
g:
	fb = af + -5
	fc = af + -4
eK:
	fd = 4
	fe = fb + fd
	b5 = fc + fd
	ff = *(*int32)(unsafe.Add(a, uint32(b5)))
	fg = -2139062144
	if (16843008-ff|ff)&fg == fg {
		fb = fe
		fc = b5
		goto eK
	}
	fh = fe
	b6 = b5
eL:
	fi = 1
	fj = fh + fi
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if lq != 0 {
		fh = fj
		b6 = b6 + fi
		goto eL
	}
	at = fj
	goto h
eG:
	aU = n + 1
	if aU&3 == 0 {
		af = aU
		goto g
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ln == 0 {
		at = aU
		goto h
	}
	aV = n + 2
	if aV&3 == 0 {
		af = aV
		goto g
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if lo == 0 {
		at = aV
		goto h
	}
	fa = 3
	aW = n + fa
	if aW&fa == 0 {
		af = aW
		goto g
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if lp == 0 {
		at = aW
		goto h
	}
	b4 = n + 4
	if b4&3 != 0 {
		at = b4
		goto h
	}
	af = b4
	goto g
eC:
	aX = 16919277
	goto eD
eE:
	if l0 != 20198636 {
		goto eM
	}
	fl = 16920033
eN:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = fl
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aX
	ly = Fn4663(m, l4, l5, 16847997, S+16)
	a = m.M
	goto eF
eM:
	lw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw+12)))
	fl = lx
	goto eN
bP:
	fG = 4
	fH = l6 + fG
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI + 1
	l8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	fJ = l8 + fI<<3
	*(*int32)(unsafe.Add(a, uint32(fJ))) = au
	*(*int32)(unsafe.Add(a, uint32(fJ+fG))) = 1782
	c = o + 2
	goto b
bO:
	b7 = b + 144
	b8 = 0
	lH = m.G0
	ag = lH - 48
	m.G0 = ag
	lI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(lI+80)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if fr == b8 {
		goto ak
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	if lJ == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = 16800589
	av = -1
al:
	m.G0 = ag + 48
	if -1 < av {
		goto eO
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	lN = m.G0
	U = lN - 32
	m.G0 = U
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if lO != 40 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	lP = Fn4663(m, l4, l5, 16856490, U)
	a = m.M
eQ:
	m.G0 = U + 32
	goto a
bQ:
	if l0 != 20198636 {
		goto eR
	}
	fq = 16920033
eS:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = fq
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = fp
	lG = Fn4663(m, l4, l5, 16847997, T+16)
	a = m.M
	goto bR
eR:
	lE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE+12)))
	fq = lF
	goto eS
eO:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if lT != 35 {
		goto eT
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fu + 4
	lU = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = av
	c = o + 2
	goto b
ak:
	fs = 0
	lK = Fn516(m, l0, ag+4, fs)
	a = m.M
	if lK != fs {
		*(*int32)(unsafe.Add(a, uint32(b7))) = 16800679
		av = -1
		goto al
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn515(m, ag+4)
	a = m.M
	av = lM
	goto al
eP:
	if l0 != 20198636 {
		goto eU
	}
	ft = 16920033
eV:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = ft
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = b9
	lS = Fn4663(m, l4, l5, 16847997, U+16)
	a = m.M
	goto eQ
eU:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ+12)))
	ft = lR
	goto eV
eT:
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	if q&3 == 0 {
		ah = q
		goto i
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if lV != 0 {
		goto eW
	}
	fF = q - q
eX:
	if fF == av {
		c = d
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, l7, 16912549)
	a = m.M
	goto a
j:
	fF = aw - q
	goto eX
i:
	fw = ah + -5
	fx = ah + -4
eY:
	fy = 4
	fz = fw + fy
	cb = fx + fy
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	fB = -2139062144
	if (16843008-fA|fA)&fB == fB {
		fw = fz
		fx = cb
		goto eY
	}
	fC = fz
	cc = cb
eZ:
	fD = 1
	fE = fC + fD
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if lZ != 0 {
		fC = fE
		cc = cc + fD
		goto eZ
	}
	aw = fE
	goto j
eW:
	aY = q + 1
	if aY&3 == 0 {
		ah = aY
		goto i
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if lW == 0 {
		aw = aY
		goto j
	}
	aZ = q + 2
	if aZ&3 == 0 {
		ah = aZ
		goto i
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if lX == 0 {
		aw = aZ
		goto j
	}
	fv = 3
	a0 = q + fv
	if a0&fv == 0 {
		ah = a0
		goto i
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if lY == 0 {
		aw = a0
		goto j
	}
	ca = q + 4
	if ca&3 != 0 {
		aw = ca
		goto j
	}
	ah = ca
	goto i
bK:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if fR == 1 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 16902898
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16867139
	mi = m.G0
	a1 = mi - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = b + 112
	if 2147483646 < uint32(l5) {
		goto e1
	}
	mj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	mk = Fn12661(m, l4, l5, 16940320, mj)
	a = m.M
	if l5 == 0 {
		goto e2
	}
e1:
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(ml)
e2:
	m.G0 = a1 + 16
	goto a
bL:
	if l0 != 20198636 {
		goto e3
	}
	fQ = 16920033
e4:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = fQ
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = fP
	mh = Fn4663(m, l4, l5, 16847997, V+16)
	a = m.M
	goto bM
e3:
	mf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf+12)))
	fQ = mg
	goto e4
e0:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cd&32 == 0 {
		goto e5
	}
	if cd&64 != 0 {
		goto e6
	}
	fS = 28
e7:
	a2 = l0 + fS
e8:
	ce = *(*int32)(unsafe.Add(a, uint32(fN)))
	switch int32(uint32(cd)>>2)&7 + -1 {
	case 0:
		goto e9
	case 1:
		goto fa
	default:
	}
	mp = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mp
	c = d
	goto b
e5:
	mm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a2 = mm
	goto e8
e6:
	fS = 20
	goto e7
fa:
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mo
	c = d
	goto b
e9:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mn
	c = d
	goto b
am:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*uint8)(unsafe.Add(a, uint32(mq))) = uint8(mI)
	c = d
	goto b
bH:
	f5 = l0 + 16
	goto am
bG:
	if a3 == 20152128 {
		goto fb
	}
	fW = 20152128
	cf = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if cf != 0 {
		goto fc
	}
	cg = a3
fd:
	if cg != fW {
		goto fe
	}
	cj = 1
an:
	if cj == 0 {
		goto ff
	}
fb:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f2 == 1 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 16798910
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 17002421
	mx = m.G0
	a5 = mx - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = b + 80
	if 2147483646 < uint32(l5) {
		goto fh
	}
	my = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	mz = Fn12661(m, l4, l5, 16940320, my)
	a = m.M
	if l5 == 0 {
		goto fi
	}
fh:
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l5+-1))) = uint8(mA)
fi:
	m.G0 = a5 + 16
	goto a
ff:
	f3 = 17002421
	mC = m.G0
	W = mC - 32
	m.G0 = W
	mD = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if mD != 40 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = f3
	mE = Fn4663(m, l4, l5, 16856490, W)
	a = m.M
fk:
	m.G0 = W + 32
	goto a
x:
	cj = ci
	goto an
fc:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if fZ < 1 {
		ci = fY
		goto x
	}
	ch = cf + 16
	f0 = fZ
fl:
	mw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if mw == fW {
		goto fm
	}
	f1 = f0 + -1
	if f1 == 0 {
		ci = fY
		goto x
	}
	ch = ch + 4
	f0 = f1
	goto fl
fn:
	ci = 0
	goto x
fe:
	fX = *(*int32)(unsafe.Add(a, uint32(cg+128)))
	if fX != 0 {
		cg = fX
		goto fd
	}
	goto fn
fm:
	cj = 1
	goto an
fg:
	mB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f5 = mB
	goto am
fj:
	if l0 != 20198636 {
		goto fo
	}
	f4 = 16920033
fp:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = f4
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f3
	mH = Fn4663(m, l4, l5, 16847997, W+16)
	a = m.M
	goto fk
fo:
	mF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF+12)))
	f4 = mG
	goto fp
bE:
	ai = Fn974(m, l0)
	a = m.M
	if ai == 0 {
		goto fq
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(ai+16)))
	n9 = *(*float64)(unsafe.Add(a, uint32(ai+8)))
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		goto ao
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		goto ao
	}
	Fn2144(m, ai)
	a = m.M
ao:
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = n8
	*(*float64)(unsafe.Add(a, uint32(u))) = n9
	goto m
fq:
	mK = Fn4117(m)
	a = m.M
	if mK != 0 {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(u))) = -4616189618054758400
		goto m
	}
	oa = Fn1341(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(u))) = oa
	goto m
bw:
	gu = Fn1665(m, l0, mT, 8, 23)
	a = m.M
	if gu < 0 {
		goto a
	}
	if uint32(gu) < 9 {
		c = d
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn3052(m, 16929885)
	a = m.M
	if ax != 0 {
		goto fr
	}
	gC = -1
fs:
	if gC < 0 {
		goto a
	}
	c = d
	goto b
bu:
	mV = *(*int32)(unsafe.Add(a, uint32(gq+132)))
	gr = base.B2i32(mV != 0)
	goto bv
bx:
	if l0 != 20198636 {
		goto ft
	}
	gt = 16920033
fu:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = gs
	m1 = Fn4663(m, l4, l5, 16847997, X+16)
	a = m.M
	goto by
ft:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ+12)))
	gt = m0
	goto fu
fr:
	ck = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if gv != 0 {
		goto fv
	}
	gw = m2
fw:
	gx = 0
	a6 = Fn3416(m, ax, gw, 1, gx, gx)
	a = m.M
	if a6 != 0 {
		goto fx
	}
	a7 = -1
y:
	gA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gA {
		goto ap
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB
	if gB != 0 {
		goto ap
	}
	Fn2144(m, ax)
	a = m.M
ap:
	gC = a7
	goto fs
fx:
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gy {
		a7 = ck
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gz
	if gz != 0 {
		a7 = ck
		goto y
	}
	Fn2144(m, a6)
	a = m.M
	a7 = ck
	goto y
fv:
	gw = gv
	goto fw
br:
	m5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5+84)))
	gE = m6 & 16777216
	if gE != 0 {
		Y = l0
		goto aq
	}
	gF = Fn507(m, l0)
	a = m.M
	if gF != 0 {
		Y = gF
		goto aq
	}
	bp = -1
	goto I
aq:
	gG = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if 15 < uint32(gG) {
		goto fy
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_s(m7 * (1 - gG&3))
	gI = 0
fz:
	if gE != 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gJ {
		goto z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gK
	if gK != 0 {
		goto z
	}
	Fn2144(m, Y)
	a = m.M
z:
	n7 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if gI != 0 {
		goto fA
	}
	h5 = n7
fB:
	bp = h5
	goto I
fy:
	gH = 8
	cl = 1
	m8 = Fn1664(m, Y, ay+gH, gH, cl, cl, cl)
	a = m.M
	gI = int32(uint32(m8) >> 31)
	goto fz
fA:
	h5 = -1
	goto fB
bo:
	gU = Fn1665(m, l0, nb, 4, 23)
	a = m.M
	if gU < 0 {
		goto a
	}
	if uint32(gU) < 5 {
		c = d
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, _consts[2]))
	az = Fn3052(m, 16929885)
	a = m.M
	if az != 0 {
		goto fC
	}
	g2 = -1
fD:
	if g2 < 0 {
		goto a
	}
	c = d
	goto b
bm:
	nd = *(*int32)(unsafe.Add(a, uint32(gQ+132)))
	gR = base.B2i32(nd != 0)
	goto bn
bp:
	if l0 != 20198636 {
		goto fE
	}
	gT = 16920033
fF:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = gT
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = gS
	nj = Fn4663(m, l4, l5, 16847997, Z+16)
	a = m.M
	goto bq
fE:
	nh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh+12)))
	gT = ni
	goto fF
fC:
	cm = 0
	nk = *(*int32)(unsafe.Add(a, _consts[13]))
	if gV != 0 {
		goto fG
	}
	gW = nk
fH:
	gX = 0
	a8 = Fn3416(m, az, gW, 1, gX, gX)
	a = m.M
	if a8 != 0 {
		goto fI
	}
	a9 = -1
A:
	g0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g0 {
		goto ar
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g1
	if g1 != 0 {
		goto ar
	}
	Fn2144(m, az)
	a = m.M
ar:
	g2 = a9
	goto fD
fI:
	gY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gY {
		a9 = cm
		goto A
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gZ
	if gZ != 0 {
		a9 = cm
		goto A
	}
	Fn2144(m, a8)
	a = m.M
	a9 = cm
	goto A
fG:
	gW = gV
	goto fH
bf:
	ns = *(*int32)(unsafe.Add(a, uint32(t+4)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+87))))
	if nt&1 == 0 {
		nu = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, nu, 16951298)
		a = m.M
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(bb)) {
		nv = *(*int32)(unsafe.Add(a, uint32(t+12)))
		bd = nv * (1 - bb&3)
		goto G
	}
	g9 = 3
	ha = int32(uint32(bb) >> (uint(g9) % 32))
	hb = bb & g9
	hc = ha<<2 + t
	nw = *(*int32)(unsafe.Add(a, uint32(hc+8)))
	cn = nw
	co = hc + 4
	hd = ha + -1
fJ:
	if 3 < uint32(cn) {
		goto B
	}
	nx = *(*int32)(unsafe.Add(a, uint32(co)))
	bc = nx | cn<<30
	he = hd + -1
	if 0 < he {
		cn = bc
		co = co + -4
		hd = he
		goto fJ
	}
	if bc < 0 {
		goto fK
	}
	bd = bc * (1 - hb)
	goto G
B:
	ny = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ny, 16803312)
	a = m.M
	goto F
fK:
	if uint32(hb) < 2 {
		goto B
	}
	hf = -2147483648
	if bc == hf {
		hg = hf
		goto bg
	}
	goto B
bc:
	cp = 0
	nC = *(*int32)(unsafe.Add(a, _consts[13]))
	if hq != 0 {
		goto fL
	}
	hr = nC
fM:
	hs = 0
	be = Fn3416(m, aA, hr, 1, hs, hs)
	a = m.M
	if be != 0 {
		goto fN
	}
	bf = -1
C:
	hv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hv {
		goto as
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hw
	if hw != 0 {
		goto as
	}
	Fn2144(m, aA)
	a = m.M
as:
	hx = bf
	goto bd
fN:
	ht = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ht {
		bf = cp
		goto C
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hu
	if hu != 0 {
		bf = cp
		goto C
	}
	Fn2144(m, be)
	a = m.M
	bf = cp
	goto C
fL:
	hr = hq
	goto fM
a7:
	cq = 0
	nK = *(*int32)(unsafe.Add(a, _consts[13]))
	if hF != 0 {
		goto fO
	}
	hG = nK
fP:
	hH = 0
	bh = Fn3416(m, aB, hG, 1, hH, hH)
	a = m.M
	if bh != 0 {
		goto fQ
	}
	bi = -1
D:
	hK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hK {
		goto at
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hL
	if hL != 0 {
		goto at
	}
	Fn2144(m, aB)
	a = m.M
at:
	hM = bi
	goto a8
fQ:
	hI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hI {
		bi = cq
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hJ
	if hJ != 0 {
		bi = cq
		goto D
	}
	Fn2144(m, bh)
	a = m.M
	bi = cq
	goto D
fO:
	hG = hF
	goto fP
a4:
	if !(-32769 < bk) {
		nR = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, nR, 16891032)
		a = m.M
		goto a
	}
	if bk < 32768 {
		goto a6
	}
	nS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, nS, 16890842)
	a = m.M
	goto a
a1:
	cr = 0
	nU = *(*int32)(unsafe.Add(a, _consts[13]))
	if hT != 0 {
		goto fR
	}
	hU = nU
fS:
	hV = 0
	bl = Fn3416(m, aC, hU, 1, hV, hV)
	a = m.M
	if bl != 0 {
		goto fT
	}
	bm = -1
E:
	hY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hY {
		goto au
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hZ
	if hZ != 0 {
		goto au
	}
	Fn2144(m, aC)
	a = m.M
au:
	h0 = bm
	goto a2
fT:
	hW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hW {
		bm = cr
		goto E
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hX
	if hX != 0 {
		bm = cr
		goto E
	}
	Fn2144(m, bl)
	a = m.M
	bm = cr
	goto E
fR:
	hU = hT
	goto fS
fU:
	if uint32(bo) < 256 {
		goto aX
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, n2, 16890887)
	a = m.M
	goto a
l:
	n1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, n1, 16891074)
	a = m.M
	goto a
aZ:
	if -1 < bo {
		goto fU
	}
	goto l
	goto l
}
func Fn4480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var kh, ki, b, am, kj, g, kk, kl, km, kn, ko, kp, kq, kr, ft, ks int32
	var kt, ku, kv, fu, kw, kx, fv, ky, kz, kA, fw, kB, kC, fx, kD, kE int32
	var fy, kF, kG, fz, kH, kI, fA, kJ, kK, fB, kL, kM, fC, kN, kO, fD int32
	var kP, kQ, kR, fE, kS, kT, kU, fF, kV, kW, kX, fG, kY, kZ, k0, fH int32
	var k1, k2, k3, fI, k4, fJ, k5, k6, fK, c4, bC, c5, c6, c7, bD, fL int32
	var aO, aP, k7, k8, fM, k9, fN, la, fO, fP, fQ, fR, fS, fT, fU, lb int32
	var lc, ld, le, fV, fW, fX, fY, fZ, f0, bE, lf, an, lg, lh, li, f1 int32
	var c8, lj, lk, ll, lm, f2, f3, f4, f5, ln, lo, lp, P, lq, f6, c9 int32
	var h, e, bF, lr, ls, lt, lu, f7, lv, bG, lw, f8, da, bH, lx, f9 int32
	var ly, ga, lz, gb, gc, lA, ao, lB, lC, lD, lE, lF, gd, lG, ge, db int32
	var lH, lI, ag, dc, bI, dd, de, df, bJ, gf, aQ, aR, dg, bK, dh, di int32
	var dj, bL, gg, aS, aT, dk, bM, dl, dm, dn, bN, gh, aU, aV, ap, lJ int32
	var lK, i, lL, lM, lN, lO, lP, lQ, lR, lS, gi, gj, lT, lU, lV, do int32
	var lW, lX, bO, c, lY, bP, lZ, l3, l4, l5, l6, gk, l7, l8, l9, bQ int32
	var I, ma, bR, l, bS, dp, gl, aq, mb, gm, gn, mc, md, me, mf, mg int32
	var mh, mi, mj, mk, ml, mm, mn, gp, n, bT, dq, gq, ar, mo, gr, gs int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, dr, mz, mA, ds, mB, mC int32
	var dt, mD, bU, mE, mF, mG, mH, mI, gt, mJ, mK, mL, bV, as, mM, gu int32
	var o, bW, du, gv, at, mN, gw, gx, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, dv, mY, mZ, dw, m0, m1, dx, m2, bX, m3, m4, m5, m6, m7 int32
	var gy, m8, m9, na, bY, au, nb, gz, p, bZ, dy, gA, av, nc, gB, gC int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, b0, J, nn, b1, no, np int32
	var nq, nr, ns, gD, nt, nu, nv, b2, aw, nw, gE, q, b3, dz, gF, ax int32
	var nx, gG, gH, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, b4, K, nI int32
	var b5, nJ, nK, nL, nM, nN, gI, nO, nP, nQ, b6, ay, nR, gJ, r, b7 int32
	var dA, gK, az, nS, gL, gM, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int32
	var gN, n3, gO, n4, gP, gQ, n5, gR, n6, gS, n7, b8, d, n8, b9, n9 int32
	var oa, ob, oc, od, gT, oe, of, og, ca, L, oh, cb, s, cc, dB, gU int32
	var aA, oi, gV, gW, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int32
	var gX, t, cd, dC, gY, aB, ov, gZ, g0, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, dD, ce, cf, cg, oG, oH, dE, g1, dF, g2, oI, ch, F int32
	var oJ, ci, oK, oL, oM, oN, oO, g3, oP, oQ, oR, cj, aC, oS, ck, u int32
	var cl, dG, g4, aD, oT, g5, g6, oU, oV, oW, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, g7, g8, g9, o6, o7, o8, aW, o9, pa, dH, dI, cm, dJ int32
	var dK, dL, cn, ha, aX, aY, hb, pb, hc, pc, pd, pe, pf, pg, hd, aj int32
	var he, ph, pi, pj, pk, hf, pl, pm, hg, dM, dN, pn, hh, po, pp, pq int32
	var hi, hj, hk, dO, hl, dP, hm, pr, hn, ho, ps, dQ, pt, hp, dR, hq int32
	var pu, pv, hr, pw, px, dS, dT, dU, co, hs, ht, hu, hv, hw, py, hx int32
	var hy, pz, dV, pA, pB, pC, hz, pD, pE, dW, v, j, pF, cp, hA, cq int32
	var dX, pG, pH, dY, hB, dZ, d0, pI, hC, pJ, hD, aZ, cr, pK, aE, pL int32
	var pM, k, pN, pO, pP, pQ, pR, pS, pT, pU, hE, d1, a0, pV, cs, hF int32
	var pW, ak, pX, hG, d2, hH, ct, hI, d3, pY, a1, pZ, hJ, p0, d4, p1 int32
	var a2, d5, d6, hK, d7, cu, d8, hL, a3, hM, cv, d9, p2, a4, p3, hN int32
	var p4, ea, p5, a5, eb, hO, hP, hQ, hR, ec, hS, H, N, a6, p6, p7 int32
	var Q, hT, hU, ed, p8, p9, hV, hW, qa, hX, hY, cw, hZ, qb, h0, qc int32
	var qd, qe, qf, ee, h1, qg, ef, h2, h3, eg, cx, eh, ei, ej, cy, h4 int32
	var a7, a8, h5, h6, h7, ek, h8, h9, cz, ia, ib, el, em, en, R, w int32
	var a9, ic, qh, eo, id, ie, ep, cA, ig, eq, er, es, cB, ih, ba, bb int32
	var ii, et, ij, ik, eu, cC, il, ev, ew, ex, cD, im, bc, bd, in, ey int32
	var io, ez, be, bf, ip, eA, eB, eC, S, x, bg, iq, qi, eD, ir, is int32
	var eE, cE, it, eF, eG, eH, cF, iu, bh, bi, iv, eI, iw, ix, eJ, cG int32
	var iy, eK, eL, eM, cH, iz, bj, bk, iA, eN, iB, eO, bl, bm, iC, ah int32
	var G, iD, aF, iE, qj, eP, iF, iG, eQ, cI, iH, eR, eS, eT, cJ, iI int32
	var bn, bo, iJ, eU, iK, iL, eV, cK, iM, eW, eX, eY, cL, iN, bp, bq int32
	var iO, iP, iQ, iR, iS, eZ, e0, iT, cM, iU, cN, cO, iV, qk, e1, T int32
	var y, br, iW, ql, e2, iX, iY, e3, cP, iZ, e4, e5, e6, cQ, i0, bs int32
	var bt, i1, e7, i2, i3, e8, cR, i4, e9, fa, fb, cS, i5, bu, bv, i6 int32
	var fc, i7, fd, cT, cU, i8, cV, i9, aG, qm, ja, fe, jb, qn, qo, qp int32
	var qq, jc, qr, jd, qs, qt, qu, qv, qw, je, ff, jf, qx, qy, jg, qz int32
	var qA, cW, fg, aH, aI, cX, cY, cZ, aJ, aK, aL, aM, aN, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, fh, ju, fi, jv, qB, jw int32
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var qC, qD, qE, jN, z, A, B, C, D, E, jO, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, O, fj, jP, qF, jQ, fk, jR, qG, jS, bw int32
	var c0, fl, f, c1, fm, fn, fo, fp, qH, jT, fq, jU, qI, qJ, jV, qK int32
	var qL, bx, qM, qN, af, jW, jX, fr, qO, qP, jY, jZ, qQ, j0, j1, c2 int32
	var j2, qR, j3, j4, c3, j5, qS, qT, qU, ai, al, by, bz, bA, bB, fs int32
	var j6, qV, qW, j7, qX, qY, qZ, q0, q1, q2, q3, j8, q4, q5, j9, q6 int64
	var ka, q7, q8, kb, q9, kc, ra, rb, kd, rc, rd, ke, kf, re, rf, rg int64
	var kg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lF, lH, lV, lX, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mq, mr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ms, mt, mu, mv, mw, mx, my, mA, mC, mP, mQ, mR, mS, mT, mU, mV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mW, mX, mZ, m1, ne, nf, ng, nh, ni, nj, nk, nl, nm, nz, nA, nB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nC, nD, nE, nF, nG, nH, nU, nV, nW, nX, nY, nZ, n0, n1, n2, ok
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ol, om, on, oo, op, oq, or, os, ot, ox, oy, oz, oA, oB, oC, oD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = oE, oF, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, pf
	kh = 0
	ki = m.G0
	b = ki - 112
	m.G0 = b
	am = b + 64
	kj = m.G0
	g = kj - 80
	m.G0 = g
	kk = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if kk == kh {
		goto bg
	}
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = j6
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = j6
bh:
	ko = *(*int32)(unsafe.Add(a, _consts[25]))
	if ko == 0 {
		goto bi
	}
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = j7
	*(*int64)(unsafe.Add(a, uint32(am))) = j7
J:
	m.G0 = g + 80
	ft = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ft == 0 {
		goto bj
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ku
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(l0))) = ft
	fs = b
aw:
	m.G0 = fs + 112
	return
bg:
	kl = 0
	km = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(km)
	Fn4754(m, g+64, 20243040)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if kn == kl {
		goto bh
	}
	qV = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(am))) = qW
	goto J
bi:
	Fn4690(m, g+24, l1)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if kp == 0 {
		Fn4717(m, am, g+24, 0)
		a = m.M
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = kr
	Fn4717(m, am, g+24, g+8)
	a = m.M
	goto J
bj:
	kv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if kv != 1 {
		goto ax
	}
	fu = l1 + 4
	kw = *(*int32)(unsafe.Add(a, uint32(fu)))
	if kw != -1 {
		goto bk
	}
	kx = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fu))) = kx
bk:
	fv = l1 + 8
	ky = *(*int32)(unsafe.Add(a, uint32(fv)))
	if ky != -1 {
		goto bl
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(fv))) = base.B2i32(kA == kz)
bl:
	fw = l1 + 124
	kB = *(*int32)(unsafe.Add(a, uint32(fw)))
	if kB != -1 {
		goto bm
	}
	kC = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(fw))) = kC
bm:
	fx = l1 + 132
	kD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if kD != -1 {
		goto bn
	}
	kE = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(fx))) = kE
bn:
	fy = l1 + 136
	kF = *(*int32)(unsafe.Add(a, uint32(fy)))
	if kF != -1 {
		goto bo
	}
	kG = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(fy))) = kG
bo:
	fz = l1 + 140
	kH = *(*int32)(unsafe.Add(a, uint32(fz)))
	if kH != -1 {
		goto bp
	}
	kI = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(fz))) = kI
bp:
	fA = l1 + 144
	kJ = *(*int32)(unsafe.Add(a, uint32(fA)))
	if kJ != -1 {
		goto bq
	}
	kK = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(fA))) = kK
bq:
	fB = l1 + 152
	kL = *(*int32)(unsafe.Add(a, uint32(fB)))
	if kL != -1 {
		goto br
	}
	kM = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(fB))) = kM
br:
	fC = l1 + 156
	kN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if kN != -1 {
		goto bs
	}
	kO = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(fC))) = kO
bs:
	fD = l1 + 212
	kP = *(*int32)(unsafe.Add(a, uint32(fD)))
	if kP != -1 {
		goto bt
	}
	kQ = 0
	kR = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(fD))) = base.B2i32(kR == kQ)
bt:
	fE = l1 + 168
	kS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if kS != -1 {
		goto bu
	}
	kT = 0
	kU = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(fE))) = base.B2i32(kU == kT)
bu:
	fF = l1 + 120
	kV = *(*int32)(unsafe.Add(a, uint32(fF)))
	if kV != -1 {
		goto bv
	}
	kW = 0
	kX = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(fF))) = base.B2i32(kX == kW)
bv:
	fG = l1 + 148
	kY = *(*int32)(unsafe.Add(a, uint32(fG)))
	if kY != -1 {
		goto bw
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(fG))) = base.B2i32(k0 == kZ)
bw:
	fH = l1 + 160
	k1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if k1 != -1 {
		goto ax
	}
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(fH))) = base.B2i32(k3 == k2)
ax:
	fI = l1 + 88
	k4 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if k4 != 0 {
		goto ay
	}
	fJ = l1 + 96
	k5 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if k5 != 1 {
		goto bx
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	fK = *(*int32)(unsafe.Add(a, uint32(k6)))
	c4 = *(*int32)(unsafe.Add(a, _consts[40]))
	bC = *(*int32)(unsafe.Add(a, uint32(fK)))
	if bC == 0 {
		aO = c4
		aP = bC
		goto K
	}
	if bC != c4 {
		aO = c4
		aP = bC
		goto K
	}
	c5 = fK + 4
	c6 = 17283284
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bD = *(*int32)(unsafe.Add(a, uint32(c5)))
	if bD == 0 {
		aO = c7
		aP = bD
		goto K
	}
	fL = 4
	if bD == c7 {
		c5 = c5 + fL
		c6 = c6 + fL
		goto by
	}
	aO = c7
	aP = bD
K:
	if base.B2i32(aO < aP)-base.B2i32(aP < aO) == 0 {
		goto ay
	}
bx:
	k7 = Fn4462(m, fI, fJ, 0)
	a = m.M
	if !(-1 < k7) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16956168
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		fs = b
		goto aw
	}
ay:
	k8 = 0
	qX = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qX
	qY = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qY
	qZ = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qZ
	q0 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q0
	fM = 1
	k9 = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if k9 != fM {
		goto az
	}
	fN = 0
	la = Fn4462(m, b+16, l1+96, fN)
	a = m.M
	if fN <= la {
		goto az
	}
	ai = l0
	al = b
	by = fM
	bz = k8
	bA = 16952822
	bB = 16920438
p:
	Fn4460(m, al+16)
	a = m.M
	Fn4460(m, al+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ai))) = by
	fs = al
	goto aw
az:
	fO = b + 48
	fP = b + 64
	fQ = b + 80
	*(*int64)(unsafe.Add(a, uint32(fQ))) = -4294967295
	fR = b + 88
	*(*int64)(unsafe.Add(a, uint32(fR))) = -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = 2
	fS = b + 96
	*(*int64)(unsafe.Add(a, uint32(fS))) = 4294967295
	fT = b + 68
	*(*int64)(unsafe.Add(a, uint32(fT))) = 1
	fU = b + 76
	*(*int32)(unsafe.Add(a, uint32(fU))) = 1
	q1 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = q1
	q2 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(fR))) = q2
	lb = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(fP))) = lb
	lc = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(fU))) = lc
	q3 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(fT))) = q3
	ld = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(fS))) = ld
	le = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = le
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = j8
	*(*int64)(unsafe.Add(a, uint32(fO))) = j8
	fV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if fV != 0 {
		c8 = fV
		goto aA
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if fW == -1 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = fW
bz:
	fX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if fX == -1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = fX
bA:
	fY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if fY == -1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = fY
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if fZ == -1 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fZ
bC:
	Fn4685(m, b+48, b+16, b+64)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f0 != 0 {
		c8 = f0
		goto aA
	}
	bE = b + 48
	lf = m.G0
	an = lf - 16
	m.G0 = an
	Fn4465(m, an, l1+104, b+24)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(an)))
	if lg == 0 {
		goto bD
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = q5
bE:
	m.G0 = an + 16
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f1 == 0 {
		goto bF
	}
	c8 = f1
aA:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ai = l0
	al = b
	by = c8
	bz = lj
	bA = lk
	bB = ll
	goto p
bF:
	lm = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if lm == 0 {
		goto bG
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1+160))) = f2
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = f2
	*(*int32)(unsafe.Add(a, uint32(l1+188))) = 1
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	f3 = l1 + 84
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if -1 < f4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = 1
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1+216)))
	if f5 != 0 {
		P = f5
		goto aB
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	if 1 <= ln {
		goto bJ
	}
	P = 0
aB:
	lq = 0
	f6 = 1
	*(*int32)(unsafe.Add(a, _consts[52])) = f6
	*(*int32)(unsafe.Add(a, _consts[53])) = f6
	*(*int32)(unsafe.Add(a, _consts[54])) = 17503544
	*(*int32)(unsafe.Add(a, _consts[55])) = lq
	c9 = 0
	h = c9
	e = c9
	bF = c9
a:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	lr = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	ls = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	lt = Fn5192(m, lr, ls, b+48)
	a = m.M
	switch lt + 1 {
	case 0:
		goto n
	case 1:
		goto bK
	case 2:
		goto bL
	case 3:
		goto bM
	case 4:
		goto bN
	default:
	case 64, 105:
		goto bO
	case 67:
		goto bP
	case 70, 74, 89, 117:
		goto a
	case 80:
		goto bQ
	case 81:
		goto bR
	case 83:
		goto bS
	case 84:
		goto bT
	case 87:
		goto bU
	case 88:
		goto bV
	case 99:
		goto bW
	case 100:
		goto bX
	case 101:
		goto bY
	case 106:
		goto bZ
	case 110:
		goto b0
	case 114:
		goto b1
	case 116:
		goto b2
	case 118:
		goto b3
	case 119:
		goto b4
	case 121:
		goto b5
	}
	ch = 0
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	oJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if oJ != 0 {
		goto q
	}
	ci = Fn12453(m, 16977876)
	a = m.M
	if ci == 0 {
		goto q
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	switch oK + -48 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
q:
	oN = Fn12453(m, 16979237)
	a = m.M
	if oN != 0 {
		cj = ch
		goto r
	}
	oO = Fn12453(m, 16979246)
	a = m.M
	if oO == 0 {
		goto b8
	}
	aC = 1
aC:
	oS = m.G0
	ck = oS - 16
	m.G0 = ck
	u = 17283504
c:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cl == 35 {
		goto b9
	}
	if cl == 125 {
		goto ca
	}
	if cl != 0 {
		goto aD
	}
	m.G0 = ck + 16
	o5 = Fn12646(m, 17057179, 38, 1, F)
	a = m.M
	g7 = ch
cb:
	g8 = 2
	z = g8
	A = g8
	B = 0
	C = g7
	D = h
	E = e
b:
	jO = 0
	U = l0
	V = l1
	W = l2
	X = b
	Y = z
	Z = A
	aa = B
	ab = C
	ac = D
	ad = jO
	ae = E
	O = jO
l:
	if ae < 1 {
		goto cc
	}
	fj = ac
	jP = ae
cd:
	qF = *(*int32)(unsafe.Add(a, uint32(fj)))
	Fn2361(m, qF)
	a = m.M
	jQ = jP + -1
	if jQ != 0 {
		fj = fj + 4
		jP = jQ
		goto cd
	}
cc:
	Fn2361(m, ac)
	a = m.M
	if ad < 1 {
		bw = U
		c0 = V
		fl = W
		f = X
		c1 = Y
		fm = Z
		fn = aa
		fo = ab
		fp = O
		goto aE
	}
	fk = O
	jR = ad
ce:
	qG = *(*int32)(unsafe.Add(a, uint32(fk)))
	Fn2361(m, qG)
	a = m.M
	jS = jR + -1
	if jS != 0 {
		fk = fk + 4
		jR = jS
		goto ce
	}
	bw = U
	c0 = V
	fl = W
	f = X
	c1 = Y
	fm = Z
	fn = aa
	fo = ab
	fp = O
aE:
	Fn2361(m, fp)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if qH < 1 {
		goto cf
	}
	jT = 0
	fq = jT
	jU = jT
cg:
	qI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI+fq)))
	Fn2361(m, qJ)
	a = m.M
	jV = jU + 1
	qK = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if jV < qK {
		fq = fq + 4
		jU = jV
		goto cg
	}
cf:
	qL = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Fn2361(m, qL)
	a = m.M
	if c1 != 0 {
		ai = bw
		al = f
		by = c1
		bz = fm
		bA = fn
		bB = fo
		goto p
	}
	bx = f + 64
	qM = 0
	qN = m.G0
	af = qN - 32
	m.G0 = af
	jW = *(*int32)(unsafe.Add(a, _consts[57]))
	if jW == qM {
		goto L
	}
	jX = af + 4
	fr = jW
ch:
	qO = *(*int32)(unsafe.Add(a, uint32(fr)))
	Fn4464(m, af, c0+104, qO)
	a = m.M
	rf = *(*int64)(unsafe.Add(a, uint32(jX)))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = rf
	qP = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = qP
	jY = *(*int32)(unsafe.Add(a, uint32(af)))
	if jY != 0 {
		goto ci
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	if jZ == 0 {
		goto cj
	}
	fr = jZ
	goto ch
bD:
	j9 = 0
	*(*int64)(unsafe.Add(a, uint32(bE))) = j9
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = j9
	lh = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = lh
	q6 = *(*int64)(unsafe.Add(a, uint32(b+36)))
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = q6
	li = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l1+128))) = li
	goto bE
aF:
	z = 1
	A = jN
	B = 16952822
	C = 16920459
	D = h
	E = e
	goto b
aG:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = jK
	A = qC
	B = qD
	C = qE
	D = jL
	E = jM
	goto b
aH:
	a6 = b + 64
	p6 = 0
	p7 = m.G0
	Q = p7 - 32
	m.G0 = Q
	hT = *(*int32)(unsafe.Add(a, _consts[58]))
	if hT == p6 {
		goto M
	}
	hU = Q + 4
	ed = hT
ck:
	p8 = *(*int32)(unsafe.Add(a, uint32(ed)))
	Fn4464(m, Q, b+104, p8)
	a = m.M
	rc = *(*int64)(unsafe.Add(a, uint32(hU)))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = rc
	p9 = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = p9
	hV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if hV != 0 {
		goto cl
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	if hW == 0 {
		goto cm
	}
	ed = hW
	goto ck
N:
	hS = 0
	H = hS
	N = hS
	goto aH
cn:
	ec = 0
	Fn2361(m, ec)
	a = m.M
	bw = l0
	c0 = l1
	fl = l2
	f = b
	c1 = 1
	fm = ec
	fn = 16952822
	fo = 16899124
	fp = ec
	goto aE
O:
	pF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if pF == 0 {
		goto N
	}
	cp = 16978336
	Fn12408(m)
	a = m.M
	hA = Fn12678(m, cp, 61)
	a = m.M
	if hA != cp {
		goto co
	}
	cr = 0
cp:
	if cr == 0 {
		goto N
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if pK == 0 {
		goto N
	}
	aE = b + 64
	pL = 0
	pM = m.G0
	k = pM - 80
	m.G0 = k
	pN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if pN == pL {
		goto cq
	}
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = kc
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = kc
cr:
	pR = *(*int32)(unsafe.Add(a, _consts[25]))
	if pR == 0 {
		goto cs
	}
	kd = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = kd
	*(*int64)(unsafe.Add(a, uint32(aE))) = kd
P:
	m.G0 = k + 80
	hE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if hE != 0 {
		jK = hE
		jL = v
		jM = j
		goto aG
	}
	d1 = b + 48
	a0 = 0
	pV = m.G0
	cs = pV - 16
	m.G0 = cs
	hF = Fn5224(m, cr, cs+12, d1, a0, a0, 2)
	a = m.M
	if hF == a0 {
		goto ct
	}
	if d1 == 0 {
		ak = a0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hF
	ak = a0
aI:
	m.G0 = cs + 16
	if ak != 0 {
		goto cu
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if pX == -2 {
		goto cv
	}
	hG = 16952822
cw:
	z = 1
	A = 0
	B = hG
	C = 16901444
	D = v
	E = j
	goto b
cx:
	hx = *(*int32)(unsafe.Add(a, uint32(l1+284)))
	if hx != 0 {
		goto cy
	}
	dW = 0
aJ:
	v = dW
	j = 0
	goto O
bH:
	if f4 != 1 {
		goto cx
	}
	goto bI
bJ:
	lo = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	P = lp
	goto aB
aK:
	hw = l1 + 180
	py = *(*int32)(unsafe.Add(a, uint32(hw)))
	Fn2361(m, py)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv
	goto a
aL:
	hu = 0
	z = hs
	A = hu
	B = hu
	C = ht
	D = h
	E = e
	goto b
s:
	hs = 2
	ht = co
	goto aL
cz:
	o7 = *(*int32)(unsafe.Add(a, uint32(l1+276)))
	if o7 != 0 {
		goto t
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l1+280)))
	if o8 != 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	o9 = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	if o9 <= aW {
		aj = aW
		goto o
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	dH = *(*int32)(unsafe.Add(a, uint32(pa+aW<<2)))
	dI = *(*int32)(unsafe.Add(a, _consts[59]))
	cm = *(*int32)(unsafe.Add(a, uint32(dH)))
	if cm == 0 {
		aX = dI
		aY = cm
		goto Q
	}
	if cm != dI {
		aX = dI
		aY = cm
		goto Q
	}
	dJ = dH + 4
	dK = 17283492
cA:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	cn = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if cn == 0 {
		aX = dL
		aY = cn
		goto Q
	}
	ha = 4
	if cn == dL {
		dJ = dJ + ha
		dK = dK + ha
		goto cA
	}
	aX = dL
	aY = cn
Q:
	if base.B2i32(aX < aY)-base.B2i32(aY < aX) == 0 {
		aj = aW
		goto o
	}
	hb = l1 + 284
	pb = *(*int32)(unsafe.Add(a, uint32(hb)))
	if pb != 0 {
		aj = aW
		goto o
	}
	hc = Fn2366(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	if hc != 0 {
		goto cB
	}
	z = 1
	A = 0
	B = 16952822
	C = 16920459
	D = h
	E = e
	goto b
bW:
	g9 = l1 + 124
	o6 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = o6 + 1
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 0
	goto a
b1:
	g2 = l1 + 156
	oI = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = oI + 1
	goto a
bV:
	dD = 16952822
	ce = 16789779
	cf = 1
	if e != 2147483647 {
		goto cC
	}
	z = cf
	A = 0
	B = dD
	C = ce
	D = h
	E = 2147483647
	goto b
bU:
	bF = bF + 1
	goto a
bO:
	b8 = 0
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	n8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if n8 != 0 {
		goto u
	}
	b9 = Fn12453(m, 16977876)
	a = m.M
	if b9 == 0 {
		goto u
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	switch n9 + -48 {
	case 0:
		goto cD
	case 1:
		goto cE
	default:
	}
u:
	oc = Fn12453(m, 16979237)
	a = m.M
	if oc != 0 {
		ca = b8
		goto v
	}
	od = Fn12453(m, 16979246)
	a = m.M
	if od == 0 {
		goto cF
	}
	L = 1
aM:
	oh = m.G0
	cb = oh - 16
	m.G0 = cb
	s = 17283504
d:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cc == 35 {
		goto cG
	}
	if cc == 125 {
		goto cH
	}
	if cc != 0 {
		goto aN
	}
	m.G0 = cb + 16
	ou = m.G0
	gX = ou - 16
	m.G0 = gX
	t = 17283616
e:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cd == 35 {
		goto cI
	}
	if cd == 125 {
		goto cJ
	}
	if cd != 0 {
		goto aO
	}
	m.G0 = gX + 16
	co = b8
	goto s
b5:
	*(*int32)(unsafe.Add(a, uint32(l1+272))) = 1
	goto a
b4:
	gS = l1 + 152
	n7 = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = n7 + 1
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = 0
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 0
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(l1+160))) = 0
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(l1+148))) = 0
	goto a
bR:
	*(*int32)(unsafe.Add(a, uint32(l1+188))) = 1
	goto a
bQ:
	gR = l1 + 140
	n6 = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = n6 + 1
	goto a
bZ:
	gO = l1 + 132
	n4 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = n4 + gP
	gQ = l1 + 136
	n5 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = n5 + gP
	goto a
bY:
	gN = l1 + 144
	n3 = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = n3 + 1
	goto a
bN:
	b4 = 0
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	nI = *(*int32)(unsafe.Add(a, _consts[27]))
	if nI != 0 {
		goto w
	}
	b5 = Fn12453(m, 16977876)
	a = m.M
	if b5 == 0 {
		goto w
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	switch nJ + -48 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
w:
	nM = Fn12453(m, 16979237)
	a = m.M
	if nM != 0 {
		b6 = b4
		goto x
	}
	nN = Fn12453(m, 16979246)
	a = m.M
	if nN == 0 {
		goto cM
	}
	ay = 1
aP:
	nR = m.G0
	gJ = nR - 16
	m.G0 = gJ
	r = 17290864
f:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if b7 == 35 {
		goto cN
	}
	if b7 == 125 {
		goto cO
	}
	if b7 != 0 {
		goto aQ
	}
	m.G0 = gJ + 16
	co = b4
	goto s
bM:
	b0 = 0
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	nn = *(*int32)(unsafe.Add(a, _consts[27]))
	if nn != 0 {
		goto y
	}
	b1 = Fn12453(m, 16977876)
	a = m.M
	if b1 == 0 {
		goto y
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	switch no + -48 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
y:
	nr = Fn12453(m, 16979237)
	a = m.M
	if nr != 0 {
		b2 = b0
		goto z
	}
	ns = Fn12453(m, 16979246)
	a = m.M
	if ns == 0 {
		goto cR
	}
	aw = 1
aR:
	nw = m.G0
	gE = nw - 16
	m.G0 = gE
	q = 17286432
g:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if b3 == 35 {
		goto cS
	}
	if b3 == 125 {
		goto cT
	}
	if b3 != 0 {
		goto aS
	}
	m.G0 = gE + 16
	co = b0
	goto s
bL:
	bO = 0
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	lY = *(*int32)(unsafe.Add(a, _consts[27]))
	if lY != 0 {
		goto A
	}
	bP = Fn12453(m, 16977876)
	a = m.M
	if bP == 0 {
		goto A
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	switch lZ + -48 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
	}
A:
	l5 = Fn12453(m, 16979237)
	a = m.M
	if l5 != 0 {
		bQ = bO
		goto B
	}
	l6 = Fn12453(m, 16979246)
	a = m.M
	if l6 == 0 {
		goto cW
	}
	I = 1
aT:
	ma = m.G0
	bR = ma - 16
	m.G0 = bR
	l = 17283504
h:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bS == 35 {
		goto cX
	}
	if bS == 125 {
		goto cY
	}
	if bS != 0 {
		goto aU
	}
	m.G0 = bR + 16
	mn = m.G0
	gp = mn - 16
	m.G0 = gp
	n = 17283616
i:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bT == 35 {
		goto cZ
	}
	if bT == 125 {
		goto c0
	}
	if bT != 0 {
		goto aV
	}
	m.G0 = gp + 16
	dr = 10
	mz = *(*int32)(unsafe.Add(a, _consts[61]))
	if dr == mz {
		goto aW
	}
	mA = 0
	ds = *(*int32)(unsafe.Add(a, _consts[62]))
	mB = *(*int32)(unsafe.Add(a, _consts[63]))
	if ds == mB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ds + 1
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(dr)
c1:
	dt = 0
	mD = *(*int32)(unsafe.Add(a, _consts[27]))
	if mD != 0 {
		goto C
	}
	bU = Fn12453(m, 16977876)
	a = m.M
	if bU == 0 {
		goto C
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	switch mE + -48 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
C:
	mH = Fn12453(m, 16979237)
	a = m.M
	if mH != 0 {
		bV = dt
		goto D
	}
	mI = Fn12453(m, 16979246)
	a = m.M
	if mI == 0 {
		goto c4
	}
	as = 1
aX:
	mM = m.G0
	gu = mM - 16
	m.G0 = gu
	o = 17286432
j:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bW == 35 {
		goto c5
	}
	if bW == 125 {
		goto c6
	}
	if bW != 0 {
		goto aY
	}
	m.G0 = gu + 16
	dv = 10
	mY = *(*int32)(unsafe.Add(a, _consts[61]))
	if dv == mY {
		goto aZ
	}
	mZ = 0
	dw = *(*int32)(unsafe.Add(a, _consts[62]))
	m0 = *(*int32)(unsafe.Add(a, _consts[63]))
	if dw == m0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = dw + 1
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(dv)
c7:
	dx = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if m2 != 0 {
		goto E
	}
	bX = Fn12453(m, 16977876)
	a = m.M
	if bX == 0 {
		goto E
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	switch m3 + -48 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
	}
E:
	m6 = Fn12453(m, 16979237)
	a = m.M
	if m6 != 0 {
		bY = dx
		goto F
	}
	m7 = Fn12453(m, 16979246)
	a = m.M
	if m7 == 0 {
		goto da
	}
	au = 1
a0:
	nb = m.G0
	gz = nb - 16
	m.G0 = gz
	p = 17290864
k:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bZ == 35 {
		goto db
	}
	if bZ == 125 {
		goto dc
	}
	if bZ != 0 {
		goto a1
	}
	m.G0 = gz + 16
	co = bO
	goto s
bK:
	lI = 0
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
	dc = *(*int32)(unsafe.Add(a, _consts[64]))
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bI == lI {
		aQ = dc
		aR = bI
		goto R
	}
	if bI != dc {
		aQ = dc
		aR = bI
		goto R
	}
	dd = ag + 4
	de = 17283408
dd:
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bJ == 0 {
		aQ = df
		aR = bJ
		goto R
	}
	gf = 4
	if bJ == df {
		dd = dd + gf
		de = de + gf
		goto dd
	}
	aQ = df
	aR = bJ
R:
	if base.B2i32(aQ < aR)-base.B2i32(aR < aQ) == 0 {
		goto a2
	}
	dg = *(*int32)(unsafe.Add(a, _consts[65]))
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bK == 0 {
		aS = dg
		aT = bK
		goto S
	}
	if bK != dg {
		aS = dg
		aT = bK
		goto S
	}
	dh = ag + 4
	di = 17283436
de:
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if bL == 0 {
		aS = dj
		aT = bL
		goto S
	}
	gg = 4
	if bL == dj {
		dh = dh + gg
		di = di + gg
		goto de
	}
	aS = dj
	aT = bL
S:
	if base.B2i32(aS < aT)-base.B2i32(aT < aS) == 0 {
		goto a2
	}
	dk = *(*int32)(unsafe.Add(a, _consts[66]))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bM == 0 {
		aU = dk
		aV = bM
		goto T
	}
	if bM != dk {
		aU = dk
		aV = bM
		goto T
	}
	dl = ag + 4
	dm = 17283460
df:
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bN = *(*int32)(unsafe.Add(a, uint32(dl)))
	if bN == 0 {
		aU = dn
		aV = bN
		goto T
	}
	gh = 4
	if bN == dn {
		dl = dl + gh
		dm = dm + gh
		goto df
	}
	aU = dn
	aV = bN
T:
	if base.B2i32(aU < aV)-base.B2i32(aV < aU) != 0 {
		goto dg
	}
a2:
	ap = b + 64
	lJ = 0
	lK = m.G0
	i = lK - 80
	m.G0 = i
	lL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if lL == lJ {
		goto dh
	}
	ka = 0
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = ka
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = ka
di:
	lP = *(*int32)(unsafe.Add(a, _consts[25]))
	if lP == 0 {
		goto dj
	}
	kb = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = kb
	*(*int64)(unsafe.Add(a, uint32(ap))) = kb
U:
	m.G0 = i + 80
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gi != 0 {
		jK = gi
		jL = h
		jM = e
		goto aG
	}
	if ag != 0 {
		goto dk
	}
	hv = 0
	goto aK
n:
	if bF == 0 {
		goto cz
	}
	gc = 2
	if bF < gc {
		gd = 17001846
		goto dl
	}
	lA = m.G0
	ao = lA - 16
	m.G0 = ao
	lB = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if lB != 0 {
		goto dm
	}
	lC = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(lC)
	lD = Fn52(m)
	a = m.M
	lE = Fn4256(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = lE
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = lD
	*(*int32)(unsafe.Add(a, uint32(ao))) = 17001846
	lF = Fn4663(m, 20537056, 300, 16847961, ao)
	a = m.M
dm:
	m.G0 = ao + 16
	gd = 20537056
dl:
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	lG = m.G0
	ge = 16
	db = lG - ge
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = b
	lH = Fn12717(m, 20515544, 17054373, b)
	a = m.M
	m.G0 = db + ge
	hs = gc
	ht = 0
	goto aL
b0:
	f9 = l1 + 280
	ly = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ly != 0 {
		goto n
	}
	ga = 0
	lz = *(*int32)(unsafe.Add(a, _consts[55]))
	gb = Fn2366(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb
	if gb == ga {
		jN = ga
		goto aF
	}
	goto n
bX:
	lu = *(*int32)(unsafe.Add(a, uint32(l1+276)))
	if lu != 0 {
		goto n
	}
	f7 = 0
	lv = *(*int32)(unsafe.Add(a, _consts[55]))
	bG = f7
dn:
	lw = *(*int32)(unsafe.Add(a, uint32(lv+bG)))
	if lw != 0 {
		bG = bG + 4
		goto dn
	}
	f8 = (bG + 0) >> 2
	da = f8 << 2
	bH = Fn2358(m, da+8)
	a = m.M
	if bH == 0 {
		jN = f7
		goto aF
	}
	if da == 0 {
		goto do
	}
	lx = *(*int32)(unsafe.Add(a, _consts[55]))
	base.MemoryCopy(m, bH, lx, da)
do:
	*(*int32)(unsafe.Add(a, uint32(l1+276))) = bH
	*(*int64)(unsafe.Add(a, uint32(bH+f8<<2))) = 10
	goto n
dg:
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[56]))
	lV = Fn12646(m, 17059179, 71, 1, lU)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[56]))
	lW = Fn4482(m, do)
	a = m.M
	Fn4483(m, do, 17283504, lW, P)
	a = m.M
	lX = Fn12646(m, 17057179, 38, 1, do)
	a = m.M
	g7 = lT
	goto cb
dh:
	lM = 0
	lN = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(lN)
	Fn4754(m, i+64, 20243040)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if lO == lM {
		goto di
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(ap))) = q8
	goto U
dj:
	Fn4690(m, i+24, l1)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if lQ == 0 {
		Fn4717(m, ap, i+24, 0)
		a = m.M
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = lS
	Fn4717(m, ap, i+24, i+8)
	a = m.M
	goto U
dk:
	gj = Fn2366(m, ag)
	a = m.M
	if gj != 0 {
		hv = gj
		goto aK
	}
	z = 1
	A = 0
	B = 16952822
	C = 16902907
	D = h
	E = e
	goto b
B:
	I = bQ
	goto aT
cV:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if l4 != 0 {
		goto A
	}
	I = 1
	goto aT
cU:
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if l3 == 0 {
		bQ = bO
		goto B
	}
	goto A
cW:
	gk = Fn12453(m, 16985948)
	a = m.M
	if gk == 0 {
		goto dp
	}
	l7 = Fn12679(m, gk, 16961605)
	a = m.M
	if l7 == 0 {
		bQ = bO
		goto B
	}
dp:
	l8 = Fn12625(m, c)
	a = m.M
	l9 = Fn12413(m, l8)
	a = m.M
	bQ = l9
	goto B
aU:
	mm = Fn12637(m, base.I32_extend8_s(bS), c)
	a = m.M
	l = l + 1
	goto h
cY:
	if I == 0 {
		goto dq
	}
	ml = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
dq:
	l = l + 1
	goto h
cX:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	gl = dp & 255
	if gl == 0 {
		goto aU
	}
	aq = l + 2
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if mb != 123 {
		goto dr
	}
	gm = dp + -66
	gn = gm & 255
	if 49 < uint32(gn) {
		goto V
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gm)&255)%64)))&1 == 0 {
		goto V
	}
	if I == 0 {
		goto V
	}
	mc = *(*int32)(unsafe.Add(a, uint32(gn<<2)+uint32(_consts[68])))
	md = Fn12638(m, mc, c)
	a = m.M
V:
	l = l + 3
	goto h
dr:
	switch gl + -68 {
	case 0:
		goto ds
	default:
	case 4:
		goto dt
	case 12:
		goto du
	}
	mj = Fn12637(m, 35, c)
	a = m.M
	mk = Fn12637(m, dp, c)
	a = m.M
	l = aq
	goto h
dt:
	mi = Fn12646(m, 16969824, 22, 1, c)
	a = m.M
	l = aq
	goto h
ds:
	mh = Fn12637(m, 58, c)
	a = m.M
	l = aq
	goto h
du:
	if I == 0 {
		goto dv
	}
	me = Fn12646(m, 16892481, 7, 1, c)
	a = m.M
dv:
	if P == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = P
	mf = Fn12634(m, c, 16837581, bR)
	a = m.M
dw:
	if I == 0 {
		l = aq
		goto h
	}
	mg = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
	l = aq
	goto h
aV:
	my = Fn12637(m, base.I32_extend8_s(bT), c)
	a = m.M
	n = n + 1
	goto i
c0:
	if I == 0 {
		goto dx
	}
	mx = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
dx:
	n = n + 1
	goto i
cZ:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	gq = dq & 255
	if gq == 0 {
		goto aV
	}
	ar = n + 2
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if mo != 123 {
		goto dy
	}
	gr = dq + -66
	gs = gr & 255
	if 49 < uint32(gs) {
		goto W
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gr)&255)%64)))&1 == 0 {
		goto W
	}
	if I == 0 {
		goto W
	}
	mp = *(*int32)(unsafe.Add(a, uint32(gs<<2)+uint32(_consts[68])))
	mq = Fn12638(m, mp, c)
	a = m.M
W:
	n = n + 3
	goto i
dy:
	switch gq + -68 {
	case 0:
		goto dz
	default:
	case 4:
		goto dA
	case 12:
		goto dB
	}
	mv = Fn12637(m, 35, c)
	a = m.M
	mw = Fn12637(m, dq, c)
	a = m.M
	n = ar
	goto i
dA:
	mu = Fn12646(m, 16969824, 22, 1, c)
	a = m.M
	n = ar
	goto i
dz:
	mt = Fn12637(m, 58, c)
	a = m.M
	n = ar
	goto i
dB:
	if I == 0 {
		goto dC
	}
	mr = Fn12646(m, 16892481, 7, 1, c)
	a = m.M
dC:
	if I == 0 {
		n = ar
		goto i
	}
	ms = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
	n = ar
	goto i
aW:
	mC = Fn12636(m, 20515544, dr)
	a = m.M
	goto c1
D:
	as = bV
	goto aX
c3:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	if mG != 0 {
		goto C
	}
	as = 1
	goto aX
c2:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	if mF == 0 {
		bV = dt
		goto D
	}
	goto C
c4:
	gt = Fn12453(m, 16985948)
	a = m.M
	if gt == 0 {
		goto dD
	}
	mJ = Fn12679(m, gt, 16961605)
	a = m.M
	if mJ == 0 {
		bV = dt
		goto D
	}
dD:
	mK = Fn12625(m, c)
	a = m.M
	mL = Fn12413(m, mK)
	a = m.M
	bV = mL
	goto D
aY:
	mX = Fn12637(m, base.I32_extend8_s(bW), c)
	a = m.M
	o = o + 1
	goto j
c6:
	if as == 0 {
		goto dE
	}
	mW = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
dE:
	o = o + 1
	goto j
c5:
	du = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	gv = du & 255
	if gv == 0 {
		goto aY
	}
	at = o + 2
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if mN != 123 {
		goto dF
	}
	gw = du + -66
	gx = gw & 255
	if 49 < uint32(gx) {
		goto X
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gw)&255)%64)))&1 == 0 {
		goto X
	}
	if as == 0 {
		goto X
	}
	mO = *(*int32)(unsafe.Add(a, uint32(gx<<2)+uint32(_consts[68])))
	mP = Fn12638(m, mO, c)
	a = m.M
X:
	o = o + 3
	goto j
dF:
	switch gv + -68 {
	case 0:
		goto dG
	default:
	case 4:
		goto dH
	case 12:
		goto dI
	}
	mU = Fn12637(m, 35, c)
	a = m.M
	mV = Fn12637(m, du, c)
	a = m.M
	o = at
	goto j
dH:
	mT = Fn12646(m, 16969824, 22, 1, c)
	a = m.M
	o = at
	goto j
dG:
	mS = Fn12637(m, 58, c)
	a = m.M
	o = at
	goto j
dI:
	if as == 0 {
		goto dJ
	}
	mQ = Fn12646(m, 16892481, 7, 1, c)
	a = m.M
dJ:
	if as == 0 {
		o = at
		goto j
	}
	mR = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
	o = at
	goto j
aZ:
	m1 = Fn12636(m, 20515544, dv)
	a = m.M
	goto c7
F:
	au = bY
	goto a0
c9:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	if m5 != 0 {
		goto E
	}
	au = 1
	goto a0
c8:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	if m4 == 0 {
		bY = dx
		goto F
	}
	goto E
da:
	gy = Fn12453(m, 16985948)
	a = m.M
	if gy == 0 {
		goto dK
	}
	m8 = Fn12679(m, gy, 16961605)
	a = m.M
	if m8 == 0 {
		bY = dx
		goto F
	}
dK:
	m9 = Fn12625(m, c)
	a = m.M
	na = Fn12413(m, m9)
	a = m.M
	bY = na
	goto F
a1:
	nm = Fn12637(m, base.I32_extend8_s(bZ), c)
	a = m.M
	p = p + 1
	goto k
dc:
	if au == 0 {
		goto dL
	}
	nl = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
dL:
	p = p + 1
	goto k
db:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	gA = dy & 255
	if gA == 0 {
		goto a1
	}
	av = p + 2
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if nc != 123 {
		goto dM
	}
	gB = dy + -66
	gC = gB & 255
	if 49 < uint32(gC) {
		goto Y
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gB)&255)%64)))&1 == 0 {
		goto Y
	}
	if au == 0 {
		goto Y
	}
	nd = *(*int32)(unsafe.Add(a, uint32(gC<<2)+uint32(_consts[68])))
	ne = Fn12638(m, nd, c)
	a = m.M
Y:
	p = p + 3
	goto k
dM:
	switch gA + -68 {
	case 0:
		goto dN
	default:
	case 4:
		goto dO
	case 12:
		goto dP
	}
	nj = Fn12637(m, 35, c)
	a = m.M
	nk = Fn12637(m, dy, c)
	a = m.M
	p = av
	goto k
dO:
	ni = Fn12646(m, 16969824, 22, 1, c)
	a = m.M
	p = av
	goto k
dN:
	nh = Fn12637(m, 58, c)
	a = m.M
	p = av
	goto k
dP:
	if au == 0 {
		goto dQ
	}
	nf = Fn12646(m, 16892481, 7, 1, c)
	a = m.M
dQ:
	if au == 0 {
		p = av
		goto k
	}
	ng = Fn12646(m, 16892525, 4, 1, c)
	a = m.M
	p = av
	goto k
z:
	aw = b2
	goto aR
cQ:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	if nq != 0 {
		goto y
	}
	aw = 1
	goto aR
cP:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	if np == 0 {
		b2 = b0
		goto z
	}
	goto y
cR:
	gD = Fn12453(m, 16985948)
	a = m.M
	if gD == 0 {
		goto dR
	}
	nt = Fn12679(m, gD, 16961605)
	a = m.M
	if nt == 0 {
		b2 = b0
		goto z
	}
dR:
	nu = Fn12625(m, J)
	a = m.M
	nv = Fn12413(m, nu)
	a = m.M
	b2 = nv
	goto z
aS:
	nH = Fn12637(m, base.I32_extend8_s(b3), J)
	a = m.M
	q = q + 1
	goto g
cT:
	if aw == 0 {
		goto dS
	}
	nG = Fn12646(m, 16892525, 4, 1, J)
	a = m.M
dS:
	q = q + 1
	goto g
cS:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	gF = dz & 255
	if gF == 0 {
		goto aS
	}
	ax = q + 2
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if nx != 123 {
		goto dT
	}
	gG = dz + -66
	gH = gG & 255
	if 49 < uint32(gH) {
		goto Z
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gG)&255)%64)))&1 == 0 {
		goto Z
	}
	if aw == 0 {
		goto Z
	}
	ny = *(*int32)(unsafe.Add(a, uint32(gH<<2)+uint32(_consts[68])))
	nz = Fn12638(m, ny, J)
	a = m.M
Z:
	q = q + 3
	goto g
dT:
	switch gF + -68 {
	case 0:
		goto dU
	default:
	case 4:
		goto dV
	case 12:
		goto dW
	}
	nE = Fn12637(m, 35, J)
	a = m.M
	nF = Fn12637(m, dz, J)
	a = m.M
	q = ax
	goto g
dV:
	nD = Fn12646(m, 16969824, 22, 1, J)
	a = m.M
	q = ax
	goto g
dU:
	nC = Fn12637(m, 58, J)
	a = m.M
	q = ax
	goto g
dW:
	if aw == 0 {
		goto dX
	}
	nA = Fn12646(m, 16892481, 7, 1, J)
	a = m.M
dX:
	if aw == 0 {
		q = ax
		goto g
	}
	nB = Fn12646(m, 16892525, 4, 1, J)
	a = m.M
	q = ax
	goto g
x:
	ay = b6
	goto aP
cL:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if nL != 0 {
		goto w
	}
	ay = 1
	goto aP
cK:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if nK == 0 {
		b6 = b4
		goto x
	}
	goto w
cM:
	gI = Fn12453(m, 16985948)
	a = m.M
	if gI == 0 {
		goto dY
	}
	nO = Fn12679(m, gI, 16961605)
	a = m.M
	if nO == 0 {
		b6 = b4
		goto x
	}
dY:
	nP = Fn12625(m, K)
	a = m.M
	nQ = Fn12413(m, nP)
	a = m.M
	b6 = nQ
	goto x
aQ:
	n2 = Fn12637(m, base.I32_extend8_s(b7), K)
	a = m.M
	r = r + 1
	goto f
cO:
	if ay == 0 {
		goto dZ
	}
	n1 = Fn12646(m, 16892525, 4, 1, K)
	a = m.M
dZ:
	r = r + 1
	goto f
cN:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	gK = dA & 255
	if gK == 0 {
		goto aQ
	}
	az = r + 2
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if nS != 123 {
		goto d0
	}
	gL = dA + -66
	gM = gL & 255
	if 49 < uint32(gM) {
		goto aa
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gL)&255)%64)))&1 == 0 {
		goto aa
	}
	if ay == 0 {
		goto aa
	}
	nT = *(*int32)(unsafe.Add(a, uint32(gM<<2)+uint32(_consts[68])))
	nU = Fn12638(m, nT, K)
	a = m.M
aa:
	r = r + 3
	goto f
d0:
	switch gK + -68 {
	case 0:
		goto d1
	default:
	case 4:
		goto d2
	case 12:
		goto d3
	}
	nZ = Fn12637(m, 35, K)
	a = m.M
	n0 = Fn12637(m, dA, K)
	a = m.M
	r = az
	goto f
d2:
	nY = Fn12646(m, 16969824, 22, 1, K)
	a = m.M
	r = az
	goto f
d1:
	nX = Fn12637(m, 58, K)
	a = m.M
	r = az
	goto f
d3:
	if ay == 0 {
		goto d4
	}
	nV = Fn12646(m, 16892481, 7, 1, K)
	a = m.M
d4:
	if ay == 0 {
		r = az
		goto f
	}
	nW = Fn12646(m, 16892525, 4, 1, K)
	a = m.M
	r = az
	goto f
v:
	L = ca
	goto aM
cE:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if ob != 0 {
		goto u
	}
	L = 1
	goto aM
cD:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if oa == 0 {
		ca = b8
		goto v
	}
	goto u
cF:
	gT = Fn12453(m, 16985948)
	a = m.M
	if gT == 0 {
		goto d5
	}
	oe = Fn12679(m, gT, 16961605)
	a = m.M
	if oe == 0 {
		ca = b8
		goto v
	}
d5:
	of = Fn12625(m, d)
	a = m.M
	og = Fn12413(m, of)
	a = m.M
	ca = og
	goto v
aN:
	ot = Fn12637(m, base.I32_extend8_s(cc), d)
	a = m.M
	s = s + 1
	goto d
cH:
	if L == 0 {
		goto d6
	}
	os = Fn12646(m, 16892525, 4, 1, d)
	a = m.M
d6:
	s = s + 1
	goto d
cG:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	gU = dB & 255
	if gU == 0 {
		goto aN
	}
	aA = s + 2
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if oi != 123 {
		goto d7
	}
	gV = dB + -66
	gW = gV & 255
	if 49 < uint32(gW) {
		goto ab
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gV)&255)%64)))&1 == 0 {
		goto ab
	}
	if L == 0 {
		goto ab
	}
	oj = *(*int32)(unsafe.Add(a, uint32(gW<<2)+uint32(_consts[68])))
	ok = Fn12638(m, oj, d)
	a = m.M
ab:
	s = s + 3
	goto d
d7:
	switch gU + -68 {
	case 0:
		goto d8
	default:
	case 4:
		goto d9
	case 12:
		goto ea
	}
	oq = Fn12637(m, 35, d)
	a = m.M
	or = Fn12637(m, dB, d)
	a = m.M
	s = aA
	goto d
d9:
	op = Fn12646(m, 16969824, 22, 1, d)
	a = m.M
	s = aA
	goto d
d8:
	oo = Fn12637(m, 58, d)
	a = m.M
	s = aA
	goto d
ea:
	if L == 0 {
		goto eb
	}
	ol = Fn12646(m, 16892481, 7, 1, d)
	a = m.M
eb:
	if P == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = P
	om = Fn12634(m, d, 16837581, cb)
	a = m.M
ec:
	if L == 0 {
		s = aA
		goto d
	}
	on = Fn12646(m, 16892525, 4, 1, d)
	a = m.M
	s = aA
	goto d
aO:
	oF = Fn12637(m, base.I32_extend8_s(cd), d)
	a = m.M
	t = t + 1
	goto e
cJ:
	if L == 0 {
		goto ed
	}
	oE = Fn12646(m, 16892525, 4, 1, d)
	a = m.M
ed:
	t = t + 1
	goto e
cI:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	gY = dC & 255
	if gY == 0 {
		goto aO
	}
	aB = t + 2
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if ov != 123 {
		goto ee
	}
	gZ = dC + -66
	g0 = gZ & 255
	if 49 < uint32(g0) {
		goto ac
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(gZ)&255)%64)))&1 == 0 {
		goto ac
	}
	if L == 0 {
		goto ac
	}
	ow = *(*int32)(unsafe.Add(a, uint32(g0<<2)+uint32(_consts[68])))
	ox = Fn12638(m, ow, d)
	a = m.M
ac:
	t = t + 3
	goto e
ee:
	switch gY + -68 {
	case 0:
		goto ef
	default:
	case 4:
		goto eg
	case 12:
		goto eh
	}
	oC = Fn12637(m, 35, d)
	a = m.M
	oD = Fn12637(m, dC, d)
	a = m.M
	t = aB
	goto e
eg:
	oB = Fn12646(m, 16969824, 22, 1, d)
	a = m.M
	t = aB
	goto e
ef:
	oA = Fn12637(m, 58, d)
	a = m.M
	t = aB
	goto e
eh:
	if L == 0 {
		goto ei
	}
	oy = Fn12646(m, 16892481, 7, 1, d)
	a = m.M
ei:
	if L == 0 {
		t = aB
		goto e
	}
	oz = Fn12646(m, 16892525, 4, 1, d)
	a = m.M
	t = aB
	goto e
cC:
	cg = 0
	if !(cg <= e) {
		z = cf
		A = cg
		B = 17003438
		C = ce
		D = h
		E = e
		goto b
	}
	oG = 0
	oH = *(*int32)(unsafe.Add(a, _consts[55]))
	dE = Fn2366(m, oH)
	a = m.M
	if dE == oG {
		z = cf
		A = cg
		B = dD
		C = ce
		D = h
		E = e
		goto b
	}
	g1 = e << 2
	dF = Fn2360(m, h, g1+4)
	a = m.M
	if dF == 0 {
		Fn2361(m, dE)
		a = m.M
		z = cf
		A = cg
		B = dD
		C = ce
		D = h
		E = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(dF+g1))) = dE
	h = dF
	e = e + 1
	goto a
r:
	aC = cj
	goto aC
b7:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if oM != 0 {
		goto q
	}
	aC = 1
	goto aC
b6:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if oL == 0 {
		cj = ch
		goto r
	}
	goto q
b8:
	g3 = Fn12453(m, 16985948)
	a = m.M
	if g3 == 0 {
		goto ej
	}
	oP = Fn12679(m, g3, 16961605)
	a = m.M
	if oP == 0 {
		cj = ch
		goto r
	}
ej:
	oQ = Fn12625(m, F)
	a = m.M
	oR = Fn12413(m, oQ)
	a = m.M
	cj = oR
	goto r
aD:
	o4 = Fn12637(m, base.I32_extend8_s(cl), F)
	a = m.M
	u = u + 1
	goto c
ca:
	if aC == 0 {
		goto ek
	}
	o3 = Fn12646(m, 16892525, 4, 1, F)
	a = m.M
ek:
	u = u + 1
	goto c
b9:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(u+1))))
	g4 = dG & 255
	if g4 == 0 {
		goto aD
	}
	aD = u + 2
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if oT != 123 {
		goto el
	}
	g5 = dG + -66
	g6 = g5 & 255
	if 49 < uint32(g6) {
		goto ad
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(g5)&255)%64)))&1 == 0 {
		goto ad
	}
	if aC == 0 {
		goto ad
	}
	oU = *(*int32)(unsafe.Add(a, uint32(g6<<2)+uint32(_consts[68])))
	oV = Fn12638(m, oU, F)
	a = m.M
ad:
	u = u + 3
	goto c
el:
	switch g4 + -68 {
	case 0:
		goto em
	default:
	case 4:
		goto en
	case 12:
		goto eo
	}
	o1 = Fn12637(m, 35, F)
	a = m.M
	o2 = Fn12637(m, dG, F)
	a = m.M
	u = aD
	goto c
en:
	o0 = Fn12646(m, 16969824, 22, 1, F)
	a = m.M
	u = aD
	goto c
em:
	oZ = Fn12637(m, 58, F)
	a = m.M
	u = aD
	goto c
eo:
	if aC == 0 {
		goto ep
	}
	oW = Fn12646(m, 16892481, 7, 1, F)
	a = m.M
ep:
	if P == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = P
	oX = Fn12634(m, F, 16837581, ck)
	a = m.M
eq:
	if aC == 0 {
		u = aD
		goto c
	}
	oY = Fn12646(m, 16892525, 4, 1, F)
	a = m.M
	u = aD
	goto c
o:
	he = *(*int32)(unsafe.Add(a, uint32(l1+284)))
	if he == 0 {
		goto ae
	}
	ph = *(*int32)(unsafe.Add(a, uint32(he)))
	if ph == 47 {
		goto ae
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l1+284)))
	pj = Fn5245(m, pi, b+64)
	a = m.M
	if pj < 0 {
		goto ae
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if pk == 0 {
		goto er
	}
	hf = l1 + 284
	pl = *(*int32)(unsafe.Add(a, uint32(hf)))
	Fn2361(m, pl)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(hf))) = pm
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	if aj < hg {
		goto es
	}
	dM = Fn2366(m, 17283280)
	a = m.M
	if dM != 0 {
		goto et
	}
	dU = 16789779
a3:
	z = 1
	A = 0
	B = 16952822
	C = dU
	D = h
	E = e
	goto b
t:
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[52]))
	hd = pg + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = hd
	aj = hd
	goto o
cB:
	pc = *(*int32)(unsafe.Add(a, uint32(l1+276)))
	if pc != 0 {
		goto t
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l1+280)))
	if pd != 0 {
		goto t
	}
	pe = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = pe
	goto o
af:
	Fn2361(m, dT)
	a = m.M
	dU = dS
	goto a3
er:
	z = 1
	A = 0
	B = 16952822
	C = 16899124
	D = h
	E = e
	goto b
a4:
	pp = *(*int32)(unsafe.Add(a, uint32(l1+276)))
	if pp == 0 {
		goto eu
	}
	hi = 17293932
ev:
	hj = Fn2366(m, hi)
	a = m.M
	if hj != 0 {
		goto ew
	}
	hk = 16786632
	dO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if hl < 1 {
		dS = hk
		dT = dO
		goto af
	}
	dP = dO
	hm = hl
ex:
	pr = *(*int32)(unsafe.Add(a, uint32(dP)))
	Fn2361(m, pr)
	a = m.M
	hn = hm + -1
	if hn != 0 {
		dP = dP + 4
		hm = hn
		goto ex
	}
	dS = hk
	dT = dO
	goto af
ey:
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto a4
es:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hg - aj
	pn = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pn + aj<<2
	hh = 0
	po = Fn4462(m, b+64, b+48, hh)
	a = m.M
	if hh <= po {
		goto a4
	}
	dU = 16786632
	goto a3
et:
	dN = Fn2360(m, 0, 4)
	a = m.M
	if dN != 0 {
		goto ey
	}
	dS = 16789779
	dT = dM
	goto af
a5:
	dQ = l1 + 96
	pt = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if pt < 1 {
		goto ez
	}
	hp = 0
	dR = hp
	hq = hp
eA:
	pu = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu+dR)))
	Fn2361(m, pv)
	a = m.M
	hr = hq + 1
	pw = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if hr < pw {
		dR = dR + 4
		hq = hr
		goto eA
	}
ez:
	px = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	Fn2361(m, px)
	a = m.M
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = q9
	v = h
	j = e
	goto O
eu:
	pq = *(*int32)(unsafe.Add(a, uint32(l1+280)))
	if pq == 0 {
		goto a5
	}
	hi = 17293944
	goto ev
ew:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ps = *(*int32)(unsafe.Add(a, uint32(ho)))
	Fn2361(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho))) = hj
	goto a5
cy:
	hy = 0
	pz = *(*int32)(unsafe.Add(a, uint32(hx)))
	if pz == 47 {
		v = hy
		j = hy
		goto O
	}
	dV = 0
	pA = *(*int32)(unsafe.Add(a, uint32(l1+284)))
	pB = Fn5245(m, pA, b+64)
	a = m.M
	if pB < dV {
		dW = dV
		goto aJ
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if pC == 0 {
		goto cn
	}
	hz = l1 + 284
	pD = *(*int32)(unsafe.Add(a, uint32(hz)))
	Fn2361(m, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(hz))) = pE
	dW = dV
	goto aJ
co:
	cq = 0
	dX = hA - cp
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[69]))))
	if pG != 0 {
		aZ = cq
		goto G
	}
	pH = 0
	dY = *(*int32)(unsafe.Add(a, _consts[70]))
	if dY == pH {
		aZ = cq
		goto G
	}
	hB = *(*int32)(unsafe.Add(a, uint32(dY)))
	if hB == 0 {
		aZ = cq
		goto G
	}
	dZ = hB
	d0 = dY + 4
eB:
	pI = Fn12687(m, cp, dZ, dX)
	a = m.M
	if pI != 0 {
		goto eC
	}
	hC = dZ + dX
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if pJ == 61 {
		goto eD
	}
eC:
	hD = *(*int32)(unsafe.Add(a, uint32(d0)))
	if hD != 0 {
		dZ = hD
		d0 = d0 + 4
		goto eB
	}
	aZ = cq
G:
	cr = aZ
	goto cp
eD:
	aZ = hC + 1
	goto G
cq:
	pO = 0
	pP = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(pP)
	Fn4754(m, k+64, 20243040)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if pQ == pO {
		goto cr
	}
	ra = *(*int64)(unsafe.Add(a, uint32(k)+72))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(k)+64))
	*(*int64)(unsafe.Add(a, uint32(aE))) = rb
	goto P
cs:
	Fn4690(m, k+24, l1)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if pS == 0 {
		Fn4717(m, aE, k+24, 0)
		a = m.M
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	pT = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = pU
	Fn4717(m, aE, k+24, k+8)
	a = m.M
	goto P
cu:
	d2 = 0
	Fn2361(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	hH = 17293956
	ct = b + 64
	if ak != 0 {
		d3 = ak
		goto a6
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ct)))
	if hI != 0 {
		d3 = hI
		goto a6
	}
	a2 = 0
ag:
	if a2 != 0 {
		goto eE
	}
	hQ = 0
	hR = d2
eF:
	Fn2361(m, ak)
	a = m.M
	H = hQ
	N = hR
	goto aH
ct:
	pW = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ak = pW
	goto aI
cv:
	hG = 16978322
	goto cw
eE:
	d5 = 0
	d6 = d5
	hK = a2
	d7 = d5
	cu = d5
eG:
	d8 = Fn2366(m, hK)
	a = m.M
	if d8 == 0 {
		goto eH
	}
	hL = d6 + 4
	a3 = Fn2360(m, d7, hL)
	a = m.M
	if a3 != 0 {
		goto eI
	}
	Fn2361(m, d8)
	a = m.M
eH:
	hO = cu
	hP = d7
eJ:
	Fn2361(m, ak)
	a = m.M
	U = l0
	V = l1
	W = l2
	X = b
	Y = 1
	Z = 0
	aa = 16952822
	ab = 16789779
	ac = v
	ad = hO
	ae = j
	O = hP
	goto l
a6:
	pY = Fn12704(m, d3, hH)
	a = m.M
	a1 = d3 + pY<<2
	pZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if pZ == 0 {
		hJ = 0
		*(*int32)(unsafe.Add(a, uint32(ct))) = hJ
		a2 = hJ
		goto ag
	}
	p0 = Fn12705(m, a1, hH)
	a = m.M
	d4 = a1 + p0<<2
	p1 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if p1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d4))) = 0
		*(*int32)(unsafe.Add(a, uint32(ct))) = d4 + 4
		a2 = a1
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	a2 = a1
	goto ag
eK:
	hQ = cu + 1
	hR = a3
	goto eF
eL:
	hO = eb
	hP = a3
	goto eJ
eI:
	*(*int32)(unsafe.Add(a, uint32(a3+d6))) = d8
	hM = 17293956
	cv = b + 64
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if d9 != 0 {
		goto eM
	}
	a5 = 0
ah:
	if a5 == 0 {
		goto eK
	}
	eb = cu + 1
	if eb != 2147483647 {
		d6 = hL
		hK = a5
		d7 = a3
		cu = eb
		goto eG
	}
	goto eL
eM:
	p2 = Fn12704(m, d9, hM)
	a = m.M
	a4 = d9 + p2<<2
	p3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if p3 == 0 {
		hN = 0
		*(*int32)(unsafe.Add(a, uint32(cv))) = hN
		a5 = hN
		goto ah
	}
	p4 = Fn12705(m, a4, hM)
	a = m.M
	ea = a4 + p4<<2
	p5 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if p5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(ea))) = 0
		*(*int32)(unsafe.Add(a, uint32(cv))) = ea + 4
		a5 = a4
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	a5 = a4
	goto ah
eN:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h0 == 0 {
		goto eO
	}
	qc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U = l0
	V = l1
	W = l2
	X = b
	Y = h0
	Z = qc
	aa = qd
	ab = qe
	ac = v
	ad = H
	ae = j
	O = N
	goto l
a7:
	m.G0 = Q + 32
	goto eN
M:
	ke = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ke
	*(*int64)(unsafe.Add(a, uint32(a6))) = ke
	goto a7
cm:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = hX
	if hY == hX {
		goto M
	}
	cw = hY
eP:
	hZ = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	qb = *(*int32)(unsafe.Add(a, uint32(cw)))
	Fn2340(m, qb)
	a = m.M
	Fn2340(m, cw)
	a = m.M
	if hZ != 0 {
		cw = hZ
		goto eP
	}
	goto M
cl:
	*(*int32)(unsafe.Add(a, uint32(a6))) = hV
	rd = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(a6)+4)) = rd
	qa = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = qa
	goto a7
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	qf = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if qf == 0 {
		goto a8
	}
	ee = 1
	h1 = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if h1 < ee {
		goto eQ
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	ef = qg
	h2 = h1
eR:
	h3 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, _consts[66]))
	cx = *(*int32)(unsafe.Add(a, uint32(h3)))
	if cx == 0 {
		a7 = eg
		a8 = cx
		goto ai
	}
	if cx != eg {
		a7 = eg
		a8 = cx
		goto ai
	}
	eh = h3 + 4
	ei = 17283460
eS:
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	cy = *(*int32)(unsafe.Add(a, uint32(eh)))
	if cy == 0 {
		a7 = ej
		a8 = cy
		goto ai
	}
	h4 = 4
	if cy == ej {
		eh = eh + h4
		ei = ei + h4
		goto eS
	}
	a7 = ej
	a8 = cy
ai:
	if base.B2i32(a7 < a8)-base.B2i32(a8 < a7) == 0 {
		goto a8
	}
	h5 = h2 + -1
	if h5 != 0 {
		ef = ef + 4
		h2 = h5
		goto eR
	}
eQ:
	h6 = 16952822
	h7 = 16789779
	ek = Fn2366(m, 17283456)
	a = m.M
	if ek != 0 {
		goto eT
	}
	h8 = 0
	Fn2361(m, h8)
	a = m.M
	U = l0
	V = l1
	W = l2
	X = b
	Y = ee
	Z = h8
	aa = h6
	ab = h7
	ac = v
	ad = H
	ae = j
	O = N
	goto l
a9:
	if H < 1 {
		eA = el
		eB = em
		goto ba
	}
	en = 0
	R = el
	w = em
eU:
	a9 = *(*int32)(unsafe.Add(a, uint32(N+en<<2)))
	ic = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if ic < 1 {
		goto eV
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	eo = qh
	id = ic
eW:
	ie = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a9)))
	cA = *(*int32)(unsafe.Add(a, uint32(ie)))
	if cA == 0 {
		ba = ep
		bb = cA
		goto aj
	}
	if cA != ep {
		ba = ep
		bb = cA
		goto aj
	}
	ig = 4
	eq = ie + ig
	er = a9 + ig
eX:
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	cB = *(*int32)(unsafe.Add(a, uint32(eq)))
	if cB == 0 {
		ba = es
		bb = cB
		goto aj
	}
	ih = 4
	if cB == es {
		eq = eq + ih
		er = er + ih
		goto eX
	}
	ba = es
	bb = cB
aj:
	if base.B2i32(ba < bb)-base.B2i32(bb < ba) == 0 {
		be = R
		bf = w
		goto ak
	}
	ii = id + -1
	if ii != 0 {
		eo = eo + 4
		id = ii
		goto eW
	}
eV:
	if w < 1 {
		goto eY
	}
	et = R
	ij = w
eZ:
	ik = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(a9)))
	cC = *(*int32)(unsafe.Add(a, uint32(ik)))
	if cC == 0 {
		bc = eu
		bd = cC
		goto al
	}
	if cC != eu {
		bc = eu
		bd = cC
		goto al
	}
	il = 4
	ev = ik + il
	ew = a9 + il
e0:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cD = *(*int32)(unsafe.Add(a, uint32(ev)))
	if cD == 0 {
		bc = ex
		bd = cD
		goto al
	}
	im = 4
	if cD == ex {
		ev = ev + im
		ew = ew + im
		goto e0
	}
	bc = ex
	bd = cD
al:
	if base.B2i32(bc < bd)-base.B2i32(bd < bc) == 0 {
		be = R
		bf = w
		goto ak
	}
	in = ij + -1
	if in != 0 {
		et = et + 4
		ij = in
		goto eZ
	}
	if w == 2147483647 {
		aH = R
		aI = w
		goto m
	}
eY:
	if 0 <= w {
		goto e1
	}
	cX = 17003438
	cY = R
	cZ = w
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	aJ = 1
	aK = 0
	aL = cX
	aM = 16789779
	aN = cZ
H:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 1 {
		jx = l0
		jy = l1
		jz = l2
		jA = b
		jB = aJ
		jC = aK
		jD = aL
		jE = aM
		jF = v
		jG = H
		jH = j
		jI = N
		jJ = jh
		goto e2
	}
	ji = l0
	jj = l1
	jk = l2
	jl = b
	jm = aJ
	jn = aK
	jo = aL
	jp = aM
	jq = v
	jr = H
	js = j
	jt = N
	fh = jh
	ju = aN
e3:
	fi = fh
	jv = ju
e4:
	qB = *(*int32)(unsafe.Add(a, uint32(fi)))
	Fn2361(m, qB)
	a = m.M
	jw = jv + -1
	if jw != 0 {
		fi = fi + 4
		jv = jw
		goto e4
	}
	jx = ji
	jy = jj
	jz = jk
	jA = jl
	jB = jm
	jC = jn
	jD = jo
	jE = jp
	jF = jq
	jG = jr
	jH = js
	jI = jt
	jJ = fh
e2:
	Fn2361(m, jJ)
	a = m.M
	U = jx
	V = jy
	W = jz
	X = jA
	Y = jB
	Z = jC
	aa = jD
	ab = jE
	ac = jF
	ad = jG
	ae = jH
	O = jI
	goto l
a8:
	ib = 0
	el = ib
	em = ib
	goto a9
eT:
	h9 = 0
	cz = Fn2360(m, h9, 4)
	a = m.M
	if cz == 0 {
		Fn2361(m, ek)
		a = m.M
		Fn2361(m, 0)
		a = m.M
		U = l0
		V = l1
		W = l2
		X = b
		Y = ee
		Z = h9
		aa = h6
		ab = h7
		ac = v
		ad = H
		ae = j
		O = N
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ia
	el = cz
	em = ia
	goto a9
m:
	cX = 16952822
	cY = aH
	cZ = aI
	goto am
an:
	aJ = 1
	aK = 0
	aL = 16952822
	aM = 16789779
	aN = fg
	goto H
ba:
	if j < 1 {
		ah = eA
		G = eB
		goto bb
	}
	eC = 0
	S = eA
	x = eB
e5:
	bg = *(*int32)(unsafe.Add(a, uint32(v+eC<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if iq < 1 {
		goto e6
	}
	qi = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	eD = qi
	ir = iq
e7:
	is = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	cE = *(*int32)(unsafe.Add(a, uint32(is)))
	if cE == 0 {
		bh = eE
		bi = cE
		goto ao
	}
	if cE != eE {
		bh = eE
		bi = cE
		goto ao
	}
	it = 4
	eF = is + it
	eG = bg + it
e8:
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if cF == 0 {
		bh = eH
		bi = cF
		goto ao
	}
	iu = 4
	if cF == eH {
		eF = eF + iu
		eG = eG + iu
		goto e8
	}
	bh = eH
	bi = cF
ao:
	if base.B2i32(bh < bi)-base.B2i32(bi < bh) == 0 {
		bl = S
		bm = x
		goto ap
	}
	iv = ir + -1
	if iv != 0 {
		eD = eD + 4
		ir = iv
		goto e7
	}
e6:
	if x < 1 {
		goto e9
	}
	eI = S
	iw = x
fa:
	ix = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	cG = *(*int32)(unsafe.Add(a, uint32(ix)))
	if cG == 0 {
		bj = eJ
		bk = cG
		goto aq
	}
	if cG != eJ {
		bj = eJ
		bk = cG
		goto aq
	}
	iy = 4
	eK = ix + iy
	eL = bg + iy
fb:
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cH = *(*int32)(unsafe.Add(a, uint32(eK)))
	if cH == 0 {
		bj = eM
		bk = cH
		goto aq
	}
	iz = 4
	if cH == eM {
		eK = eK + iz
		eL = eL + iz
		goto fb
	}
	bj = eM
	bk = cH
aq:
	if base.B2i32(bj < bk)-base.B2i32(bk < bj) == 0 {
		bl = S
		bm = x
		goto ap
	}
	iA = iw + -1
	if iA != 0 {
		eI = eI + 4
		iw = iA
		goto fa
	}
	if x == 2147483647 {
		aH = S
		aI = x
		goto m
	}
e9:
	if 0 <= x {
		goto fc
	}
	cX = 17003438
	cY = S
	cZ = x
	goto am
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	eA = be
	eB = bf
	goto ba
ak:
	ip = en + 1
	if ip != H {
		en = ip
		R = be
		w = bf
		goto eU
	}
	goto fd
e1:
	ey = Fn2366(m, a9)
	a = m.M
	if ey == 0 {
		aH = R
		aI = w
		goto m
	}
	io = w << 2
	ez = Fn2360(m, R, io+4)
	a = m.M
	if ez == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
		Fn2361(m, ey)
		a = m.M
		fg = w
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ez+io))) = ey
	be = ez
	bf = w + 1
	goto ak
bb:
	iD = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if iD == 0 {
		cN = ah
		cO = G
		goto I
	}
	if 1 < iD {
		goto fe
	}
	aF = 17294044
ff:
	iE = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if iE < 1 {
		goto fg
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	eP = qj
	iF = iE
fh:
	iG = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	cI = *(*int32)(unsafe.Add(a, uint32(iG)))
	if cI == 0 {
		bn = eQ
		bo = cI
		goto ar
	}
	if cI != eQ {
		bn = eQ
		bo = cI
		goto ar
	}
	iH = 4
	eR = iG + iH
	eS = aF + iH
fi:
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cJ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if cJ == 0 {
		bn = eT
		bo = cJ
		goto ar
	}
	iI = 4
	if cJ == eT {
		eR = eR + iI
		eS = eS + iI
		goto fi
	}
	bn = eT
	bo = cJ
ar:
	if base.B2i32(bn < bo)-base.B2i32(bo < bn) == 0 {
		cN = ah
		cO = G
		goto I
	}
	iJ = iF + -1
	if iJ != 0 {
		eP = eP + 4
		iF = iJ
		goto fh
	}
fg:
	if G < 1 {
		goto bc
	}
	eU = ah
	iK = G
fj:
	iL = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aF)))
	cK = *(*int32)(unsafe.Add(a, uint32(iL)))
	if cK == 0 {
		bp = eV
		bq = cK
		goto as
	}
	if cK != eV {
		bp = eV
		bq = cK
		goto as
	}
	iM = 4
	eW = iL + iM
	eX = aF + iM
fk:
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cL = *(*int32)(unsafe.Add(a, uint32(eW)))
	if cL == 0 {
		bp = eY
		bq = cL
		goto as
	}
	iN = 4
	if cL == eY {
		eW = eW + iN
		eX = eX + iN
		goto fk
	}
	bp = eY
	bq = cL
as:
	if base.B2i32(bp < bq)-base.B2i32(bq < bp) == 0 {
		cN = ah
		cO = G
		goto I
	}
	iO = iK + -1
	if iO != 0 {
		eU = eU + 4
		iK = iO
		goto fj
	}
	if G != 2147483647 {
		goto bc
	}
	ji = l0
	jj = l1
	jk = l2
	jl = b
	jm = 1
	jn = 0
	jo = 16952822
	jp = 16789779
	jq = v
	jr = H
	js = j
	jt = N
	fh = ah
	ju = 2147483647
	goto e3
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	ah = bl
	G = bm
	goto bb
ap:
	iC = eC + 1
	if iC != j {
		eC = iC
		S = bl
		x = bm
		goto e5
	}
	goto fl
fc:
	eN = Fn2366(m, bg)
	a = m.M
	if eN == 0 {
		aH = S
		aI = x
		goto m
	}
	iB = x << 2
	eO = Fn2360(m, S, iB+4)
	a = m.M
	if eO == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
		Fn2361(m, eN)
		a = m.M
		fg = x
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(eO+iB))) = eN
	bl = eO
	bm = x + 1
	goto ap
I:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if iV < 1 {
		goto bd
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e1 = 0
	T = cN
	y = cO
fm:
	br = *(*int32)(unsafe.Add(a, uint32(qk+e1<<2)))
	iW = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if iW < 1 {
		goto fn
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	e2 = ql
	iX = iW
fo:
	iY = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	cP = *(*int32)(unsafe.Add(a, uint32(iY)))
	if cP == 0 {
		bs = e3
		bt = cP
		goto at
	}
	if cP != e3 {
		bs = e3
		bt = cP
		goto at
	}
	iZ = 4
	e4 = iY + iZ
	e5 = br + iZ
fp:
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if cQ == 0 {
		bs = e6
		bt = cQ
		goto at
	}
	i0 = 4
	if cQ == e6 {
		e4 = e4 + i0
		e5 = e5 + i0
		goto fp
	}
	bs = e6
	bt = cQ
at:
	if base.B2i32(bs < bt)-base.B2i32(bt < bs) == 0 {
		cT = T
		cU = y
		goto au
	}
	i1 = iX + -1
	if i1 != 0 {
		e2 = e2 + 4
		iX = i1
		goto fo
	}
fn:
	if y < 1 {
		goto fq
	}
	e7 = T
	i2 = y
fr:
	i3 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(br)))
	cR = *(*int32)(unsafe.Add(a, uint32(i3)))
	if cR == 0 {
		bu = e8
		bv = cR
		goto av
	}
	if cR != e8 {
		bu = e8
		bv = cR
		goto av
	}
	i4 = 4
	e9 = i3 + i4
	fa = br + i4
fs:
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cS = *(*int32)(unsafe.Add(a, uint32(e9)))
	if cS == 0 {
		bu = fb
		bv = cS
		goto av
	}
	i5 = 4
	if cS == fb {
		e9 = e9 + i5
		fa = fa + i5
		goto fs
	}
	bu = fb
	bv = cS
av:
	if base.B2i32(bu < bv)-base.B2i32(bv < bu) == 0 {
		cT = T
		cU = y
		goto au
	}
	i6 = i2 + -1
	if i6 != 0 {
		e7 = e7 + 4
		i2 = i6
		goto fr
	}
	if y == 2147483647 {
		aH = T
		aI = y
		goto m
	}
fq:
	if 0 <= y {
		goto ft
	}
	cX = 17003438
	cY = T
	cZ = y
	goto am
fe:
	aF = 17293964
	goto ff
bc:
	iP = 0
	if !(iP <= G) {
		Fn2361(m, ah)
		a = m.M
		U = l0
		V = l1
		W = l2
		X = b
		Y = 1
		Z = iP
		aa = 17003438
		ab = 16789779
		ac = v
		ad = H
		ae = j
		O = N
		goto l
	}
	iQ = 1
	iR = 16789779
	iS = 16952822
	eZ = 0
	e0 = Fn2366(m, aF)
	a = m.M
	if e0 == eZ {
		aJ = iQ
		aK = eZ
		aL = iS
		aM = iR
		aN = G
		goto H
	}
	iT = G << 2
	cM = Fn2360(m, ah, iT+4)
	a = m.M
	if cM == 0 {
		Fn2361(m, e0)
		a = m.M
		aJ = iQ
		aK = eZ
		aL = iS
		aM = iR
		aN = G
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	*(*int32)(unsafe.Add(a, uint32(cM+iT))) = e0
	iU = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	cN = cM
	cO = iU
	goto I
bd:
	cV = b + 64
	i9 = b + 48
	aG = l1 + 112
	qm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if qm < 1 {
		goto fu
	}
	ja = 0
	fe = ja
	jb = ja
fv:
	qn = *(*int32)(unsafe.Add(a, uint32(i9)))
	qo = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo+fe)))
	Fn4463(m, cV, i9, qn, qp)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if qq != 0 {
		goto fw
	}
	jc = jb + 1
	qr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if jc < qr {
		fe = fe + 4
		jb = jc
		goto fv
	}
fu:
	kf = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = kf
	*(*int64)(unsafe.Add(a, uint32(cV))) = kf
fw:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jd == 0 {
		goto fx
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = jd
	aK = qs
	aL = qt
	aM = qu
	aN = qv
	goto H
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	goto bd
au:
	i8 = e1 + 1
	if i8 != iV {
		e1 = i8
		T = cT
		y = cU
		goto fm
	}
	goto fy
ft:
	fc = Fn2366(m, br)
	a = m.M
	if fc == 0 {
		aH = T
		aI = y
		goto m
	}
	i7 = y << 2
	fd = Fn2360(m, T, i7+4)
	a = m.M
	if fd == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
		Fn2361(m, fc)
		a = m.M
		fg = y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(fd+i7))) = fc
	cT = fd
	cU = y + 1
	goto au
fx:
	qw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if qw < 1 {
		goto fz
	}
	je = 0
	ff = je
	jf = je
fA:
	qx = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx+ff)))
	Fn2361(m, qy)
	a = m.M
	jg = jf + 1
	qz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if jg < qz {
		ff = ff + 4
		jf = jg
		goto fA
	}
fz:
	qA = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	Fn2361(m, qA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	re = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(aG))) = re
	cW = 0
	U = l0
	V = l1
	W = l2
	X = b
	Y = cW
	Z = cW
	aa = cW
	ab = cW
	ac = v
	ad = H
	ae = j
	O = N
	goto l
fB:
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if j3 != 0 {
		j5 = j3
		goto be
	}
	Fn4484(m, f+64, c0, fl)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if j4 != 0 {
		j5 = j4
		goto be
	}
	c3 = 0
	ai = bw
	al = f
	by = c3
	bz = c3
	bA = c3
	bB = c3
	goto p
bf:
	m.G0 = af + 32
	goto fB
L:
	kg = 0
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = kg
	*(*int64)(unsafe.Add(a, uint32(bx))) = kg
	goto bf
cj:
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = j0
	if j1 == j0 {
		goto L
	}
	c2 = j1
fC:
	j2 = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	qR = *(*int32)(unsafe.Add(a, uint32(c2)))
	Fn2340(m, qR)
	a = m.M
	Fn2340(m, c2)
	a = m.M
	if j2 != 0 {
		c2 = j2
		goto fC
	}
	goto L
ci:
	*(*int32)(unsafe.Add(a, uint32(bx))) = jY
	rg = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+4)) = rg
	qQ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = qQ
	goto bf
be:
	qS = *(*int32)(unsafe.Add(a, uint32(f)+76))
	qT = *(*int32)(unsafe.Add(a, uint32(f)+72))
	qU = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ai = bw
	al = f
	by = j5
	bz = qS
	bA = qT
	bB = qU
	goto p
}
func Fn4966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ci, c, at, cj, e, j, au, ck, q, av, cl, cm, cn, co, cp int32
	var P, cq, cr, aw, cs, ct, r, cu, f, ax, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, ay, cI, cJ, az, cK, s, cL, aA, Q int32
	var aB, cM, cN, aC, cO, cP, cQ, cR, cS, R, t, cT, aD, aE, S, cU int32
	var cV, aF, cW, cX, T, u, aG, U, aH, aI, aJ, cY, cZ, V, aK, c0 int32
	var c1, c2, c3, k, c4, c5, c6, c7, c8, aL, aM, n, aN, c9, W, da int32
	var db, dc, X, aO, dd, de, df, dg, dh, di, v, aP, Y, aQ, aR, aS int32
	var dj, dk, Z, aT, w, dl, aU, aa, aV, dm, dn, aW, do, x, dp, aX int32
	var ab, aY, dq, dr, aZ, ds, a0, dt, du, dv, a1, dw, dx, dy, a2, dz int32
	var dA, dB, dC, dD, dE, dF, y, dG, g, a3, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, a4, dU, dV, a5, a6, dW, a7, dX, a8 int32
	var dY, dZ, d0, d1, d2, d3, d4, a9, d5, ba, d6, d7, d8, bb, d9, ea int32
	var z, eb, h, bc, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, bd, ep, eq, be, er, es, bf, et, bg, eu, ev, ew, ex, ey, ez int32
	var eA, bh, eB, bi, eC, eD, eE, bj, eF, eG, A, eH, i, bk, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, bl, eV, eW, bm, ac int32
	var ad, bn, eX, eY, eZ, e0, e1, e2, e3, bo, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, bp, fd, fe, ff, fg, fh, bq, fi, fj, fk, fl, B, fm int32
	var br, ae, bs, fn, fo, bt, fp, fq, fr, C, fs, bu, af, ft, fu, bv int32
	var fv, bw, D, bx, by, bz, ag, bA, o, bB, fw, fx, fy, fz, fA, fB int32
	var ah, bC, bD, fC, fD, fE, bE, ai, bF, E, bG, bH, aj, bI, bJ, fF int32
	var fG, fH, ak, bK, fI, fJ, bL, fK, fL, fM, bM, fN, F, fO, bN, al int32
	var bO, fP, fQ, bP, fR, G, fS, bQ, am, bR, fT, fU, bS, fV, fW, fX int32
	var fY, fZ, bT, f0, H, an, f1, f2, bU, f3, f4, f5, f6, f7, bV, f8 int32
	var f9, I, ga, gb, gc, gd, ge, gf, gg, gh, bW, gi, bX, gj, bY, gk int32
	var gl, gm, gn, gp, gq, gr, J, bZ, b0, K, l, gs, p, gt, gu, gv int32
	var gw, gx, gy, b1, gz, gA, gB, b2, gC, b3, b4, gD, gE, gF, ao, gG int32
	var b5, gH, b6, L, b7, ap, b8, gI, b9, gJ, ca, gK, aq, gL, cb, gM int32
	var gN, gO, gP, gQ, N, gR, cc, ar, cd, gS, gT, ce, gU, O, gV, cf int32
	var as, cg, gW, gX, ch, gY, gZ, g0, b int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cs, cx, cA, cC, cE, dJ, dM, dO, dQ, ee, eh, ej, el, eK, eN
	_, _ = eP, eR
	d = 0
	ci = m.G0
	c = ci - 128
	m.G0 = c
	at = 16886299
	cj = m.G0
	e = cj - 112
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(j+788)))
	if uint32(au) <= uint32(e) {
		P = d
		goto m
	}
	if uint32(e) < uint32(au+-16384) {
		P = d
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if uint32(e) < uint32(ck) {
		goto z
	}
	q = j + 44
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	cl = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	cm = base.I32_div_s(cl-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, _consts[71]))
	co = Fn4108(m, j, cn, 16857192, e+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cp + -1
A:
	P = base.B2i32(av == 0)
m:
	m.G0 = e + 112
	if P != 0 {
		b = d
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ct + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	case 15:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	case 18:
		goto T
	case 19:
		goto U
	case 20:
		goto V
	default:
	case 22:
		goto W
	case 23:
		goto X
	case 24:
		goto Y
	case 25:
		goto Z
	case 26:
		goto aa
	case 27:
		goto ab
	case 28:
		goto ac
	}
b:
	b = 1
a:
	m.G0 = c + 128
	return b
z:
	cq = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	cr = base.I32_div_s(cq-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	aw = e + 32
	cs = Fn12657(m, aw, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g0 = Fn4966(m, l0, gZ)
	a = m.M
	if g0 == 0 {
		b = d
		goto a
	}
	goto b
ab:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O == 0 {
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if gV < 1 {
		goto b
	}
	cf = 0
	as = O + 8
	cg = cf
ad:
	gW = *(*int32)(unsafe.Add(a, uint32(as)))
	gX = Fn4966(m, l0, gW)
	a = m.M
	if gX == 0 {
		b = cf
		goto a
	}
	ch = cg + 1
	gY = *(*int32)(unsafe.Add(a, uint32(O)))
	if gY <= ch {
		goto b
	}
	as = as + 4
	cg = ch
	goto ad
aa:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 0 {
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(N)))
	if gR < 1 {
		goto b
	}
	cc = 0
	ar = N + 8
	cd = cc
ae:
	gS = *(*int32)(unsafe.Add(a, uint32(ar)))
	gT = Fn4966(m, l0, gS)
	a = m.M
	if gT == 0 {
		b = cc
		goto a
	}
	ce = cd + 1
	gU = *(*int32)(unsafe.Add(a, uint32(N)))
	if gU <= ce {
		goto b
	}
	ar = ar + 4
	cd = ce
	goto ae
Z:
	gl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+61))))
	if gm&32 != 0 {
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gr
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bZ = l1 + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g6
	if b0 == 1 {
		goto af
	}
	K = 2
ag:
	l = c + 48
	gs = m.G0
	p = gs - 16
	m.G0 = p
	if K&134 == 0 {
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	switch b0 + -2 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
g:
	if uint32(K) < 1024 {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(gC+36)))
	if b3 == 0 {
		goto n
	}
	b4 = 0
	gD = Fn2469(m, b3, J)
	a = m.M
	if gD < b4 {
		ao = b4
		goto o
	}
n:
	gE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g7 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(p))) = g8
	gF = Fn4969(m, l0, J, K, gE, p)
	a = m.M
	ao = gF
o:
	m.G0 = p + 16
	if ao == 0 {
		b = d
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gG != 1 {
		goto b
	}
	b5 = 4
	gH = *(*int32)(unsafe.Add(a, uint32(l0+b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(gH+40)))
	if uint32(b6+-3) < uint32(b5) {
		goto aj
	}
	if b6 != 0 {
		goto b
	}
aj:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b7 = 16867604
	ap = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if b8&64 == ap {
		aq = ap
		goto p
	}
	gI = Fn12685(m, b7)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if gI != b9 {
		aq = ap
		goto p
	}
	if b8&32 == 0 {
		goto ak
	}
	ca = L + 20
al:
	gK = Fn12675(m, ca, b7, b9)
	a = m.M
	aq = base.B2i32(gK == 0)
p:
	if aq == 0 {
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	cb = 32
	gM = *(*int32)(unsafe.Add(a, uint32(l1+cb)))
	gN = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	gO = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = gN
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = gL
	gP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ha
	gQ = Fn4969(m, l0, 20277432, 16, gP, c+cb)
	a = m.M
	if gQ != 0 {
		goto b
	}
	b = d
	goto a
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bW == 0 {
		goto am
	}
	gi = Fn4966(m, l0, bW)
	a = m.M
	if gi == 0 {
		b = d
		goto a
	}
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bX == 0 {
		goto an
	}
	gj = Fn4966(m, l0, bX)
	a = m.M
	if gj == 0 {
		b = d
		goto a
	}
an:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bY == 0 {
		goto b
	}
	gk = Fn4966(m, l0, bY)
	a = m.M
	if gk != 0 {
		goto b
	}
	b = d
	goto a
Y:
	gg = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gh = Fn4966(m, l0, gg)
	a = m.M
	if gh != 0 {
		goto b
	}
	b = d
	goto a
X:
	gc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gd = Fn4966(m, l0, gc)
	a = m.M
	if gd == 0 {
		b = d
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	gf = Fn4966(m, l0, ge)
	a = m.M
	if gf != 0 {
		goto b
	}
	b = d
	goto a
W:
	fW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fZ
	bT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	g3 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g4
	H = c + 16
	an = 1
	switch f0 + -2 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		I = an
	}
h:
	if I == 0 {
		b = d
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gb = Fn4966(m, l0, ga)
	a = m.M
	if gb != 0 {
		goto b
	}
	b = d
	goto a
V:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if G == 0 {
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(G)))
	if fS < 1 {
		goto b
	}
	bQ = 0
	am = G + 8
	bR = bQ
aq:
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	fU = Fn4966(m, l0, fT)
	a = m.M
	if fU == 0 {
		b = bQ
		goto a
	}
	bS = bR + 1
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if fV <= bS {
		goto b
	}
	am = am + 4
	bR = bS
	goto aq
U:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(F)))
	if fO < 1 {
		goto b
	}
	bN = 0
	al = F + 8
	bO = bN
ar:
	fP = *(*int32)(unsafe.Add(a, uint32(al)))
	fQ = Fn4966(m, l0, fP)
	a = m.M
	if fQ == 0 {
		b = bN
		goto a
	}
	bP = bO + 1
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	if fR <= bP {
		goto b
	}
	al = al + 4
	bO = bP
	goto ar
T:
	fL = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fM = Fn4966(m, l0, fL)
	a = m.M
	if fM == 0 {
		b = d
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bM == 0 {
		goto b
	}
	fN = Fn4966(m, l0, bM)
	a = m.M
	if fN != 0 {
		goto b
	}
	b = d
	goto a
S:
	fI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fJ = Fn4966(m, l0, fI)
	a = m.M
	if fJ == 0 {
		b = d
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bL == 0 {
		goto b
	}
	fK = Fn4966(m, l0, bL)
	a = m.M
	if fK != 0 {
		goto b
	}
	b = d
	goto a
R:
	fq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fr = Fn4966(m, l0, fq)
	a = m.M
	if fr == 0 {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if C == 0 {
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(C)))
	if fs < 1 {
		goto i
	}
	bu = 0
	af = C + 8
as:
	ft = *(*int32)(unsafe.Add(a, uint32(af)))
	fu = Fn4966(m, l0, ft)
	a = m.M
	if fu == 0 {
		goto at
	}
	bv = bu + 1
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	if fv <= bv {
		goto i
	}
	bu = bv
	af = af + 4
	goto as
Q:
	fk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fl = Fn4966(m, l0, fk)
	a = m.M
	if fl == 0 {
		b = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if B == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if fm < 1 {
		goto b
	}
	br = 0
	ae = B + 8
	bs = br
au:
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	fo = Fn4966(m, l0, fn)
	a = m.M
	if fo == 0 {
		b = br
		goto a
	}
	bt = bs + 1
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if fp <= bt {
		goto b
	}
	ae = ae + 4
	bs = bt
	goto au
N:
	A = 16886711
	eH = m.G0
	i = eH - 64
	m.G0 = i
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(bk+40)))
	switch eI + -3 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	default:
		bm = 1
	}
az:
	m.G0 = i + 64
	if bm == 0 {
		b = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+40)))
	bn = 32
	eX = *(*int32)(unsafe.Add(a, uint32(l0+bn)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+1)))
	if eY&bn == 0 {
		goto aA
	}
	if ad == 2 {
		goto j
	}
aA:
	if uint32(ad+-3) < 4 {
		goto q
	}
	if ad == 0 {
		goto aB
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, e0, 16880054)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bo = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4157(m, e1, e2, e3+bo, e4, e5+bo)
	a = m.M
	b = eZ
	goto a
P:
	z = 16887142
	eb = m.G0
	h = eb - 64
	m.G0 = h
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(bc+40)))
	switch ec + -3 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	default:
		be = 1
	}
aG:
	m.G0 = h + 64
	if be == 0 {
		b = d
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	es = Fn4966(m, l0, er)
	a = m.M
	if es == 0 {
		b = d
		goto a
	}
	bf = l0 + 4
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = et + 52
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ev = eu | 1
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(bf)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+56)))
	if ex == 0 {
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, _consts[72]))
	ez = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+56)))
	bh = eA + -1
	if 2 < uint32(bh) {
		bi = 16886778
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[73])))
	bi = eB
aH:
	Fn4116(m, ey, bi)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	eE = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bj = 1
	eF = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, eC, eD, eE+bj, eF, eG+bj)
	a = m.M
	b = d
	goto a
O:
	y = 16887142
	dG = m.G0
	g = dG - 64
	m.G0 = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dH = *(*int32)(unsafe.Add(a, uint32(a3+40)))
	switch dH + -3 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	default:
		a5 = 1
	}
aM:
	m.G0 = g + 64
	if a5 == 0 {
		b = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a6 == 0 {
		goto aN
	}
	dW = Fn4966(m, l0, a6)
	a = m.M
	if dW == 0 {
		b = d
		goto a
	}
aN:
	a7 = l0 + 4
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dX + 52
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dZ = dY | 1
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+56)))
	if d1 == 0 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[72]))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+56)))
	a9 = d4 + -1
	if 2 < uint32(a9) {
		ba = 16886778
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[73])))
	ba = d5
aO:
	Fn4116(m, d2, ba)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ea = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, d6, d7, d8+bb, d9, ea+bb)
	a = m.M
	b = d
	goto a
L:
	dC = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dF = Fn4988(m, l0, l1, 20274996, dC, dD, dE)
	a = m.M
	if dF != 0 {
		goto b
	}
	b = d
	goto a
K:
	a2 = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dB = Fn4988(m, l0, l1, 20275184, dz, dA, a2)
	a = m.M
	if dB != 0 {
		goto b
	}
	b = a2
	goto a
J:
	a1 = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dx = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dy = Fn4988(m, l0, l1, 20275092, dw, dx, a1)
	a = m.M
	if dy != 0 {
		goto b
	}
	b = a1
	goto a
M:
	a0 = 0
	dt = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	du = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dv = Fn4988(m, l0, l1, 20275028, dt, du, a0)
	a = m.M
	if dv != 0 {
		goto b
	}
	b = a0
	goto a
I:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if dp < 1 {
		goto b
	}
	aX = 0
	ab = x + 8
	aY = aX
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	dr = Fn4966(m, l0, dq)
	a = m.M
	if dr == 0 {
		b = aX
		goto a
	}
	aZ = aY + 1
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if ds <= aZ {
		goto b
	}
	ab = ab + 4
	aY = aZ
	goto aP
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if aP < 1 {
		goto k
	}
	Y = v + 8
	aQ = aP
	aR = 0
aQ:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS == 0 {
		Z = aQ
		goto r
	}
	dj = Fn4966(m, l0, aS)
	a = m.M
	if dj != 0 {
		goto aR
	}
	b = 0
	goto a
G:
	dd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	de = Fn4966(m, l0, dd)
	a = m.M
	if de == 0 {
		b = d
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dg = Fn4966(m, l0, df)
	a = m.M
	if dg == 0 {
		b = d
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	di = Fn4966(m, l0, dh)
	a = m.M
	if di != 0 {
		goto b
	}
	b = d
	goto a
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if t == 0 {
		T = R
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if cT < 1 {
		T = R
		goto s
	}
	aD = 0
	aE = aD
	S = t + 8
aS:
	cU = *(*int32)(unsafe.Add(a, uint32(S)))
	cV = Fn4966(m, l0, cU)
	a = m.M
	if cV == 0 {
		b = aD
		goto a
	}
	aF = aE + 1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if aF < cW {
		aE = aF
		S = S + 4
		goto aS
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = cX
s:
	u = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if u == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG < 1 {
		goto l
	}
	U = u + 8
	aH = aG
	aI = 0
aT:
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aJ == 0 {
		V = aH
		goto t
	}
	cY = Fn4966(m, l0, aJ)
	a = m.M
	if cY != 0 {
		goto aU
	}
	b = 0
	goto a
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cQ = Fn4966(m, l0, cP)
	a = m.M
	if cQ == 0 {
		b = d
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cS = Fn4966(m, l0, cR)
	a = m.M
	if cS != 0 {
		goto b
	}
	b = d
	goto a
B:
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL < 1 {
		goto b
	}
	aA = 0
	Q = s + 8
	aB = aA
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	cN = Fn4966(m, l0, cM)
	a = m.M
	if cN == 0 {
		b = aA
		goto a
	}
	aC = aB + 1
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if cO <= aC {
		goto b
	}
	Q = Q + 4
	aB = aC
	goto aV
C:
	r = 16887181
	cu = m.G0
	f = cu - 64
	m.G0 = f
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax+40)))
	switch cv + -3 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	default:
		az = 1
	}
a0:
	m.G0 = f + 64
	if az == 0 {
		b = d
		goto a
	}
	cK = Fn4987(m, l0, l1)
	a = m.M
	if cK != 0 {
		goto b
	}
	b = d
	goto a
c:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ay = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, cF, cG, cH+ay, cI, cJ+ay)
	a = m.M
	az = 0
	goto a0
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = r
	cD = *(*int32)(unsafe.Add(a, _consts[72]))
	cE = Fn4103(m, cD, 16959491, f+48)
	a = m.M
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	cB = *(*int32)(unsafe.Add(a, _consts[72]))
	cC = Fn4103(m, cB, 16847336, f+32)
	a = m.M
	goto c
aZ:
	cy = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cy
	cz = *(*int32)(unsafe.Add(a, _consts[72]))
	cA = Fn4103(m, cz, 16858603, f+16)
	a = m.M
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	cw = *(*int32)(unsafe.Add(a, _consts[72]))
	cx = Fn4103(m, cw, 16880957, f)
	a = m.M
	goto c
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c3
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c))) = g2
	k = 0
	c4 = Fn4968(m, l0, 20275060, k, l1, c)
	a = m.M
	if c4 == k {
		b = k
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c6 = Fn4974(m, l0, c5)
	a = m.M
	if c6 == 0 {
		b = k
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c8 = Fn4966(m, l0, c7)
	a = m.M
	if c8 == 0 {
		b = k
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if n != 0 {
		goto a1
	}
	aO = 1
a2:
	if aO != 0 {
		goto b
	}
	b = k
	goto a
t:
	aK = aI + 1
	if aK < V {
		U = U + 4
		aH = V
		aI = aK
		goto aT
	}
	goto l
aU:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	V = cZ
	goto t
a1:
	aN = 0
	c9 = Fn1573(m, aM, n+-1, n, aN)
	a = m.M
	if c9 < aN {
		X = aL
		goto u
	}
	W = 1
	if n == W {
		X = W
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	db = *(*int32)(unsafe.Add(a, uint32(da+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+n<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = dc
	X = W
u:
	aO = X
	goto a2
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if w == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if dl < 1 {
		goto b
	}
	aU = 0
	aa = w + 8
	aV = aU
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	dn = Fn4966(m, l0, dm)
	a = m.M
	if dn == 0 {
		b = aU
		goto a
	}
	aW = aV + 1
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if do <= aW {
		goto b
	}
	aa = aa + 4
	aV = aW
	goto a3
r:
	aT = aR + 1
	if aT < Z {
		Y = Y + 4
		aQ = Z
		aR = aT
		goto aQ
	}
	goto k
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = dk
	goto r
d:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	dT = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a4 = 1
	dU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, dR, dS, dT+a4, dU, dV+a4)
	a = m.M
	a5 = 0
	goto aM
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	dP = *(*int32)(unsafe.Add(a, _consts[72]))
	dQ = Fn4103(m, dP, 16959491, g+48)
	a = m.M
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	dN = *(*int32)(unsafe.Add(a, _consts[72]))
	dO = Fn4103(m, dN, 16847336, g+32)
	a = m.M
	goto d
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(a3+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dK
	dL = *(*int32)(unsafe.Add(a, _consts[72]))
	dM = Fn4103(m, dL, 16858603, g+16)
	a = m.M
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	dI = *(*int32)(unsafe.Add(a, _consts[72]))
	dJ = Fn4103(m, dI, 16880957, g)
	a = m.M
	goto d
e:
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	eo = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bd = 1
	ep = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, em, en, eo+bd, ep, eq+bd)
	a = m.M
	be = 0
	goto aG
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = z
	ek = *(*int32)(unsafe.Add(a, _consts[72]))
	el = Fn4103(m, ek, 16959491, h+48)
	a = m.M
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	ei = *(*int32)(unsafe.Add(a, _consts[72]))
	ej = Fn4103(m, ei, 16847336, h+32)
	a = m.M
	goto e
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[72]))
	eh = Fn4103(m, eg, 16858603, h+16)
	a = m.M
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	ed = *(*int32)(unsafe.Add(a, _consts[72]))
	ee = Fn4103(m, ed, 16880957, h)
	a = m.M
	goto e
f:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	eU = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bl = 1
	eV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4160(m, eS, eT, eU+bl, eV, eW+bl)
	a = m.M
	bm = 0
	goto az
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = A
	eQ = *(*int32)(unsafe.Add(a, _consts[72]))
	eR = Fn4103(m, eQ, 16959491, i+48)
	a = m.M
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	eO = *(*int32)(unsafe.Add(a, _consts[72]))
	eP = Fn4103(m, eO, 16847336, i+32)
	a = m.M
	goto f
ay:
	eL = *(*int32)(unsafe.Add(a, uint32(bk+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = eL
	eM = *(*int32)(unsafe.Add(a, _consts[72]))
	eN = Fn4103(m, eM, 16858603, i+16)
	a = m.M
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	eJ = *(*int32)(unsafe.Add(a, _consts[72]))
	eK = Fn4103(m, eJ, 16880957, i)
	a = m.M
	goto f
j:
	ff = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fg = Fn4966(m, l0, ff)
	a = m.M
	if fg == 0 {
		b = d
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bq = fh + 52
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	fj = fi | 2
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fj)
	goto b
q:
	e7 = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	if e7 != 0 {
		goto j
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, e9, 16880205)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	fb = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	fc = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bp = 1
	fd = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fe = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4157(m, fa, fb, fc+bp, fd, fe+bp)
	a = m.M
	b = e8
	goto a
aB:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+52))))
	if e6&2 != 0 {
		goto j
	}
	goto q
i:
	bw = l1 + 12
	D = *(*int32)(unsafe.Add(a, uint32(bw)))
	if D != 0 {
		goto a4
	}
	bF = 1
a5:
	if bF == 0 {
		b = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	if E == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if bG < 1 {
		goto b
	}
	bH = 0
	aj = E + 8
	bI = bG
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bJ == 0 {
		ak = bI
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	fG = Fn4966(m, l0, fF)
	a = m.M
	if fG != 0 {
		goto a7
	}
	b = 0
	goto a
at:
	b = 0
	goto a
a4:
	bx = 1
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if by < bx {
		ai = bx
		goto w
	}
	bz = by
	ag = D + 8
	bA = 0
a8:
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if bB == 0 {
		ah = bz
		goto a9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(o+20)))
	fx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	fy = *(*int32)(unsafe.Add(a, uint32(o+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(o+8)))
	fA = Fn3172(m, bB, 16966298)
	a = m.M
	if fA != 0 {
		goto ba
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = fB
a9:
	bC = 1
	bD = bA + bC
	if bD < ah {
		bz = ah
		ag = ag + 4
		bA = bD
		goto a8
	}
	ai = bC
w:
	bF = ai
	goto a5
ba:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, fD, 16966257)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = 1
	Fn4160(m, fE, fz, fx+bE, fy, fw+bE)
	a = m.M
	ai = fC
	goto w
v:
	bK = bH + 1
	if bK < ak {
		bH = bK
		aj = aj + 4
		bI = ak
		goto a6
	}
	goto b
a7:
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = fH
	goto v
x:
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, f4, bU)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f6 = *(*int32)(unsafe.Add(a, uint32(H)))
	f7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bV = 1
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn4160(m, f5, f6, f7+bV, f8, f9+bV)
	a = m.M
	I = f3
	goto h
ap:
	f2 = Fn3172(m, bT, 16966298)
	a = m.M
	if f2 == 0 {
		I = an
		goto h
	}
	bU = 16966284
	goto x
ao:
	f1 = Fn3172(m, bT, 16966298)
	a = m.M
	if f1 == 0 {
		I = an
		goto h
	}
	bU = 16966257
	goto x
af:
	K = 16
	goto ag
y:
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, gA, b1)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = 1
	Fn4160(m, gB, gw, gu+b2, gv, gt+b2)
	a = m.M
	ao = gz
	goto o
ai:
	gy = Fn3172(m, J, 16966298)
	a = m.M
	if gy == 0 {
		goto g
	}
	b1 = 16966284
	goto y
ah:
	gx = Fn3172(m, J, 16966298)
	a = m.M
	if gx == 0 {
		goto g
	}
	b1 = 16966257
	goto y
ak:
	gJ = *(*int32)(unsafe.Add(a, uint32(L+28)))
	ca = gJ
	goto al
}
func Fn4987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, b, I, a3, J, a4, a5, a6, a7, a8, K, a9, ba, bb, L, d int32
	var c, N, O, bc, P, y, bd, z, A, e, be, bf, bg, j, Q, R int32
	var S, T, h, U, V, bh, bi, W, X, B, Y, Z, bj, bk, k, aa int32
	var ab, l, ac, bl, bm, bn, bo, bp, bq, n, ad, ae, af, ag, i, ah int32
	var ai, br, bs, aj, ak, C, al, am, bt, bu, o, an, ao, p, ap, aq int32
	var ar, as, bv, bw, bx, by, at, bz, D, au, bA, av, bB, aw, bC, v int32
	var bD, f, ax, ay, bE, E, az, aA, aB, bF, aC, aD, aE, aF, aG, F int32
	var bG, bH, bI, bJ, q, bK, bL, bM, aH, aI, r, bN, bO, bP, bQ, bR int32
	var aJ, bS, aK, bT, aL, bU, aM, bV, bW, bX, bY, bZ, b0, b1, w, b2 int32
	var aN, g, aO, aP, b3, G, aQ, aR, aS, b4, aT, aU, aV, aW, aX, H int32
	var b5, b6, b7, b8, s, b9, ca, cb, aY, aZ, t, cc, cd, ce, cf, cg int32
	var a0, x, ch, ci, cj, ck, cl, cm, a1, cn, co, cp, cq, cr, cs, u int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	_, _, _ = a5, bn, cj
	a2 = m.G0
	b = a2 - 208
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(I+64)))
	if a3 < 1 {
		goto D
	}
	J = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	a5 = Fn4103(m, a4, 16887066, J)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	K = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4157(m, a6, a7, a8+K, a9, ba+K)
	a = m.M
	u = J
b:
	m.G0 = b + 208
	return u
D:
	bb = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if bb == 0 {
		goto h
	}
	L = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	c = *(*int32)(unsafe.Add(a, uint32(d+L)))
	N = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = O
	y = bc
E:
	bd = *(*int32)(unsafe.Add(a, uint32(P+12)))
	z = bd + y<<2 + -4
	A = y + -1
F:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	be = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if be == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bg = m.G0
	j = bg - 16
	m.G0 = j
	Q = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if Q == 0 {
		goto i
	}
	R = Fn2466(m, Q, c)
	a = m.M
	if R < 0 {
		goto j
	}
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		h = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
	h = c
k:
	U = 0
	V = 12
	bh = *(*int32)(unsafe.Add(a, uint32(e+V)))
	bi = Fn1799(m, bh, h, j+V)
	a = m.M
	if bi < U {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == 0 {
		k = U
		goto m
	}
	X = Fn1654(m, W)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
n:
	if -1 < X {
		k = X
		goto m
	}
	bj = Fn4117(m)
	a = m.M
	if bj != 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, bk, 16892806)
	a = m.M
l:
	k = -1
m:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		l = k
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		l = k
		goto f
	}
	Fn2144(m, h)
	a = m.M
	l = k
f:
	m.G0 = j + 16
	if l < 0 {
		goto a
	}
	ac = 514
	if l&ac == ac {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	P = bl
	y = A
	goto E
h:
	cp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cq = Fn4966(m, l0, cp)
	a = m.M
	if cq != 0 {
		goto I
	}
	u = 0
	goto b
a:
	u = 0
	goto b
o:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cm = *(*int32)(unsafe.Add(a, uint32(d+24)))
	a1 = 1
	cn = *(*int32)(unsafe.Add(a, uint32(d+28)))
	co = *(*int32)(unsafe.Add(a, uint32(d+32)))
	Fn4157(m, ck, cl, cm+a1, cn, co+a1)
	a = m.M
	goto a
c:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[72]))
	cj = Fn4103(m, ci, x, ch)
	a = m.M
	goto o
J:
	x = 16959544
	goto c
K:
	x = 16784102
	goto c
L:
	x = 16944539
	goto c
M:
	x = 16847374
	goto c
p:
	if a0 != 0 {
		goto h
	}
	u = 0
	goto b
N:
	aJ = d + 24
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = d + 32
	bT = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = d + 20
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = d + 28
	bV = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	bW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	bX = Fn4969(m, l0, c, 1, bW, b+96)
	a = m.M
	if bX == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	cD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	w = b + 80
	b2 = m.G0
	aN = 32
	g = b2 - aN
	m.G0 = g
	aO = l0 + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP+aN)))
	if b3 != 0 {
		aS = aP
		goto O
	}
	G = 0
	aQ = Fn1558(m, G)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aR+32))) = aQ
	if aQ == G {
		t = G
		goto d
	}
	aS = aR
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+36)))
	if aT == 0 {
		goto q
	}
	aU = 0
	aV = Fn2466(m, aT, c)
	a = m.M
	if aV < aU {
		t = aU
		goto d
	}
	if aV != 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		H = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	H = c
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	s = Fn4647(m, 17030185, g)
	a = m.M
	if s != 0 {
		goto P
	}
	t = 0
d:
	m.G0 = g + 32
	if t == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	cF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	cg = Fn4969(m, l0, c, 1, e, b+64)
	a = m.M
	a0 = cg
	goto p
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bq = m.G0
	n = bq - 16
	m.G0 = n
	ad = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if ad == 0 {
		goto s
	}
	ae = Fn2466(m, ad, c)
	a = m.M
	if ae < 0 {
		goto t
	}
	if ae != 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	i = c
u:
	ah = 0
	ai = 12
	br = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	bs = Fn1799(m, br, i, n+ai)
	a = m.M
	if bs < ah {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aj == 0 {
		o = ah
		goto w
	}
	ak = Fn1654(m, aj)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	if am != 0 {
		goto x
	}
	Fn2144(m, C)
	a = m.M
x:
	if -1 < ak {
		o = ak
		goto w
	}
	bt = Fn4117(m)
	a = m.M
	if bt != 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, bu, 16892806)
	a = m.M
v:
	o = -1
w:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		p = o
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		p = o
		goto g
	}
	Fn2144(m, i)
	a = m.M
	p = o
g:
	m.G0 = n + 16
	if p < 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+28)))
	as = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if p&1 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	bw = Fn4969(m, l0, c, 1, bv, b+48)
	a = m.M
	if bw != 0 {
		goto y
	}
	goto a
G:
	bo = *(*int32)(unsafe.Add(a, uint32(e+40)))
	switch bo {
	case 0:
		goto Q
	case 1:
		goto K
	case 2:
		goto N
	default:
		z = z + -4
		A = A + -1
		goto F
	case 4:
		goto M
	case 5:
		goto J
	case 6:
		goto L
	}
j:
	l = -1
	goto f
i:
	T = Fn4998(m, bf, c)
	a = m.M
	if T != 0 {
		h = T
		goto k
	}
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bm = *(*int32)(unsafe.Add(a, _consts[72]))
	bn = Fn4103(m, bm, 17049850, b+112)
	a = m.M
	goto o
t:
	p = -1
	goto g
s:
	ag = Fn4998(m, bp, c)
	a = m.M
	if ag != 0 {
		i = ag
		goto u
	}
	goto t
y:
	at = d + 24
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	D = 32
	au = d + D
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	av = d + 20
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	aw = d + 28
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	cx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	v = b + 16
	bD = m.G0
	f = bD - D
	m.G0 = f
	ax = l0 + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay+D)))
	if bE != 0 {
		aB = ay
		goto S
	}
	E = 0
	az = Fn1558(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aA+32))) = az
	if az == E {
		r = E
		goto e
	}
	aB = aA
S:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	if aC == 0 {
		goto z
	}
	aD = 0
	aE = Fn2466(m, aC, c)
	a = m.M
	if aE < aD {
		r = aD
		goto e
	}
	if aE != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		F = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	F = c
A:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	q = Fn4647(m, 17030185, f)
	a = m.M
	if q != 0 {
		goto T
	}
	r = 0
e:
	m.G0 = f + 32
	if r == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	cz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	bR = Fn4969(m, l0, c, 2, e, b)
	a = m.M
	a0 = bR
	goto p
R:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	by = Fn4969(m, l0, c, 8, bx, b+32)
	a = m.M
	if by == 0 {
		goto a
	}
	goto y
z:
	aG = Fn4998(m, bF, c)
	a = m.M
	if aG != 0 {
		F = aG
		goto A
	}
	r = 0
	goto e
T:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+32)))
	bM = Fn1567(m, bL, q)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto B
	}
	Fn2144(m, q)
	a = m.M
B:
	r = base.B2i32(bM == 0)
	goto e
q:
	aX = Fn4998(m, b4, c)
	a = m.M
	if aX != 0 {
		H = aX
		goto r
	}
	t = 0
	goto d
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	cb = Fn1567(m, ca, s)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto C
	}
	Fn2144(m, s)
	a = m.M
C:
	t = base.B2i32(cb == 0)
	goto d
I:
	cr = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cs = Fn4966(m, l0, cr)
	a = m.M
	u = cs
	goto b
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, a2, P, b, Q, R, a3, S, a4, a5, T, t, a6, a7, a8, U int32
	var a9, ba, V, bb, bc, bd, u, d, W, be, bf, X, l, Y, bg, v int32
	var bh, Z, w, aa, bi, bj, bk, bl, bm, D, ab, n, E, bn, bo, bp int32
	var bq, f, ac, ad, ae, af, br, ag, bs, ah, bt, ai, bu, bv, aj, ak int32
	var bw, i, al, bx, by, e, am, an, bz, bA, ao, F, ap, bB, aq, bC int32
	var ar, bD, G, bE, H, bF, bG, bH, as, at, au, av, g, j, I, aw int32
	var bI, bJ, bK, o, ax, ay, az, bL, p, bM, bN, bO, aA, bP, aB, bQ int32
	var bR, bS, bT, bU, aC, bV, bW, x, bX, aD, J, aE, bY, bZ, aF, b0 int32
	var q, y, b1, aG, z, b2, aH, b3, b4, K, b5, b6, b7, aI, b8, b9 int32
	var ca, aJ, cb, cc, cd, ce, aK, cf, A, cg, aL, L, aM, ch, ci, aN int32
	var cj, ck, cl, aO, cm, cn, co, cp, N, cq, aP, aQ, cr, aR, cs, ct int32
	var cu, O, h, k, aS, cv, cw, cx, r, aT, aU, aV, cy, s, cz, cA int32
	var cB, aW, B, aX, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aY, cL, cM int32
	var aZ, cN, cO, c int32
	var cP, cQ, a0, a1, cR, cS int64
	C = 0
	a2 = m.G0
	P = 64
	b = a2 - P
	m.G0 = b
	Q = 4
	R = l0 + Q
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a3 + P
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a4 + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = l3 + 8
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = *(*int32)(unsafe.Add(a, uint32(t+Q)))
	a7 = Fn4966(m, l0, a6)
	a = m.M
	if a7 == C {
		c = C
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	U = a8 + 64
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + -1
	if l2 == 0 {
		c = C
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	V = 32
	bb = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	cP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	u = 0
	d = Fn4963(m, l0, l2, u, l1, b+V)
	a = m.M
	if d == u {
		c = u
		goto a
	}
	W = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bf = Fn1567(m, be, d)
	a = m.M
	if bf < W {
		f = W
		goto b
	}
	X = l0 + 4
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
		goto e
	}
	Y = 64
	bg = *(*int32)(unsafe.Add(a, uint32(l+Y)))
	*(*int32)(unsafe.Add(a, uint32(d+Y))) = bg
	v = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if v == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bh == 1 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d+36))) = v
e:
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	w = 1
	aa = *(*int32)(unsafe.Add(a, uint32(d+40)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+3)))
	if bj&w == 0 {
		goto q
	}
	if aa == 3 {
		f = w
		goto b
	}
q:
	if aa != 2 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bk
r:
	if l == 0 {
		f = w
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bm = Fn1567(m, bl, d)
	a = m.M
	if -1 < bm {
		f = w
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = D
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if n == D {
		f = D
		goto b
	}
	E = 0
	bn = Fn1573(m, ab, n+-1, n, E)
	a = m.M
	if n == 1 {
		f = E
		goto b
	}
	if bn < 0 {
		f = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+n<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bq
	f = 0
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	if f == 0 {
		c = u
		goto a
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = br + -9
	if 2 < uint32(ag) {
		ah = ae
		goto s
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[75]))))
	ah = bs
s:
	*(*int32)(unsafe.Add(a, uint32(af+56))) = ah
	bt = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bt == 0 {
		goto t
	}
	ai = af + 52
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bv = bu | 2
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bv)
t:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = b + 16
	bw = m.G0
	i = bw - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	al = i + 12
	Fn2994(m, al)
	a = m.M
	bx = Fn3065(m, al, 16956740, ak)
	a = m.M
	if -1 < bx {
		goto u
	}
	Fn2998(m, i+12)
	a = m.M
	e = 0
v:
	m.G0 = i + 48
	if e == 0 {
		goto w
	}
	am = l0 + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	a0 = *(*int64)(unsafe.Add(a, uint32(an+76)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(an+68)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = 16966298
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ap&64 == F {
		G = F
		goto h
	}
	bB = Fn12685(m, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bB != aq {
		G = F
		goto h
	}
	if ap&32 == 0 {
		goto x
	}
	ar = e + 20
y:
	bD = Fn12675(m, ar, ao, aq)
	a = m.M
	G = base.B2i32(bD == 0)
h:
	if G == 0 {
		goto z
	}
	bE = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, bE, 16966257)
	a = m.M
	H = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn4157(m, bF, base.I32_wrap_i64(a1), base.I32_wrap_i64(a0)+H, bA, bz+H)
	a = m.M
	as = H
A:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if as == 0 {
		goto B
	}
w:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = av
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if j == av {
		c = aj
		goto a
	}
	I = 0
	aw = j + -1
	bI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if bJ&2 != 0 {
		goto C
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	p = -1
c:
	if j == 1 {
		c = I
		goto a
	}
	if p < 0 {
		c = I
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+j<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bO
	c = 0
a:
	m.G0 = b + 64
	return c
B:
	aA = l0 + 4
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bP + 60
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	bR = bQ | 64
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = Fn4966(m, l0, bS)
	a = m.M
	if bT != 0 {
		goto D
	}
	c = 0
	goto a
u:
	by = Fn3011(m, i+12)
	a = m.M
	e = by
	goto v
z:
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	bH = Fn4969(m, l0, e, 4, bG, b)
	a = m.M
	as = base.B2i32(bH == 0)
	goto A
x:
	bC = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ar = bC
	goto y
C:
	if g != I {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = Fn1569(m, g, 0, bK)
	a = m.M
	if o != 0 {
		goto F
	}
	p = -1
	goto c
j:
	p = ax
	goto c
E:
	bL = Fn1574(m, g, aw, j, 0)
	a = m.M
	p = bL
	goto c
F:
	ax = Fn1574(m, g, aw, j, o)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
	p = ax
	goto c
D:
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = bU + 60
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	bW = bV & 65471
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(bW)
	x = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if x == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if bX < 1 {
		goto k
	}
	aD = 0
	J = x + 8
	aE = aD
G:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	bZ = Fn4966(m, l0, bY)
	a = m.M
	if bZ == 0 {
		c = aD
		goto a
	}
	aF = aE + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if aF < b0 {
		J = J + 4
		aE = aF
		goto G
	}
k:
	q = l0 + 4
	y = 1
H:
	if l3 != 0 {
		goto I
	}
	aG = 0
J:
	if aG <= y {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(T+y<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = b2 + 60
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	b4 = b3 | 64
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(b4)
	K = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	b6 = Fn4966(m, l0, b5)
	a = m.M
	if b6 == K {
		c = K
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = b7 + 60
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	b9 = b8 & 65471
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = ca + 64
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cb + 1
	cc = *(*int32)(unsafe.Add(a, uint32(z+4)))
	cd = Fn4966(m, l0, cc)
	a = m.M
	if cd == 0 {
		c = K
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = ce + 64
	cf = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf + -1
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if cg < 1 {
		goto l
	}
	aL = 0
	L = A + 8
	aM = aL
L:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	ci = Fn4966(m, l0, ch)
	a = m.M
	if ci == 0 {
		c = aL
		goto a
	}
	aN = aM + 1
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aN < cj {
		L = L + 4
		aM = aN
		goto L
	}
l:
	ck = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ck == 0 {
		goto M
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = cl + 52
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cn = cm | 2
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cn)
M:
	y = y + 1
	goto H
K:
	if l5 == 0 {
		goto m
	}
	co = Fn4966(m, l0, l5)
	a = m.M
	if co != 0 {
		goto m
	}
	c = 0
	goto a
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aG = b1
	goto J
m:
	cp = Fn4966(m, l0, l4)
	a = m.M
	if cp == 0 {
		c = 0
		goto a
	}
	N = l0 + 4
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	aP = 52
	aQ = cq + aP
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = base.B2i32(a5 == 12)
	cs = cr&254 | aR
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aP))))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if k == O {
		goto n
	}
	aS = k + -1
	cv = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&2 != 0 {
		goto N
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	s = -1
d:
	if s < 0 {
		c = O
		goto a
	}
	if k == 1 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+k<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = cB
n:
	aW = 1
	if base.B2i32(cu&2 == 0)|aR != 0 {
		c = aW
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(B+40)))
	if aX != 0 {
		goto O
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(B+52))))
	if cC&2 != 0 {
		goto f
	}
O:
	cD = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if cD != 0 {
		goto f
	}
	if aX != 2 {
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF&8192 != 0 {
		goto f
	}
P:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, cH, 16879867)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aY = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cM = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4157(m, cI, cJ, cK+aY, cL, cM+aY)
	a = m.M
	c = cG
	goto a
N:
	if h != 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	r = Fn1569(m, h, 0, cx)
	a = m.M
	if r != 0 {
		goto R
	}
	s = -1
	goto d
o:
	s = aT
	goto d
Q:
	cy = Fn1574(m, h, aS, k, 0)
	a = m.M
	s = cy
	goto d
R:
	aT = Fn1574(m, h, aS, k, r)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto o
	}
	Fn2144(m, r)
	a = m.M
	s = aT
	goto d
f:
	aZ = B + 52
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cO = cN | 2
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cO)
	c = aW
	goto a
}
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var fl, b, e, fm, k, fn, cf, c6, fo, fp, fq, bI, fr, l, c7, fs int32
	var ft, fu, bJ, c8, c9, fv, aS, fw, da, db, bK, dc, dd, fx, bc, fy int32
	var de, i, bd, fz, c, bL, az, bM, fA, be, fB, aT, df, dg, cg, ch int32
	var dh, di, dj, ci, dk, fC, dl, cj, ck, bf, fD, fE, j, cl, dm, cm int32
	var fF, fG, dn, fH, bg, fI, do, dp, fJ, bN, bO, fK, fL, bh, fM, dq int32
	var bP, dr, ds, cn, co, g, dt, fN, aU, cp, fO, fP, fQ, fR, du, dv int32
	var aV, fS, dw, fT, dx, cq, dy, dz, fU, aW, fV, fW, dA, bQ, fX, fY int32
	var fZ, f0, aX, dB, dC, f1, f2, f3, f4, dD, bR, dE, f5, dF, f, f6 int32
	var dG, aY, bS, dH, f7, bT, dI, dJ, dK, cr, cs, dL, dM, f8, f9, ga int32
	var dN, gb, gc, aQ, dO, dP, gd, ge, gf, gg, dQ, ct, bi, gh, aZ, cu int32
	var gi, gj, gk, gl, dR, dS, a0, gm, dT, gn, dU, cv, dV, dW, gp, a1 int32
	var gq, cw, bU, gr, gs, gt, dX, a2, bV, dY, d, aA, bW, gu, bj, gv int32
	var a3, dZ, cx, cy, d0, d1, d2, cz, d3, gw, d4, cA, cB, bk, gx, gy int32
	var aB, cC, d5, cD, gz, gA, d6, gB, bl, d7, d8, cE, gC, cF, d9, bX int32
	var ea, gD, eb, bY, gE, bZ, b0, gF, gG, bm, gH, ec, b1, ed, ee, cG int32
	var cH, h, ef, gI, a4, cI, gJ, gK, gL, gM, eg, eh, a5, gN, ei, gO int32
	var ej, cJ, ek, el, gP, a6, em, gQ, cK, b2, gR, gS, gT, gU, a7, b3 int32
	var en, gV, cL, gW, cM, eo, b4, ep, gX, eq, b5, er, cN, cO, es, et int32
	var aR, gY, gZ, a8, g0, g1, eu, g2, g3, a9, g4, b6, g5, g6, g7, g8 int32
	var ev, b7, cP, g9, ha, cQ, hb, cR, ew, b8, ex, hc, ey, b9, ez, hd int32
	var eA, ca, eB, eC, eD, eE, he, cS, eF, cb, eG, hf, hg, cT, eH, cc int32
	var eI, hh, eJ, eK, hi, cU, eL, cd, eM, hj, eN, hk, cV, eO, ce, eP int32
	var hl, eQ int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, ba, cW, eR, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, eS, eT, eU, eV, hS, hT, eW, hU, hV, hW, hX, hY, cX int64
	var eX, eY, eZ, hZ, h0, h1, h2, h3, h4, h5, h6, bn, bo, n, o, p int64
	var q, r, s, t, aC, u, as, aD, e0, cY, e1, bp, bb, cZ, e2, e3 int64
	var bq, br, v, w, x, y, z, A, B, aE, C, at, aF, e4, c0, e5 int64
	var bs, h7, h8, h9, ia, ib, ic, id, ie, e6, e7, e8, e9, ig, ih, ii int64
	var ij, ik, il, im, in, io, bt, bu, D, E, F, G, H, I, J, aG int64
	var K, au, aH, fa, c1, fb, bv, bw, fc, bx, L, N, O, P, Q, R int64
	var S, aI, T, av, aJ, fd, c2, fe, by, bz, bA, U, V, W, X, Y int64
	var Z, aa, aK, ab, aw, aL, ff, c3, fg, bB, bC, bD, ac, ad, ae, af int64
	var ag, ah, ai, aM, aj, ax, aN, fh, c4, fi, bE, bF, bG, ak, al, am int64
	var an, ao, ap, aq, aO, ar, ay, aP, fj, c5, fk, bH int64
	_, _, _, _, _, _, _ = fM, fT, f8, gn, gH, gO, gY
	fl = m.G0
	b = fl - 208
	m.G0 = b
	e = b + 160
	fm = m.G0
	k = fm - 80
	m.G0 = k
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fn != 1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 24
d:
	m.G0 = k + 80
	fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fy != 1 {
		goto ab
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
aa:
	cf = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c6 == cf {
		l = cf
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, k, c6, fo, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if fq&1 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	bI = k + 8
	hm = *(*int64)(unsafe.Add(a, uint32(bI)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hp
	goto d
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c7 == 0 {
		aS = cf
		goto H
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, k+40, c7, fs, ft)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if fu&1 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	bJ = k + 48
	hq = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ht
	if l == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
ac:
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = fr
	goto G
H:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fw != 1 {
		goto ae
	}
	if l == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto r
	}
	Fn2144(m, l)
	a = m.M
r:
	bK = l1 + 24
	if aS == 0 {
		bc = bK
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dc {
		bc = bK
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dd
	if dd != 0 {
		bc = bK
		goto l
	}
	Fn2144(m, aS)
	a = m.M
	bc = bK
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bc
	goto d
ad:
	fv = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aS = fv
	goto H
ae:
	fx = Fn8842(m, l1+20, l, aS)
	a = m.M
	bc = fx
	goto l
ab:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(de+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fz = *(*int32)(unsafe.Add(a, uint32(bd)))
	c = *(*int32)(unsafe.Add(a, uint32(de)))
	bL = 0
	az = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if az == bL {
		d = bL
		goto b
	}
	if az == 20198636 {
		d = bL
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if fA&32 != 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < be {
		aT = bM
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = be + 1
	if be == 1073741823 {
		aT = bM
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = be
	if be != 0 {
		aT = bM
		goto s
	}
	Fn2144(m, 20190240)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aT = fB
s:
	df = bd + 4
	if aT == 20213584 {
		goto I
	}
	dg = 20213584
	cg = *(*int32)(unsafe.Add(a, uint32(aT+172)))
	if cg != 0 {
		goto ag
	}
	ch = aT
ah:
	if ch != dg {
		goto ai
	}
	ck = 1
J:
	if ck != 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741824 <= bf {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bf + 1
	if bf == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bf
	if bf != 0 {
		goto t
	}
	Fn2144(m, 20213584)
	a = m.M
t:
	Fn8843(m, b+88, df, l2)
	a = m.M
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if fD == 0 {
		goto aj
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	if fz == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if aA == 20198636 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+87)))
	if gu&32 != 0 {
		goto ak
	}
	bj = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < bj {
		a3 = bW
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = bj + 1
	if bj == 1073741823 {
		a3 = bW
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = bj
	if bj != 0 {
		a3 = bW
		goto u
	}
	Fn2144(m, 20190240)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	a3 = gv
u:
	if a3 == 20213584 {
		goto K
	}
	dZ = 20213584
	cx = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if cx != 0 {
		goto al
	}
	cy = a3
am:
	if cy != dZ {
		goto an
	}
	cB = 1
L:
	if cB != 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741824 <= bk {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bk + 1
	if bk == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bk
	if bk != 0 {
		goto v
	}
	Fn2144(m, 20213584)
	a = m.M
v:
	Fn8843(m, b+160, bd, l2)
	a = m.M
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if gx == 0 {
		goto ao
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if d == 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
w:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto M
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto M
	}
	Fn2144(m, g)
	a = m.M
M:
	if cr == 0 {
		goto ap
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+118))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+110))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+102))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+94))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eS
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aq:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	switch f7 {
	case 0:
		d = 0
		goto b
	default:
	case 2:
		goto as
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0))) = dK
	goto a
I:
	ba = base.I64_extend_i32_u(l2)
	if 1024 < uint64(ba) {
		goto at
	}
	g = base.I32_wrap_i64(ba)<<4 + 20252432
m:
	if g == 0 {
		goto ar
	}
	dt = 1
	fN = m.G0
	aU = fN - 16
	m.G0 = aU
	cp = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if cp == 20213584 {
		goto n
	}
	if cp == 20214160 {
		goto n
	}
	fO = Fn2627(m, cp, 20213584)
	a = m.M
	if fO != 0 {
		goto n
	}
	fP = *(*int32)(unsafe.Add(a, uint32(az+4)))
	fQ = Fn2627(m, fP, 20214160)
	a = m.M
	if fQ != 0 {
		goto n
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	aW = -1
g:
	m.G0 = aU + 16
	switch aW {
	case 0:
		goto au
	case 1:
		cr = 0
		cs = dt
		goto w
	default:
	}
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = fW + 88
	bQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = fV
	if bQ == 0 {
		goto av
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	fY = *(*int32)(unsafe.Add(a, _consts[78]))
	if fY == 2 {
		goto aw
	}
	fZ = 0
	f0 = m.G0
	aX = f0 - 16
	m.G0 = aX
	dB = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fZ
	dC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = b + 207
	f1 = *(*int32)(unsafe.Add(a, _consts[78]))
	if f1 != 2 {
		goto ax
	}
	Fn4273(m, dC)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = dB
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if f3 == f2 {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	m.G0 = aX + 16
aw:
	f4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if fX != f4 {
		goto ay
	}
	Fn8570(m, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8844(m, b+160, az, l2)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fE != 1 {
		goto az
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	ck = cj
	goto J
ag:
	di = 0
	dj = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	if dj < 1 {
		cj = di
		goto x
	}
	ci = cg + 16
	dk = dj
aA:
	fC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fC == dg {
		goto aB
	}
	dl = dk + -1
	if dl == 0 {
		cj = di
		goto x
	}
	ci = ci + 4
	dk = dl
	goto aA
aC:
	cj = 0
	goto x
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(ch+128)))
	if dh != 0 {
		ch = dh
		goto ah
	}
	goto aC
aB:
	ck = 1
	goto J
az:
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == 0 {
		d = bL
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < cl {
		cm = cl
		goto aD
	}
	dm = cl + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = dm
	cm = dm
aD:
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[79]))
	if fF < fG {
		goto aE
	}
	Fn8601(m, 20214836)
	a = m.M
y:
	if j == 20214836 {
		goto O
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fH == 20150792 {
		goto aF
	}
	bg = *(*int32)(unsafe.Add(a, _consts[83]))
	if bg <= 1073741823 {
		goto aG
	}
	d = j
	goto b
aE:
	if 1073741823 < cm {
		goto y
	}
	dn = cm + -1
	*(*int32)(unsafe.Add(a, _consts[82])) = dn
	if dn != 0 {
		goto y
	}
	Fn2144(m, 20214836)
	a = m.M
	goto y
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
aF:
	if j == 20150616 {
		goto O
	}
	d = j
	goto b
aG:
	*(*int32)(unsafe.Add(a, _consts[83])) = bg + 1
	if bg == 1073741823 {
		d = j
		goto b
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = bg
	if bg != fI {
		d = j
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	d = j
	goto b
at:
	if 1073741823 < uint64(ba) {
		goto aH
	}
	fJ = 0
	bN = *(*int32)(unsafe.Add(a, _consts[84]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85])))
	if bO == fJ {
		goto aI
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[85]))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86]))) = fL + -1
	Fn2197(m, bO)
	a = m.M
	bP = bO
aJ:
	*(*int32)(unsafe.Add(a, uint32(bP+12))) = base.I32_wrap_i64(ba)
	dr = 8
	*(*int32)(unsafe.Add(a, uint32(bP+dr))) = dr
	g = bP
	goto m
aH:
	if uint64(ba) < 1152921504606846976 {
		goto aK
	}
	ds = 3
aL:
	cn = Fn1646(m, ds)
	a = m.M
	if cn != 0 {
		goto aM
	}
	g = 0
	goto m
aI:
	bh = Fn2372(m, 16)
	a = m.M
	if bh == 0 {
		fM = Fn4137(m)
		a = m.M
		g = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = 20189268
	dq = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < dq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = dq + 1
aN:
	Fn2197(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh+8))) = 1
	bP = bh
	goto aJ
aM:
	cW = ba
	co = cn + 12
aO:
	*(*int32)(unsafe.Add(a, uint32(co))) = base.I32_wrap_i64(cW) & 1073741823
	eR = int64(uint64(cW) >> 30)
	if eR != 0 {
		cW = eR
		co = co + 4
		goto aO
	}
	g = cn
	goto m
aK:
	ds = 2
	goto aL
P:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+94)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+118)) = hR
	cr = 1
	cs = dt
	goto w
av:
	dG = 8
	aY = b + dG
	bS = Fn12722(m, dG)
	a = m.M
	if bS != 0 {
		goto aP
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bR = b + 168
	dE = 0
	f5 = m.G0
	dF = 48
	f = f5 - dF
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(dE)
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(f6)
	Fn11411(m, f+36, f+47)
	a = m.M
	hG = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(bR)+24)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(bR))) = hJ
	m.G0 = f + dF
	hK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hN
	goto P
au:
	dD = 0
	cr = dD
	cs = dD
	goto w
n:
	fR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if fR != 20225472 {
		goto aQ
	}
	du = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if du != -1 {
		dz = du
		goto Q
	}
aQ:
	dv = Fn2165(m, g)
	a = m.M
	if dv != -1 {
		dz = dv
		goto Q
	}
	aV = Fn4125(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	dw = *(*int32)(unsafe.Add(a, _consts[23]))
	if fS == dw {
		goto aR
	}
	Fn4105(m, aV)
	a = m.M
	aW = -1
	goto g
Q:
	fU = Fn2442(m, az, g, dz, aU+12)
	a = m.M
	aW = fU
	goto g
aR:
	*(*int32)(unsafe.Add(a, uint32(aU))) = g
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aV
	fT = Fn4103(m, dw, 17037031, aU)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dx {
		aW = -1
		goto g
	}
	cq = -1
	dy = dx + cq
	*(*int32)(unsafe.Add(a, uint32(aV))) = dy
	if dy != 0 {
		aW = cq
		goto g
	}
	Fn2144(m, aV)
	a = m.M
	aW = cq
	goto g
ax:
	Fn11406(m, aX+4)
	a = m.M
	goto N
aP:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bS))) = 19765396
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+28)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dH)
	goto P
as:
	bT = Fn12723(m, 8)
	a = m.M
	if bT == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(bT))) = 19581308
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bT
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dJ
	goto a
ap:
	if cs&1 != 0 {
		goto R
	}
	f8 = 0
	hS = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = hS
	f9 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if f9 == 2 {
		dQ = 20508148
		goto aS
	}
	ga = 20508144
	dN = b + 160
	gb = 0
	gc = m.G0
	aQ = gc - 32
	m.G0 = aQ
	dO = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gb
	dP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = dO
	gd = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = gd
	hT = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = hT
	ge = *(*int32)(unsafe.Add(a, _consts[89]))
	if ge != 2 {
		goto aT
	}
	Fn4273(m, dP)
	a = m.M
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = dO
	gg = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gg == gf {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = aQ + 32
	dQ = 20508148
aS:
	ct = *(*int32)(unsafe.Add(a, uint32(df)))
	bi = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gh = m.G0
	aZ = gh - 16
	m.G0 = aZ
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if cu == 20213584 {
		goto o
	}
	if cu == 20214160 {
		goto o
	}
	gi = Fn2627(m, cu, 20213584)
	a = m.M
	if gi != 0 {
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	gk = Fn2627(m, gj, 20214160)
	a = m.M
	if gk != 0 {
		goto o
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	a1 = -1
h:
	m.G0 = aZ + 16
	switch a1 {
	case 0:
		goto aU
	case 1:
		goto R
	default:
	}
	gq = m.G0
	cw = gq - 16
	m.G0 = cw
	bU = Fn4125(m)
	a = m.M
	if bU == 0 {
		eW = 0
		goto aV
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	gs = *(*int32)(unsafe.Add(a, _consts[78]))
	if gs == 2 {
		goto aW
	}
	Fn8564(m, cw+15)
	a = m.M
aW:
	gt = *(*int32)(unsafe.Add(a, _consts[81]))
	if gr == gt {
		goto aX
	}
	Fn8565(m, b+168, bU)
	a = m.M
	eW = 1
aV:
	*(*int64)(unsafe.Add(a, uint32(b+160))) = eW
	m.G0 = cw + 16
	hU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if hU != 1 {
		goto aY
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hY
aZ:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = cX
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cX
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eY
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aT:
	Fn8670(m, ga, aQ+8)
	a = m.M
	goto S
aU:
	d = 0
	goto b
o:
	gl = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if gl != 20225472 {
		goto a0
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	if dR != -1 {
		dW = dR
		goto T
	}
a0:
	dS = Fn2165(m, bi)
	a = m.M
	if dS != -1 {
		dW = dS
		goto T
	}
	a0 = Fn4125(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	dT = *(*int32)(unsafe.Add(a, _consts[23]))
	if gm == dT {
		goto a1
	}
	Fn4105(m, a0)
	a = m.M
	a1 = -1
	goto h
T:
	gp = Fn2442(m, ct, bi, dW, aZ+12)
	a = m.M
	a1 = gp
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bi
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = a0
	gn = Fn4103(m, dT, 17037031, aZ)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dU {
		a1 = -1
		goto h
	}
	cv = -1
	dV = dU + cv
	*(*int32)(unsafe.Add(a, uint32(a0))) = dV
	if dV != 0 {
		a1 = cv
		goto h
	}
	Fn2144(m, a0)
	a = m.M
	a1 = cv
	goto h
aX:
	Fn8570(m, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dX = 8
	a2 = b + dX
	bV = Fn12722(m, dX)
	a = m.M
	if bV != 0 {
		goto a2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	goto aZ
a2:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bV))) = 19765396
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+28)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dY)
	goto a3
f:
	if d == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
a5:
	ez = 8
	hd = m.G0
	eA = hd - 16
	m.G0 = eA
	ca = Fn12722(m, ez)
	a = m.M
	if ca != 0 {
		goto a6
	}
	Fn8571(m, 4, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
z:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto U
	}
	Fn2144(m, h)
	a = m.M
U:
	if cN == 0 {
		goto a7
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = e9
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e6
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e7
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
V:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ie
	cN = 1
	cO = ef
	goto z
a8:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ia
	goto V
a9:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	switch gV {
	case 0:
		goto ba
	default:
	case 2:
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
K:
	bb = base.I64_extend_i32_u(l2)
	if 1024 < uint64(bb) {
		goto bb
	}
	h = base.I32_wrap_i64(bb)<<4 + 20252432
p:
	if h == 0 {
		goto a9
	}
	ef = 1
	gI = m.G0
	a4 = gI - 16
	m.G0 = a4
	cI = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if cI == 20213584 {
		goto q
	}
	if cI == 20214160 {
		goto q
	}
	gJ = Fn2627(m, cI, 20213584)
	a = m.M
	if gJ != 0 {
		goto q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	gL = Fn2627(m, gK, 20214160)
	a = m.M
	if gL != 0 {
		goto q
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	a6 = -1
j:
	m.G0 = a4 + 16
	switch a6 {
	case 0:
		goto bc
	case 1:
		cN = 0
		cO = ef
		goto z
	default:
	}
	gQ = m.G0
	cK = gQ - 16
	m.G0 = cK
	b2 = Fn4125(m)
	a = m.M
	if b2 == 0 {
		e3 = 0
		goto bd
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	gS = *(*int32)(unsafe.Add(a, _consts[78]))
	if gS == 2 {
		goto be
	}
	Fn8564(m, cK+15)
	a = m.M
be:
	gT = *(*int32)(unsafe.Add(a, _consts[81]))
	if gR == gT {
		goto bf
	}
	Fn8565(m, b+168, b2)
	a = m.M
	e3 = 1
bd:
	*(*int64)(unsafe.Add(a, uint32(b+160))) = e3
	m.G0 = cK + 16
	gU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gU != 0 {
		goto a8
	}
	a7 = b + 128
	b3 = Fn12722(m, 8)
	a = m.M
	if b3 != 0 {
		goto bg
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8844(m, b+160, aA, l2)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gy != 1 {
		goto bh
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
A:
	cB = cA
	goto L
al:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	if d2 < 1 {
		cA = d1
		goto A
	}
	cz = cx + 16
	d3 = d2
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(cz)))
	if gw == dZ {
		goto bj
	}
	d4 = d3 + -1
	if d4 == 0 {
		cA = d1
		goto A
	}
	cz = cz + 4
	d3 = d4
	goto bi
bk:
	cA = 0
	goto A
an:
	d0 = *(*int32)(unsafe.Add(a, uint32(cy+128)))
	if d0 != 0 {
		cy = d0
		goto am
	}
	goto bk
bj:
	cB = 1
	goto L
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aB == 0 {
		goto bl
	}
	cC = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < cC {
		cD = cC
		goto bm
	}
	d5 = cC + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = d5
	cD = d5
bm:
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[79]))
	if gz < gA {
		goto bn
	}
	Fn8601(m, 20214836)
	a = m.M
B:
	if aB == 20214836 {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if gB == 20150792 {
		goto bo
	}
	bl = *(*int32)(unsafe.Add(a, _consts[83]))
	if 1073741823 < bl {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = bl + 1
	if bl == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = bl
	if bl != 0 {
		goto i
	}
	Fn2144(m, 20150792)
	a = m.M
	goto i
bl:
	cE = 0
	if c == cE {
		bY = cE
		goto C
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gC == 0 {
		bY = cE
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bo = bn ^ base.I64_extend_i32_u(l2)
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	aC = (bo<<(uint(n)%64) | bo&o<<(uint(p)%64) | (bo&q<<(uint(r)%64) | bo&s<<(uint(t)%64)) | (int64(uint64(bn)>>(uint(t)%64))&s | int64(uint64(bn)>>(uint(r)%64))&q | (int64(uint64(bn)>>(uint(p)%64))&o | int64(uint64(bn)>>(uint(n)%64))))) * -6364136223846793006
	u = aC<<(uint(n)%64) | aC&o<<(uint(p)%64) | (aC&q<<(uint(r)%64) | aC&s<<(uint(t)%64)) | (int64(uint64(aC)>>(uint(t)%64))&s | int64(uint64(aC)>>(uint(r)%64))&q | (int64(uint64(aC)>>(uint(p)%64))&o | int64(uint64(aC)>>(uint(n)%64)))) ^ bo*3278503208170049880
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aD = (u<<(uint(n)%64) | u&o<<(uint(p)%64) | (u&q<<(uint(r)%64) | u&s<<(uint(t)%64)) | (int64(uint64(u)>>(uint(t)%64))&s | int64(uint64(u)>>(uint(r)%64))&q | (int64(uint64(u)>>(uint(p)%64))&o | int64(uint64(u)>>(uint(n)%64))))) * (as ^ -1)
	e0 = base.I64_rotl(aD<<(uint(n)%64)|aD&o<<(uint(p)%64)|(aD&q<<(uint(r)%64)|aD&s<<(uint(t)%64))|(int64(uint64(aD)>>(uint(t)%64))&s|int64(uint64(aD)>>(uint(r)%64))&q|(int64(uint64(aD)>>(uint(p)%64))&o|int64(uint64(aD)>>(uint(n)%64))))^u*(as<<(uint(n)%64)|as&o<<(uint(p)%64)|(as&q<<(uint(r)%64)|as&s<<(uint(t)%64))|(int64(uint64(as)>>(uint(t)%64))&s|int64(uint64(as)>>(uint(r)%64))&q|(int64(uint64(as)>>(uint(p)%64))&o|int64(uint64(as)>>(uint(n)%64))))), u)
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = cF & base.I32_wrap_i64(e0)
	ea = 0
bp:
	cY = *(*int64)(unsafe.Add(a, uint32(d9+bX)))
	e1 = cY ^ int64(uint64(e0)>>25)&127*72340172838076673
	bp = (e1 ^ -1) & (e1 + -72340172838076673) & -9187201950435737472
bq:
	if bp == 0 {
		goto br
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d9-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3)+bX)&cF<<2+-4)))
	if l2 != gD {
		bp = (bp + -1) & bp
		goto bq
	}
	bY = 1
C:
	if bY != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bn:
	if 1073741823 < cD {
		goto B
	}
	d6 = cD + -1
	*(*int32)(unsafe.Add(a, _consts[82])) = d6
	if d6 != 0 {
		goto B
	}
	Fn2144(m, 20214836)
	a = m.M
	goto B
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto a
	}
	Fn2144(m, aB)
	a = m.M
	goto a
bo:
	if aB != 20150616 {
		goto i
	}
	goto W
br:
	if cY&(cY<<1)&-9187201950435737472 != 0 {
		bY = 0
		goto C
	}
	eb = ea + 8
	bX = (bX + eb) & cF
	ea = eb
	goto bp
bb:
	if 1073741823 < uint64(bb) {
		goto bs
	}
	gE = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[84]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85])))
	if b0 == gE {
		goto bt
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85]))) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[86]))) = gG + -1
	Fn2197(m, b0)
	a = m.M
	b1 = b0
bu:
	*(*int32)(unsafe.Add(a, uint32(b1+12))) = base.I32_wrap_i64(bb)
	ed = 8
	*(*int32)(unsafe.Add(a, uint32(b1+ed))) = ed
	h = b1
	goto p
bs:
	if uint64(bb) < 1152921504606846976 {
		goto bv
	}
	ee = 3
bw:
	cG = Fn1646(m, ee)
	a = m.M
	if cG != 0 {
		goto bx
	}
	h = 0
	goto p
bt:
	bm = Fn2372(m, 16)
	a = m.M
	if bm == 0 {
		gH = Fn4137(m)
		a = m.M
		h = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = 20189268
	ec = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ec {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ec + 1
by:
	Fn2197(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = 1
	b1 = bm
	goto bu
bx:
	cZ = bb
	cH = cG + 12
bz:
	*(*int32)(unsafe.Add(a, uint32(cH))) = base.I32_wrap_i64(cZ) & 1073741823
	e2 = int64(uint64(cZ) >> 30)
	if e2 != 0 {
		cZ = e2
		cH = cH + 4
		goto bz
	}
	h = cG
	goto p
bv:
	ee = 2
	goto bw
bc:
	em = 0
	cN = em
	cO = em
	goto z
q:
	gM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if gM != 20225472 {
		goto bA
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if eg != -1 {
		el = eg
		goto X
	}
bA:
	eh = Fn2165(m, h)
	a = m.M
	if eh != -1 {
		el = eh
		goto X
	}
	a5 = Fn4125(m)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	ei = *(*int32)(unsafe.Add(a, _consts[23]))
	if gN == ei {
		goto bB
	}
	Fn4105(m, a5)
	a = m.M
	a6 = -1
	goto j
X:
	gP = Fn2442(m, aA, h, el, a4+12)
	a = m.M
	a6 = gP
	goto j
bB:
	*(*int32)(unsafe.Add(a, uint32(a4))) = h
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a5
	gO = Fn4103(m, ei, 17037031, a4)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		a6 = -1
		goto j
	}
	cJ = -1
	ek = ej + cJ
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		a6 = cJ
		goto j
	}
	Fn2144(m, a5)
	a = m.M
	a6 = cJ
	goto j
bf:
	Fn8570(m, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	goto V
bg:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(b3))) = 19765396
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+28)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(en)
	goto bC
ba:
	cL = 0
	if c == cL {
		b5 = cL
		goto D
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gW == 0 {
		b5 = cL
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	br = bq ^ base.I64_extend_i32_u(l2)
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	aE = (br<<(uint(v)%64) | br&w<<(uint(x)%64) | (br&y<<(uint(z)%64) | br&A<<(uint(B)%64)) | (int64(uint64(bq)>>(uint(B)%64))&A | int64(uint64(bq)>>(uint(z)%64))&y | (int64(uint64(bq)>>(uint(x)%64))&w | int64(uint64(bq)>>(uint(v)%64))))) * -6364136223846793006
	C = aE<<(uint(v)%64) | aE&w<<(uint(x)%64) | (aE&y<<(uint(z)%64) | aE&A<<(uint(B)%64)) | (int64(uint64(aE)>>(uint(B)%64))&A | int64(uint64(aE)>>(uint(z)%64))&y | (int64(uint64(aE)>>(uint(x)%64))&w | int64(uint64(aE)>>(uint(v)%64)))) ^ br*3278503208170049880
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aF = (C<<(uint(v)%64) | C&w<<(uint(x)%64) | (C&y<<(uint(z)%64) | C&A<<(uint(B)%64)) | (int64(uint64(C)>>(uint(B)%64))&A | int64(uint64(C)>>(uint(z)%64))&y | (int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(v)%64))))) * (at ^ -1)
	e4 = base.I64_rotl(aF<<(uint(v)%64)|aF&w<<(uint(x)%64)|(aF&y<<(uint(z)%64)|aF&A<<(uint(B)%64))|(int64(uint64(aF)>>(uint(B)%64))&A|int64(uint64(aF)>>(uint(z)%64))&y|(int64(uint64(aF)>>(uint(x)%64))&w|int64(uint64(aF)>>(uint(v)%64))))^C*(at<<(uint(v)%64)|at&w<<(uint(x)%64)|(at&y<<(uint(z)%64)|at&A<<(uint(B)%64))|(int64(uint64(at)>>(uint(B)%64))&A|int64(uint64(at)>>(uint(z)%64))&y|(int64(uint64(at)>>(uint(x)%64))&w|int64(uint64(at)>>(uint(v)%64))))), C)
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = cM & base.I32_wrap_i64(e4)
	ep = 0
bD:
	c0 = *(*int64)(unsafe.Add(a, uint32(eo+b4)))
	e5 = c0 ^ int64(uint64(e4)>>25)&127*72340172838076673
	bs = (e5 ^ -1) & (e5 + -72340172838076673) & -9187201950435737472
bE:
	if bs == 0 {
		goto bF
	}
	gX = *(*int32)(unsafe.Add(a, uint32(eo-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bs)))>>3)+b4)&cM<<2+-4)))
	if l2 != gX {
		bs = (bs + -1) & bs
		goto bE
	}
	b5 = 1
D:
	if b5 != 0 {
		goto f
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(l0))) = er
	goto c
bF:
	if c0&(c0<<1)&-9187201950435737472 != 0 {
		b5 = 0
		goto D
	}
	eq = ep + 8
	b4 = (b4 + eq) & cM
	ep = eq
	goto bD
a7:
	if cO&1 != 0 {
		goto Y
	}
	aR = b + 160
	gY = 20508152
	gZ = m.G0
	a8 = gZ - 16
	m.G0 = a8
	ig = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(a8)+4)) = ig
	g0 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8 + 15
	if g0 != 2 {
		goto bG
	}
	eu = 20508164
bH:
	m.G0 = a8 + 16
	g2 = *(*int32)(unsafe.Add(a, uint32(eu)))
	g3 = m.G0
	a9 = g3 - 48
	m.G0 = a9
	g4 = Fn2466(m, aA, g2)
	a = m.M
	switch g4 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	b6 = Fn4125(m)
	a = m.M
	if b6 == 0 {
		goto bK
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	g6 = *(*int32)(unsafe.Add(a, _consts[78]))
	if g6 == 2 {
		goto bL
	}
	Fn8564(m, a9+47)
	a = m.M
bL:
	g7 = *(*int32)(unsafe.Add(a, _consts[81]))
	if g5 != g7 {
		goto bM
	}
	Fn8570(m, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
bG:
	g1 = Fn8648(m, 20508160, a8)
	a = m.M
	eu = g1
	goto bH
bN:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if g9 != 1 {
		goto bO
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = io
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
E:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cP)
	m.G0 = a9 + 48
	goto bN
Z:
	b7 = a9 + 8
	ih = *(*int64)(unsafe.Add(a, uint32(b7)+24))
	*(*int64)(unsafe.Add(a, uint32(aR)+32)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = ik
	cP = 1
	goto E
bK:
	Fn8566(m, a9+8)
	a = m.M
	goto Z
bM:
	Fn8565(m, a9+8, b6)
	a = m.M
	goto Z
bI:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(ev)
	cP = ev
	goto E
bJ:
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(g8)
	cP = 0
	goto E
bO:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if ha != 0 {
		goto Y
	}
	cQ = 0
	if c == cQ {
		b9 = cQ
		goto F
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hb == 0 {
		b9 = cQ
		goto F
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bu = bt ^ base.I64_extend_i32_u(l2)
	D = 56
	E = 65280
	F = 40
	G = 16711680
	H = 24
	I = 4278190080
	J = 8
	aG = (bu<<(uint(D)%64) | bu&E<<(uint(F)%64) | (bu&G<<(uint(H)%64) | bu&I<<(uint(J)%64)) | (int64(uint64(bt)>>(uint(J)%64))&I | int64(uint64(bt)>>(uint(H)%64))&G | (int64(uint64(bt)>>(uint(F)%64))&E | int64(uint64(bt)>>(uint(D)%64))))) * -6364136223846793006
	K = aG<<(uint(D)%64) | aG&E<<(uint(F)%64) | (aG&G<<(uint(H)%64) | aG&I<<(uint(J)%64)) | (int64(uint64(aG)>>(uint(J)%64))&I | int64(uint64(aG)>>(uint(H)%64))&G | (int64(uint64(aG)>>(uint(F)%64))&E | int64(uint64(aG)>>(uint(D)%64)))) ^ bu*3278503208170049880
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aH = (K<<(uint(D)%64) | K&E<<(uint(F)%64) | (K&G<<(uint(H)%64) | K&I<<(uint(J)%64)) | (int64(uint64(K)>>(uint(J)%64))&I | int64(uint64(K)>>(uint(H)%64))&G | (int64(uint64(K)>>(uint(F)%64))&E | int64(uint64(K)>>(uint(D)%64))))) * (au ^ -1)
	fa = base.I64_rotl(aH<<(uint(D)%64)|aH&E<<(uint(F)%64)|(aH&G<<(uint(H)%64)|aH&I<<(uint(J)%64))|(int64(uint64(aH)>>(uint(J)%64))&I|int64(uint64(aH)>>(uint(H)%64))&G|(int64(uint64(aH)>>(uint(F)%64))&E|int64(uint64(aH)>>(uint(D)%64))))^K*(au<<(uint(D)%64)|au&E<<(uint(F)%64)|(au&G<<(uint(H)%64)|au&I<<(uint(J)%64))|(int64(uint64(au)>>(uint(J)%64))&I|int64(uint64(au)>>(uint(H)%64))&G|(int64(uint64(au)>>(uint(F)%64))&E|int64(uint64(au)>>(uint(D)%64))))), K)
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = cR & base.I32_wrap_i64(fa)
	ex = 0
bP:
	c1 = *(*int64)(unsafe.Add(a, uint32(ew+b8)))
	fb = c1 ^ int64(uint64(fa)>>25)&127*72340172838076673
	bv = (fb ^ -1) & (fb + -72340172838076673) & -9187201950435737472
bQ:
	if bv == 0 {
		goto bR
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ew-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv)))>>3)+b8)&cR<<2+-4)))
	if l2 != hc {
		bv = (bv + -1) & bv
		goto bQ
	}
	b9 = 1
F:
	if b9 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bR:
	if c1&(c1<<1)&-9187201950435737472 != 0 {
		b9 = 0
		goto F
	}
	ey = ex + 8
	b8 = (b8 + ey) & cR
	ex = ey
	goto bP
bS:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(ca))) = 19581349
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ca
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC
	goto c
a6:
	m.G0 = eA + 16
	goto bS
a4:
	if c == 0 {
		goto bT
	}
	if i == 0 {
		goto bU
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	fc = base.I64_extend_i32_u(l2)
	bx = bw ^ fc
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	aI = (bx<<(uint(L)%64) | bx&N<<(uint(O)%64) | (bx&P<<(uint(Q)%64) | bx&R<<(uint(S)%64)) | (int64(uint64(bw)>>(uint(S)%64))&R | int64(uint64(bw)>>(uint(Q)%64))&P | (int64(uint64(bw)>>(uint(O)%64))&N | int64(uint64(bw)>>(uint(L)%64))))) * -6364136223846793006
	T = aI<<(uint(L)%64) | aI&N<<(uint(O)%64) | (aI&P<<(uint(Q)%64) | aI&R<<(uint(S)%64)) | (int64(uint64(aI)>>(uint(S)%64))&R | int64(uint64(aI)>>(uint(Q)%64))&P | (int64(uint64(aI)>>(uint(O)%64))&N | int64(uint64(aI)>>(uint(L)%64)))) ^ bx*3278503208170049880
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aJ = (T<<(uint(L)%64) | T&N<<(uint(O)%64) | (T&P<<(uint(Q)%64) | T&R<<(uint(S)%64)) | (int64(uint64(T)>>(uint(S)%64))&R | int64(uint64(T)>>(uint(Q)%64))&P | (int64(uint64(T)>>(uint(O)%64))&N | int64(uint64(T)>>(uint(L)%64))))) * (av ^ -1)
	fd = base.I64_rotl(aJ<<(uint(L)%64)|aJ&N<<(uint(O)%64)|(aJ&P<<(uint(Q)%64)|aJ&R<<(uint(S)%64))|(int64(uint64(aJ)>>(uint(S)%64))&R|int64(uint64(aJ)>>(uint(Q)%64))&P|(int64(uint64(aJ)>>(uint(O)%64))&N|int64(uint64(aJ)>>(uint(L)%64))))^T*(av<<(uint(L)%64)|av&N<<(uint(O)%64)|(av&P<<(uint(Q)%64)|av&R<<(uint(S)%64))|(int64(uint64(av)>>(uint(S)%64))&R|int64(uint64(av)>>(uint(Q)%64))&P|(int64(uint64(av)>>(uint(O)%64))&N|int64(uint64(av)>>(uint(L)%64))))), T)
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = cS & base.I32_wrap_i64(fd)
	eG = 0
bV:
	c2 = *(*int64)(unsafe.Add(a, uint32(eF+cb)))
	fe = c2 ^ int64(uint64(fd)>>25)&127*72340172838076673
	by = (fe ^ -1) & (fe + -72340172838076673) & -9187201950435737472
bW:
	if by == 0 {
		goto bX
	}
	hf = *(*int32)(unsafe.Add(a, uint32(eF-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(by)))>>3)+cb)&cS<<2+-4)))
	if l2 != hf {
		by = (by + -1) & by
		goto bW
	}
	hg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if hg == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(i)+24))
	bA = bz ^ fc
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	aK = (bA<<(uint(U)%64) | bA&V<<(uint(W)%64) | (bA&X<<(uint(Y)%64) | bA&Z<<(uint(aa)%64)) | (int64(uint64(bz)>>(uint(aa)%64))&Z | int64(uint64(bz)>>(uint(Y)%64))&X | (int64(uint64(bz)>>(uint(W)%64))&V | int64(uint64(bz)>>(uint(U)%64))))) * -6364136223846793006
	ab = aK<<(uint(U)%64) | aK&V<<(uint(W)%64) | (aK&X<<(uint(Y)%64) | aK&Z<<(uint(aa)%64)) | (int64(uint64(aK)>>(uint(aa)%64))&Z | int64(uint64(aK)>>(uint(Y)%64))&X | (int64(uint64(aK)>>(uint(W)%64))&V | int64(uint64(aK)>>(uint(U)%64)))) ^ bA*3278503208170049880
	aw = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aL = (ab<<(uint(U)%64) | ab&V<<(uint(W)%64) | (ab&X<<(uint(Y)%64) | ab&Z<<(uint(aa)%64)) | (int64(uint64(ab)>>(uint(aa)%64))&Z | int64(uint64(ab)>>(uint(Y)%64))&X | (int64(uint64(ab)>>(uint(W)%64))&V | int64(uint64(ab)>>(uint(U)%64))))) * (aw ^ -1)
	ff = base.I64_rotl(aL<<(uint(U)%64)|aL&V<<(uint(W)%64)|(aL&X<<(uint(Y)%64)|aL&Z<<(uint(aa)%64))|(int64(uint64(aL)>>(uint(aa)%64))&Z|int64(uint64(aL)>>(uint(Y)%64))&X|(int64(uint64(aL)>>(uint(W)%64))&V|int64(uint64(aL)>>(uint(U)%64))))^ab*(aw<<(uint(U)%64)|aw&V<<(uint(W)%64)|(aw&X<<(uint(Y)%64)|aw&Z<<(uint(aa)%64))|(int64(uint64(aw)>>(uint(aa)%64))&Z|int64(uint64(aw)>>(uint(Y)%64))&X|(int64(uint64(aw)>>(uint(W)%64))&V|int64(uint64(aw)>>(uint(U)%64))))), ab)
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = cT & base.I32_wrap_i64(ff)
	eI = 0
bY:
	c3 = *(*int64)(unsafe.Add(a, uint32(eH+cc)))
	fg = c3 ^ int64(uint64(ff)>>25)&127*72340172838076673
	bB = (fg ^ -1) & (fg + -72340172838076673) & -9187201950435737472
bZ:
	if bB == 0 {
		goto b0
	}
	hh = *(*int32)(unsafe.Add(a, uint32(eH-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3)+cc)&cT<<2+-4)))
	if l2 != hh {
		bB = (bB + -1) & bB
		goto bZ
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto b1
bT:
	if i == 0 {
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if hk == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	bG = bF ^ base.I64_extend_i32_u(l2)
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	aO = (bG<<(uint(ak)%64) | bG&al<<(uint(am)%64) | (bG&an<<(uint(ao)%64) | bG&ap<<(uint(aq)%64)) | (int64(uint64(bF)>>(uint(aq)%64))&ap | int64(uint64(bF)>>(uint(ao)%64))&an | (int64(uint64(bF)>>(uint(am)%64))&al | int64(uint64(bF)>>(uint(ak)%64))))) * -6364136223846793006
	ar = aO<<(uint(ak)%64) | aO&al<<(uint(am)%64) | (aO&an<<(uint(ao)%64) | aO&ap<<(uint(aq)%64)) | (int64(uint64(aO)>>(uint(aq)%64))&ap | int64(uint64(aO)>>(uint(ao)%64))&an | (int64(uint64(aO)>>(uint(am)%64))&al | int64(uint64(aO)>>(uint(ak)%64)))) ^ bG*3278503208170049880
	ay = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aP = (ar<<(uint(ak)%64) | ar&al<<(uint(am)%64) | (ar&an<<(uint(ao)%64) | ar&ap<<(uint(aq)%64)) | (int64(uint64(ar)>>(uint(aq)%64))&ap | int64(uint64(ar)>>(uint(ao)%64))&an | (int64(uint64(ar)>>(uint(am)%64))&al | int64(uint64(ar)>>(uint(ak)%64))))) * (ay ^ -1)
	fj = base.I64_rotl(aP<<(uint(ak)%64)|aP&al<<(uint(am)%64)|(aP&an<<(uint(ao)%64)|aP&ap<<(uint(aq)%64))|(int64(uint64(aP)>>(uint(aq)%64))&ap|int64(uint64(aP)>>(uint(ao)%64))&an|(int64(uint64(aP)>>(uint(am)%64))&al|int64(uint64(aP)>>(uint(ak)%64))))^ar*(ay<<(uint(ak)%64)|ay&al<<(uint(am)%64)|(ay&an<<(uint(ao)%64)|ay&ap<<(uint(aq)%64))|(int64(uint64(ay)>>(uint(aq)%64))&ap|int64(uint64(ay)>>(uint(ao)%64))&an|(int64(uint64(ay)>>(uint(am)%64))&al|int64(uint64(ay)>>(uint(ak)%64))))), ar)
	eO = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = cV & base.I32_wrap_i64(fj)
	eP = 0
b2:
	c5 = *(*int64)(unsafe.Add(a, uint32(eO+ce)))
	fk = c5 ^ int64(uint64(fj)>>25)&127*72340172838076673
	bH = (fk ^ -1) & (fk + -72340172838076673) & -9187201950435737472
b3:
	if bH == 0 {
		goto b4
	}
	hl = *(*int32)(unsafe.Add(a, uint32(eO-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3)+ce)&cV<<2+-4)))
	if l2 == hl {
		goto k
	}
	bH = (bH + -1) & bH
	goto b3
bU:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hi == 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bD = bC ^ base.I64_extend_i32_u(l2)
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	aM = (bD<<(uint(ac)%64) | bD&ad<<(uint(ae)%64) | (bD&af<<(uint(ag)%64) | bD&ah<<(uint(ai)%64)) | (int64(uint64(bC)>>(uint(ai)%64))&ah | int64(uint64(bC)>>(uint(ag)%64))&af | (int64(uint64(bC)>>(uint(ae)%64))&ad | int64(uint64(bC)>>(uint(ac)%64))))) * -6364136223846793006
	aj = aM<<(uint(ac)%64) | aM&ad<<(uint(ae)%64) | (aM&af<<(uint(ag)%64) | aM&ah<<(uint(ai)%64)) | (int64(uint64(aM)>>(uint(ai)%64))&ah | int64(uint64(aM)>>(uint(ag)%64))&af | (int64(uint64(aM)>>(uint(ae)%64))&ad | int64(uint64(aM)>>(uint(ac)%64)))) ^ bD*3278503208170049880
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aN = (aj<<(uint(ac)%64) | aj&ad<<(uint(ae)%64) | (aj&af<<(uint(ag)%64) | aj&ah<<(uint(ai)%64)) | (int64(uint64(aj)>>(uint(ai)%64))&ah | int64(uint64(aj)>>(uint(ag)%64))&af | (int64(uint64(aj)>>(uint(ae)%64))&ad | int64(uint64(aj)>>(uint(ac)%64))))) * (ax ^ -1)
	fh = base.I64_rotl(aN<<(uint(ac)%64)|aN&ad<<(uint(ae)%64)|(aN&af<<(uint(ag)%64)|aN&ah<<(uint(ai)%64))|(int64(uint64(aN)>>(uint(ai)%64))&ah|int64(uint64(aN)>>(uint(ag)%64))&af|(int64(uint64(aN)>>(uint(ae)%64))&ad|int64(uint64(aN)>>(uint(ac)%64))))^aj*(ax<<(uint(ac)%64)|ax&ad<<(uint(ae)%64)|(ax&af<<(uint(ag)%64)|ax&ah<<(uint(ai)%64))|(int64(uint64(ax)>>(uint(ai)%64))&ah|int64(uint64(ax)>>(uint(ag)%64))&af|(int64(uint64(ax)>>(uint(ae)%64))&ad|int64(uint64(ax)>>(uint(ac)%64))))), aj)
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = cU & base.I32_wrap_i64(fh)
	eM = 0
b5:
	c4 = *(*int64)(unsafe.Add(a, uint32(eL+cd)))
	fi = c4 ^ int64(uint64(fh)>>25)&127*72340172838076673
	bE = (fi ^ -1) & (fi + -72340172838076673) & -9187201950435737472
b6:
	if bE == 0 {
		goto b7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(eL-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bE)))>>3)+cd)&cU<<2+-4)))
	if l2 != hj {
		bE = (bE + -1) & bE
		goto b6
	}
	goto e
bX:
	if c2&(c2<<1)&-9187201950435737472 != 0 {
		goto k
	}
	eK = eG + 8
	cb = (cb + eK) & cS
	eG = eK
	goto bV
b0:
	if c3&(c3<<1)&-9187201950435737472 != 0 {
		goto e
	}
	eJ = eI + 8
	cc = (cc + eJ) & cT
	eI = eJ
	goto bY
b7:
	if c4&(c4<<1)&-9187201950435737472 != 0 {
		goto k
	}
	eN = eM + 8
	cd = (cd + eN) & cU
	eM = eN
	goto b5
b4:
	if c5&(c5<<1)&-9187201950435737472 != 0 {
		goto e
	}
	eQ = eP + 8
	ce = (ce + eQ) & cV
	eP = eQ
	goto b2
}
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, ft, b, fu, T, G, i, j, b1, fv, bd, al, fw, H, be, b2 int32
	var b3, fx, b4, b5, bf, bg, fy, fz, fA, fB, fC, bh, fD, fE, fF, I int32
	var fG, fH, ad, b6, b7, fI, fJ, fK, U, V, fL, q, b8, b9, fM, fN int32
	var ca, am, cb, fO, J, fP, bi, cc, an, fQ, fR, cd, fS, v, fT, ce int32
	var p, cf, fU, fV, cg, ch, bj, ci, ao, fW, fX, cj, ck, cl, fY, cm int32
	var ae, fZ, f0, cn, co, f1, f2, af, f3, f4, cp, cq, cr, cs, ct, cu int32
	var r, f5, cv, f6, f7, k, cw, cx, f8, cy, f9, cz, ga, cA, gb, cB int32
	var gc, gd, ag, ge, gf, cC, gg, gh, gi, gj, ap, gk, gl, gm, aq, cD int32
	var gn, cE, gp, gq, cF, bk, gr, cG, bl, ar, W, bm, bn, gs, gt, cH int32
	var cI, l, c, ah, as, cJ, gu, cK, gv, gw, gx, gy, cL, cM, at, cN int32
	var K, cO, gz, bo, au, gA, gB, gC, bp, bq, br, bs, bt, bu, cP, cQ int32
	var av, aw, ax, ay, az, aA, gD, gE, X, cR, aB, g, Y, cS, cT, cU int32
	var w, x, gF, gG, gH, gI, gJ, h, gK, bv, cV, gL, gM, cW, gN, cX int32
	var gO, cY, cZ, c0, gP, gQ, aC, c1, c2, L, N, c3, gR, gS, c4, c5 int32
	var c6, c7, gT, gU, gV, c8, gW, c9, da, db, dc, gX, gY, f, gZ, g0 int32
	var bw, aD, g1, O, bx, dd, de, g2, df, dg, by, bz, g3, g4, g5, g6 int32
	var g7, bA, g8, g9, ha, dh, hb, bB, aE, hc, P, bC, di, dj, hd, dk int32
	var dl, bD, bE, he, hf, hg, hh, hi, bF, hj, hk, dm, dn, aF, aG, do int32
	var dp, dq, dr, aH, ds, dt, hl, hm, du, dv, dw, dx, dy, dz, aI, aJ int32
	var dA, dB, dC, dD, aK, dE, dF, hn, y, s, z, A, B, C, ho, hp int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, Z, ai, aa, aj, dQ, hq int32
	var dR, dS, t, hr, hs, dT, dU, dV, dW, dX, dY, bG, dZ, ht, d0, d1 int32
	var bH, n, o, aL, aM, d2, d3, hu, D, bI, hv, hw, hx, bJ, hy, hz int32
	var aN, d4, aO, d5, aP, d6, d7, d8, aQ, aR, d9, hA, hB, bK, ea, eb int32
	var aS, ec, ed, ee, hC, E, bL, hD, hE, hF, bM, hG, hH, aT, ef, aU int32
	var eg, aV, eh, ei, ej, aW, aX, hI, hJ, F, d, hK, aY, ek, el, aZ int32
	var em, en, a0, eo, ep, hL, hM, hN, eq, u, hO, bN, a1, hP, Q, bO int32
	var er, es, hQ, et, eu, bP, bQ, hR, hS, hT, hU, hV, bR, hW, hX, hY int32
	var hZ, ev, ew, a2, ex, ey, bS, ez, h0, bT, a3, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, h9, ia, a4 int32
	var ib, ic, id, ie, eK, eL, ig, ih, eM, eN, eO, eP, bU, eQ, eR, a5 int32
	var ii, e, ij, eS, R, a6, bV, eT, ik, eU, eV, il, eW, eX, eY, eZ int32
	var e0, e1, e2, im, a7, e3, e4, a8, e5, e6, a9, e7, e8, e9, fa, fb int32
	var fc, bW, ba, in, fd, bX, io, bb, ip, S, bY, fe, iq, ff, bZ, ir int32
	var is, it, iu, iv, ab, fg, fh, ac, fi, iw, fj, ix, fk, fl, fm, iy int32
	var iz int32
	var iA, iB, iC, iD, iE, iF, fn, fo, fp, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, b0, bc, iO, iP, iQ, iR, iS, iT, iU, fq, iV, iW, iX, iY, iZ int64
	var i0, fr, i1, fs, i2, i3, i4, i5 int64
	_, _, _ = fK, gl, in
	ak = 0
	ft = m.G0
	b = ft - 560
	m.G0 = b
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8966(m, b+24, fu, T)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == ak {
		goto ar
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= b1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn8967(m, b+40, G)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(l4)))
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fv != bd {
		bh = bd
		goto M
	}
	al = 1
	fw = m.G0
	H = fw - 16
	m.G0 = H
	be = al + bd
	if uint32(al) <= uint32(be) {
		goto au
	}
	b2 = 0
	Fn8633(m, b2, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	iw = Fn8694(m, fh, l2, b+40)
	a = m.M
	fj = iw & 255
	if fj != 39 {
		fk = fj
		goto ax
	}
	ix = Fn8695(m, fh, l2)
	a = m.M
	fk = ix & 255
ax:
	fl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fl {
		goto N
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm
	if fm != 0 {
		goto N
	}
	Fn2144(m, ac)
	a = m.M
N:
	Fn9011(m, b+232, fk, l2, l4, l3)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if iy == -1 {
		goto ay
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iz
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
	goto b
n:
	ba = Fn12723(m, 14)
	a = m.M
	if ba == 0 {
		goto av
	}
	in = 0
	i3 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(ba)+6)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(ba))) = i4
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= fd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fd + 1
az:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	io = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bX != io {
		goto O
	}
	bb = l3 + 144
	ip = m.G0
	S = ip - 16
	m.G0 = S
	bY = 4
	fe = *(*int32)(unsafe.Add(a, uint32(bb)))
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ff = fe << 1
	if uint32(bY) < uint32(ff) {
		goto aA
	}
	bZ = bY
aB:
	Fn8635(m, S+bY, fe, iq, bZ, 4, 36)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ir != 1 {
		goto aC
	}
	is = *(*int32)(unsafe.Add(a, uint32(S)+8))
	it = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, is, it)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2144(m, G)
	a = m.M
	goto b
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		goto Q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	if fa != 0 {
		goto Q
	}
	Fn2144(m, j)
	a = m.M
Q:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto b
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto b
	}
	goto P
e:
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		goto R
	}
	Fn2144(m, F)
	a = m.M
R:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		goto S
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	if e2 != 0 {
		goto S
	}
	Fn2144(m, d)
	a = m.M
S:
	im = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if im == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if a7 == 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e3 {
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e4
	if e4 != 0 {
		goto i
	}
	Fn2144(m, a7)
	a = m.M
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if a8 == 0 {
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e5 {
		goto o
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6
	if e6 != 0 {
		goto o
	}
	Fn2144(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a9 == 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto a
	}
	Fn2144(m, a9)
	a = m.M
	goto a
T:
	if i == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eX {
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eY
	if eY != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
U:
	Fn8968(m, b+232)
	a = m.M
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ht == 0 {
		goto aD
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(bG) < uint32(d0) {
		goto aE
	}
aD:
	d1 = b + 509
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	n = b + 256
	o = b + 240
	aL = bH
	aM = dZ
j:
	d2 = 16
	d3 = b + d2
	hu = m.G0
	D = hu - d2
	m.G0 = D
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if bI != 0 {
		goto aF
	}
	aQ = o
	aR = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d3))) = aR
	m.G0 = D + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d9 == 0 {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = hA
	d = d9
aH:
	if d != 0 {
		goto aI
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hK == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aY == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = el
	if el != 0 {
		goto k
	}
	Fn2144(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aZ == 0 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < em {
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = en
	if en != 0 {
		goto q
	}
	Fn2144(m, aZ)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a0 == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto r
	}
	Fn2144(m, a0)
	a = m.M
r:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if hL == -1 {
		goto V
	}
	Fn9040(m, b+232, l1+80, b+36, b+224, l1, l3, ag)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hM == -1 {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hN
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	goto a
f:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto W
	}
	Fn2144(m, l)
	a = m.M
W:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto X
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto X
	}
	Fn2144(m, c)
	a = m.M
X:
	Fn8968(m, b+232)
	a = m.M
	goto T
c:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[79]))
	if hr < hs {
		goto aJ
	}
	Fn8601(m, t)
	a = m.M
	goto f
Y:
	t = c
	goto c
aK:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iY
	Fn9002(m, l0, b+384)
	a = m.M
	if i == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	Fn8968(m, b+40)
	a = m.M
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
	bW = ad
	goto n
Z:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ge == 0 {
		goto aa
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gf&1 != 0 {
		goto aa
	}
	aq = l1 + 72
ab:
	base.MemoryCopy(m, b+232, b+40, int32(144))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if cD == gn {
		bG = 0
		dZ = ak
		goto U
	}
	cE = b + 549
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	cG = 0
	bl = cD
	ar = cG
	W = cG
	bm = ak
	bn = ak
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bl + 1
	gs = *(*int32)(unsafe.Add(a, uint32(b)+240))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if 16 < uint32(gt) {
		goto aN
	}
	cH = b + 236
aO:
	cI = cH + bl<<3
	l = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	c = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l
	if uint32(bk) <= uint32(W) {
		goto ac
	}
	ah = cF + W*36
	as = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if as != c {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cJ {
		cK = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	gu = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	cK = gu
aP:
	gv = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	g = cK
	Y = ah
	cS = W
	cT = gv
	cU = gw
	w = bm
	x = bn
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+33)))
	gG = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn8950(m, b+384, gq, gp, b+380, l, Y, l3, gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gH == 0 {
		goto aR
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iO
	Fn9002(m, l0, b+440)
	a = m.M
	t = g
	goto c
aS:
	r = b + 232
	f5 = 20539396
	cv = b + 384
	f6 = 0
	f7 = m.G0
	k = f7 - 64
	m.G0 = k
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = f6
	cx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cw
	iI = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(k))) = iI
	f8 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f8
	cy = 20539400
	f9 = *(*int32)(unsafe.Add(a, _consts[94]))
	if f9 != 2 {
		goto aT
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cy
	Fn4273(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = cw
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ga == cz {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = k + 64
	gc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gc != 0 {
		goto aK
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = gd
	goto Z
aU:
	fK = 0
	iB = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(I)+31)) = iB
	iC = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(I))) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 167503724544
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = -4294967257
	U = b + 192
	V = b + 232
	fL = m.G0
	q = fL - 32
	m.G0 = q
	b8 = Fn8818(m)
	a = m.M
	Fn8799(m, q+4, V)
	a = m.M
	if b8 == 2 {
		goto aV
	}
	Fn4821(m, b8)
	a = m.M
aV:
	b9 = -1
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[79]))
	ca = fN + b9
	*(*int32)(unsafe.Add(a, _consts[79])) = ca
	am = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if am == fM {
		goto u
	}
	if 0 < ca {
		goto aW
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if T == 20198636 {
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fG != 0 {
		goto aX
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fH == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if ad != 0 {
		goto aY
	}
	bW = 0
	goto n
as:
	I = Fn12723(m, 39)
	a = m.M
	if I != 0 {
		goto aU
	}
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bh + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fE = 123
	*(*uint8)(unsafe.Add(a, uint32(fD+bh))) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 19599460
	fF = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 559
	if fF != 2 {
		goto aS
	}
	ag = 20539400
	goto Z
aZ:
	fC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bh = fC
	goto M
au:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b4 = 8
	b5 = b3 << 1
	if uint32(be) < uint32(b5) {
		goto a0
	}
	bf = be
a1:
	if uint32(bf) < uint32(b4) {
		goto a2
	}
	bg = bf
a3:
	Fn8635(m, H+4, b3, fx, bg, al, al)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fy != 1 {
		goto a4
	}
	fz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fz, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bf = b5
	goto a1
a2:
	bg = b4
	goto a3
a4:
	fB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bg
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fB
	m.G0 = H + 16
	goto aZ
aX:
	b7 = 40
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+384)
	Fn8591(m, b+232, 16780778, b+b7)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fI == -1 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fJ
	iA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	goto b
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6 < 1073741824 {
		goto aL
	}
	bW = ad
	goto n
a5:
	p = b + 232
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if cf == 2 {
		goto v
	}
	if cf != 0 {
		goto a6
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fU == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = fV
a7:
	Fn12725(m, cm)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ae == 0 {
		goto l
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[79]))
	if fZ < f0 {
		goto a8
	}
	Fn8601(m, ae)
	a = m.M
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if f1 < 1 {
		goto a9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Fn12725(m, f2)
	a = m.M
a9:
	af = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if af == 0 {
		goto m
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[79]))
	if f3 < f4 {
		goto ba
	}
	Fn8601(m, af)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	Fn9002(m, l0, b+192)
	a = m.M
	if i == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu == 0 {
		goto P
	}
	goto b
u:
	fO = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fO != -1 {
		goto bc
	}
	cc = b9
	fp = fn
bd:
	an = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if an == 0 {
		goto x
	}
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[79]))
	if fQ < fR {
		goto be
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cb + 1
	goto u
x:
	fS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fS
	iG = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = iG
	v = Fn12722(m, 32)
	a = m.M
	if v == 0 {
		goto bf
	}
	fT = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fT
	iH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = iH
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fp
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cc
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+28)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ce)
	m.G0 = q + 32
	goto a5
bg:
	Fn8633(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	J = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if J != 0 {
		goto bh
	}
	fo = 1
bi:
	cc = J
	fp = base.I64_extend_i32_u(J)<<32 | fo
	goto bd
bh:
	fP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bi = Fn12722(m, J)
	a = m.M
	if bi == 0 {
		goto bg
	}
	if J == 0 {
		goto bj
	}
	base.MemoryCopy(m, bi, fP, J)
bj:
	fo = base.I64_extend_i32_u(bi)
	goto bi
be:
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cd {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cd + 1
	goto x
bf:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ch == 0 {
		goto bk
	}
	bj = cg
	ci = ch
bl:
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[79]))
	if fW < fX {
		goto bm
	}
	Fn8601(m, ao)
	a = m.M
y:
	cl = ci + -1
	if cl != 0 {
		bj = bj + 4
		ci = cl
		goto bl
	}
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fY == 0 {
		goto v
	}
	cm = cg
	goto a7
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ck
	if ck != 0 {
		goto y
	}
	Fn2144(m, ao)
	a = m.M
	goto y
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto l
	}
	Fn2144(m, ae)
	a = m.M
	goto l
m:
	goto bb
ba:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto m
	}
	Fn2144(m, af)
	a = m.M
	goto m
aT:
	Fn8982(m, k+24, f5, k)
	a = m.M
	iJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if iJ == 1 {
		iK = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = iK
		iL = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = iL
		iM = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = iM
		iN = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = iN
		*(*int32)(unsafe.Add(a, uint32(r))) = 1
		goto t
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	gb = *(*int32)(unsafe.Add(a, _consts[100]))
	if gb != 0 {
		goto bn
	}
	cB = cA
bo:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cB
	goto t
bn:
	cB = cy
	goto bo
aa:
	cC = 20539504
	gg = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if gg == 3 {
		aq = cC
		goto ab
	}
	gh = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	switch gh {
	default:
	case 2:
		goto bp
	case 3:
		goto bq
	}
	gi = 0
	gj = 2
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(gj)
	ap = Fn12722(m, 112)
	a = m.M
	if ap == gi {
		goto br
	}
	gk = 32
	*(*uint8)(unsafe.Add(a, uint32(ap)+8)) = uint8(gk)
	*(*int64)(unsafe.Add(a, uint32(ap))) = 4294967297
	gl = 0
	gm = 3
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(gm)
	*(*int32)(unsafe.Add(a, _consts[102])) = ap
bq:
	aq = cC
	goto ab
bp:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cH = gs
	goto aO
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if dQ != hq {
		bl = dQ
		ar = Z
		W = ai
		bm = aa
		bn = aj
		goto aM
	}
	bG = Z
	dZ = aa
	goto U
ad:
	Fn2144(m, c)
	a = m.M
	Z = dM
	ai = dN
	aa = dO
	aj = dP
	goto g
d:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[79]))
	if ho < hp {
		goto bs
	}
	Fn8601(m, s)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto ae
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto ae
	}
	Fn2144(m, l)
	a = m.M
ae:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		Z = z
		ai = A
		aa = B
		aj = C
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		Z = z
		ai = A
		aa = B
		aj = C
		goto g
	}
	dM = z
	dN = A
	dO = B
	dP = C
	goto ad
bt:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	hn = m.G0
	y = hn - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	fq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fq | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = fq | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19581408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	L = cS + 1
	N = ar + gF
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if c3 == 0 {
		goto bw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = g
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gS
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gR
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if gT == 1 {
		goto bt
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c3)))
	gV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gV != 0 {
		goto by
	}
	c8 = 20
bz:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+32)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if c9 == 2 {
		goto bA
	}
	da = c9
bB:
	if da&1 != 0 {
		goto bC
	}
	db = 20
bD:
	dc = Y + db
	gX = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+228))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if gZ == 1 {
		goto af
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g0 != bw {
		bA = bw
		goto ag
	}
	aD = 1
	g1 = m.G0
	O = g1 - 16
	m.G0 = O
	bx = aD + bw
	if uint32(aD) <= uint32(bx) {
		goto bE
	}
	dd = 0
	Fn8633(m, dd, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c
	if gr&255 == 2 {
		goto bG
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if gI != 1 {
		s = c
		z = ar
		A = W
		B = K
		C = X
		goto d
	}
	gJ = m.G0
	h = gJ - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 428
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(h+12)
	Fn8591(m, h+52, 16963301, h+16)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(gK)))
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cV {
		cW = bv
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV + 1
	gL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cW = gM
bH:
	gN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, h+32, gN)
	a = m.M
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cW
	iS = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = iS
	gO = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gO
	cY = h + 16
	Fn8924(m, b+384, cY)
	a = m.M
	Fn8798(m, cY)
	a = m.M
	m.G0 = h + 64
	Fn9002(m, l0, b+384)
	a = m.M
	goto Y
ac:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+87)))
	if gy&16 != 0 {
		goto bI
	}
	cL = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = cL + 1
bJ:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
bK:
	at = Fn12723(m, 8)
	a = m.M
	if at == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	av = 0
	aw = at
	ax = 19765972
	ay = bm & -256
	az = 1
	bc = 0
	aA = bn
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ay
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(gE)
	Fn9002(m, l0, b+384)
	a = m.M
	goto f
bL:
	X = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cR = Fn8949(m, l1+8, K, X)
	a = m.M
	if cR == 0 {
		goto bF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if uint32(bk) <= uint32(aB) {
		goto bu
	}
	g = c
	Y = cF + aB*36
	cS = aB
	cT = X
	cU = K
	w = K
	x = X
	goto aQ
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	K = Fn3114(m, c, b+384)
	a = m.M
	if K != 0 {
		goto bL
	}
	cO = b + 520
	gz = m.G0
	bo = gz - 16
	m.G0 = bo
	au = Fn4125(m)
	a = m.M
	if au == 0 {
		goto bN
	}
	gA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gB = *(*int32)(unsafe.Add(a, _consts[78]))
	if gB == 2 {
		goto bO
	}
	Fn8564(m, bo+15)
	a = m.M
bO:
	gC = *(*int32)(unsafe.Add(a, _consts[81]))
	if gA == gC {
		goto bP
	}
	Fn8565(m, cO, au)
	a = m.M
bQ:
	m.G0 = bo + 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+544))
	br = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+536))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		av = bp
		aw = br
		ax = bq
		ay = bu
		az = bs
		bc = b0
		aA = bt
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		av = bp
		aw = br
		ax = bq
		ay = bu
		az = bs
		bc = b0
		aA = bt
		goto A
	}
	Fn2144(m, c)
	a = m.M
	av = bp
	aw = br
	ax = bq
	ay = bu
	az = bs
	bc = b0
	aA = bt
	goto A
bP:
	Fn8570(m, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8566(m, cO)
	a = m.M
	goto bQ
bG:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ + 1
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c0
	Fn9022(m, b+384, l1, b+428, b+424, l3, ag, aq, b+224)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gP != -1 {
		gQ = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gQ
		iT = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iT
		Fn8954(m, b+440)
		a = m.M
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c0
	if aC == 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		goto B
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c2
	if c2 != 0 {
		goto B
	}
	Fn2144(m, aC)
	a = m.M
B:
	s = c
	z = ar
	A = W
	B = K
	C = X
	goto d
bS:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c7
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aJ == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dB
	if dB != 0 {
		goto C
	}
	Fn2144(m, aJ)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD
	if dD != 0 {
		goto D
	}
	Fn2144(m, aI)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c5
	if aK == 0 {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	Fn2144(m, aK)
	a = m.M
	s = g
	z = N
	A = L
	B = w
	C = x
	goto d
bw:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[79]))
	if hl < hm {
		goto bT
	}
	Fn8601(m, g)
	a = m.M
E:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ah
	}
	Fn2144(m, l)
	a = m.M
ah:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		Z = N
		ai = L
		aa = w
		aj = x
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz == 0 {
		dM = N
		dN = L
		dO = w
		dP = x
		goto ad
	}
	Z = N
	ai = L
	aa = w
	aj = x
	goto g
by:
	c8 = 0
	goto bz
bA:
	da = gW
	goto bB
bC:
	db = c8
	goto bD
af:
	ha = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(ha)
	Fn9023(m, b+384, f, gY, gX)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dh != -1 {
		dn = dh
		goto ai
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hb != bB {
		bF = bB
		goto aj
	}
	aE = 1
	hc = m.G0
	P = hc - 16
	m.G0 = P
	bC = aE + bB
	if uint32(aE) <= uint32(bC) {
		goto bU
	}
	di = 0
	Fn8633(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bA + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = 44
	*(*uint8)(unsafe.Add(a, uint32(g8+bA))) = uint8(g9)
	goto af
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = g7
	goto ag
bE:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = 8
	dg = de << 1
	if uint32(bx) < uint32(dg) {
		goto bW
	}
	by = bx
bX:
	if uint32(by) < uint32(df) {
		goto bY
	}
	bz = by
bZ:
	Fn8635(m, O+4, de, g2, bz, aD, aD)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if g3 != 1 {
		goto b0
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, g4, g5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	by = dg
	goto bX
bY:
	bz = df
	goto bZ
b0:
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g6
	m.G0 = O + 16
	goto bV
ai:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c7
	if aF == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		goto F
	}
	Fn2144(m, aF)
	a = m.M
F:
	if aG == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr
	if dr != 0 {
		goto G
	}
	Fn2144(m, aG)
	a = m.M
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c5
	if aH == 0 {
		t = g
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		t = g
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		t = g
		goto c
	}
	Fn2144(m, aH)
	a = m.M
	t = g
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF + 1
	hj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = 58
	*(*uint8)(unsafe.Add(a, uint32(hj+bF))) = uint8(hk)
	Fn8994(m, b+384, gU+8, b+424, f, l3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dm == -1 {
		goto bS
	}
	dn = dm
	goto ai
b1:
	hi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = hi
	goto aj
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = 8
	dl = dj << 1
	if uint32(bC) < uint32(dl) {
		goto b2
	}
	bD = bC
b3:
	if uint32(bD) < uint32(dk) {
		goto b4
	}
	bE = bD
b5:
	Fn8635(m, P+4, dj, hd, bE, aE, aE)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if he != 1 {
		goto b6
	}
	hf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, hf, hg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bD = dl
	goto b3
b4:
	bE = dk
	goto b5
b6:
	hh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hh
	m.G0 = P + 16
	goto b1
bT:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
	goto E
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto z
	}
	Fn2144(m, s)
	a = m.M
	goto z
aJ:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
	goto f
b7:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	ii = m.G0
	e = ii - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fs | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fs | base.I64_extend_i32_u(e+8)
	Fn8591(m, e+52, 16777605, e+16)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	R = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if R != 0 {
		goto b9
	}
	bV = 1
ak:
	if a5 == 0 {
		goto al
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eT < 1073741824 {
		goto ca
	}
al:
	ik = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, e+52, ik)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= eU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eV
	i2 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i2
	il = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = il
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	eW = e + 16
	Fn8924(m, b+232, eW)
	a = m.M
	Fn8798(m, eW)
	a = m.M
	if ij == eV {
		goto cc
	}
	Fn12725(m, eS)
	a = m.M
cc:
	m.G0 = e + 64
	Fn9002(m, l0, b+232)
	a = m.M
	goto T
aF:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if hv != hw {
		goto cd
	}
	hx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hx == -1 {
		goto ce
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bJ
	hy = Fn1786(m, bI, b+244, D+8, D+12)
	a = m.M
	if hy == bJ {
		goto cf
	}
	hz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hz + -1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4 + 1
cg:
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		aQ = aO
		aR = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5 + 1
	aQ = aO
	aR = aN
	goto p
ce:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if aP == 0 {
		goto H
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d6 {
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d7
	if d7 != 0 {
		goto H
	}
	Fn2144(m, aP)
	a = m.M
H:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	aQ = o
	aR = d8
	goto p
aG:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hB != 1 {
		goto am
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ea
	if bK == ea {
		goto am
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aS == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ed
	if ed != 0 {
		goto I
	}
	Fn2144(m, aS)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	goto j
am:
	ee = b + 8
	hC = m.G0
	E = hC - 16
	m.G0 = E
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if bL != 0 {
		goto ch
	}
	aW = n
	aX = 0
J:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ee))) = aX
	m.G0 = E + 16
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = hI
	d = hJ
	goto aH
ch:
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if hD != hE {
		goto ci
	}
	hF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hF == -1 {
		goto cj
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bM
	hG = Fn1786(m, bL, b+260, E+8, E+12)
	a = m.M
	if hG == bM {
		goto ck
	}
	hH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = hH + -1
	aT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ef + 1
cl:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		aW = aU
		aX = aT
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eg + 1
	aW = aU
	aX = aT
	goto J
cj:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ei
	if ei != 0 {
		goto K
	}
	Fn2144(m, aV)
	a = m.M
K:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	aW = n
	aX = ej
	goto J
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = F
	hY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+87)))
	if hZ&16 != 0 {
		goto cm
	}
	ev = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ev {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ev + 1
cn:
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ew + 1
co:
	a2 = Fn12723(m, 8)
	a = m.M
	if a2 == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	ex = 0
	eD = ex
	eE = ex
	eF = a2
	eG = 1
	eH = aL
	eI = 19765972
	eJ = aM
	fr = 0
cp:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(eE)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eJ
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(h9)
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(ia)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eH<<8 | eD
	Fn9002(m, l0, b+384)
	a = m.M
	goto e
V:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eq&1 != 0 {
		goto b8
	}
	if eq&65280 == 0 {
		goto an
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hO != bN {
		bR = bN
		goto ao
	}
	a1 = 1
	hP = m.G0
	Q = hP - 16
	m.G0 = Q
	bO = a1 + bN
	if uint32(a1) <= uint32(bO) {
		goto cq
	}
	er = 0
	Fn8633(m, er, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bR + 1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hX = 125
	*(*uint8)(unsafe.Add(a, uint32(hW+bR))) = uint8(hX)
	goto an
cr:
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = hV
	goto ao
cq:
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	et = 8
	eu = es << 1
	if uint32(bO) < uint32(eu) {
		goto cs
	}
	bP = bO
ct:
	if uint32(bP) < uint32(et) {
		goto cu
	}
	bQ = bP
cv:
	Fn8635(m, Q+4, es, hQ, bQ, a1, a1)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hR != 1 {
		goto cw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, hS, hT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bP = eu
	goto ct
cu:
	bQ = et
	goto cv
cw:
	hU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = hU
	m.G0 = Q + 16
	goto cr
cx:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bS
	Fn9022(m, b+428, l1, b+440, b+424, l3, ag, aq, b+224)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ib == -1 {
		goto cy
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ic
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i1
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[79]))
	if id < ie {
		goto cz
	}
	Fn8601(m, d)
	a = m.M
	goto e
cm:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bS = Fn3114(m, d, b+384)
	a = m.M
	if bS != 0 {
		goto cx
	}
	ez = b + 480
	h0 = m.G0
	bT = h0 - 16
	m.G0 = bT
	a3 = Fn4125(m)
	a = m.M
	if a3 == 0 {
		goto cB
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h2 = *(*int32)(unsafe.Add(a, _consts[78]))
	if h2 == 2 {
		goto cC
	}
	Fn8564(m, bT+15)
	a = m.M
cC:
	h3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if h1 == h3 {
		goto cD
	}
	Fn8565(m, ez, a3)
	a = m.M
cE:
	m.G0 = bT + 16
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+480))
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto ap
	}
	Fn2144(m, d)
	a = m.M
ap:
	eD = eA & 255
	eE = h4
	eF = h6
	eG = h7
	eH = int32(uint32(eA) >> 8)
	eI = h5
	eJ = h8
	fr = i0
	goto cp
cD:
	Fn8570(m, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn8566(m, ez)
	a = m.M
	goto cE
cy:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[79]))
	if ig < ih {
		goto cF
	}
	Fn8601(m, d)
	a = m.M
L:
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eO {
		goto aq
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eP
	if eP != 0 {
		goto aq
	}
	Fn2144(m, F)
	a = m.M
aq:
	bU = int32(uint32(bS) >> 8)
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		aL = bU
		aM = a4
		goto j
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		aL = bU
		aM = a4
		goto j
	}
	Fn2144(m, d)
	a = m.M
	aL = bU
	aM = a4
	goto j
cz:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto e
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
cF:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto L
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto L
	}
	Fn2144(m, d)
	a = m.M
	goto L
ca:
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT + 1
	goto al
cG:
	Fn8633(m, 1, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	a6 = Fn12722(m, R)
	a = m.M
	if a6 == 0 {
		goto cG
	}
	if R == 0 {
		bV = a6
		goto ak
	}
	base.MemoryCopy(m, a6, eS, R)
	bV = a6
	goto ak
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bX + 1
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ab = iv + bX*36
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = bW
	fg = 14
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = fg
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	goto h
aA:
	bZ = ff
	goto aB
aC:
	iu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = iu
	m.G0 = S + 16
	goto O
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, ft, b, fu, T, G, i, j, b1, fv, bd, al, fw, H, be, b2 int32
	var b3, fx, b4, b5, bf, bg, fy, fz, fA, fB, fC, bh, fD, fE, fF, I int32
	var fG, fH, ad, b6, b7, fI, fJ, fK, U, V, fL, q, b8, b9, fM, fN int32
	var ca, am, cb, fO, J, fP, bi, cc, an, fQ, fR, cd, fS, v, fT, ce int32
	var p, cf, fU, fV, cg, ch, bj, ci, ao, fW, fX, cj, ck, cl, fY, cm int32
	var ae, fZ, f0, cn, co, f1, f2, af, f3, f4, cp, cq, cr, cs, ct, cu int32
	var r, f5, cv, f6, f7, k, cw, cx, f8, cy, f9, cz, ga, cA, gb, cB int32
	var gc, gd, ag, ge, gf, cC, gg, gh, gi, gj, ap, gk, gl, gm, aq, cD int32
	var gn, cE, gp, gq, cF, bk, gr, cG, bl, ar, W, bm, bn, gs, gt, cH int32
	var cI, l, c, ah, as, cJ, gu, cK, gv, gw, gx, gy, cL, cM, at, cN int32
	var K, cO, gz, bo, au, gA, gB, gC, bp, bq, br, bs, bt, bu, cP, cQ int32
	var av, aw, ax, ay, az, aA, gD, gE, X, cR, aB, g, Y, cS, cT, cU int32
	var w, x, gF, gG, gH, gI, gJ, h, gK, bv, cV, gL, gM, cW, gN, cX int32
	var gO, cY, cZ, c0, gP, gQ, aC, c1, c2, L, N, c3, gR, gS, c4, c5 int32
	var c6, c7, gT, gU, gV, c8, gW, c9, da, db, dc, gX, gY, f, gZ, g0 int32
	var bw, aD, g1, O, bx, dd, de, g2, df, dg, by, bz, g3, g4, g5, g6 int32
	var g7, bA, g8, g9, ha, dh, hb, bB, aE, hc, P, bC, di, dj, hd, dk int32
	var dl, bD, bE, he, hf, hg, hh, hi, bF, hj, hk, dm, dn, aF, aG, do int32
	var dp, dq, dr, aH, ds, dt, hl, hm, du, dv, dw, dx, dy, dz, aI, aJ int32
	var dA, dB, dC, dD, aK, dE, dF, hn, y, s, z, A, B, C, ho, hp int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, Z, ai, aa, aj, dQ, hq int32
	var dR, dS, t, hr, hs, dT, dU, dV, dW, dX, dY, bG, dZ, ht, d0, d1 int32
	var bH, n, o, aL, aM, d2, d3, hu, D, bI, hv, hw, hx, bJ, hy, hz int32
	var aN, d4, aO, d5, aP, d6, d7, d8, aQ, aR, d9, hA, hB, bK, ea, eb int32
	var aS, ec, ed, ee, hC, E, bL, hD, hE, hF, bM, hG, hH, aT, ef, aU int32
	var eg, aV, eh, ei, ej, aW, aX, hI, hJ, F, d, hK, aY, ek, el, aZ int32
	var em, en, a0, eo, ep, hL, hM, hN, eq, u, hO, bN, a1, hP, Q, bO int32
	var er, es, hQ, et, eu, bP, bQ, hR, hS, hT, hU, hV, bR, hW, hX, hY int32
	var hZ, ev, ew, a2, ex, ey, bS, ez, h0, bT, a3, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, h9, ia, a4 int32
	var ib, ic, id, ie, eK, eL, ig, ih, eM, eN, eO, eP, bU, eQ, eR, a5 int32
	var ii, e, ij, eS, R, a6, bV, eT, ik, eU, eV, il, eW, eX, eY, eZ int32
	var e0, e1, e2, im, a7, e3, e4, a8, e5, e6, a9, e7, e8, e9, fa, fb int32
	var fc, bW, ba, in, fd, bX, io, bb, ip, S, bY, fe, iq, ff, bZ, ir int32
	var is, it, iu, iv, ab, fg, fh, ac, fi, iw, fj, ix, fk, fl, fm, iy int32
	var iz int32
	var iA, iB, iC, iD, iE, iF, fn, fo, fp, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, b0, bc, iO, iP, iQ, iR, iS, iT, iU, fq, iV, iW, iX, iY, iZ int64
	var i0, fr, i1, fs, i2, i3, i4, i5 int64
	_, _, _ = fK, gl, in
	ak = 0
	ft = m.G0
	b = ft - 560
	m.G0 = b
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8966(m, b+24, fu, T)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == ak {
		goto ar
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if j == 0 {
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= b1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn8967(m, b+40, G)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(l4)))
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fv != bd {
		bh = bd
		goto M
	}
	al = 1
	fw = m.G0
	H = fw - 16
	m.G0 = H
	be = al + bd
	if uint32(al) <= uint32(be) {
		goto au
	}
	b2 = 0
	Fn8633(m, b2, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8571(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 560
	return
h:
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	iw = Fn8694(m, fh, l2, b+40)
	a = m.M
	fj = iw & 255
	if fj != 39 {
		fk = fj
		goto ax
	}
	ix = Fn8695(m, fh, l2)
	a = m.M
	fk = ix & 255
ax:
	fl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fl {
		goto N
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm
	if fm != 0 {
		goto N
	}
	Fn2144(m, ac)
	a = m.M
N:
	Fn9047(m, b+232, fk, l2, l4, l3)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if iy == -1 {
		goto ay
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iz
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i5
	goto b
n:
	ba = Fn12723(m, 14)
	a = m.M
	if ba == 0 {
		goto av
	}
	in = 0
	i3 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(ba)+6)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(ba))) = i4
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= fd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fd + 1
az:
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	io = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if bX != io {
		goto O
	}
	bb = l3 + 144
	ip = m.G0
	S = ip - 16
	m.G0 = S
	bY = 4
	fe = *(*int32)(unsafe.Add(a, uint32(bb)))
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ff = fe << 1
	if uint32(bY) < uint32(ff) {
		goto aA
	}
	bZ = bY
aB:
	Fn8635(m, S+bY, fe, iq, bZ, 4, 36)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ir != 1 {
		goto aC
	}
	is = *(*int32)(unsafe.Add(a, uint32(S)+8))
	it = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, is, it)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2144(m, G)
	a = m.M
	goto b
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		goto Q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	if fa != 0 {
		goto Q
	}
	Fn2144(m, j)
	a = m.M
Q:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto b
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto b
	}
	goto P
e:
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		goto R
	}
	Fn2144(m, F)
	a = m.M
R:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		goto S
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	if e2 != 0 {
		goto S
	}
	Fn2144(m, d)
	a = m.M
S:
	im = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if im == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if a7 == 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e3 {
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e4
	if e4 != 0 {
		goto i
	}
	Fn2144(m, a7)
	a = m.M
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if a8 == 0 {
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e5 {
		goto o
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6
	if e6 != 0 {
		goto o
	}
	Fn2144(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a9 == 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto a
	}
	Fn2144(m, a9)
	a = m.M
	goto a
T:
	if i == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eX {
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eY
	if eY != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
U:
	Fn8968(m, b+232)
	a = m.M
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ht == 0 {
		goto aD
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(bG) < uint32(d0) {
		goto aE
	}
aD:
	d1 = b + 509
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	n = b + 256
	o = b + 240
	aL = bH
	aM = dZ
j:
	d2 = 16
	d3 = b + d2
	hu = m.G0
	D = hu - d2
	m.G0 = D
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if bI != 0 {
		goto aF
	}
	aQ = o
	aR = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d3))) = aR
	m.G0 = D + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d9 == 0 {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = hA
	d = d9
aH:
	if d != 0 {
		goto aI
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hK == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aY == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = el
	if el != 0 {
		goto k
	}
	Fn2144(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aZ == 0 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < em {
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = en
	if en != 0 {
		goto q
	}
	Fn2144(m, aZ)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a0 == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto r
	}
	Fn2144(m, a0)
	a = m.M
r:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if hL == -1 {
		goto V
	}
	Fn9063(m, b+232, l1+80, b+36, b+224, l1, l3, ag)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hM == -1 {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hN
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	goto a
f:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto W
	}
	Fn2144(m, l)
	a = m.M
W:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto X
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto X
	}
	Fn2144(m, c)
	a = m.M
X:
	Fn8968(m, b+232)
	a = m.M
	goto T
c:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[79]))
	if hr < hs {
		goto aJ
	}
	Fn8601(m, t)
	a = m.M
	goto f
Y:
	t = c
	goto c
aK:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iY
	Fn9002(m, l0, b+384)
	a = m.M
	if i == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	Fn8968(m, b+40)
	a = m.M
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
	bW = ad
	goto n
Z:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ge == 0 {
		goto aa
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gf&1 != 0 {
		goto aa
	}
	aq = l1 + 72
ab:
	base.MemoryCopy(m, b+232, b+40, int32(144))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if cD == gn {
		bG = 0
		dZ = ak
		goto U
	}
	cE = b + 549
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	cG = 0
	bl = cD
	ar = cG
	W = cG
	bm = ak
	bn = ak
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bl + 1
	gs = *(*int32)(unsafe.Add(a, uint32(b)+240))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if 16 < uint32(gt) {
		goto aN
	}
	cH = b + 236
aO:
	cI = cH + bl<<3
	l = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	c = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l
	if uint32(bk) <= uint32(W) {
		goto ac
	}
	ah = cF + W*36
	as = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if as != c {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cJ {
		cK = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	gu = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	cK = gu
aP:
	gv = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	g = cK
	Y = ah
	cS = W
	cT = gv
	cU = gw
	w = bm
	x = bn
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+33)))
	gG = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn8950(m, b+384, gq, gp, b+380, l, Y, l3, gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gH == 0 {
		goto aR
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iO
	Fn9002(m, l0, b+440)
	a = m.M
	t = g
	goto c
aS:
	r = b + 232
	f5 = 20539396
	cv = b + 384
	f6 = 0
	f7 = m.G0
	k = f7 - 64
	m.G0 = k
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = f6
	cx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cw
	iI = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(k))) = iI
	f8 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f8
	cy = 20539400
	f9 = *(*int32)(unsafe.Add(a, _consts[94]))
	if f9 != 2 {
		goto aT
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cy
	Fn4273(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = cw
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ga == cz {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = k + 64
	gc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gc != 0 {
		goto aK
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = gd
	goto Z
aU:
	fK = 0
	iB = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(I)+31)) = iB
	iC = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(I))) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 167503724544
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = -4294967257
	U = b + 192
	V = b + 232
	fL = m.G0
	q = fL - 32
	m.G0 = q
	b8 = Fn8818(m)
	a = m.M
	Fn8799(m, q+4, V)
	a = m.M
	if b8 == 2 {
		goto aV
	}
	Fn4821(m, b8)
	a = m.M
aV:
	b9 = -1
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[79]))
	ca = fN + b9
	*(*int32)(unsafe.Add(a, _consts[79])) = ca
	am = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if am == fM {
		goto u
	}
	if 0 < ca {
		goto aW
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if T == 20198636 {
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if fG != 0 {
		goto aX
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fH == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	if ad != 0 {
		goto aY
	}
	bW = 0
	goto n
as:
	I = Fn12723(m, 39)
	a = m.M
	if I != 0 {
		goto aU
	}
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bh + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fE = 123
	*(*uint8)(unsafe.Add(a, uint32(fD+bh))) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = base.I64_extend_i32_u(l4)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 19599460
	fF = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 440
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 559
	if fF != 2 {
		goto aS
	}
	ag = 20539400
	goto Z
aZ:
	fC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bh = fC
	goto M
au:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b4 = 8
	b5 = b3 << 1
	if uint32(be) < uint32(b5) {
		goto a0
	}
	bf = be
a1:
	if uint32(bf) < uint32(b4) {
		goto a2
	}
	bg = bf
a3:
	Fn8635(m, H+4, b3, fx, bg, al, al)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fy != 1 {
		goto a4
	}
	fz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fz, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bf = b5
	goto a1
a2:
	bg = b4
	goto a3
a4:
	fB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bg
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fB
	m.G0 = H + 16
	goto aZ
aX:
	b7 = 40
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 19598984
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+384)
	Fn8591(m, b+232, 16780778, b+b7)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fI == -1 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fJ
	iA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	goto b
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6 < 1073741824 {
		goto aL
	}
	bW = ad
	goto n
a5:
	p = b + 232
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if cf == 2 {
		goto v
	}
	if cf != 0 {
		goto a6
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fU == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = fV
a7:
	Fn12725(m, cm)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ae == 0 {
		goto l
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[79]))
	if fZ < f0 {
		goto a8
	}
	Fn8601(m, ae)
	a = m.M
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if f1 < 1 {
		goto a9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Fn12725(m, f2)
	a = m.M
a9:
	af = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if af == 0 {
		goto m
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[79]))
	if f3 < f4 {
		goto ba
	}
	Fn8601(m, af)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	Fn9002(m, l0, b+192)
	a = m.M
	if i == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu == 0 {
		goto P
	}
	goto b
u:
	fO = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fO != -1 {
		goto bc
	}
	cc = b9
	fp = fn
bd:
	an = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if an == 0 {
		goto x
	}
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[79]))
	if fQ < fR {
		goto be
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cb + 1
	goto u
x:
	fS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fS
	iG = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = iG
	v = Fn12722(m, 32)
	a = m.M
	if v == 0 {
		goto bf
	}
	fT = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fT
	iH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = iH
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fp
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cc
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+28)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ce)
	m.G0 = q + 32
	goto a5
bg:
	Fn8633(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	J = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if J != 0 {
		goto bh
	}
	fo = 1
bi:
	cc = J
	fp = base.I64_extend_i32_u(J)<<32 | fo
	goto bd
bh:
	fP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bi = Fn12722(m, J)
	a = m.M
	if bi == 0 {
		goto bg
	}
	if J == 0 {
		goto bj
	}
	base.MemoryCopy(m, bi, fP, J)
bj:
	fo = base.I64_extend_i32_u(bi)
	goto bi
be:
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cd {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cd + 1
	goto x
bf:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ch == 0 {
		goto bk
	}
	bj = cg
	ci = ch
bl:
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[79]))
	if fW < fX {
		goto bm
	}
	Fn8601(m, ao)
	a = m.M
y:
	cl = ci + -1
	if cl != 0 {
		bj = bj + 4
		ci = cl
		goto bl
	}
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fY == 0 {
		goto v
	}
	cm = cg
	goto a7
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ck
	if ck != 0 {
		goto y
	}
	Fn2144(m, ao)
	a = m.M
	goto y
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto l
	}
	Fn2144(m, ae)
	a = m.M
	goto l
m:
	goto bb
ba:
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto m
	}
	Fn2144(m, af)
	a = m.M
	goto m
aT:
	Fn8982(m, k+24, f5, k)
	a = m.M
	iJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if iJ == 1 {
		iK = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = iK
		iL = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = iL
		iM = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = iM
		iN = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = iN
		*(*int32)(unsafe.Add(a, uint32(r))) = 1
		goto t
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	gb = *(*int32)(unsafe.Add(a, _consts[100]))
	if gb != 0 {
		goto bn
	}
	cB = cA
bo:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cB
	goto t
bn:
	cB = cy
	goto bo
aa:
	cC = 20539504
	gg = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if gg == 3 {
		aq = cC
		goto ab
	}
	gh = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	switch gh {
	default:
	case 2:
		goto bp
	case 3:
		goto bq
	}
	gi = 0
	gj = 2
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(gj)
	ap = Fn12722(m, 112)
	a = m.M
	if ap == gi {
		goto br
	}
	gk = 32
	*(*uint8)(unsafe.Add(a, uint32(ap)+8)) = uint8(gk)
	*(*int64)(unsafe.Add(a, uint32(ap))) = 4294967297
	gl = 0
	gm = 3
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(gm)
	*(*int32)(unsafe.Add(a, _consts[102])) = ap
bq:
	aq = cC
	goto ab
bp:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cH = gs
	goto aO
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if dQ != hq {
		bl = dQ
		ar = Z
		W = ai
		bm = aa
		bn = aj
		goto aM
	}
	bG = Z
	dZ = aa
	goto U
ad:
	Fn2144(m, c)
	a = m.M
	Z = dM
	ai = dN
	aa = dO
	aj = dP
	goto g
d:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[79]))
	if ho < hp {
		goto bs
	}
	Fn8601(m, s)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto ae
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto ae
	}
	Fn2144(m, l)
	a = m.M
ae:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		Z = z
		ai = A
		aa = B
		aj = C
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		Z = z
		ai = A
		aa = B
		aj = C
		goto g
	}
	dM = z
	dN = A
	dO = B
	dP = C
	goto ad
bt:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	hn = m.G0
	y = hn - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	fq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fq | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = fq | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19581408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	L = cS + 1
	N = ar + gF
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if c3 == 0 {
		goto bw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = g
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gS
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gR
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if gT == 1 {
		goto bt
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c3)))
	gV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gV != 0 {
		goto by
	}
	c8 = 20
bz:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+32)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	if c9 == 2 {
		goto bA
	}
	da = c9
bB:
	if da&1 != 0 {
		goto bC
	}
	db = 20
bD:
	dc = Y + db
	gX = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+228))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if gZ == 1 {
		goto af
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g0 != bw {
		bA = bw
		goto ag
	}
	aD = 1
	g1 = m.G0
	O = g1 - 16
	m.G0 = O
	bx = aD + bw
	if uint32(aD) <= uint32(bx) {
		goto bE
	}
	dd = 0
	Fn8633(m, dd, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c
	if gr&255 == 2 {
		goto bG
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if gI != 1 {
		s = c
		z = ar
		A = W
		B = K
		C = X
		goto d
	}
	gJ = m.G0
	h = gJ - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 428
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(h+12)
	Fn8591(m, h+52, 16963301, h+16)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(gK)))
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cV {
		cW = bv
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV + 1
	gL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cW = gM
bH:
	gN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, h+32, gN)
	a = m.M
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cW
	iS = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = iS
	gO = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gO
	cY = h + 16
	Fn8924(m, b+384, cY)
	a = m.M
	Fn8798(m, cY)
	a = m.M
	m.G0 = h + 64
	Fn9002(m, l0, b+384)
	a = m.M
	goto Y
ac:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+87)))
	if gy&16 != 0 {
		goto bI
	}
	cL = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = cL + 1
bJ:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
bK:
	at = Fn12723(m, 8)
	a = m.M
	if at == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	av = 0
	aw = at
	ax = 19765972
	ay = bm & -256
	az = 1
	bc = 0
	aA = bn
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ay
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(gE)
	Fn9002(m, l0, b+384)
	a = m.M
	goto f
bL:
	X = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cR = Fn8949(m, l1+8, K, X)
	a = m.M
	if cR == 0 {
		goto bF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if uint32(bk) <= uint32(aB) {
		goto bu
	}
	g = c
	Y = cF + aB*36
	cS = aB
	cT = X
	cU = K
	w = K
	x = X
	goto aQ
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	K = Fn3114(m, c, b+384)
	a = m.M
	if K != 0 {
		goto bL
	}
	cO = b + 520
	gz = m.G0
	bo = gz - 16
	m.G0 = bo
	au = Fn4125(m)
	a = m.M
	if au == 0 {
		goto bN
	}
	gA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gB = *(*int32)(unsafe.Add(a, _consts[78]))
	if gB == 2 {
		goto bO
	}
	Fn8564(m, bo+15)
	a = m.M
bO:
	gC = *(*int32)(unsafe.Add(a, _consts[81]))
	if gA == gC {
		goto bP
	}
	Fn8565(m, cO, au)
	a = m.M
bQ:
	m.G0 = bo + 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+548)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+544))
	br = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+536))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		av = bp
		aw = br
		ax = bq
		ay = bu
		az = bs
		bc = b0
		aA = bt
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		av = bp
		aw = br
		ax = bq
		ay = bu
		az = bs
		bc = b0
		aA = bt
		goto A
	}
	Fn2144(m, c)
	a = m.M
	av = bp
	aw = br
	ax = bq
	ay = bu
	az = bs
	bc = b0
	aA = bt
	goto A
bP:
	Fn8570(m, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8566(m, cO)
	a = m.M
	goto bQ
bG:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ + 1
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 4652
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = c0
	Fn9051(m, b+384, l1, b+428, b+424, l3, ag, aq, b+224)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gP != -1 {
		gQ = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gQ
		iT = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iT
		Fn8954(m, b+440)
		a = m.M
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c0
	if aC == 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		goto B
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c2
	if c2 != 0 {
		goto B
	}
	Fn2144(m, aC)
	a = m.M
B:
	s = c
	z = ar
	A = W
	B = K
	C = X
	goto d
bS:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c7
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	if aJ == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dB
	if dB != 0 {
		goto C
	}
	Fn2144(m, aJ)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD
	if dD != 0 {
		goto D
	}
	Fn2144(m, aI)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c5
	if aK == 0 {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		s = g
		z = N
		A = L
		B = w
		C = x
		goto d
	}
	Fn2144(m, aK)
	a = m.M
	s = g
	z = N
	A = L
	B = w
	C = x
	goto d
bw:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[79]))
	if hl < hm {
		goto bT
	}
	Fn8601(m, g)
	a = m.M
E:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto ah
	}
	Fn2144(m, l)
	a = m.M
ah:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		Z = N
		ai = L
		aa = w
		aj = x
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz == 0 {
		dM = N
		dN = L
		dO = w
		dP = x
		goto ad
	}
	Z = N
	ai = L
	aa = w
	aj = x
	goto g
by:
	c8 = 0
	goto bz
bA:
	da = gW
	goto bB
bC:
	db = c8
	goto bD
af:
	ha = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+225)) = uint8(ha)
	Fn9052(m, b+384, f, gY, gX)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dh != -1 {
		dn = dh
		goto ai
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hb != bB {
		bF = bB
		goto aj
	}
	aE = 1
	hc = m.G0
	P = hc - 16
	m.G0 = P
	bC = aE + bB
	if uint32(aE) <= uint32(bC) {
		goto bU
	}
	di = 0
	Fn8633(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bA + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = 44
	*(*uint8)(unsafe.Add(a, uint32(g8+bA))) = uint8(g9)
	goto af
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = g7
	goto ag
bE:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = 8
	dg = de << 1
	if uint32(bx) < uint32(dg) {
		goto bW
	}
	by = bx
bX:
	if uint32(by) < uint32(df) {
		goto bY
	}
	bz = by
bZ:
	Fn8635(m, O+4, de, g2, bz, aD, aD)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if g3 != 1 {
		goto b0
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, g4, g5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	by = dg
	goto bX
bY:
	bz = df
	goto bZ
b0:
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g6
	m.G0 = O + 16
	goto bV
ai:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c6
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c7
	if aF == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		goto F
	}
	Fn2144(m, aF)
	a = m.M
F:
	if aG == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr
	if dr != 0 {
		goto G
	}
	Fn2144(m, aG)
	a = m.M
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = c5
	if aH == 0 {
		t = g
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		t = g
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		t = g
		goto c
	}
	Fn2144(m, aH)
	a = m.M
	t = g
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF + 1
	hj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = 58
	*(*uint8)(unsafe.Add(a, uint32(hj+bF))) = uint8(hk)
	Fn8996(m, b+384, gU+8, b+424, f, l3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if dm == -1 {
		goto bS
	}
	dn = dm
	goto ai
b1:
	hi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = hi
	goto aj
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = 8
	dl = dj << 1
	if uint32(bC) < uint32(dl) {
		goto b2
	}
	bD = bC
b3:
	if uint32(bD) < uint32(dk) {
		goto b4
	}
	bE = bD
b5:
	Fn8635(m, P+4, dj, hd, bE, aE, aE)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if he != 1 {
		goto b6
	}
	hf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, hf, hg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bD = dl
	goto b3
b4:
	bE = dk
	goto b5
b6:
	hh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hh
	m.G0 = P + 16
	goto b1
bT:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
	goto E
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto z
	}
	Fn2144(m, s)
	a = m.M
	goto z
aJ:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
	goto f
b7:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	ii = m.G0
	e = ii - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fs | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fs | base.I64_extend_i32_u(e+8)
	Fn8591(m, e+52, 16777605, e+16)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	R = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if R != 0 {
		goto b9
	}
	bV = 1
ak:
	if a5 == 0 {
		goto al
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eT < 1073741824 {
		goto ca
	}
al:
	ik = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn9151(m, e+52, ik)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= eU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eV
	i2 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i2
	il = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = il
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	eW = e + 16
	Fn8924(m, b+232, eW)
	a = m.M
	Fn8798(m, eW)
	a = m.M
	if ij == eV {
		goto cc
	}
	Fn12725(m, eS)
	a = m.M
cc:
	m.G0 = e + 64
	Fn9002(m, l0, b+232)
	a = m.M
	goto T
aF:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if hv != hw {
		goto cd
	}
	hx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hx == -1 {
		goto ce
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bJ
	hy = Fn1786(m, bI, b+244, D+8, D+12)
	a = m.M
	if hy == bJ {
		goto cf
	}
	hz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hz + -1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4 + 1
cg:
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		aQ = aO
		aR = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5 + 1
	aQ = aO
	aR = aN
	goto p
ce:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if aP == 0 {
		goto H
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d6 {
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d7
	if d7 != 0 {
		goto H
	}
	Fn2144(m, aP)
	a = m.M
H:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	aQ = o
	aR = d8
	goto p
aG:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hB != 1 {
		goto am
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ea
	if bK == ea {
		goto am
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aS == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ed
	if ed != 0 {
		goto I
	}
	Fn2144(m, aS)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	goto j
am:
	ee = b + 8
	hC = m.G0
	E = hC - 16
	m.G0 = E
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if bL != 0 {
		goto ch
	}
	aW = n
	aX = 0
J:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ee))) = aX
	m.G0 = E + 16
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = hI
	d = hJ
	goto aH
ch:
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if hD != hE {
		goto ci
	}
	hF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hF == -1 {
		goto cj
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bM
	hG = Fn1786(m, bL, b+260, E+8, E+12)
	a = m.M
	if hG == bM {
		goto ck
	}
	hH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = hH + -1
	aT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ef + 1
cl:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		aW = aU
		aX = aT
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eg + 1
	aW = aU
	aX = aT
	goto J
cj:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ei
	if ei != 0 {
		goto K
	}
	Fn2144(m, aV)
	a = m.M
K:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	aW = n
	aX = ej
	goto J
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = F
	hY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+87)))
	if hZ&16 != 0 {
		goto cm
	}
	ev = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ev {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ev + 1
cn:
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ew + 1
co:
	a2 = Fn12723(m, 8)
	a = m.M
	if a2 == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	ex = 0
	eD = ex
	eE = ex
	eF = a2
	eG = 1
	eH = aL
	eI = 19765972
	eJ = aM
	fr = 0
cp:
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(eE)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eJ
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	*(*uint16)(unsafe.Add(a, uint32(b)+413)) = uint16(h9)
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(ia)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eH<<8 | eD
	Fn9002(m, l0, b+384)
	a = m.M
	goto e
V:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eq&1 != 0 {
		goto b8
	}
	if eq&65280 == 0 {
		goto an
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hO != bN {
		bR = bN
		goto ao
	}
	a1 = 1
	hP = m.G0
	Q = hP - 16
	m.G0 = Q
	bO = a1 + bN
	if uint32(a1) <= uint32(bO) {
		goto cq
	}
	er = 0
	Fn8633(m, er, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bR + 1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hX = 125
	*(*uint8)(unsafe.Add(a, uint32(hW+bR))) = uint8(hX)
	goto an
cr:
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = hV
	goto ao
cq:
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	et = 8
	eu = es << 1
	if uint32(bO) < uint32(eu) {
		goto cs
	}
	bP = bO
ct:
	if uint32(bP) < uint32(et) {
		goto cu
	}
	bQ = bP
cv:
	Fn8635(m, Q+4, es, hQ, bQ, a1, a1)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hR != 1 {
		goto cw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, hS, hT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	bP = eu
	goto ct
cu:
	bQ = et
	goto cv
cw:
	hU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = hU
	m.G0 = Q + 16
	goto cr
cx:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bS
	Fn9051(m, b+428, l1, b+440, b+424, l3, ag, aq, b+224)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ib == -1 {
		goto cy
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ic
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i1
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[79]))
	if id < ie {
		goto cz
	}
	Fn8601(m, d)
	a = m.M
	goto e
cm:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bS = Fn3114(m, d, b+384)
	a = m.M
	if bS != 0 {
		goto cx
	}
	ez = b + 480
	h0 = m.G0
	bT = h0 - 16
	m.G0 = bT
	a3 = Fn4125(m)
	a = m.M
	if a3 == 0 {
		goto cB
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h2 = *(*int32)(unsafe.Add(a, _consts[78]))
	if h2 == 2 {
		goto cC
	}
	Fn8564(m, bT+15)
	a = m.M
cC:
	h3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if h1 == h3 {
		goto cD
	}
	Fn8565(m, ez, a3)
	a = m.M
cE:
	m.G0 = bT + 16
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+480))
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto ap
	}
	Fn2144(m, d)
	a = m.M
ap:
	eD = eA & 255
	eE = h4
	eF = h6
	eG = h7
	eH = int32(uint32(eA) >> 8)
	eI = h5
	eJ = h8
	fr = i0
	goto cp
cD:
	Fn8570(m, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn8566(m, ez)
	a = m.M
	goto cE
cy:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[79]))
	if ig < ih {
		goto cF
	}
	Fn8601(m, d)
	a = m.M
L:
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eO {
		goto aq
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eP
	if eP != 0 {
		goto aq
	}
	Fn2144(m, F)
	a = m.M
aq:
	bU = int32(uint32(bS) >> 8)
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		aL = bU
		aM = a4
		goto j
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		aL = bU
		aM = a4
		goto j
	}
	Fn2144(m, d)
	a = m.M
	aL = bU
	aM = a4
	goto j
cz:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto e
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
cF:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto L
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto L
	}
	Fn2144(m, d)
	a = m.M
	goto L
ca:
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT + 1
	goto al
cG:
	Fn8633(m, 1, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	a6 = Fn12722(m, R)
	a = m.M
	if a6 == 0 {
		goto cG
	}
	if R == 0 {
		bV = a6
		goto ak
	}
	base.MemoryCopy(m, a6, eS, R)
	bV = a6
	goto ak
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = bX + 1
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ab = iv + bX*36
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = bW
	fg = 14
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = fg
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	goto h
aA:
	bZ = ff
	goto aB
aC:
	iu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = iu
	m.G0 = S + 16
	goto O
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, gf, b, gg, gh, cB, gi, gj, R, cC, cD, gk, gl, gm, gn, cE int32
	var I, gp, gq, az, gr, gs, gt, cF, gu, gv, S, cG, cH, gw, gx, gy int32
	var gz, cI, t, cJ, cK, gA, g, cL, aN, gB, aO, gC, gD, gE, gF, aP int32
	var gG, gH, cM, cN, cO, gI, bY, u, gJ, cP, gK, h, cQ, aQ, gL, aR int32
	var gM, gN, gO, gP, aS, gQ, gR, cR, cS, cT, gS, gT, aT, gU, gV, gW int32
	var cU, gX, gY, T, cV, cW, gZ, g0, g1, g2, cX, g3, g4, g5, cY, g6 int32
	var g7, U, cZ, c0, g8, g9, ha, hb, c1, hc, v, hd, c2, he, i, c3 int32
	var aU, hf, aV, hg, hh, hi, hj, aW, hk, hl, c4, c5, c6, hm, bZ, hn int32
	var w, ho, c7, hp, j, c8, aX, hq, aY, hr, hs, ht, hu, aZ, hv, hw int32
	var c9, da, db, hx, hy, dc, a0, hz, dd, hA, hB, hC, de, hD, hE, V int32
	var df, dg, hF, hG, hH, hI, dh, aA, b0, hJ, W, b1, hK, hL, hM, di int32
	var dj, af, hN, dk, dl, hO, dm, hP, dn, do, hQ, dp, dq, dr, hR, aB int32
	var ds, dt, du, a1, a2, a3, E, ag, hS, dv, a4, dw, dx, dy, hT, b2 int32
	var a5, hU, hV, hW, ah, a6, dz, dA, hX, dB, dC, a7, dD, dE, e, hY int32
	var hZ, ai, h0, h1, dF, h2, X, J, dG, h3, aC, aj, h4, h5, h6, b3 int32
	var b4, b5, h7, h8, r, h9, ia, ak, ib, ic, b6, dH, id, c, ie, dI int32
	var a8, ig, a9, ih, ii, ij, ba, ik, dJ, dK, dL, il, im, in, al, io int32
	var ip, dM, iq, am, Y, ir, is, an, it, iu, dN, iv, iw, ao, dO, bb int32
	var ix, iy, iz, bc, dP, iA, q, C, iB, K, iC, iD, dQ, dR, bd, dS int32
	var dT, dU, b7, Z, be, b8, b9, iE, dV, dW, dX, dY, dZ, d0, ca, cb int32
	var cc, d1, d2, d3, d4, bf, bg, bh, iF, iG, iH, iI, d5, bi, bj, cd int32
	var iJ, d6, d7, F, d8, d9, ea, eb, ec, ed, iK, ce, iL, iM, d, ee int32
	var p, ef, iN, iO, eg, ap, eh, bk, ei, cf, ej, ek, iP, iQ, aq, iR int32
	var iS, el, x, bl, iT, em, iU, k, en, bm, iV, bn, iW, iX, iY, iZ int32
	var bo, i0, i1, eo, ep, eq, i2, er, es, y, i3, i4, ar, i5, i6, et int32
	var i7, eu, i8, l, ev, bp, i9, bq, ja, jb, jc, jd, br, je, jf, ew int32
	var ex, ey, jg, ez, jh, z, ji, jj, as, jk, jl, eA, jm, eB, jn, n int32
	var eC, bs, jo, bt, jp, jq, jr, js, bu, jt, ju, eD, eE, eF, jv, eG int32
	var jw, eH, aD, eI, jx, jy, at, jz, jA, jB, jC, au, jD, jE, eJ, jF int32
	var aE, eK, eL, eM, jG, bv, eN, eO, eP, jH, jI, eQ, eR, bw, eS, eT int32
	var G, jJ, D, eU, jK, jL, eV, eW, jM, jN, jO, jP, jQ, jR, eX, jS int32
	var jT, aa, eY, eZ, jU, jV, jW, jX, cg, H, e0, jY, s, jZ, e1, bx int32
	var j0, j1, j2, by, av, aF, j3, ab, j4, aw, e2, ch, j5, aG, bz, bA int32
	var j6, e3, e4, e5, L, j7, j8, j9, e6, ka, kb, ac, e7, e8, kc, kd int32
	var ke, kf, e9, A, kg, fa, kh, o, fb, bB, ki, bC, kj, kk, kl, km int32
	var bD, kn, ko, fc, fd, fe, kp, ff, ci, kq, fg, kr, ax, fh, cj, ks int32
	var aH, bE, bF, kt, fi, fj, fk, ku, N, kv, fl, ck, fm, kw, ay, fn int32
	var cl, kx, aI, bG, bH, ky, fo, fp, fq, bI, kz, kA, kB, fr, kC, kD int32
	var ad, fs, ft, kE, kF, kG, kH, fu, O, kI, fv, kJ, B, fw, bJ, fx int32
	var cm, bK, bL, fy, fz, bM, kK, kL, kM, bN, kN, kO, kP, fA, cn, co int32
	var cp, bO, bP, cq, aJ, cr, cs, kQ, kR, fB, fC, aK, fD, fE, fF, fG int32
	var fH, fI, fJ, ct, cu, bQ, bR, bS, bT, bU, cv, kS, cw, kT, bV, kU int32
	var ae, cx, fK, kV, fL, cy, kW, kX, kY, kZ, k0, f, k1, fM, fN, fO int32
	var fP, fQ, fR, k2, fS, k3, k4, P, k5, fT, aL, fU, fV, fW, k6, bW int32
	var k7, fX, fY, fZ, f0, f1, f2, cz, f3, f4, f5, aM, f6, bX, f7, f8 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, f9, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, ga, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int64
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int64
	var mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int64
	var nZ, n0, gb, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int64
	var oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, oM, oN, cA, gc, gd, ge int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gr, gU, g3, hA, hQ, hY, h9, im, ir, iP, i3, ji, jx, jA, jB, jE
	_, _, _ = jP, j7, kz
	Q = 0
	gf = m.G0
	b = gf - 608
	m.G0 = b
	k8 = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = k8
	gg = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if gg == 2 {
		cE = 20508260
		goto an
	}
	gh = 20508256
	cB = b + 528
	gi = 0
	gj = m.G0
	R = gj - 32
	m.G0 = R
	cC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gi
	cD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gk
	k9 = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = k9
	gl = *(*int32)(unsafe.Add(a, _consts[105]))
	if gl != 2 {
		goto ao
	}
	Fn4273(m, cD)
	a = m.M
	gm = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cC
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gn == gm {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = R + 32
	cE = 20508260
an:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn9338(m, b+128, I, gp)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gq != 1 {
		goto ap
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ld
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 608
	return
ao:
	Fn8670(m, gh, R+8)
	a = m.M
	goto C
ap:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	gr = 0
	le = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = le
	gs = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if gs == 2 {
		cI = 20506260
		goto aq
	}
	gt = 20506256
	cF = b + 128
	gu = 0
	gv = m.G0
	S = gv - 32
	m.G0 = S
	cG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gu
	cH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = cG
	gw = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gw
	lf = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = lf
	gx = *(*int32)(unsafe.Add(a, _consts[107]))
	if gx != 2 {
		goto ar
	}
	Fn4273(m, cH)
	a = m.M
	gy = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cG
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gz == gy {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = S + 32
	cI = 20506260
aq:
	t = b + 128
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = 0
	gA = m.G0
	g = gA - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cK
	cL = Fn1799(m, I, cJ, g+44)
	a = m.M
	if cL < cK {
		goto as
	}
	if cL == 0 {
		goto at
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, aN)
	a = m.M
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gB == 0 {
		goto au
	}
	lg = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = lj
	cM = 1
av:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cN {
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO
	if cO != 0 {
		goto f
	}
	Fn2144(m, aN)
	a = m.M
f:
	m.G0 = g + 96
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if gI != 1 {
		goto aw
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lr
ax:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+78)) = cA
	gc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = cA
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cA
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ge
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if bX == 0 {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < f7 {
		goto c
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = f8
	if f8 != 0 {
		goto c
	}
	Fn2144(m, bX)
	a = m.M
	goto c
ar:
	Fn8670(m, gt, S+8)
	a = m.M
	goto D
ay:
	Fn8570(m, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(gH)
	cM = 0
	goto av
at:
	gG = 512
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(gG)
	goto f
as:
	aO = Fn4125(m)
	a = m.M
	if aO == 0 {
		goto az
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gD = *(*int32)(unsafe.Add(a, _consts[78]))
	if gD == 2 {
		goto aA
	}
	Fn8564(m, g+95)
	a = m.M
aA:
	gE = *(*int32)(unsafe.Add(a, _consts[81]))
	if gC == gE {
		goto ay
	}
	Fn8565(m, g+56, aO)
	a = m.M
aB:
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gF)
	aP = g + 56
	lk = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ln
	goto f
az:
	Fn8566(m, g+56)
	a = m.M
	goto aB
aw:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if az == 0 {
		aT = bY
		goto E
	}
	if bY&255 != 2 {
		aT = bY
		goto E
	}
	u = b + 528
	gJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = 0
	gK = m.G0
	h = gK - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cP
	cQ = Fn1799(m, gJ, cJ, h+44)
	a = m.M
	if cQ < cP {
		goto aC
	}
	if cQ == 0 {
		goto aD
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, aQ)
	a = m.M
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gL == 0 {
		goto aE
	}
	ls = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = lv
	cR = 1
aF:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cS {
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cT
	if cT != 0 {
		goto g
	}
	Fn2144(m, aQ)
	a = m.M
g:
	m.G0 = h + 96
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	if gS != 0 {
		goto ax
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+529)))
	aT = gT
E:
	gU = 0
	lA = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = lA
	gV = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if gV == 2 {
		cX = 20508436
		goto aG
	}
	gW = 20508432
	cU = b + 128
	gX = 0
	gY = m.G0
	T = gY - 32
	m.G0 = T
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gX
	cW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = cW
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = cV
	gZ = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = gZ
	lB = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = lB
	g0 = *(*int32)(unsafe.Add(a, _consts[109]))
	if g0 != 2 {
		goto aH
	}
	Fn4273(m, cW)
	a = m.M
	g1 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cV
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if g2 == g1 {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = T + 32
	cX = 20508436
aG:
	g3 = 0
	lC = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = lC
	g4 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if g4 == 2 {
		c1 = 20508276
		goto aI
	}
	g5 = 20508272
	cY = b + 128
	g6 = 0
	g7 = m.G0
	U = g7 - 32
	m.G0 = U
	cZ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = g6
	c0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = c0
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cZ
	g8 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = g8
	lD = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = lD
	g9 = *(*int32)(unsafe.Add(a, _consts[111]))
	if g9 != 2 {
		goto aJ
	}
	Fn4273(m, c0)
	a = m.M
	ha = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cZ
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if hb == ha {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = U + 32
	c1 = 20508276
aI:
	hc = *(*int32)(unsafe.Add(a, uint32(c1)))
	v = b + 128
	hd = *(*int32)(unsafe.Add(a, uint32(cX)))
	c2 = 0
	he = m.G0
	i = he - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = c2
	c3 = Fn1799(m, I, hd, i+44)
	a = m.M
	if c3 < c2 {
		goto aK
	}
	if c3 == 0 {
		goto aL
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, aU)
	a = m.M
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if hf == 0 {
		goto aM
	}
	lE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = lH
	c4 = 1
aN:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c5 {
		goto h
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6
	if c6 != 0 {
		goto h
	}
	Fn2144(m, aU)
	a = m.M
h:
	m.G0 = i + 96
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if hm != 1 {
		goto aO
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lP
aP:
	oK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aQ:
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(gR)
	cR = 0
	goto aF
aD:
	gQ = 512
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gQ)
	goto g
aC:
	aR = Fn4125(m)
	a = m.M
	if aR == 0 {
		goto aR
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gN = *(*int32)(unsafe.Add(a, _consts[78]))
	if gN == 2 {
		goto aS
	}
	Fn8564(m, h+95)
	a = m.M
aS:
	gO = *(*int32)(unsafe.Add(a, _consts[81]))
	if gM == gO {
		goto aQ
	}
	Fn8565(m, h+56, aR)
	a = m.M
aT:
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(gP)
	aS = h + 56
	lw = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = lz
	goto g
aR:
	Fn8566(m, h+56)
	a = m.M
	goto aT
aH:
	Fn8670(m, gW, T+8)
	a = m.M
	goto F
aJ:
	Fn8670(m, g5, U+8)
	a = m.M
	goto G
aU:
	Fn8570(m, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(hl)
	c4 = 0
	goto aN
aL:
	hk = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(hk)
	goto h
aK:
	aV = Fn4125(m)
	a = m.M
	if aV == 0 {
		goto aV
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hh = *(*int32)(unsafe.Add(a, _consts[78]))
	if hh == 2 {
		goto aW
	}
	Fn8564(m, i+95)
	a = m.M
aW:
	hi = *(*int32)(unsafe.Add(a, _consts[81]))
	if hg == hi {
		goto aU
	}
	Fn8565(m, i+56, aV)
	a = m.M
aX:
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(hj)
	aW = i + 56
	lI = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = lL
	goto h
aV:
	Fn8566(m, i+56)
	a = m.M
	goto aX
aO:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if az == 0 {
		goto aY
	}
	if bZ&255 == 2 {
		goto aZ
	}
aY:
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(hn)
	*(*uint8)(unsafe.Add(a, uint32(b)+249)) = uint8(bZ)
	dc = bZ
a0:
	if az != 0 {
		goto a1
	}
	a0 = 0
a2:
	Fn9486(m, b+288, l1, a0, 2)
	a = m.M
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if hz != 1 {
		goto a3
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aZ:
	w = b + 248
	ho = *(*int32)(unsafe.Add(a, uint32(b)))
	c7 = 0
	hp = m.G0
	j = hp - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = c7
	c8 = Fn1799(m, ho, hc, j+44)
	a = m.M
	if c8 < c7 {
		goto a4
	}
	if c8 == 0 {
		goto a5
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, aX)
	a = m.M
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hq == 0 {
		goto a6
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = lT
	c9 = 1
a7:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < da {
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = db
	if db != 0 {
		goto i
	}
	Fn2144(m, aX)
	a = m.M
i:
	m.G0 = j + 96
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if hx != 0 {
		goto aP
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	dc = hy
	goto a0
a8:
	Fn8570(m, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(hw)
	c9 = 0
	goto a7
a5:
	hv = 512
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(hv)
	goto i
a4:
	aY = Fn4125(m)
	a = m.M
	if aY == 0 {
		goto a9
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hs = *(*int32)(unsafe.Add(a, _consts[78]))
	if hs == 2 {
		goto ba
	}
	Fn8564(m, j+95)
	a = m.M
ba:
	ht = *(*int32)(unsafe.Add(a, _consts[81]))
	if hr == ht {
		goto a8
	}
	Fn8565(m, j+56, aY)
	a = m.M
bb:
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(hu)
	aZ = j + 56
	lU = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = lX
	goto i
a9:
	Fn8566(m, j+56)
	a = m.M
	goto bb
a1:
	a0 = b
	goto a2
a3:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	hA = 0
	l5 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = l5
	hB = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if hB == 2 {
		dh = 20508292
		goto bc
	}
	hC = 20508288
	de = b + 128
	hD = 0
	hE = m.G0
	V = hE - 32
	m.G0 = V
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = hD
	dg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = df
	hF = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = hF
	l6 = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = l6
	hG = *(*int32)(unsafe.Add(a, _consts[113]))
	if hG != 2 {
		goto bd
	}
	Fn4273(m, dg)
	a = m.M
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = df
	hI = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if hI == hH {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = V + 32
	dh = 20508292
bc:
	aA = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	b0 = b + 528
	hJ = m.G0
	W = hJ - 16
	m.G0 = W
	b1 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if b1 == 20193232 {
		goto u
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b1+84)))
	if hK&536870912 != 0 {
		goto u
	}
	hL = Fn2627(m, b1, 20193232)
	a = m.M
	if hL != 0 {
		goto u
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	a3 = -1
I:
	m.G0 = W + 16
	if a3 < 0 {
		goto be
	}
	if a3 == 0 {
		goto bf
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dd&255 == 0 {
		goto bg
	}
	ag = b + 128
	hS = m.G0
	dv = hS - 16
	m.G0 = dv
	a4 = Fn12722(m, 8)
	a = m.M
	if a4 == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19607640
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 54
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+28)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dw)
	m.G0 = dv + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto a
	}
	Fn2144(m, E)
	a = m.M
	goto a
bd:
	Fn8670(m, hC, V+8)
	a = m.M
	goto H
j:
	hY = 20508296
	hZ = m.G0
	ai = hZ - 16
	m.G0 = ai
	mo = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = mo
	h0 = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ai + 15
	if h0 != 2 {
		goto bi
	}
	dF = 20508308
bj:
	m.G0 = ai + 16
	Fn9425(m, b+128, I, dF)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if h2 == 0 {
		goto bk
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ms
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
k:
	if e == 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f5 + -1
	if f5 != 1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn9752(m, aM+8)
	a = m.M
	if aM == -1 {
		goto J
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = f6 + -1
	if f6 != 1 {
		goto J
	}
	Fn12725(m, aM)
	a = m.M
J:
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = E
	Fn9804(m, b+128, b+528, a0, l2)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hX != 1 {
		goto bl
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto a
	}
	Fn2144(m, E)
	a = m.M
	goto a
bf:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dA
	e = dA
	goto j
be:
	hT = m.G0
	b2 = hT - 16
	m.G0 = b2
	a5 = Fn4125(m)
	a = m.M
	if a5 == 0 {
		f9 = 0
		goto bm
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hV = *(*int32)(unsafe.Add(a, _consts[78]))
	if hV == 2 {
		goto bn
	}
	Fn8564(m, b2+15)
	a = m.M
bn:
	hW = *(*int32)(unsafe.Add(a, _consts[81]))
	if hU == hW {
		goto bo
	}
	Fn8565(m, b+136, a5)
	a = m.M
	f9 = 1
bm:
	*(*int64)(unsafe.Add(a, uint32(b+128))) = f9
	m.G0 = b2 + 16
	mb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if mb != 1 {
		goto bp
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mf
bq:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	hM = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if hM != 20225472 {
		goto br
	}
	di = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if di != -1 {
		dr = di
		goto K
	}
br:
	dj = Fn2165(m, aA)
	a = m.M
	if dj != -1 {
		dr = dj
		goto K
	}
	af = Fn4125(m)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dk = *(*int32)(unsafe.Add(a, _consts[23]))
	if hN == dk {
		goto bs
	}
	Fn4105(m, af)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	a3 = -1
	goto I
K:
	hR = Fn1781(m, I, aA, dr, W+12)
	a = m.M
	if hR != -3 {
		goto bt
	}
	a1 = 0
	a2 = -1
w:
	*(*int32)(unsafe.Add(a, uint32(b0))) = a1
	a3 = a2
	goto I
bs:
	dl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dl != 20193232 {
		goto bu
	}
	dn = 17036955
	do = dk
bv:
	*(*int32)(unsafe.Add(a, uint32(W))) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = af
	hQ = Fn4103(m, do, dn, W)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto v
	}
	Fn2144(m, af)
	a = m.M
	goto v
bu:
	hO = Fn2627(m, dl, 20193232)
	a = m.M
	if hO != 0 {
		goto bw
	}
	dm = 17036996
bx:
	hP = *(*int32)(unsafe.Add(a, _consts[23]))
	dn = dm
	do = hP
	goto bv
bw:
	dm = 17036955
	goto bx
bt:
	aB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aB == 0 {
		ds = 0
		a1 = ds
		a2 = ds
		goto w
	}
	dt = 1
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		a1 = aB
		a2 = dt
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = du + 1
	a1 = aB
	a2 = dt
	goto w
bh:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8570(m, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ah = b + 568
	a6 = Fn12722(m, 8)
	a = m.M
	if a6 != 0 {
		goto by
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	goto bq
by:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a6))) = 19765396
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+28)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dz)
	goto bz
bl:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		e = a7
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		e = a7
		goto j
	}
	Fn2144(m, E)
	a = m.M
	e = a7
	goto j
bi:
	h1 = Fn8648(m, 20508304, ai)
	a = m.M
	dF = h1
	goto bj
bk:
	X = b + 128
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h3 = m.G0
	aC = h3 - 16
	m.G0 = aC
	ga = base.I64_extend_i32_u(int32(76)) * base.I64_extend_i32_u(dG)
	if base.I32_wrap_i64(int64(uint64(ga)>>32)) != 0 {
		goto L
	}
	aj = base.I32_wrap_i64(ga)
	if 2147483644 < uint32(aj) {
		goto L
	}
	if aj != 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 17179869184
bB:
	b4 = 0
M:
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	m.G0 = aC + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if h7 == 1 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b5
	r = b + 8
	h9 = 20508312
	ia = m.G0
	ak = ia - 16
	m.G0 = ak
	mt = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = mt
	ib = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ak + 15
	if ib != 2 {
		goto bD
	}
	b6 = 20508324
bE:
	m.G0 = ak + 16
	dH = 0
	id = m.G0
	c = id - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b6
	ie = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dH
	dI = Fn1799(m, I, ie, c+8)
	a = m.M
	if dI < dH {
		goto bF
	}
	if dI == 0 {
		goto bG
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8810(m, c+8, a8)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig == 0 {
		goto bH
	}
	mu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mx
	dJ = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto l
	}
	Fn2144(m, a8)
	a = m.M
l:
	m.G0 = c + 96
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if il != 1 {
		goto bJ
	}
	im = 20508328
	in = m.G0
	al = in - 16
	m.G0 = al
	mD = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = mD
	io = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(al))) = al + 15
	if io != 2 {
		goto bK
	}
	dM = 20508340
bL:
	m.G0 = al + 16
	Fn9345(m, b+48, I, dM)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if iq != 0 {
		goto bM
	}
	am = b + 128
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ir = 20508344
	is = m.G0
	an = is - 16
	m.G0 = an
	mE = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = mE
	it = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(an))) = an + 15
	if it != 2 {
		goto bN
	}
	dN = 20508356
bO:
	m.G0 = an + 16
	iv = *(*int32)(unsafe.Add(a, uint32(dN)))
	iw = m.G0
	ao = iw - 48
	m.G0 = ao
	dO = Fn2167(m, Y, iv)
	a = m.M
	if dO == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dO
	dP = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	m.G0 = ao + 48
	iA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iA != 1 {
		goto bR
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
x:
	dX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dX {
		goto N
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dY
	if dY != 0 {
		goto N
	}
	Fn2144(m, Y)
	a = m.M
N:
	Fn9397(m, b+8)
	a = m.M
	Fn9802(m, b+236)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto k
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto k
	}
	Fn2144(m, J)
	a = m.M
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 0
	b4 = 1
	goto M
bA:
	if 3 < uint32(aj) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 0
	h4 = Fn12730(m, aC+12, 4, aj)
	a = m.M
	if h4 != 0 {
		goto bT
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	b3 = h5
bU:
	if b3 != 0 {
		goto bV
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 4
	b4 = 1
	goto M
bV:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dG
	goto bB
bS:
	h6 = Fn12722(m, aj)
	a = m.M
	b3 = h6
	goto bU
O:
	cd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	iJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cd != iJ {
		goto P
	}
	if aT&255 == 2 {
		goto bW
	}
	d6 = aT
bX:
	d7 = b + 328 | 4
	F = b + 336
	d8 = J
	d9 = Q
	ea = Q
	eb = Q
	ec = Q
	ed = Q
bY:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iK == -1 {
		goto bZ
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	iL = Fn1785(m, d8, b+92, b+528, b+128, ce)
	a = m.M
	if iL == 0 {
		goto b0
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iM + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+528))
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ee + 1
b1:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ef {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ef + 1
b2:
	iN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+87)))
	if iO&32 != 0 {
		goto b3
	}
	eg = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < eg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = eg + 1
b4:
	ap = b + 128
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eh + 1
b5:
	bk = Fn12722(m, 8)
	a = m.M
	if bk != 0 {
		goto b6
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = iG
	bi = iH
	bj = iI
	goto O
bC:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b5 == 0 {
		goto b7
	}
	Fn8571(m, b5, iF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	ic = Fn8648(m, 20508320, ak)
	a = m.M
	b6 = ic
	goto bE
b8:
	Fn8570(m, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ik
	mC = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = mC
	dJ = 0
	goto bI
bG:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+16, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto l
bF:
	a9 = Fn4125(m)
	a = m.M
	if a9 == 0 {
		goto b9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ii = *(*int32)(unsafe.Add(a, _consts[78]))
	if ii == 2 {
		goto ca
	}
	Fn8564(m, c+95)
	a = m.M
ca:
	ij = *(*int32)(unsafe.Add(a, _consts[81]))
	if ih == ij {
		goto b8
	}
	Fn8565(m, c+56, a9)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	ba = c + 56
	my = *(*int64)(unsafe.Add(a, uint32(ba)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mB
	goto l
b9:
	Fn8566(m, c+56)
	a = m.M
	goto cb
bK:
	ip = Fn8648(m, 20508336, al)
	a = m.M
	dM = ip
	goto bL
m:
	Fn9397(m, b+8)
	a = m.M
	d5 = bf
	bi = bg
	bj = bh
	goto O
bM:
	Fn8816(m, b+48)
	a = m.M
	bf = Q
	bg = Q
	bh = -1
	goto m
bN:
	iu = Fn8648(m, 20508352, an)
	a = m.M
	dN = iu
	goto bO
bP:
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		goto cc
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iy = *(*int32)(unsafe.Add(a, _consts[78]))
	if iy == 2 {
		goto cd
	}
	Fn8564(m, ao+47)
	a = m.M
cd:
	iz = *(*int32)(unsafe.Add(a, _consts[81]))
	if ix == iz {
		goto ce
	}
	Fn8565(m, ao+8, bb)
	a = m.M
cf:
	bc = ao + 8
	mF = *(*int64)(unsafe.Add(a, uint32(bc)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = mI
	dP = 1
	goto bQ
ce:
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn8566(m, ao+8)
	a = m.M
	goto cf
cg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+540))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+536))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+532))
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto Q
	}
	Fn2144(m, C)
	a = m.M
Q:
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		bf = ca
		bg = cb
		bh = cc
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		bf = ca
		bg = cb
		bh = cc
		goto m
	}
	Fn2144(m, Y)
	a = m.M
	bf = ca
	bg = cb
	bh = cc
	goto m
bR:
	q = b + 528
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iB = m.G0
	K = iB - 48
	m.G0 = K
	iC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+87)))
	if iD&16 != 0 {
		goto ch
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < dQ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = dQ + 1
ci:
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dR + 1
cj:
	bd = Fn12722(m, 8)
	a = m.M
	if bd == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bd
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(dS)
	b9 = dT
R:
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	m.G0 = K + 48
	iE = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if iE != 1 {
		goto cg
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mU
	dV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dV {
		goto x
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dW
	if dW != 0 {
		goto x
	}
	Fn2144(m, C)
	a = m.M
	goto x
cl:
	Fn8633(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = 0
	dU = Fn3114(m, C, K+44)
	a = m.M
	if dU == 0 {
		Fn8616(m, K+8)
		a = m.M
		mN = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = mN
		b7 = K + 16
		mO = *(*int64)(unsafe.Add(a, uint32(b7)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = mO
		mP = *(*int64)(unsafe.Add(a, uint32(b7)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = mP
		mQ = *(*int64)(unsafe.Add(a, uint32(b7)+16))
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = mQ
		b9 = 1
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(K)+44))
	if Z != 0 {
		goto cm
	}
	b8 = 1
S:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	b9 = 0
	goto R
cm:
	be = Fn12722(m, Z)
	a = m.M
	if be == 0 {
		goto cl
	}
	if Z == 0 {
		b8 = be
		goto S
	}
	base.MemoryCopy(m, be, dU, Z)
	b8 = be
	goto S
b7:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 != 0 {
		goto T
	}
	Fn2144(m, p)
	a = m.M
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f1 {
		goto U
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto U
	}
	Fn2144(m, d)
	a = m.M
U:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f3 {
		goto V
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f4
	if f4 != 0 {
		goto V
	}
	Fn2144(m, cz)
	a = m.M
V:
	if !(4294967293 < uint32(bj+-1)) {
		Fn12726(m, bi)
		a = m.M
	}
	Fn9802(m, b+236)
	a = m.M
	goto k
b:
	Fn9802(m, b+236)
	a = m.M
	if 4294967293 < uint32(bj+-1) {
		goto a
	}
	Fn12726(m, bi)
	a = m.M
	goto a
n:
	k6 = 0
	bW = *(*int32)(unsafe.Add(a, uint32(b+104)))
	k7 = *(*int32)(unsafe.Add(a, _consts[79]))
	if k6 < k7 {
		goto cn
	}
	Fn8601(m, bW)
	a = m.M
co:
	goto y
z:
	fV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fV {
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW
	if fW != 0 {
		goto n
	}
	Fn2144(m, ab)
	a = m.M
	goto n
d:
	fT = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fT + -1
	if fT != 1 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+124)))
	Fn9752(m, aL+8)
	a = m.M
	if aL == -1 {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = fU + -1
	if fU != 1 {
		goto W
	}
	Fn12725(m, aL)
	a = m.M
W:
	goto z
cp:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	k4 = m.G0
	P = k4 - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 19590536
	k5 = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(k5)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn11145(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	d6 = 0
	goto bX
o:
	kz = 0
	ou = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = ou
	kA = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if kA == 2 {
		fu = 20508404
		goto cq
	}
	kB = 20508400
	fr = b + 528
	kC = 0
	kD = m.G0
	ad = kD - 32
	m.G0 = ad
	fs = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = kC
	ft = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = ft
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = fs
	kE = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = kE
	ov = *(*int64)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ov
	kF = *(*int32)(unsafe.Add(a, _consts[123]))
	if kF != 2 {
		goto cr
	}
	Fn4273(m, ft)
	a = m.M
	kG = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = fs
	kH = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if kH == kG {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = ad + 32
	fu = 20508404
cq:
	O = b + 128
	kI = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = 0
	kJ = m.G0
	B = kJ - 96
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = fv
	fw = Fn1799(m, p, kI, B+44)
	a = m.M
	if fw < fv {
		goto cs
	}
	if fw == 0 {
		goto ct
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+44))
	Fn9491(m, B, bJ)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto cu
	}
	cm = 4
cv:
	bK = O + cm
	bL = B + cm
	ow = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(bL)+24))
	*(*int64)(unsafe.Add(a, uint32(bK)+24)) = oz
	fy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fz
	if fz != 0 {
		goto p
	}
	Fn2144(m, bJ)
	a = m.M
p:
	m.G0 = B + 96
	kN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kN == 0 {
		goto cw
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	oF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	oG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	oH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oH
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oG
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oF
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
Y:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(L+42))))
	if kw != 1 {
		bI = fm
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+104)
	ay = b + 128
	fn = 16846443
	cl = b + 528
	kx = m.G0
	aI = kx - 16
	m.G0 = aI
	if cl&1 == 0 {
		goto cx
	}
	bG = Fn12722(m, 8)
	a = m.M
	if bG == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fn
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = int32(uint32(cl) >> 1)
	fo = 19578008
	fp = bG
cz:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+28)) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = fo
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(fq)
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ot
	goto d
Z:
	if fl != 55 {
		bI = ck
		goto o
	}
	fm = ck
	goto Y
bZ:
	ku = m.G0
	N = ku - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 19590479
	kv = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+28)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = N + 12
	Fn11145(m, N+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	jH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+87)))
	if jI&16 != 0 {
		goto cA
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < eQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = eQ + 1
cB:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cC:
	bw = Fn12722(m, 8)
	a = m.M
	if bw != 0 {
		goto cD
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ej = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ej {
		goto aa
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek
	if ek != 0 {
		goto aa
	}
	Fn2144(m, cf)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e
	iP = 20508408
	iQ = m.G0
	aq = iQ - 16
	m.G0 = aq
	mZ = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = mZ
	iR = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aq + 15
	if iR != 2 {
		goto cE
	}
	el = 20508420
cF:
	m.G0 = aq + 16
	if az == 0 {
		goto cG
	}
	x = b + 408
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	iT = *(*int32)(unsafe.Add(a, uint32(el)))
	em = 0
	iU = m.G0
	k = iU - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = em
	en = Fn1799(m, bl, iT, k+44)
	a = m.M
	if en < em {
		goto cH
	}
	if en == 0 {
		goto cI
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, bm)
	a = m.M
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if iV == 0 {
		goto cJ
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = m3
	eo = 1
cK:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eq
	if eq != 0 {
		goto q
	}
	Fn2144(m, bm)
	a = m.M
q:
	m.G0 = k + 96
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+408)))
	if i2 != 1 {
		goto cL
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = er + -1
	if er != 1 {
		goto b
	}
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(b+528)))
	Fn9752(m, aD+8)
	a = m.M
	if aD == -1 {
		goto ac
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = eI + -1
	if eI != 1 {
		goto ac
	}
	Fn12725(m, aD)
	a = m.M
ac:
	goto b
cM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mY
	goto y
b6:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(bk))) = p
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+28)) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ei)
	goto cM
cE:
	iS = Fn8648(m, 20508416, aq)
	a = m.M
	el = iS
	goto cF
ad:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jG
	nE = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = nE
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(eK)
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(eM)
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	bv = Fn12722(m, 112)
	a = m.M
	if bv != 0 {
		goto cN
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	jx = 20508440
	jy = m.G0
	at = jy - 16
	m.G0 = at
	nC = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = nC
	jz = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(at))) = at + 15
	if jz != 2 {
		goto cO
	}
cP:
	m.G0 = at + 16
	jB = 20508456
	jC = m.G0
	au = jC - 16
	m.G0 = au
	nD = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = nD
	jD = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(au))) = au + 15
	if jD != 2 {
		goto cQ
	}
cR:
	m.G0 = au + 16
	eJ = 2
	jF = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = jF
	eK = eJ
	eL = 1
	eM = eJ
	goto ad
cS:
	Fn8570(m, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(i1)
	eo = 0
	goto cK
cI:
	i0 = 512
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(i0)
	goto q
cH:
	bn = Fn4125(m)
	a = m.M
	if bn == 0 {
		goto cT
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iX = *(*int32)(unsafe.Add(a, _consts[78]))
	if iX == 2 {
		goto cU
	}
	Fn8564(m, k+95)
	a = m.M
cU:
	iY = *(*int32)(unsafe.Add(a, _consts[81]))
	if iW == iY {
		goto cS
	}
	Fn8565(m, k+56, bn)
	a = m.M
cV:
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(iZ)
	bo = k + 56
	m4 = *(*int64)(unsafe.Add(a, uint32(bo)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = m7
	goto q
cT:
	Fn8566(m, k+56)
	a = m.M
	goto cV
cL:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+409)))
	y = b + 448
	i3 = 20508440
	i4 = m.G0
	ar = i4 - 16
	m.G0 = ar
	nc = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = nc
	i5 = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ar + 15
	if i5 != 2 {
		goto cW
	}
	et = 20508452
cX:
	m.G0 = ar + 16
	i7 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = 0
	i8 = m.G0
	l = i8 - 96
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = eu
	ev = Fn1799(m, bl, i7, l+44)
	a = m.M
	if ev < eu {
		goto cY
	}
	if ev == 0 {
		goto cZ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Fn8690(m, l, bp)
	a = m.M
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if i9 == 0 {
		goto c0
	}
	nd = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ng
	ew = 1
c1:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ey
	if ey != 0 {
		goto r
	}
	Fn2144(m, bp)
	a = m.M
r:
	m.G0 = l + 96
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+448)))
	if jg != 1 {
		goto c2
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = no
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + -1
	if ez == 1 {
		goto ab
	}
	goto b
cW:
	i6 = Fn8648(m, 20508448, ar)
	a = m.M
	et = i6
	goto cX
c3:
	Fn8570(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(jf)
	ew = 0
	goto c1
cZ:
	je = 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(je)
	goto r
cY:
	bq = Fn4125(m)
	a = m.M
	if bq == 0 {
		goto c4
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	jb = *(*int32)(unsafe.Add(a, _consts[78]))
	if jb == 2 {
		goto c5
	}
	Fn8564(m, l+95)
	a = m.M
c5:
	jc = *(*int32)(unsafe.Add(a, _consts[81]))
	if ja == jc {
		goto c3
	}
	Fn8565(m, l+56, bq)
	a = m.M
c6:
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(jd)
	br = l + 56
	nh = *(*int64)(unsafe.Add(a, uint32(br)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(br)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = nk
	goto r
c4:
	Fn8566(m, l+56)
	a = m.M
	goto c6
c2:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+449)))
	z = b + 488
	ji = 20508456
	jj = m.G0
	as = jj - 16
	m.G0 = as
	np = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = np
	jk = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(as))) = as + 15
	if jk != 2 {
		goto c7
	}
	eA = 20508468
c8:
	m.G0 = as + 16
	jm = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = 0
	jn = m.G0
	n = jn - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = eB
	eC = Fn1799(m, bl, jm, n+44)
	a = m.M
	if eC < eB {
		goto c9
	}
	if eC == 0 {
		goto da
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)+44))
	Fn8690(m, n, bs)
	a = m.M
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jo == 0 {
		goto db
	}
	nq = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = nt
	eD = 1
dc:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eE {
		goto s
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eF
	if eF != 0 {
		goto s
	}
	Fn2144(m, bs)
	a = m.M
s:
	m.G0 = n + 96
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	if jv != 0 {
		goto dd
	}
	if es == 2 {
		goto de
	}
	eG = es
df:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+489)))
	aE = bl
	eK = jw
	eL = eG
	eM = jh
	goto ad
c7:
	jl = Fn8648(m, 20508464, as)
	a = m.M
	eA = jl
	goto c8
dg:
	Fn8570(m, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ju)
	eD = 0
	goto dc
da:
	jt = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(jt)
	goto s
c9:
	bt = Fn4125(m)
	a = m.M
	if bt == 0 {
		goto dh
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jq = *(*int32)(unsafe.Add(a, _consts[78]))
	if jq == 2 {
		goto di
	}
	Fn8564(m, n+95)
	a = m.M
di:
	jr = *(*int32)(unsafe.Add(a, _consts[81]))
	if jp == jr {
		goto dg
	}
	Fn8565(m, n+56, bt)
	a = m.M
dj:
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(js)
	bu = n + 56
	nu = *(*int64)(unsafe.Add(a, uint32(bu)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = nx
	goto s
dh:
	Fn8566(m, n+56)
	a = m.M
	goto dj
dd:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eH + -1
	if eH != 1 {
		goto b
	}
	goto ab
de:
	eG = 1
	goto df
cO:
	jA = Fn8648(m, 20508448, at)
	a = m.M
	goto cP
cQ:
	jE = Fn8648(m, 20508464, au)
	a = m.M
	goto cR
dk:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	if aE == eN {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eP
	if eP != 0 {
		goto A
	}
	Fn2144(m, aE)
	a = m.M
A:
	goto c
cN:
	*(*int64)(unsafe.Add(a, uint32(bv))) = 4294967297
	base.MemoryCopy(m, bv+8, b+128, int32(104))
	goto dk
dl:
	jO = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jO
	nM = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nM
	jP = 0
	nN = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = nN
	jQ = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 607
	if jQ == 2 {
		cg = 20508372
		goto dm
	}
	jR = 20508368
	eX = b + 528
	jS = 0
	jT = m.G0
	aa = jT - 32
	m.G0 = aa
	eY = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = jS
	eZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = eZ
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = eY
	jU = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = jU
	nO = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = nO
	jV = *(*int32)(unsafe.Add(a, _consts[131]))
	if jV != 2 {
		goto dn
	}
	Fn4273(m, eZ)
	a = m.M
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = eY
	jX = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if jX == jW {
		goto ae
	}
	Fn8563(m)
	a = m.M
ae:
	m.G0 = aa + 32
	cg = 20508372
dm:
	H = b + 128
	e0 = 0
	jY = m.G0
	s = jY - 64
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cg
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e0
	e1 = Fn1799(m, p, jZ, s+8)
	a = m.M
	if e1 < e0 {
		goto do
	}
	if e1 != 0 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(s+4)
	Fn9433(m, b+136, 16780778, s+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
e:
	m.G0 = s + 64
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j3 != 1 {
		goto dq
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto n
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nI = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nL
	goto y
cA:
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eT + 1
dr:
	G = b + 328
	jJ = m.G0
	D = jJ - 48
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = 0
	eU = Fn3114(m, d, D+44)
	a = m.M
	if eU != 0 {
		goto ds
	}
	Fn8616(m, D+8)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = jK
	nF = *(*int64)(unsafe.Add(a, uint32(D)+12))
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(D)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+20)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(D)+28))
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = nH
	jL = *(*int32)(unsafe.Add(a, uint32(D)+36))
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = jL
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eW
	if eW != 0 {
		goto B
	}
	Fn2144(m, d)
	a = m.M
B:
	m.G0 = D + 48
	jN = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if jN != 1 {
		goto dl
	}
	goto af
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	goto af
cD:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(bw))) = d
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(eS)
	goto dt
ds:
	jM = *(*int32)(unsafe.Add(a, uint32(D)+44))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jM
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto B
dn:
	Fn8670(m, jR, aa+8)
	a = m.M
	goto ae
du:
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(av)))
	if aF < 1073741824 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	goto e
do:
	bx = Fn4125(m)
	a = m.M
	if bx == 0 {
		goto dw
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	j1 = *(*int32)(unsafe.Add(a, _consts[78]))
	if j1 == 2 {
		goto dx
	}
	Fn8564(m, s+63)
	a = m.M
dx:
	j2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if j0 == j2 {
		goto du
	}
	Fn8565(m, s+24, bx)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	by = s + 24
	nP = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = nS
	goto e
dw:
	Fn8566(m, s+24)
	a = m.M
	goto dy
dv:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = aF + 1
	if aF == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aF
	if aF != 0 {
		goto e
	}
	Fn2144(m, av)
	a = m.M
	goto e
dq:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn9804(m, b+128, b+120, a0, l2)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j4 != 1 {
		goto dz
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n0
	gb = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4658))<<(uint(gb)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4631))<<(uint(gb)%64) | base.I64_extend_i32_u(b+104)
	aw = b + 528
	e2 = 16780732
	ch = b + 8
	j5 = m.G0
	aG = j5 - 16
	m.G0 = aG
	if ch&1 == 0 {
		goto dA
	}
	bz = Fn12722(m, 8)
	a = m.M
	if bz == 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = e2
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = int32(uint32(ch) >> 1)
	e3 = 19578008
	e4 = bz
dC:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+28)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = e3
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e5)
	m.G0 = aG + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n5
	Fn9035(m, b+48)
	a = m.M
	goto z
dz:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	j7 = 0
	n6 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = n6
	j8 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 607
	if j8 == 2 {
		e9 = 20508388
		goto dD
	}
	j9 = 20508384
	e6 = b + 128
	ka = 0
	kb = m.G0
	ac = kb - 32
	m.G0 = ac
	e7 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ka
	e8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = e8
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e7
	kc = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = kc
	n7 = *(*int64)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = n7
	kd = *(*int32)(unsafe.Add(a, _consts[133]))
	if kd != 2 {
		goto dE
	}
	Fn4273(m, e8)
	a = m.M
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = e7
	kf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if kf == ke {
		goto ag
	}
	Fn8563(m)
	a = m.M
ag:
	m.G0 = ac + 32
	e9 = 20508388
dD:
	A = b + 368
	kg = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = 0
	kh = m.G0
	o = kh - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = fa
	fb = Fn1799(m, p, kg, o+44)
	a = m.M
	if fb < fa {
		goto dF
	}
	if fb == 0 {
		goto dG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+44))
	Fn8690(m, o, bB)
	a = m.M
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ki == 0 {
		goto dH
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ob
	fc = 1
dI:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fe
	if fe != 0 {
		goto t
	}
	Fn2144(m, bB)
	a = m.M
t:
	m.G0 = o + 96
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+368)))
	if kp != 1 {
		goto dJ
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
dK:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn8591(m, aG+4, e2, ch)
	a = m.M
	bA = Fn12722(m, 12)
	a = m.M
	if bA == 0 {
		goto dK
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = j6
	n1 = *(*int64)(unsafe.Add(a, uint32(aG)+4))
	*(*int64)(unsafe.Add(a, uint32(bA))) = n1
	e3 = 19578024
	e4 = bA
	goto dC
dE:
	Fn8670(m, j9, ac+8)
	a = m.M
	goto ag
dL:
	Fn8570(m, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(ko)
	fc = 0
	goto dI
dG:
	kn = 512
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kn)
	goto t
dF:
	bC = Fn4125(m)
	a = m.M
	if bC == 0 {
		goto dM
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	kk = *(*int32)(unsafe.Add(a, _consts[78]))
	if kk == 2 {
		goto dN
	}
	Fn8564(m, o+95)
	a = m.M
dN:
	kl = *(*int32)(unsafe.Add(a, _consts[81]))
	if kj == kl {
		goto dL
	}
	Fn8565(m, o+56, bC)
	a = m.M
dO:
	km = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(km)
	bD = o + 56
	oc = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = of
	goto t
dM:
	Fn8566(m, o+56)
	a = m.M
	goto dO
dJ:
	ff = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+369)))
	switch ci {
	case 0:
		bI = ff
		goto o
	default:
	case 2:
		goto dP
	}
	fg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fg == 55 {
		goto dQ
	}
	fl = fg
	ck = ci
	goto Z
dP:
	if dc&255 == 0 {
		bI = ff
		goto o
	}
	kq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fl = kq
	ck = 1
	goto Z
dQ:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(L+24))))
	if kr == 0 {
		fm = ci
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+104)
	ax = b + 128
	fh = 16911475
	cj = b + 528
	ks = m.G0
	aH = ks - 16
	m.G0 = aH
	if cj&1 == 0 {
		goto dR
	}
	bE = Fn12722(m, 8)
	a = m.M
	if bE == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fh
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = int32(uint32(cj) >> 1)
	fi = 19578008
	fj = bE
dT:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+28)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = fj
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(fk)
	m.G0 = aH + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ol = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oo
	goto d
dU:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn8591(m, aH+4, fh, cj)
	a = m.M
	bF = Fn12722(m, 12)
	a = m.M
	if bF == 0 {
		goto dU
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = kt
	ok = *(*int64)(unsafe.Add(a, uint32(aH)+4))
	*(*int64)(unsafe.Add(a, uint32(bF))) = ok
	fi = 19578024
	fj = bF
	goto dT
dV:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn8591(m, aI+4, fn, cl)
	a = m.M
	bH = Fn12722(m, 12)
	a = m.M
	if bH == 0 {
		goto dV
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ky
	op = *(*int64)(unsafe.Add(a, uint32(aI)+4))
	*(*int64)(unsafe.Add(a, uint32(bH))) = op
	fo = 19578024
	fp = bH
	goto cz
cr:
	Fn8670(m, kB, ad+8)
	a = m.M
	goto X
dW:
	Fn8570(m, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int64)(unsafe.Add(a, uint32(O))) = -4294967296
	goto p
cs:
	bM = Fn4125(m)
	a = m.M
	if bM == 0 {
		goto dX
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	kL = *(*int32)(unsafe.Add(a, _consts[78]))
	if kL == 2 {
		goto dY
	}
	Fn8564(m, B+95)
	a = m.M
dY:
	kM = *(*int32)(unsafe.Add(a, _consts[81]))
	if kK == kM {
		goto dW
	}
	Fn8565(m, B+56, bM)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	bN = B + 56
	oA = *(*int64)(unsafe.Add(a, uint32(bN)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = oD
	goto p
cu:
	cm = 8
	goto cv
dX:
	Fn8566(m, B+56)
	a = m.M
	goto dZ
cw:
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[79]))
	if kP <= kO {
		goto cp
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs + 1
d0:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != -1 {
		goto d1
	}
	fD = cs
	fE = 0
	fF = d9
	fG = ea
	fH = eb
	fI = ec
	fJ = ed
d2:
	ct = fD
	cu = fE
	bQ = fF
	bR = fG
	bS = fH
	bT = fI
	bU = fJ
	cv = 0
ah:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kS
	oI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oI
	cw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cw != kT {
		goto ai
	}
	bV = b + 236
	kU = m.G0
	ae = kU - 16
	m.G0 = ae
	cx = 4
	fK = *(*int32)(unsafe.Add(a, uint32(bV)))
	kV = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	fL = fK << 1
	if uint32(cx) < uint32(fL) {
		goto d3
	}
	cy = cx
d4:
	Fn8635(m, ae+cx, fK, kV, cy, 4, 76)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if kW != 1 {
		goto d5
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn8633(m, kX, kY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	fB = 1
	fC = 2
	if uint32(aJ) < uint32(fC) {
		goto d6
	}
	aK = aJ + -2
d7:
	switch aK {
	default:
		ct = aK
		cu = fB
		bQ = 4
		bR = bO
		bS = bP
		bT = cq
		bU = aK
		cv = aK
		goto ah
	case 1:
		goto d8
	case 2:
		goto d9
	}
d6:
	aK = fC
	goto d7
d8:
	fD = bO
	fE = fB
	fF = bP
	fG = cn
	fH = co
	fI = cp
	fJ = cq
	goto d2
d9:
	if aJ != 2 {
		ct = bO
		cu = fA
		bQ = bP
		bR = cn
		bS = co
		bT = cp
		bU = cq
		cv = aJ
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fA
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
ai:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	f = k0 + cw*76
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = kQ
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = kR
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cr
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = oJ
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = k1
	*(*uint8)(unsafe.Add(a, uint32(f)+72)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw + 1
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto aj
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto aj
	}
	Fn2144(m, ab)
	a = m.M
aj:
	fO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fP
	if fP != 0 {
		goto ak
	}
	Fn2144(m, p)
	a = m.M
ak:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fR
	if fR != 0 {
		goto al
	}
	Fn2144(m, d)
	a = m.M
al:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k3 = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if k2 == k3 {
		d8 = fS
		d9 = bQ
		ea = bR
		eb = bS
		ec = bT
		ed = bU
		goto bY
	}
	goto P
d3:
	cy = fL
	goto d4
d5:
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cy
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = kZ
	m.G0 = ae + 16
	goto ai
cn:
	fX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fX {
		goto am
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fY
	if fY != 0 {
		goto am
	}
	Fn2144(m, bW)
	a = m.M
am:
	goto co
}
func Fn10516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gA, gB, b, gC, bw, c, dh, di, gD, gE, av, gF, aw, ax, bx, dj int32
	var y, dk, gG, by, bz, bA, bB, dl, bC, dm, dn, gH, gI, gJ, do, t int32
	var dp, dq, dr, T, ay, ds, dt, du, dv, ad, az, z, dw, f, dx, gK int32
	var gL, gM, gN, dy, dz, gO, u, gP, gQ, v, gR, gS, gT, gU, dA, gV int32
	var aA, gW, gX, gY, bD, gZ, dB, aB, dC, bE, ae, dD, g0, g1, g2, g3 int32
	var g4, aC, aD, dE, bF, bG, bH, bI, g5, bJ, dF, aE, af, g6, g7, h int32
	var bK, g8, dG, dH, g9, aF, ha, hb, hc, bL, dI, dJ, dK, hd, he, hf int32
	var hg, dL, ag, hh, aG, aH, hi, A, bM, dM, bN, dN, hj, dO, bO, bP int32
	var hk, hl, hm, hn, ho, hp, hq, bQ, dP, dQ, bR, dR, bS, dS, dT, bT int32
	var hr, B, bU, dU, hs, dV, bV, ht, hu, hv, hw, hx, dW, aI, dX, aJ int32
	var dY, dZ, d0, d1, hy, hz, hA, hB, hC, aK, C, hD, d2, hE, ah, ai int32
	var d3, d4, d5, bW, U, bX, d6, hF, bY, w, aj, d7, d8, d9, ea, hG int32
	var aL, eb, hH, D, bZ, ec, b0, ed, hI, ee, b1, b2, hJ, hK, hL, hM int32
	var hN, b3, ef, hO, eg, eh, ei, ej, hP, hQ, hR, ek, b4, el, b5, em int32
	var en, i, V, W, ak, g, al, b6, eo, hS, ep, eq, aM, b7, b8, aN int32
	var b9, ca, cb, X, cc, Y, cd, hT, er, es, aO, et, eu, hU, E, ev int32
	var aP, am, hV, hW, j, ce, hX, ew, ex, hY, aQ, hZ, h0, h1, cf, ey int32
	var ez, eA, h2, h3, h4, h5, h6, h7, h8, eB, an, h9, aR, aS, ia, F int32
	var cg, eC, ch, eD, ib, eE, ci, cj, ic, id, ie, ig, ih, ii, ij, ck int32
	var eF, eG, cl, eH, cm, eI, eJ, cn, ik, G, co, eK, il, eL, cp, im int32
	var in, io, ip, iq, eM, aT, eN, aU, eO, eP, eQ, eR, ir, is, it, iu int32
	var cq, iv, eS, eT, cr, cs, ct, cu, cv, eU, eV, ao, aV, Z, ap, aa int32
	var aW, eW, aX, iw, ix, eX, eY, ab, ac, eZ, iy, aY, cw, cx, iz, aZ int32
	var iA, H, cy, e0, iB, e1, cz, e2, iC, iD, iE, iF, iG, d, e3, e4 int32
	var iH, iI, a0, iJ, a1, a2, cA, e5, I, e6, iK, cB, cC, cD, cE, e7 int32
	var cF, e8, a3, iL, cG, iM, a4, a5, iN, J, e9, iO, fa, cH, iP, iQ int32
	var iR, iS, iT, q, fb, a6, aq, iU, iV, k, cI, iW, fc, fd, iX, a7 int32
	var iY, iZ, i0, cJ, fe, ff, fg, i1, i2, i3, i4, i5, i6, i7, fh, ar int32
	var i8, a8, a9, i9, K, cK, fi, cL, fj, ja, fk, cM, cN, jb, jc, jd int32
	var je, jf, cO, fl, jg, cP, fm, cQ, fn, fo, cR, jh, L, cS, fp, ji int32
	var fq, cT, jj, jk, jl, jm, jn, fr, ba, fs, bb, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, bc, bd, be, bf, jo, jp, jq, jr, fE, js int32
	var jt, ju, l, n, o, p, fF, fG, cU, fH, bg, jv, jw, fI, fJ, fK int32
	var jx, s, N, as, cV, jy, fL, jz, jA, fM, fN, fO, cW, fP, bh, jB int32
	var jC, fQ, fR, fS, bi, jD, jE, jF, e, fT, fU, jG, jH, bj, jI, bk int32
	var bl, cX, fV, O, fW, jJ, cY, cZ, c0, c1, fX, c2, fY, c3, jK, bm int32
	var bn, jL, P, fZ, jM, f0, c4, jN, jO, jP, jQ, jR, x, f1, jS, f2 int32
	var c5, f3, bo, jT, jU, f4, f5, f6, bp, Q, bq, br, bs, f7, c6, f8 int32
	var jV, r, jW, c7, at, c8, f9, c9, da, bt, db, jX, ga, dc, dd, gb int32
	var jY, gc, gd, jZ, j0, de, df, ge, gf, gg, R, gh, j1, j2, bu, j3 int32
	var j4, gi, gj, gk, j5, j6, dg, gl, gm, gn, S, gp, j7, j8, bv, j9 int32
	var ka, gq, gr, gs, kb, au int32
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, gt int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, gu, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, gv int64
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int64
	var lb, lc, ld, gw, gx, gy, gz, le, lf, lg, lh int64
	var li, lj, lk float64
	_, _ = gH, iL
	gA = 0
	gB = m.G0
	b = gB - 352
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(gA)
	gC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gC == -2147483642 {
		goto ae
	}
	bw = Fn12723(m, 72)
	a = m.M
	if bw == 0 {
		goto af
	}
	c = b + 208
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dh < 0 {
		goto ag
	}
	di = 3
ah:
	switch di {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
c:
	dn = b + 280
	Fn10560(m, dn, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = -1
	gH = 0
	kd = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kf
	kg = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kg
	kh = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kh
	base.MemoryCopy(m, bw, dn, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	au = b
f:
	m.G0 = au + 352
	return
v:
	do = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(do)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	dp = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp + t<<(uint(dq)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 40
	if dr != 0 {
		goto ap
	}
	ay = T
aq:
	if ay == 0 {
		du = dq
		goto ar
	}
	ds = ay << 2
	dt = Fn12723(m, ds)
	a = m.M
	if dt == 0 {
		goto as
	}
	du = dt
ar:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	if dr == dv {
		goto at
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(T) < uint32(ad) {
		goto au
	}
	if T == ad {
		goto av
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10589(m, b+280, az, z, l2, l3, b+132, b+4, dw, ad, b+108, t, f)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dx == -1 {
		goto aw
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kk
	fE = dx
ax:
	js = *(*int32)(unsafe.Add(a, uint32(b)+292))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+284))
	l = jt
	n = js
	o = fE
	p = ju
b:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fG == 0 {
		goto ay
	}
	cU = fF
	fH = fG
az:
	bg = *(*int32)(unsafe.Add(a, uint32(cU)))
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[79]))
	if jv < jw {
		goto aA
	}
	Fn8601(m, bg)
	a = m.M
n:
	fK = fH + -1
	if fK != 0 {
		cU = cU + 4
		fH = fK
		goto az
	}
ay:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if jx != 0 {
		Fn12726(m, fF)
		a = m.M
	}
	if o != -1 {
		goto aB
	}
	s = n
	N = l
	as = p
w:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cV != -1 {
		goto aC
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jy == 0 {
		goto aD
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(s) < uint32(fL) {
		goto aE
	}
aD:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jz != 0 {
		goto x
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	f7 = b + 280
	c6 = b + 208
	f8 = 19580372
	jV = m.G0
	r = jV - 48
	m.G0 = r
	jW = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	c8 = Fn2567(m, at)
	a = m.M
	if c8 == 0 {
		goto aG
	}
	if at == 0 {
		goto aH
	}
	f9 = at << 2
	c9 = f9
	da = c8 + 16
	bt = 0
	db = c7
aI:
	if c9 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bt
	gc = bt
aK:
	if at != gc {
		goto aL
	}
aH:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(f7))) = gd
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = c8
	if jW == gd {
		goto aM
	}
	Fn12725(m, c7)
	a = m.M
aM:
	m.G0 = r + 48
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if jZ == 0 {
		goto aN
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = gz
	le = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = gy
	lf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = gx
	lg = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = gw
	lh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = lh
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j0
	de = b
aO:
	df = de + 4
	ge = *(*int32)(unsafe.Add(a, uint32(df)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if gf == 0 {
		goto aP
	}
	gg = gf
	R = ge
aQ:
	Fn9357(m, R+16)
	a = m.M
	gh = R + 56
	j1 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if j1 == -1 {
		goto aR
	}
	Fn9358(m, gh)
	a = m.M
aR:
	j2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if j2 != -1 {
		goto aS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R+4)))
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[79]))
	if j3 < j4 {
		goto aT
	}
	Fn8601(m, bu)
	a = m.M
g:
	gk = gg + -1
	if gk != 0 {
		gg = gk
		R = R + 72
		goto aQ
	}
aP:
	j5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if j5 == 0 {
		goto aU
	}
	Fn12725(m, ge)
	a = m.M
aU:
	au = de
	goto f
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if gI != 2 {
		goto v
	}
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(gJ)
	goto v
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	goto c
y:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8633(m, 4, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dm + 1
	if dm < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC
	goto c
an:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dl + 1
	if 0 <= dl {
		goto aV
	}
	goto y
am:
	dj = -1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gG != dj {
		goto aY
	}
	bz = dk
	bA = dj
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	li = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = li
	goto c
ak:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 0 {
		goto aZ
	}
	bx = 4
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kc
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gD)
	goto c
ag:
	di = dh ^ -2147483648
	goto ah
aZ:
	gF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = av << 2
	ax = Fn12722(m, aw)
	a = m.M
	if ax == 0 {
		goto aX
	}
	if aw == 0 {
		bx = ax
		goto A
	}
	base.MemoryCopy(m, ax, gF, aw)
	bx = ax
	goto A
aY:
	if y == 0 {
		bz = 1
		bA = 0
		goto z
	}
	by = Fn12722(m, y)
	a = m.M
	if by == 0 {
		goto aW
	}
	if y == 0 {
		goto a0
	}
	base.MemoryCopy(m, by, dk, y)
a0:
	bz = by
	bA = y
	goto z
aN:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j6
	dg = b + 4
	gl = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if gm == 0 {
		goto a1
	}
	gn = gm
	S = gl
a2:
	Fn9357(m, S+16)
	a = m.M
	gp = S + 56
	j7 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if j7 == -1 {
		goto a3
	}
	Fn9358(m, gp)
	a = m.M
a3:
	j8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if j8 != -1 {
		goto a4
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[79]))
	if j9 < ka {
		goto a5
	}
	Fn8601(m, bv)
	a = m.M
h:
	gs = gn + -1
	if gs != 0 {
		gn = gs
		S = S + 72
		goto a2
	}
a1:
	kb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if kb == 0 {
		goto a6
	}
	Fn12725(m, gl)
	a = m.M
a6:
	au = b
	goto f
i:
	lb = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ld
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
	de = Q
	goto aO
a7:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jS
	la = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = la
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f2
	if s == f2 {
		goto a8
	}
	c5 = N
	f3 = s
a9:
	bo = *(*int32)(unsafe.Add(a, uint32(c5)))
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[79]))
	if jT < jU {
		goto ba
	}
	Fn8601(m, bo)
	a = m.M
o:
	f6 = f3 + -1
	if f6 != 0 {
		c5 = c5 + 4
		f3 = f6
		goto a9
	}
a8:
	if as == 0 {
		au = b
		goto f
	}
	Fn12726(m, N)
	a = m.M
	au = b
	goto f
aE:
	bi = Fn12723(m, 5)
	a = m.M
	if bi == 0 {
		goto a7
	}
	jD = 0
	jE = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(bi)+4)) = uint8(jE)
	jF = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(bi))) = jF
	e = b + 280
	fT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fT < jD {
		goto bb
	}
	fU = 3
bc:
	switch fU {
	default:
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	Fn10560(m, b+208, b+280)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c3 != jK {
		goto B
	}
	bm = 4
	bn = b + bm
	jL = m.G0
	P = jL - 16
	m.G0 = P
	fZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	jM = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	f0 = fZ << 1
	if uint32(bm) < uint32(f0) {
		goto bk
	}
	c4 = bm
bl:
	Fn8635(m, P+bm, fZ, jM, c4, 8, 72)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if jN != 1 {
		goto bm
	}
	jO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, jO, jP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k6
	fM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto bn
	}
	cW = N
	fP = s
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(cW)))
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[79]))
	if jB < jC {
		goto bp
	}
	Fn8601(m, bh)
	a = m.M
p:
	fS = fP + -1
	if fS != 0 {
		cW = cW + 4
		fP = fS
		goto bo
	}
bn:
	if as == 0 {
		bp = fN
		Q = b
		bq = fM
		br = cV
		bs = fO
		goto i
	}
	Fn12726(m, N)
	a = m.M
	bp = fN
	Q = b
	bq = fM
	br = cV
	bs = fO
	goto i
aB:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k3
	jA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jA == -1 {
		bp = l
		Q = b
		bq = n
		br = o
		bs = p
		goto i
	}
	Fn9637(m, b+40)
	a = m.M
	bp = l
	Q = b
	bq = n
	br = o
	bs = p
	goto i
a:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	s = jp
	N = jq
	as = jr
	goto w
C:
	bE = dw + ad<<2
	ae = T + (ad ^ -1)
	if ae != 0 {
		goto bq
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if g0 != -1 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aC = b + 336
	aD = g2
	dE = g3
	bF = g4
br:
	if aD == g1 {
		goto a
	}
	bG = 1
	bH = dE + bG
	bI = bF + bG
	g5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	Fn10249(m, b+168, g5+8, aD, l3)
	a = m.M
	bJ = aD + 16
	dF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch dF + bG {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	case 3:
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	kr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kt
	hz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l = hA
	n = hz
	o = dF
	p = hB
	goto b
D:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if gU != -1 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA == gV {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA + 16
	aA = Fn12723(m, 5)
	a = m.M
	if aA == 0 {
		goto bv
	}
	gW = 0
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(gX)
	gY = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(aA))) = gY
	bD = Fn12723(m, 72)
	a = m.M
	if bD == 0 {
		goto bw
	}
	gZ = m.G0
	dB = 16
	aB = gZ - dB
	m.G0 = aB
	Fn10559(m, aB, l2)
	a = m.M
	Fn10560(m, b+280, aB)
	a = m.M
	m.G0 = aB + dB
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6442450970
	base.MemoryCopy(m, bD, b+280, int32(72))
	dC = 1
	l = bD
	n = dC
	o = gW
	p = dC
	goto b
bx:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gS != 0 {
		goto a
	}
	goto D
av:
	gQ = m.G0
	v = gQ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 19577884
	gR = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(gR)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn11145(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gO = m.G0
	u = gO - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19778828
	gP = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8571(m, 4, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ay = t
	goto aq
at:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10589(m, b+280, gL, gM, l2, l3, b+132, b+4, gN, T, b+108, t, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dz == -1 {
		goto by
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kn
	fE = dz
	goto ax
aw:
	if f == 0 {
		goto C
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gK == 0 {
		goto C
	}
	goto a
by:
	if dy != 0 {
		goto bx
	}
	goto D
bw:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hD = *(*int32)(unsafe.Add(a, uint32(C)))
	if hD == -1 {
		goto bz
	}
	d2 = 0
	hE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = d2
	V = hE
	W = d2
	ak = aK
	g = 4
	al = C
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eo = b6 + 1
	hS = *(*int32)(unsafe.Add(a, uint32(al)))
	if hS != -1 {
		eT = ak
		goto E
	}
	ep = ak + 1
	eq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == eq {
		eT = ep
		goto E
	}
	if W == 0 {
		goto bA
	}
	aM = b + 336
	b8 = 0
	b9 = b6
	cb = V
	cc = ep
	cd = eo
	b7 = b8
	aN = b9
	ca = cb
	X = cc
	Y = cd
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(g+b7<<2)))
	er = b7 + 1
	if uint32(er) < uint32(i) {
		goto bC
	}
	es = i
bD:
	aO = er - es
	et = aO + (W + -1)
	if uint32(et) < uint32(i) {
		goto bE
	}
	eu = i
bF:
	*(*int32)(unsafe.Add(a, uint32(g+(et-eu)<<2))) = ca
	hU = *(*int32)(unsafe.Add(a, uint32(bE)))
	Fn10249(m, b+168, hU+8, hT, l3)
	a = m.M
	E = ca + 16
	ev = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch ev + 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	case 3:
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	kx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kz
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn12726(m, g)
	a = m.M
	l = h6
	n = h5
	o = ev
	p = h7
	goto b
j:
	hC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hC == -1 {
		aD = bJ
		dE = bH
		bF = bI
		goto br
	}
	goto a
bJ:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hy != 0 {
		goto a
	}
	goto j
bK:
	if f == 0 {
		goto j
	}
	goto r
bu:
	Fn9637(m, b+168)
	a = m.M
	if f != 0 {
		goto r
	}
	goto j
bt:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) <= uint32(hh-aG) {
		goto bL
	}
	aH = b + 4
	hi = m.G0
	A = hi - 16
	m.G0 = A
	bM = ag + aG
	if uint32(ag) <= uint32(bM) {
		goto bM
	}
	dM = 0
	Fn8633(m, dM, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	aE = b + 280
	af = b + 132
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	g7 = m.G0
	h = g7 - 96
	m.G0 = h
	bK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if bK != g8 {
		goto bN
	}
	Fn8791(m, af)
	a = m.M
bN:
	dG = 1
	dH = bK + dG
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dH
	g9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(g9+bK<<2))) = g6
	if az != dG {
		goto bO
	}
	if uint32(z) < uint32(dH) {
		goto bP
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(aE))) = -1
bQ:
	m.G0 = h + 96
	dK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dK == -1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	ko = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kq
	hd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	he = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	l = he
	n = hf
	o = dK
	p = hd
	goto b
bR:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	aF = Fn12722(m, 5)
	a = m.M
	if aF == 0 {
		goto bS
	}
	ha = 0
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+4)) = uint8(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(aF))) = hc
	bL = Fn12722(m, 72)
	a = m.M
	if bL == ha {
		goto bR
	}
	dI = h + 80
	Fn10559(m, dI, l2)
	a = m.M
	dJ = h + 8
	Fn10560(m, dJ, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 6442450970
	base.MemoryCopy(m, bL, dJ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(aE))) = 4294967296
	goto bQ
F:
	if hg != 0 {
		Fn12726(m, dL)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	if f == 0 {
		goto j
	}
	goto r
G:
	dQ = 72
	gt = base.I64_extend_i32_u(bF)
	bR = dL
	dR = bQ
	bS = dP + bQ*dQ
	dS = ag * dQ
bT:
	base.MemoryCopy(m, b+280, bR, int32(72))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dT == -1 {
		goto bU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bT != dT {
		goto H
	}
	hr = m.G0
	B = hr - 16
	m.G0 = B
	bU = 4
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	hs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dV = dU << 1
	if uint32(bU) < uint32(dV) {
		goto bV
	}
	bV = bU
bW:
	Fn8635(m, B+bU, dU, hs, bV, 8, 16)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ht != 1 {
		goto bX
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, hu, hv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if ag == 0 {
		d1 = aG
		goto F
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = aG
	dP = hq
	goto G
bY:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bQ = hp
	dP = ho
	goto G
bM:
	bN = 4
	dN = *(*int32)(unsafe.Add(a, uint32(aH)))
	hj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dO = dN << 1
	if uint32(bM) < uint32(dO) {
		goto bZ
	}
	bO = bM
b0:
	if uint32(bO) < uint32(bN) {
		goto b1
	}
	bP = bO
b2:
	Fn8635(m, A+bN, dN, hj, bP, 8, 72)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hk != 1 {
		goto b3
	}
	hl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, hl, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	bO = dO
	goto b0
b1:
	bP = bN
	goto b2
b3:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bP
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hn
	m.G0 = A + 16
	goto bY
b4:
	d1 = dZ
	goto F
I:
	aJ = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dX
	dY = b + 208
	base.MemoryCopy(m, dY, b+280, aJ)
	base.MemoryCopy(m, bS, dY, aJ)
	dZ = dR + 1
	d0 = dS + -72
	if d0 != 0 {
		bR = bR + aJ
		dR = dZ
		bS = bS + aJ
		dS = d0
		goto bT
	}
	goto b4
bU:
	aI = Fn12723(m, 48)
	a = m.M
	if aI == 0 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(aI))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	dX = 1
	goto I
H:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+340))
	dW = hx + bT<<4
	*(*int64)(unsafe.Add(a, uint32(dW)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(dW))) = 2
	dX = bT + 1
	goto I
bV:
	bV = dV
	goto bW
bX:
	hw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bV
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = hw
	m.G0 = B + 16
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	eU = bE + 4
	eV = eU + ae<<2
	ao = b + 296
	aV = b + 336
	Z = cs
	ap = eU
	aa = cu
	aW = W
J:
	eW = aa + 1
	aX = ap + 4
	if aW == 0 {
		goto b5
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ap)))
	ix = *(*int32)(unsafe.Add(a, uint32(g+Z<<2)))
	Fn10249(m, b+168, iw+8, ix, l3)
	a = m.M
	eX = Z + 1
	if uint32(eX) < uint32(i) {
		goto b6
	}
	eY = i
b7:
	ab = eX - eY
	ac = aW + -1
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch eZ + 1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	case 3:
		goto ca
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kU
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fz = i5
	fA = i4
	fB = eZ
	fC = i6
cb:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k0
	Fn12726(m, g)
	a = m.M
	l = fz
	n = fA
	o = fB
	p = fC
	goto b
E:
	cr = eo
	cs = 0
	ct = V
	cu = b6
	cv = eT
	goto s
bA:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ah = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == d3 {
		d4 = 0
		i = d4
		V = ai
		W = d4
		ak = ah
		g = 4
		al = C
		goto q
	}
	d5 = 16
	bW = ai + d5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	U = Fn12723(m, d5)
	a = m.M
	if U == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = U
	d6 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d6
	if ae == bX {
		i = d6
		V = bW
		W = bX
		ak = ah
		g = U
		al = C
		goto q
	}
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if hF == -1 {
		goto cd
	}
	ek = 4
	b4 = bW
	el = 1
	b5 = ah
	em = U
	en = C
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	i = ek
	V = b4
	W = el
	ak = b5
	g = em
	al = en
	goto q
cd:
	bY = 4
	w = 0
	aj = ai + 32
	d7 = ah
	d8 = U
cf:
	d9 = aj + -16
	if d9 == d3 {
		goto cg
	}
	ea = w + 1
	hG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ea != hG {
		b3 = d8
		goto K
	}
	aL = b + 280
	eb = 4
	hH = m.G0
	D = hH - 16
	m.G0 = D
	bZ = w + 2
	if 1 <= uint32(bZ) {
		goto ch
	}
	ec = 0
	Fn8633(m, ec, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ek = hR
	b4 = eh
	el = ei
	b5 = ej
	em = hQ
	en = hP
	goto ce
cg:
	eh = aj + -16
	ei = w + 1
	ej = aK + w + 2
	goto L
M:
	eh = aj
	ei = w + 2
	ej = eg
	goto L
ci:
	eg = ae + aK
	goto M
K:
	*(*int32)(unsafe.Add(a, uint32(b3+bY))) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = w + 2
	if ae+-2 == w {
		goto ci
	}
	ef = d7 + 1
	hO = *(*int32)(unsafe.Add(a, uint32(C)))
	if hO != -1 {
		eg = ef
		goto M
	}
	bY = bY + 4
	w = ea
	aj = aj + 16
	d7 = ef
	d8 = b3
	goto cf
cj:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	b3 = hN
	goto K
ch:
	b0 = 4
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	hI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ee = ed << 1
	if uint32(bZ) < uint32(ee) {
		goto ck
	}
	b1 = bZ
cl:
	if uint32(b1) < uint32(b0) {
		goto cm
	}
	b2 = b1
cn:
	Fn8635(m, D+b0, ed, hI, b2, eb, eb)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hJ != 1 {
		goto co
	}
	hK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, hK, hL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	b1 = ee
	goto cl
cm:
	b2 = b0
	goto cn
co:
	hM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = b2
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = hM
	m.G0 = D + 16
	goto cj
bC:
	es = 0
	goto bD
bE:
	eu = 0
	goto bF
k:
	cq = Y + 1
	iv = *(*int32)(unsafe.Add(a, uint32(al)))
	if iv != -1 {
		cr = cq
		cs = aO
		ct = E
		cu = aN
		cv = X
		goto s
	}
	eS = X + 1
	if E == eq {
		cr = cq
		cs = aO
		ct = E
		cu = aN
		cv = eS
		goto s
	}
	b8 = aO
	b9 = Y
	cb = E
	cc = eS
	cd = cq
	b7 = b8
	aN = b9
	ca = cb
	X = cc
	Y = cd
	goto bB
cp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ir == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	is = *(*int32)(unsafe.Add(a, uint32(b)+132))
	it = *(*int32)(unsafe.Add(a, uint32(b)+136))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn12726(m, g)
	a = m.M
	s = iu
	N = it
	as = is
	goto w
cq:
	if f == 0 {
		goto k
	}
	goto t
bI:
	Fn9637(m, b+168)
	a = m.M
	if f != 0 {
		goto t
	}
	goto k
bH:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(an) <= uint32(h9-aR) {
		goto cr
	}
	aS = b + 4
	ia = m.G0
	F = ia - 16
	m.G0 = F
	cg = an + aR
	if uint32(an) <= uint32(cg) {
		goto cs
	}
	eC = 0
	Fn8633(m, eC, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	aP = b + 280
	am = b + 132
	hV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hW = m.G0
	j = hW - 96
	m.G0 = j
	ce = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(am)))
	if ce != hX {
		goto ct
	}
	Fn8791(m, am)
	a = m.M
ct:
	ew = 1
	ex = ce + ew
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ex
	hY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(hY+ce<<2))) = hV
	if az != ew {
		goto cu
	}
	if uint32(z) < uint32(ex) {
		goto cv
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(aP))) = -1
cw:
	m.G0 = j + 96
	eA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if eA == -1 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ku = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kw
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn12726(m, g)
	a = m.M
	l = h3
	n = h4
	o = eA
	p = h2
	goto b
cx:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	aQ = Fn12722(m, 5)
	a = m.M
	if aQ == 0 {
		goto cy
	}
	hZ = 0
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(h0)
	h1 = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h1
	cf = Fn12722(m, 72)
	a = m.M
	if cf == hZ {
		goto cx
	}
	ey = j + 80
	Fn10559(m, ey, l2)
	a = m.M
	ez = j + 8
	Fn10560(m, ez, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 6442450970
	base.MemoryCopy(m, cf, ez, int32(72))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(aP))) = 4294967296
	goto cw
N:
	if h8 != 0 {
		Fn12726(m, eB)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR
	if f == 0 {
		goto k
	}
	goto t
O:
	eG = 72
	gu = base.I64_extend_i32_u(aN)
	cl = eB
	eH = ck
	cm = eF + ck*eG
	eI = an * eG
cz:
	base.MemoryCopy(m, b+280, cl, int32(72))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eJ == -1 {
		goto cA
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cn != eJ {
		goto P
	}
	ik = m.G0
	G = ik - 16
	m.G0 = G
	co = 4
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	il = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eL = eK << 1
	if uint32(co) < uint32(eL) {
		goto cB
	}
	cp = co
cC:
	Fn8635(m, G+co, eK, il, cp, 8, 16)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if im != 1 {
		goto cD
	}
	in = *(*int32)(unsafe.Add(a, uint32(G)+8))
	io = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, in, io)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if an == 0 {
		eR = aR
		goto N
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = aR
	eF = ij
	goto O
cE:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ck = ii
	eF = ih
	goto O
cs:
	ch = 4
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	ib = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eE = eD << 1
	if uint32(cg) < uint32(eE) {
		goto cF
	}
	ci = cg
cG:
	if uint32(ci) < uint32(ch) {
		goto cH
	}
	cj = ci
cI:
	Fn8635(m, F+ch, eD, ib, cj, 8, 72)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ic != 1 {
		goto cJ
	}
	id = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, id, ie)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	ci = eE
	goto cG
cH:
	cj = ch
	goto cI
cJ:
	ig = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cj
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ig
	m.G0 = F + 16
	goto cE
cK:
	eR = eP
	goto N
Q:
	aU = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eN
	eO = b + 208
	base.MemoryCopy(m, eO, b+280, aU)
	base.MemoryCopy(m, cm, eO, aU)
	eP = eH + 1
	eQ = eI + -72
	if eQ != 0 {
		cl = cl + aU
		eH = eP
		cm = cm + aU
		eI = eQ
		goto cz
	}
	goto cK
cA:
	aT = Fn12723(m, 48)
	a = m.M
	if aT == 0 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(aT))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	eN = 1
	goto Q
P:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+340))
	eM = iq + cn<<4
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(eM))) = 2
	eN = cn + 1
	goto Q
cB:
	cp = eL
	goto cC
cD:
	ip = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cp
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ip
	m.G0 = G + 16
	goto P
u:
	if i == 0 {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	goto a
l:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jo != 0 {
		goto u
	}
	if aX != eV {
		Z = be
		ap = aX
		aa = eW
		aW = bf
		goto J
	}
	goto u
m:
	if aX != eV {
		Z = bc
		ap = aX
		aa = eW
		aW = bd
		goto J
	}
	goto u
R:
	fD = 0
	if f != 0 {
		be = Z
		bf = fD
		goto l
	}
	bc = Z
	bd = fD
	goto m
cL:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kX
	fx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i == 0 {
		l = fy
		n = fx
		o = cw
		p = aY
		goto b
	}
	Fn12726(m, g)
	a = m.M
	l = fy
	n = fx
	o = cw
	p = aY
	goto b
cO:
	if f == 0 {
		bc = ab
		bd = ac
		goto m
	}
	be = ab
	bf = ac
	goto l
ca:
	Fn9637(m, b+168)
	a = m.M
	if f != 0 {
		be = ab
		bf = ac
		goto l
	}
	bc = ab
	bd = ac
	goto m
b9:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+180))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ar) <= uint32(i8-a8) {
		goto cP
	}
	a9 = b + 4
	i9 = m.G0
	K = i9 - 16
	m.G0 = K
	cK = ar + a8
	if uint32(ar) <= uint32(cK) {
		goto cQ
	}
	fi = 0
	Fn8633(m, fi, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	a6 = b + 280
	aq = b + 132
	iU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iV = m.G0
	k = iV - 96
	m.G0 = k
	cI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cI != iW {
		goto cR
	}
	Fn8791(m, aq)
	a = m.M
cR:
	fc = 1
	fd = cI + fc
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = fd
	iX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(iX+cI<<2))) = iU
	if az != fc {
		goto cS
	}
	if uint32(z) < uint32(fd) {
		goto cT
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(a6))) = -1
cU:
	m.G0 = k + 96
	fg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fg == -1 {
		goto cO
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kR
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fz = i2
	fA = i1
	fB = fg
	fC = i3
	goto cb
b5:
	iy = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn10591(m, b+280, iy+8, 1, aa, l3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cw != -1 {
		goto cN
	}
	if aY == 0 {
		goto cV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx != iz {
		goto S
	}
	aZ = b + 132
	iA = m.G0
	H = iA - 16
	m.G0 = H
	cy = 4
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	iB = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e1 = e0 << 1
	if uint32(cy) < uint32(e1) {
		goto cW
	}
	cz = cy
cX:
	e2 = 4
	Fn11412(m, H+cy, e0, iB, cz, e2, e2)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if iC != 1 {
		goto cY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, iD, iE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	eY = 0
	goto b7
cV:
	d = b + 208
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e3 < 0 {
		goto cZ
	}
	e4 = 3
c0:
	switch e4 {
	default:
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	case 4:
		goto c4
	case 5:
		goto c5
	case 6:
		goto c6
	case 7:
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
e:
	Fn10560(m, b+168, b+208)
	a = m.M
	a3 = Fn12723(m, 48)
	a = m.M
	if a3 == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 2
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(aa)
	iL = 0
	kB = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(ao))) = kB
	kC = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = kC
	kD = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = kD
	kE = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = kE
	kF = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kH
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cG != iM {
		goto T
	}
	a4 = 4
	a5 = b + a4
	iN = m.G0
	J = iN - 16
	m.G0 = J
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	iO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fa = e9 << 1
	if uint32(a4) < uint32(fa) {
		goto c8
	}
	cH = a4
c9:
	Fn8635(m, J+a4, e9, iO, cH, 8, 72)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iP != 1 {
		goto da
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, iQ, iR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(iG+cx<<2))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx + 1
	goto R
cW:
	cz = e1
	goto cX
cY:
	iF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = iF
	m.G0 = H + 16
	goto S
db:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cE
	goto e
U:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn8633(m, 1, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn8633(m, 4, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = e8 + 1
	if e8 < 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cF
	goto e
c6:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = e7 + 1
	if 0 <= e7 {
		goto db
	}
	goto U
c5:
	e5 = -1
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if iK != e5 {
		goto de
	}
	cC = e6
	cD = e5
V:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto e
c4:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	lj = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = lj
	goto e
c3:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 != 0 {
		goto df
	}
	cA = 4
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(iI)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	goto e
c2:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kA
	goto e
c1:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(iH)
	goto e
cZ:
	e4 = e3 ^ -2147483648
	goto c0
df:
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = a0 << 2
	a2 = Fn12722(m, a1)
	a = m.M
	if a2 == 0 {
		goto dd
	}
	if a1 == 0 {
		cA = a2
		goto W
	}
	base.MemoryCopy(m, a2, iJ, a1)
	cA = a2
	goto W
de:
	if I == 0 {
		cC = 1
		cD = 0
		goto V
	}
	cB = Fn12722(m, I)
	a = m.M
	if cB == 0 {
		goto dc
	}
	if I == 0 {
		goto dg
	}
	base.MemoryCopy(m, cB, e6, I)
dg:
	cC = cB
	cD = I
	goto V
T:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = iT + cG*72
	kI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(q))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = kO
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = fb
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + fb
	goto R
c8:
	cH = fa
	goto c9
da:
	iS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cH
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = iS
	m.G0 = J + 16
	goto T
dh:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	a7 = Fn12722(m, 5)
	a = m.M
	if a7 == 0 {
		goto di
	}
	iY = 0
	iZ = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(a7)+4)) = uint8(iZ)
	i0 = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(a7))) = i0
	cJ = Fn12722(m, 72)
	a = m.M
	if cJ == iY {
		goto dh
	}
	fe = k + 80
	Fn10559(m, fe, l2)
	a = m.M
	ff = k + 8
	Fn10560(m, ff, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 6442450970
	base.MemoryCopy(m, cJ, ff, int32(72))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(a6))) = 4294967296
	goto cU
X:
	if i7 != 0 {
		Fn12726(m, fh)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fw
	if f == 0 {
		bc = ab
		bd = ac
		goto m
	}
	be = ab
	bf = ac
	goto l
Y:
	fl = 72
	jg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gv = base.I64_extend_i32_u(aa)
	cP = fh
	fm = cO
	cQ = jg + cO*fl
	fn = ar * fl
dj:
	base.MemoryCopy(m, b+280, cP, int32(72))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if fo == -1 {
		goto dk
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cR != fo {
		goto Z
	}
	jh = m.G0
	L = jh - 16
	m.G0 = L
	cS = 4
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	ji = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fq = fp << 1
	if uint32(cS) < uint32(fq) {
		goto dl
	}
	cT = cS
dm:
	Fn8635(m, L+cS, fp, ji, cT, 8, 16)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jj != 1 {
		goto dn
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, jk, jl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	if ar == 0 {
		fw = a8
		goto X
	}
	cO = a8
	goto Y
do:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = jf
	goto Y
cQ:
	cL = 4
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ja = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	fk = fj << 1
	if uint32(cK) < uint32(fk) {
		goto dp
	}
	cM = cK
dq:
	if uint32(cM) < uint32(cL) {
		goto dr
	}
	cN = cM
ds:
	Fn8635(m, K+cL, fj, ja, cN, 8, 72)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if jb != 1 {
		goto dt
	}
	jc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, jc, jd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	cM = fk
	goto dq
dr:
	cN = cL
	goto ds
dt:
	je = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cN
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = je
	m.G0 = K + 16
	goto do
du:
	fw = fu
	goto X
aa:
	bb = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fs
	ft = b + 208
	base.MemoryCopy(m, ft, b+280, bb)
	base.MemoryCopy(m, cQ, ft, bb)
	fu = fm + 1
	fv = fn + -72
	if fv != 0 {
		cP = cP + bb
		fm = fu
		cQ = cQ + bb
		fn = fv
		goto dj
	}
	goto du
dk:
	ba = Fn12723(m, 48)
	a = m.M
	if ba == 0 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(ba))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	fs = 1
	goto aa
Z:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fr = jn + cR<<4
	*(*int64)(unsafe.Add(a, uint32(fr)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(fr))) = 2
	fs = cR + 1
	goto aa
dl:
	cT = fq
	goto dm
dn:
	jm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cT
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = jm
	m.G0 = L + 16
	goto Z
aA:
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto n
	}
	Fn2144(m, bg)
	a = m.M
	goto n
bp:
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fR
	if fR != 0 {
		goto p
	}
	Fn2144(m, bh)
	a = m.M
	goto p
dv:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	goto d
ab:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	Fn8633(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn8633(m, 4, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = fY + 1
	if fY < 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c2
	goto d
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fX + 1
	if 0 <= fX {
		goto dv
	}
	goto ab
bh:
	fV = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if jJ != fV {
		goto dy
	}
	cZ = fW
	c0 = fV
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
bg:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	lk = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = lk
	goto d
bf:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj != 0 {
		goto dz
	}
	cX = 4
ad:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k7
	goto d
bd:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(jG)
	goto d
bb:
	fU = fT ^ -2147483648
	goto bc
dz:
	jI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = bj << 2
	bl = Fn12722(m, bk)
	a = m.M
	if bl == 0 {
		goto dx
	}
	if bk == 0 {
		cX = bl
		goto ad
	}
	base.MemoryCopy(m, bl, jI, bk)
	cX = bl
	goto ad
dy:
	if O == 0 {
		cZ = 1
		c0 = 0
		goto ac
	}
	cY = Fn12722(m, O)
	a = m.M
	if cY == 0 {
		goto dw
	}
	if O == 0 {
		goto dA
	}
	base.MemoryCopy(m, cY, fW, O)
dA:
	cZ = cY
	c0 = O
	goto ac
B:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = jR + c3*72
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(x))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = k9
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = fL
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 23622320153
	f1 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f1
	if f1 == 0 {
		goto aF
	}
	goto x
bk:
	c4 = f0
	goto bl
bm:
	jQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = c4
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = jQ
	m.G0 = P + 16
	goto B
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f4 {
		goto o
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f5
	if f5 != 0 {
		goto o
	}
	Fn2144(m, bo)
	a = m.M
	goto o
aL:
	Fn8840(m, r, r+4, 19579554, 223, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dc
	if dd == c7+f9 {
		gc = dc
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = jY
	Fn8859(m, r+8)
	a = m.M
	Fn8594(m, 19579444, 221, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	jX = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = jX
	ga = 4
	dc = bt + 1
	dd = db + ga
	gb = c9 + -4
	if gb != 0 {
		c9 = gb
		da = da + ga
		bt = dc
		db = dd
		goto aI
	}
	goto dB
aS:
	Fn9645(m, R)
	a = m.M
	goto g
aT:
	gi = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gi {
		goto g
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gj
	if gj != 0 {
		goto g
	}
	Fn2144(m, bu)
	a = m.M
	goto g
a4:
	Fn9645(m, S)
	a = m.M
	goto h
a5:
	gq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gq {
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gr
	if gr != 0 {
		goto h
	}
	Fn2144(m, bv)
	a = m.M
	goto h
}
func Fn10672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gh, b, gi, gj, cJ, gk, gl, gm, x, gn, gp, aF, gq, k, cK, a7 int32
	var b1, gr, cL, gs, C, gt, cM, gu, gv, j, cN, cO, gw, cP, gx, cQ int32
	var gy, cR, gz, cS, gA, gB, cT, gC, cU, gD, gE, gF, gG, cV, a8, gH int32
	var gI, gJ, gK, V, cW, cX, gL, gM, gN, gO, a9, cY, gP, cZ, g, gQ int32
	var W, ba, c0, gR, gS, E, b2, gT, gU, c1, gV, gW, gX, c2, gY, gZ int32
	var g0, g1, aG, l, c3, g2, y, g3, z, g4, c4, g5, g6, g7, c5, c6 int32
	var g8, g9, b3, ha, b4, c7, aH, c8, c9, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, da, hk, D, db, b5, hl, dc, b6, b7, hm, bb, hn, dd, ho int32
	var aI, de, df, aJ, bc, dg, dh, di, b8, dj, hp, hq, dk, dl, hr, aK int32
	var hs, ht, hu, hv, hw, F, bd, dm, dn, do, dp, b9, dq, ca, dr, be int32
	var cb, ds, dt, cc, hx, hy, hz, G, hA, hB, hC, hD, du, hE, X, dv int32
	var hF, dw, dx, dy, dz, dA, hG, hH, Y, O, hI, f, H, bf, cd, bg int32
	var hJ, Z, ce, dB, hK, aL, hL, dC, dD, hM, aa, cf, dE, hN, hO, hP int32
	var dF, dG, hQ, hR, I, J, K, hS, hT, bh, t, hU, aM, dH, dI, hV int32
	var cg, dJ, hW, hX, hY, ch, ci, cj, ab, dK, n, ck, dL, dM, hZ, h0 int32
	var h1, dN, aN, h2, ac, dO, h3, dP, dQ, dR, h4, dS, h5, h6, h7, h8 int32
	var h9, u, ia, ib, dT, bi, ic, id, ie, ig, ad, dU, dV, ih, ii, ij int32
	var ik, bj, dW, il, dX, h, im, ae, bk, dY, bl, in, af, dZ, io, ag int32
	var aO, ah, bm, ip, iq, ir, d0, d1, is, bn, d2, d3, it, iu, d4, d5 int32
	var bo, iv, d6, cl, iw, L, cm, ix, iy, d7, iz, iA, iB, d8, iC, iD int32
	var iE, iF, aP, d9, ea, iG, cn, bp, iH, iI, iJ, eb, iK, iL, iM, bq int32
	var v, iN, aQ, ec, ed, iO, co, ee, iP, iQ, iR, iS, P, cp, iT, ai int32
	var aj, iU, iV, iW, iX, aR, ef, br, iY, iZ, i0, eg, eh, bs, ei, ej int32
	var i1, ek, i2, el, cq, em, i3, en, i4, eo, i5, aS, o, bt, cr, ep int32
	var i6, A, bu, aT, i7, i8, eq, bv, i9, ja, jb, jc, ak, er, es, jd int32
	var je, jf, jg, bw, et, jh, eu, i, ji, al, bx, ev, by, am, jj, an int32
	var ew, bz, jk, jl, jm, bA, ex, ey, ez, eA, jn, jo, jp, eB, jq, N int32
	var cs, jr, js, eC, jt, ju, jv, eD, jw, jx, jy, jz, aU, ao, jA, Q int32
	var eE, eF, jB, jC, jD, bB, w, jE, aV, eG, eH, jF, ct, eI, jG, jH int32
	var jI, jJ, R, cu, jK, ap, aq, jL, jM, jN, jO, aW, eJ, bC, jP, jQ int32
	var jR, eK, eL, bD, eM, eN, jS, eO, jT, eP, cv, eQ, jU, eR, jV, jW int32
	var aX, p, bE, cw, eS, jX, B, bF, aY, jY, cx, bG, jZ, j0, j1, ar int32
	var bH, eT, as, j2, at, eU, bI, j3, j4, j5, bJ, eV, eW, eX, eY, j6 int32
	var j7, j8, eZ, e0, j9, c, e1, e2, e3, ka, kb, kc, kd, S, cy, ke int32
	var au, av, kf, kg, kh, ki, aZ, e4, bK, kj, kk, kl, e5, e6, bL, e7 int32
	var e8, km, e9, kn, fa, cz, fb, ko, fc, kp, kq, a0, q, bM, cA, fd int32
	var bN, a1, kr, cB, bO, ks, kt, ku, aw, bP, fe, ax, kv, ay, ff, bQ int32
	var kw, kx, ky, bR, fg, fh, fi, fj, kz, kA, kB, fk, fl, kC, d, fm int32
	var fn, fo, kD, kE, kF, kG, T, cC, kH, az, aA, kI, kJ, kK, kL, a2 int32
	var fp, bS, kM, kN, kO, fq, fr, bT, fs, ft, kP, fu, kQ, fv, cD, fw int32
	var kR, fx, kS, kT, a3, r, bU, cE, fy, bV, aB, kU, aC, a4, bW, kV int32
	var kW, kX, kY, bX, fz, fA, kZ, k0, k1, fB, fC, k2, e, fD, fE, fF int32
	var k3, k4, k5, k6, U, cF, k7, aD, aE, k8, k9, la, lb, a5, fG, bY int32
	var lc, ld, le, fH, fI, bZ, fJ, fK, lf, fL, lg, fM, cG, fN, lh, fO int32
	var li, lj, a6, s, b0, cH, fP, fQ, fR int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, cI, fS, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, mv, mw, fT, fU, fV, fW, mx, my, mz, mA int64
	var mB, mC, mD, mE, mF, mG, mH, fX, mI, mJ, mK, mL, mM, mN, mO, mP int64
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int64
	var m6, m7, m8, m9, na, fY, fZ, f0, f1, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, nk, nl, f2, f3, nm, nn, no, np, nq, nr, ns, nt, nu, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL int64
	var nM, nN, nO, nP, f4, f5, f6, f7, nQ, nR, nS, nT, nU, nV, nW, nX int64
	var nY, nZ, n0, f8, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, ou, f9, ga, gb, gc, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, oY, oZ, o0, gd, ge, gf, gg, o1, o2, o3, o4, o5, o6 int64
	var o7, o8, o9, pa, pb int64
	_, _, _, _, _, _, _ = hW, hX, h9, iP, iQ, jG, jH
	gh = m.G0
	b = gh - 448
	m.G0 = b
	if -1 < l3 {
		goto aw
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, gj, 16907809)
	a = m.M
	x = gi
i:
	if x == 0 {
		goto ax
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+87)))
	if gp&16 != 0 {
		goto ay
	}
	aF = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < aF {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aF + 1
	if aF == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aF
	if aF != 0 {
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
e:
	cL = 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19582843
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19582834
	gs = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b + cL
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if gs != 2 {
		goto az
	}
	cT = 20539236
aA:
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = Fn862(m, gC, x)
	a = m.M
	if cU == 0 {
		goto aB
	}
	ab = 0
	dK = 0
	n = cU
	ck = -1
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto K
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto K
	}
	Fn2144(m, x)
	a = m.M
K:
	if ck == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dK
	lS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lU
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	hZ = int32(uint32(ab) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(hZ)
	h0 = int32(uint32(ab) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(h0)
f:
	m.G0 = b + 448
	return
j:
	ab = ch
	dK = ci
	n = 1
	ck = cj
	goto aC
aE:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if l2 != 0 {
		cJ = 0
		gk = Fn3050(m, l2, l3, 1, cJ, cJ)
		a = m.M
		x = gk
		goto i
	}
	if l3 == 0 {
		x = 20275416
		goto i
	}
	gl = 0
	gm = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, gm, 16907861)
	a = m.M
	x = gl
	goto i
ay:
	gq = Fn10183(m, x)
	a = m.M
	if gq == 0 {
		goto e
	}
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto aF
	}
	cK = 1
	if l3 == 0 {
		b1 = cK
		goto L
	}
	a7 = Fn12723(m, l3)
	a = m.M
	if a7 == 0 {
		goto aE
	}
	if l3 == 0 {
		b1 = a7
		goto L
	}
	base.MemoryCopy(m, a7, l2, l3)
	b1 = a7
L:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	gr = 0
	lk = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = lk
	ll = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ll
	lm = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = lm
	ln = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ln
	lo = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = lo
	ch = k
	ci = cK
	cj = gr
	goto j
aB:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = gG + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = gF
	if a8 == 0 {
		goto aG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gI = *(*int32)(unsafe.Add(a, _consts[78]))
	if gI == 2 {
		goto aH
	}
	gJ = 0
	gK = m.G0
	V = gK - 16
	m.G0 = V
	cW = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gJ
	cX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b + 447
	gL = *(*int32)(unsafe.Add(a, _consts[78]))
	if gL != 2 {
		goto aI
	}
	Fn4273(m, cX)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cW
	gN = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gN == gM {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	m.G0 = V + 16
aH:
	gO = *(*int32)(unsafe.Add(a, _consts[81]))
	if gH == gO {
		goto aJ
	}
	a9 = b + 408
	cY = 0
	gP = m.G0
	cZ = 48
	g = gP - cZ
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cY)
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(gQ)
	Fn11411(m, g+36, g+47)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(a9))) = lB
	m.G0 = g + cZ
	lC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lF
aK:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	gR = 0
	gS = m.G0
	E = gS - 16
	m.G0 = E
	b2 = *(*int32)(unsafe.Add(a, _consts[79]))
	if gR < b2 {
		goto aL
	}
	if b2 == -1 {
		goto aM
	}
	gT = Fn4712(m)
	a = m.M
	gU = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if gT == gU {
		goto aN
	}
	if c1&255 == 3 {
		goto aO
	}
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(gV)
	Fn11401(m, E+14)
	a = m.M
aO:
	gW = Fn4710(m)
	a = m.M
	if gW != 0 {
		goto aP
	}
aQ:
	g1 = Fn11403(m)
	a = m.M
	aG = g1
k:
	m.G0 = E + 16
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
aR:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if g2 == 3 {
		goto aS
	}
	y = b + 368
	g3 = m.G0
	z = g3 - 16
	m.G0 = z
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(c4)
	if g4 != c4 {
		goto N
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = g5
	g7 = Fn4272(m)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(c5)
	if c5 == c6 {
		goto aT
	}
	Fn4273(m, g7)
	a = m.M
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = g6
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if g9 == g8 {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	cI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if cI == 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = cI
	b3 = *(*int32)(unsafe.Add(a, _consts[153]))
	if 2 < uint32(b3) {
		goto aV
	}
	ha = Fn11390(m, b3)
	a = m.M
	aH = ha
aW:
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = c8 + -1
	fS = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if c8 != 1 {
		goto aX
	}
	Fn11391(m, aH)
	a = m.M
aX:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fS
	if cI == fS {
		goto aY
	}
aU:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(c9)
	hb = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = c9
	hc = Fn4272(m)
	a = m.M
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if hd == 3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	Fn11404(m, b+396, z+8)
	a = m.M
aZ:
	Fn4273(m, hc)
	a = m.M
	he = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = hb
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if hf == he {
		goto a0
	}
	Fn8563(m)
	a = m.M
a0:
	hg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if hg != 1 {
		goto O
	}
	hh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if hh != 0 {
		goto O
	}
	m.G0 = z + 16
	da = b + 392
a1:
	hk = *(*int32)(unsafe.Add(a, uint32(da)))
	D = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = db + 1
a2:
	b5 = 0
	if D == b5 {
		F = b5
		goto b
	}
	if l == 0 {
		F = b5
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(hl+84)))
	if dc&67108864 == 0 {
		goto a3
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	hm = Fn3721(m, b7, 2)
	a = m.M
	if hm == b6 {
		goto a4
	}
	bb = b7 + 88
	hn = *(*int32)(unsafe.Add(a, uint32(bb)))
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = dd
	ho = *(*int32)(unsafe.Add(a, _consts[71]))
	aI = Fn3052(m, 16924155)
	a = m.M
	if aI == dd {
		goto l
	}
	Fn4107(m, b7, ho, aI)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = df
	if df != 0 {
		goto l
	}
	Fn2144(m, aI)
	a = m.M
l:
	aJ = 0
	Fn4119(m, 16924106, aJ)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = hn
	if bc == aJ {
		F = aJ
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dg {
		F = aJ
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh
	if dh != 0 {
		F = aJ
		goto b
	}
	Fn2144(m, bc)
	a = m.M
	bd = 0
m:
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		goto P
	}
	Fn2144(m, D)
	a = m.M
P:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto Q
	}
	Fn2144(m, l)
	a = m.M
Q:
	if bd != 0 {
		Y = 19581528
		goto a5
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[20]))
	dq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dq {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dq + 1
a6:
	ca = *(*int32)(unsafe.Add(a, _consts[154]))
	dr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dr + 1
a7:
	be = b + 368
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ds {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ds + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b9
	dt = b + 400
	cc = b + 328
	hx = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(cc)))
	G = Fn2567(m, 3)
	a = m.M
	if G == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = hx
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = hy
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(be)+28)))
	if hA == 3 {
		goto ba
	}
	hB = Fn8991(m, be)
	a = m.M
	du = hB
bb:
	hE = *(*int32)(unsafe.Add(a, uint32(du)))
	X = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dv {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dv + 1
bc:
	hF = Fn4118(m, X, G)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		goto R
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dx
	if dx != 0 {
		goto R
	}
	Fn2144(m, X)
	a = m.M
R:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(dt)+1)) = uint8(base.B2i32(hF != dy))
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto S
	}
	Fn2144(m, G)
	a = m.M
S:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if hG != 0 {
		goto bd
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	if hH == 0 {
		goto c
	}
	Y = 19578944
a5:
	O = *(*int32)(unsafe.Add(a, uint32(b)+364))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto be
	}
	H = 1
	if O == 0 {
		cd = H
		goto T
	}
	bf = Fn12723(m, O)
	a = m.M
	if bf == 0 {
		goto bf
	}
	if O == 0 {
		cd = bf
		goto T
	}
	base.MemoryCopy(m, bf, hI, O)
	cd = bf
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	lK = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = lO
	bg = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if hJ == bg {
		I = f
		J = H
		K = bg
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if ce == 0 {
		goto bg
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dB == 0 {
		goto bh
	}
	m.T0[dB].(func(*base.Module, int32))(m, ce)
	a = m.M
bh:
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if hK == 0 {
		I = f
		J = H
		K = bg
		goto d
	}
	Fn12726(m, ce)
	a = m.M
	I = f
	J = H
	K = bg
d:
	if aG == 2 {
		goto bi
	}
	hS = 0
	hT = m.G0
	bh = hT - 16
	m.G0 = bh
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	if t == hS {
		goto bj
	}
	hU = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != hU {
		goto bk
	}
	aM = t + 100
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dI
	if dI != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH
	Fn4760(m, t)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = hV + -1
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = cg
	*(*int32)(unsafe.Add(a, _consts[84])) = cg
	Fn4763(m, t, 1, cg)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if t != dJ+114856 {
		goto bm
	}
	base.MemoryCopy(m, t, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(dJ+3700))) = t
n:
	m.G0 = bh + 16
bi:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = hY + -1
	ch = I
	ci = J
	cj = K
	goto j
bn:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lx
	gD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ch = gE
	ci = gD
	cj = 1
	goto j
az:
	C = b + 400
	gt = 20539232
	cM = b + 360
	gu = 0
	gv = m.G0
	j = gv - 64
	m.G0 = j
	cN = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gu
	cO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cN
	lp = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(j))) = lp
	gw = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gw
	cP = 20539236
	gx = *(*int32)(unsafe.Add(a, _consts[146]))
	if gx != 2 {
		goto bo
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cP
	Fn4273(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = cN
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gy == cQ {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = j + 64
	gA = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if gA != 0 {
		goto bn
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cT = gB
	goto aA
bo:
	Fn9145(m, j+24, gt, j)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if lq == 1 {
		lr = *(*int64)(unsafe.Add(a, uint32(j)+56))
		*(*int64)(unsafe.Add(a, uint32(C)+32)) = lr
		ls = *(*int64)(unsafe.Add(a, uint32(j)+48))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = ls
		lt = *(*int64)(unsafe.Add(a, uint32(j)+40))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = lt
		lu = *(*int64)(unsafe.Add(a, uint32(j)+32))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = lu
		*(*int32)(unsafe.Add(a, uint32(C))) = 1
		goto o
	}
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	gz = *(*int32)(unsafe.Add(a, _consts[156]))
	if gz != 0 {
		goto bp
	}
	cS = cR
bq:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cS
	goto o
bp:
	cS = cP
	goto bq
c:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lR
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	I = hR
	J = hQ
	K = 1
	goto d
bf:
	Fn8571(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn8570(m, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	W = b + 328
	ba = Fn12722(m, 8)
	a = m.M
	if ba != 0 {
		goto br
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn11406(m, V+4)
	a = m.M
	goto M
br:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ba))) = 19765396
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c0)
	goto aK
aP:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if c1&255 == 3 {
		goto aQ
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(gZ)
	Fn11402(m, E+15)
	a = m.M
	g0 = Fn11403(m)
	a = m.M
	aG = g0
	goto k
aM:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, E, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = b2 + 1
	c2 = 2
	gY = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gY == gX {
		aG = c2
		goto k
	}
	Fn8563(m)
	a = m.M
	aG = c2
	goto k
aS:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if hi != 1 {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if hj != 0 {
		goto U
	}
	da = b + 392
	goto a1
O:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn11405(m, z, z+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10203(m, z+8, 17063712, 20103702, 20103736)
	a = m.M
	goto V
aV:
	b4 = b3 + -8
	c7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = c7 + 1
	if c7 <= -1 {
		goto V
	}
	aH = b4
	goto aW
b:
	bd = F
	goto m
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(D+4)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if hr&64 != 0 {
		goto bs
	}
	aK = D
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+84)))
	if -1 < ht {
		goto g
	}
	if -1 < dc {
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	if hu&1073741824 == 0 {
		goto g
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if hv&64 == 0 {
		goto g
	}
	hw = Fn2627(m, aK, l)
	a = m.M
	bd = hw
	goto m
a4:
	di = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if di < 1 {
		F = b6
		goto b
	}
	b8 = l + 16
	dj = di
bu:
	hp = *(*int32)(unsafe.Add(a, uint32(b8)))
	hq = Fn4118(m, D, hp)
	a = m.M
	if hq != 0 {
		goto bv
	}
	dk = dj + -1
	if dk == 0 {
		F = b6
		goto b
	}
	b8 = b8 + 4
	dj = dk
	goto bu
bv:
	bd = 1
	goto m
g:
	F = base.B2i32(aK == l)
	goto b
bs:
	aK = dl
	goto bt
bd:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hM == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if cf == 0 {
		goto bw
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dE == 0 {
		goto bx
	}
	m.T0[dE].(func(*base.Module, int32))(m, cf)
	a = m.M
bx:
	hN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if hN == 0 {
		goto c
	}
	Fn12726(m, cf)
	a = m.M
	goto c
W:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	hC = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if hC != 1 {
		goto W
	}
	hD = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if hD != 0 {
		goto W
	}
	du = b + 392
	goto bb
bg:
	aL = 0
	hL = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(aL < hL) {
		Fn8601(m, Z)
		a = m.M
		I = f
		J = H
		K = aL
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dC {
		I = f
		J = H
		K = aL
		goto d
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD
	if dD != 0 {
		I = f
		J = H
		K = aL
		goto d
	}
	Fn2144(m, Z)
	a = m.M
	I = f
	J = H
	K = aL
	goto d
bw:
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[79]))
	if !(hO < hP) {
		Fn8601(m, aa)
		a = m.M
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dF {
		goto c
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	if dG != 0 {
		goto c
	}
	Fn2144(m, aa)
	a = m.M
	goto c
bk:
	*(*int32)(unsafe.Add(a, uint32(bh))) = t
	Fn4738(m, 16915629, 16901368, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if aG != 1 {
		goto n
	}
	hW = Fn4272(m)
	a = m.M
	goto n
bm:
	Fn2361(m, t)
	a = m.M
	goto n
aD:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch h1 {
	default:
	case 1:
		goto by
	case 2:
		dN = ab
		goto X
	}
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN == 0 {
		goto h
	}
	h2 = m.G0
	ac = h2 - 16
	m.G0 = ac
	dO = Fn524(m, n, aN, 12)
	a = m.M
	if dO != 20199428 {
		u = dO
		goto bz
	}
	h3 = 0
	dP = *(*int32)(unsafe.Add(a, _consts[157]))
	if 1073741823 < dP {
		goto Z
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, _consts[157])) = dQ
	if dQ != 0 {
		goto Z
	}
	Fn2144(m, 20199428)
	a = m.M
Z:
	dR = 4
	h4 = *(*int32)(unsafe.Add(a, uint32(aN+dR)))
	dS = 12
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+dS)))
	h6 = *(*int32)(unsafe.Add(a, uint32(n+dR)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+dS)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = h5
	h8 = *(*int32)(unsafe.Add(a, _consts[23]))
	h9 = Fn4103(m, h8, 17045799, ac)
	a = m.M
	u = h3
bz:
	m.G0 = ac + 16
	if u != 0 {
		goto bA
	}
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = ib + 88
	bi = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ia
	if bi == 0 {
		goto bB
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	id = *(*int32)(unsafe.Add(a, _consts[78]))
	if id == 2 {
		goto bC
	}
	ie = 0
	ig = m.G0
	ad = ig - 16
	m.G0 = ad
	dU = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ie
	dV = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b + 447
	ih = *(*int32)(unsafe.Add(a, _consts[78]))
	if ih != 2 {
		goto bD
	}
	Fn4273(m, dV)
	a = m.M
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = dU
	ij = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ij == ii {
		goto aa
	}
	Fn8563(m)
	a = m.M
aa:
	m.G0 = ad + 16
bC:
	ik = *(*int32)(unsafe.Add(a, _consts[81]))
	if ic == ik {
		goto bE
	}
	bj = b + 232
	dW = 0
	il = m.G0
	dX = 48
	h = il - dX
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(dW)
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(im)
	Fn11411(m, h+36, h+47)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bj))) = lY
	m.G0 = h + dX
bF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bl = b + 232
	lZ = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(bl)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mb
	in = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = in
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fQ {
		goto f
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fR
	if fR != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
	goto f
X:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(dN)
	goto Y
by:
	if ab&255 != 0 {
		goto Y
	}
	dN = 0
	goto X
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bu == 0 {
		goto ab
	}
	aT = Fn2159(m, n, bu, 1)
	a = m.M
	if aT != 0 {
		goto bG
	}
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = i8 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = i7
	if bv == 0 {
		goto bH
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ja = *(*int32)(unsafe.Add(a, _consts[78]))
	if ja == 2 {
		goto bI
	}
	jb = 0
	jc = m.G0
	ak = jc - 16
	m.G0 = ak
	er = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = jb
	es = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b + 447
	jd = *(*int32)(unsafe.Add(a, _consts[78]))
	if jd != 2 {
		goto bJ
	}
	Fn4273(m, es)
	a = m.M
	je = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = er
	jf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if jf == je {
		goto ac
	}
	Fn8563(m)
	a = m.M
ac:
	m.G0 = ak + 16
bI:
	jg = *(*int32)(unsafe.Add(a, _consts[81]))
	if i9 == jg {
		goto bK
	}
	bw = b + 272
	et = 0
	jh = m.G0
	eu = 48
	i = jh - eu
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(et)
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(ji)
	Fn11411(m, i+36, i+47)
	a = m.M
	mI = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(bw))) = mL
	m.G0 = i + eu
bL:
	by = b + 272
	mM = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mP
bM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = m1
	jo = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jo
	goto a
bN:
	i6 = m.G0
	A = i6 - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(A))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 447
	fX = 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(fX)%64) | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(fX)%64) | base.I64_extend_i32_u(A)
	Fn8594(m, 16780435, A+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8570(m, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	af = b + 24
	dZ = 0
	io = m.G0
	ag = io - 48
	m.G0 = ag
	aO = Fn1648(m, dZ)
	a = m.M
	if aO == dZ {
		goto bO
	}
	ah = Fn2159(m, u, aO, 2)
	a = m.M
	if ah != 0 {
		goto ad
	}
	bm = Fn4125(m)
	a = m.M
	if bm == 0 {
		goto bP
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	iq = *(*int32)(unsafe.Add(a, _consts[78]))
	if iq == 2 {
		goto bQ
	}
	Fn8564(m, ag+47)
	a = m.M
bQ:
	ir = *(*int32)(unsafe.Add(a, _consts[81]))
	if ip == ir {
		goto bR
	}
	Fn8565(m, ag+8, bm)
	a = m.M
ad:
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		goto ae
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		goto ae
	}
	Fn2144(m, aO)
	a = m.M
ae:
	if ah != 0 {
		goto bS
	}
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(is)
	bn = ag + 8
	mc = *(*int64)(unsafe.Add(a, uint32(bn)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = md
	me = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = mf
p:
	m.G0 = ag + 48
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if it != 1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mn
	iu = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = iu
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
bB:
	ae = b + 232
	bk = Fn12722(m, 8)
	a = m.M
	if bk != 0 {
		goto bU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn11406(m, ad+4)
	a = m.M
	goto aa
bU:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bk))) = 19765396
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+28)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(dY)
	goto bF
bR:
	Fn8570(m, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8566(m, ag+8)
	a = m.M
	goto ad
bO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8981(m, af, ah)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3
	if d3 != 0 {
		goto p
	}
	Fn2144(m, ah)
	a = m.M
	goto p
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if iv != 0 {
		goto bV
	}
	if 1073741823 < bo {
		goto af
	}
	d6 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d6
	if d6 != 0 {
		goto af
	}
	Fn2144(m, u)
	a = m.M
af:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	iw = m.G0
	L = iw - 16
	m.G0 = L
	cm = *(*int32)(unsafe.Add(a, _consts[79]))
	if cl < cm {
		goto bW
	}
	if cm == -1 {
		goto bX
	}
	ix = Fn4712(m)
	a = m.M
	iy = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if ix == iy {
		goto bY
	}
	if d7&255 == 3 {
		goto bZ
	}
	iz = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+14)) = uint8(iz)
	Fn11401(m, L+14)
	a = m.M
bZ:
	iA = Fn4710(m)
	a = m.M
	if iA != 0 {
		goto b0
	}
b1:
	iF = Fn11403(m)
	a = m.M
	aP = iF
q:
	m.G0 = L + 16
	d9 = Fn2152(m, aN)
	a = m.M
	if d9 != 0 {
		goto b2
	}
	ea = b + 408
	iG = m.G0
	cn = iG - 16
	m.G0 = cn
	bp = Fn4125(m)
	a = m.M
	if bp == 0 {
		goto b3
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	iI = *(*int32)(unsafe.Add(a, _consts[78]))
	if iI == 2 {
		goto b4
	}
	Fn8564(m, cn+15)
	a = m.M
b4:
	iJ = *(*int32)(unsafe.Add(a, _consts[81]))
	if iH == iJ {
		goto b5
	}
	Fn8565(m, ea, bp)
	a = m.M
b6:
	m.G0 = cn + 16
	mo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mr
	eb = 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eb
	iK = Fn8801(m, aN, b+360, b+8, 19618064)
	a = m.M
	if aP == 2 {
		goto b8
	}
	iL = 0
	iM = m.G0
	bq = iM - 16
	m.G0 = bq
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	if v == iL {
		goto b9
	}
	iN = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != iN {
		goto ca
	}
	aQ = v + 100
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	Fn4760(m, v)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iO + -1
	co = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = co
	*(*int32)(unsafe.Add(a, _consts[84])) = co
	Fn4763(m, v, 1, co)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if v != ee+114856 {
		goto cc
	}
	base.MemoryCopy(m, v, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(ee+3700))) = v
r:
	m.G0 = bq + 16
b8:
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = iR + -1
	if iK != 0 {
		goto bN
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iS
	ms = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 19581032
	P = b + 400
	cp = b + 360
	iT = m.G0
	ai = iT - 48
	m.G0 = ai
	aj = Fn1776(m)
	a = m.M
	if aj == 0 {
		goto cd
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(cp)))
	iX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	aR = Fn3049(m, iW, iX)
	a = m.M
	if aR == 0 {
		goto ce
	}
	ef = Fn1807(m, aj, aR, iV)
	a = m.M
	if -1 < ef {
		goto s
	}
	br = Fn4125(m)
	a = m.M
	if br == 0 {
		goto cf
	}
	iY = *(*int32)(unsafe.Add(a, uint32(br)+4))
	iZ = *(*int32)(unsafe.Add(a, _consts[78]))
	if iZ == 2 {
		goto cg
	}
	Fn8564(m, ai+47)
	a = m.M
cg:
	i0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if iY != i0 {
		goto ch
	}
	Fn8570(m, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i5
	mB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483625
	aS = b + 360
	o = Fn12722(m, 72)
	a = m.M
	if o == 0 {
		goto cj
	}
	if l3 == 0 {
		cr = 1
		goto ag
	}
	bt = Fn12722(m, l3)
	a = m.M
	if bt == 0 {
		goto ck
	}
	if l3 == 0 {
		cr = bt
		goto ag
	}
	base.MemoryCopy(m, bt, l2, l3)
	cr = bt
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(o))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ep
	mD = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = mH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bV:
	if 1073741823 < bo {
		goto h
	}
	eo = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
	goto h
b0:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if d7&255 == 3 {
		goto b1
	}
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(iD)
	Fn11402(m, L+15)
	a = m.M
	iE = Fn11403(m)
	a = m.M
	aP = iE
	goto q
bX:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, L, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	iB = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cm + 1
	d8 = 2
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if iC == iB {
		aP = d8
		goto q
	}
	Fn8563(m)
	a = m.M
	aP = d8
	goto q
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d9
	eb = cl
	goto b7
b5:
	Fn8570(m, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8566(m, ea)
	a = m.M
	goto b6
ca:
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	Fn4738(m, 16915629, 16901368, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if aP != 1 {
		goto r
	}
	iP = Fn4272(m)
	a = m.M
	goto r
cc:
	Fn2361(m, v)
	a = m.M
	goto r
cl:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if i1 == 0 {
		goto ci
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fW
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = fW
	mx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = fV
	my = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fU
	mz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = fT
	mA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = mA
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i2
	el = b + 328
	cq = *(*int32)(unsafe.Add(a, uint32(el)))
	if cq < 0 {
		goto cm
	}
	em = ek
cn:
	switch em {
	case 0, 2:
		goto t
	case 1:
		goto co
	default:
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if i3 == 0 {
		goto t
	}
	en = b + 336
cp:
	i4 = *(*int32)(unsafe.Add(a, uint32(en)))
	Fn12725(m, i4)
	a = m.M
t:
	goto a
ce:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eg {
		goto ah
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eh
	if eh != 0 {
		goto ah
	}
	Fn2144(m, aR)
	a = m.M
ah:
	if -1 < ef {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	bs = ai + 8
	mt = *(*int64)(unsafe.Add(a, uint32(bs)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = mw
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto u
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto u
	}
	Fn2144(m, aj)
	a = m.M
u:
	m.G0 = ai + 48
	goto cl
ch:
	Fn8565(m, ai+8, br)
	a = m.M
	goto s
cf:
	Fn8566(m, ai+8)
	a = m.M
	goto s
cq:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aj
	goto u
co:
	if cq == 0 {
		goto t
	}
	en = b + 332
	goto cp
cm:
	em = cq ^ -2147483648
	goto cn
ck:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF == 0 {
		goto ai
	}
	aY = Fn2159(m, n, bF, 0)
	a = m.M
	if aY != 0 {
		goto cr
	}
	jY = m.G0
	cx = jY - 16
	m.G0 = cx
	bG = Fn4125(m)
	a = m.M
	if bG == 0 {
		f3 = 0
		goto cs
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	j0 = *(*int32)(unsafe.Add(a, _consts[78]))
	if j0 == 2 {
		goto ct
	}
	Fn8564(m, cx+15)
	a = m.M
ct:
	j1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if jZ == j1 {
		goto cu
	}
	Fn8565(m, b+408, bG)
	a = m.M
	f3 = 1
cs:
	*(*int64)(unsafe.Add(a, uint32(b+400))) = f3
	m.G0 = cx + 16
	nm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if nm != 1 {
		goto cv
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nq
cw:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nu
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nG
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j7
	goto a
cy:
	jX = m.G0
	B = jX - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(B))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 447
	f2 = 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f2)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f2)%64) | base.I64_extend_i32_u(B)
	Fn8594(m, 16780435, B+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn8570(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if jp != 0 {
		goto ab
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4294967296
	jq = m.G0
	N = jq - 16
	m.G0 = N
	cs = *(*int32)(unsafe.Add(a, _consts[79]))
	if eB < cs {
		goto cA
	}
	if cs == -1 {
		goto cB
	}
	jr = Fn4712(m)
	a = m.M
	js = 0
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if jr == js {
		goto cC
	}
	if eC&255 == 3 {
		goto cD
	}
	jt = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+14)) = uint8(jt)
	Fn11401(m, N+14)
	a = m.M
cD:
	ju = Fn4710(m)
	a = m.M
	if ju != 0 {
		goto cE
	}
cF:
	jz = Fn11403(m)
	a = m.M
	aU = jz
v:
	m.G0 = N + 16
	ao = b + 400
	jA = m.G0
	Q = jA - 48
	m.G0 = Q
	eE = Fn2152(m, bu)
	a = m.M
	if eE != 0 {
		goto cG
	}
	Fn8616(m, Q+16)
	a = m.M
	m2 = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = m5
	eF = 1
cH:
	*(*int32)(unsafe.Add(a, uint32(ao))) = eF
	m.G0 = Q + 48
	jB = Fn8801(m, bu, b+400, b+328, 19618064)
	a = m.M
	if aU == 2 {
		goto cI
	}
	jC = 0
	jD = m.G0
	bB = jD - 16
	m.G0 = bB
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	if w == jC {
		goto cJ
	}
	jE = *(*int32)(unsafe.Add(a, _consts[1]))
	if w != jE {
		goto cK
	}
	aV = w + 100
	eG = *(*int32)(unsafe.Add(a, uint32(aV)))
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eH
	if eH != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eG
	Fn4760(m, w)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = jF + -1
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = ct
	*(*int32)(unsafe.Add(a, _consts[84])) = ct
	Fn4763(m, w, 1, ct)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if w != eI+114856 {
		goto cM
	}
	base.MemoryCopy(m, w, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(eI+3700))) = w
w:
	m.G0 = bB + 16
cI:
	jH = 0
	jI = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = jI + -1
	if jB != 0 {
		goto cy
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jJ
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19949790
	R = b + 400
	cu = b + 328
	jK = m.G0
	ap = jK - 48
	m.G0 = ap
	aq = Fn1776(m)
	a = m.M
	if aq == 0 {
		goto cN
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(cu)))
	jO = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aW = Fn3049(m, jN, jO)
	a = m.M
	if aW == 0 {
		goto cO
	}
	eJ = Fn1807(m, aq, aW, jM)
	a = m.M
	if -1 < eJ {
		goto x
	}
	bC = Fn4125(m)
	a = m.M
	if bC == 0 {
		goto cP
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	jQ = *(*int32)(unsafe.Add(a, _consts[78]))
	if jQ == 2 {
		goto cQ
	}
	Fn8564(m, ap+47)
	a = m.M
cQ:
	jR = *(*int32)(unsafe.Add(a, _consts[81]))
	if jP != jR {
		goto cR
	}
	Fn8570(m, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	am = b + 64
	jj = m.G0
	an = jj - 48
	m.G0 = an
	ew = Fn2163(m, aT)
	a = m.M
	if -1 < ew {
		goto cS
	}
	bz = Fn4125(m)
	a = m.M
	if bz == 0 {
		goto cT
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	jl = *(*int32)(unsafe.Add(a, _consts[78]))
	if jl == 2 {
		goto cU
	}
	Fn8564(m, an+47)
	a = m.M
cU:
	jm = *(*int32)(unsafe.Add(a, _consts[81]))
	if jk == jm {
		goto cV
	}
	Fn8565(m, an+8, bz)
	a = m.M
cW:
	bA = an + 8
	mQ = *(*int64)(unsafe.Add(a, uint32(bA)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = mT
	ey = 1
cX:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ey)
	m.G0 = an + 48
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto aj
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eA
	if eA != 0 {
		goto aj
	}
	Fn2144(m, aT)
	a = m.M
aj:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if jn == 0 {
		goto cz
	}
	goto bM
bH:
	al = b + 272
	bx = Fn12722(m, 8)
	a = m.M
	if bx != 0 {
		goto cY
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn11406(m, ak+4)
	a = m.M
	goto ac
cY:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bx))) = 19765396
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+28)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ev)
	goto bL
cV:
	Fn8570(m, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(base.B2i32(ew != ex))
	ey = ex
	goto cX
cT:
	Fn8566(m, an+8)
	a = m.M
	goto cW
cE:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	if eC&255 == 3 {
		goto cF
	}
	jx = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+15)) = uint8(jx)
	Fn11402(m, N+15)
	a = m.M
	jy = Fn11403(m)
	a = m.M
	aU = jy
	goto v
cB:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, N, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = cs + 1
	eD = 2
	jw = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if jw == jv {
		aU = eD
		goto v
	}
	Fn8563(m)
	a = m.M
	aU = eD
	goto v
cG:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = eE
	eF = 0
	goto cH
cK:
	*(*int32)(unsafe.Add(a, uint32(bB))) = w
	Fn4738(m, 16915629, 16901368, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if aU != 1 {
		goto w
	}
	jG = Fn4272(m)
	a = m.M
	goto w
cM:
	Fn2361(m, w)
	a = m.M
	goto w
cZ:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if jS != 1 {
		goto c0
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f1
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = f1
	nb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = f0
	nc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fZ
	nd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = fY
	ne = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ne
	jT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jT
	eP = b + 8
	cv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if cv < 0 {
		goto c1
	}
	eQ = eO
c2:
	switch eQ {
	case 0, 2:
		goto y
	case 1:
		goto c3
	default:
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if jU == 0 {
		goto y
	}
	eR = b + 16
c4:
	jV = *(*int32)(unsafe.Add(a, uint32(eR)))
	Fn12725(m, jV)
	a = m.M
y:
	goto a
cO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eK {
		goto ak
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eL
	if eL != 0 {
		goto ak
	}
	Fn2144(m, aW)
	a = m.M
ak:
	if -1 < eJ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	bD = ap + 8
	m7 = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = na
	eM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eN
	if eN != 0 {
		goto z
	}
	Fn2144(m, aq)
	a = m.M
z:
	m.G0 = ap + 48
	goto cZ
cR:
	Fn8565(m, ap+8, bC)
	a = m.M
	goto x
cP:
	Fn8566(m, ap+8)
	a = m.M
	goto x
c5:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	goto z
c0:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jW
	nf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483626
	aX = b + 360
	p = Fn12722(m, 72)
	a = m.M
	if p == 0 {
		goto c6
	}
	if l3 == 0 {
		cw = 1
		goto al
	}
	bE = Fn12722(m, l3)
	a = m.M
	if bE == 0 {
		goto c7
	}
	if l3 == 0 {
		cw = bE
		goto al
	}
	base.MemoryCopy(m, bE, l2, l3)
	cw = bE
al:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eS
	nh = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(aX)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = nl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c3:
	if cv == 0 {
		goto y
	}
	eR = b + 12
	goto c4
c1:
	eQ = cv ^ -2147483648
	goto c2
c7:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bN == 0 {
		goto am
	}
	a1 = Fn2159(m, n, bN, 5)
	a = m.M
	if a1 != 0 {
		goto c8
	}
	kr = m.G0
	cB = kr - 16
	m.G0 = cB
	bO = Fn4125(m)
	a = m.M
	if bO == 0 {
		f8 = 0
		goto c9
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	kt = *(*int32)(unsafe.Add(a, _consts[78]))
	if kt == 2 {
		goto da
	}
	Fn8564(m, cB+15)
	a = m.M
da:
	ku = *(*int32)(unsafe.Add(a, _consts[81]))
	if ks == ku {
		goto db
	}
	Fn8565(m, b+408, bO)
	a = m.M
	f8 = 1
c9:
	*(*int64)(unsafe.Add(a, uint32(b+400))) = f8
	m.G0 = cB + 16
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if n1 != 1 {
		goto dc
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n5
dd:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n9
de:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oe = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ol
	kA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kA
	goto a
df:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if j8 != 0 {
		goto ai
	}
	eZ = b + 8 | 4
	e0 = 0
	j9 = m.G0
	c = j9 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	e1 = Fn8818(m)
	a = m.M
	e2 = Fn2152(m, bF)
	a = m.M
	if e2 != 0 {
		goto dg
	}
	Fn8616(m, c+72)
	a = m.M
	nH = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nK
	e3 = 1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e3
	ka = Fn8801(m, bF, c+24, c+12, 19618064)
	a = m.M
	if e1 == 2 {
		goto di
	}
	Fn4821(m, e1)
	a = m.M
di:
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = kc + -1
	if ka == kb {
		goto dj
	}
	Fn8600(m, 20089860, 55, c+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	as = b + 104
	j2 = m.G0
	at = j2 - 48
	m.G0 = at
	eU = Fn2163(m, aY)
	a = m.M
	if -1 < eU {
		goto dk
	}
	bI = Fn4125(m)
	a = m.M
	if bI == 0 {
		goto dl
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j4 = *(*int32)(unsafe.Add(a, _consts[78]))
	if j4 == 2 {
		goto dm
	}
	Fn8564(m, at+47)
	a = m.M
dm:
	j5 = *(*int32)(unsafe.Add(a, _consts[81]))
	if j3 == j5 {
		goto dn
	}
	Fn8565(m, at+8, bI)
	a = m.M
do:
	bJ = at + 8
	nv = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = ny
	eW = 1
dp:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(eW)
	m.G0 = at + 48
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto an
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto an
	}
	Fn2144(m, aY)
	a = m.M
an:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if j6 == 0 {
		goto df
	}
	goto cx
cu:
	Fn8570(m, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ar = b + 360
	bH = Fn12722(m, 8)
	a = m.M
	if bH != 0 {
		goto dq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	goto cw
dq:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bH))) = 19765396
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+28)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(eT)
	goto dr
dn:
	Fn8570(m, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(base.B2i32(eU != eV))
	eW = eV
	goto dp
dl:
	Fn8566(m, at+8)
	a = m.M
	goto do
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19938421
	S = b + 400
	cy = b + 328
	ke = m.G0
	au = ke - 48
	m.G0 = au
	av = Fn1776(m)
	a = m.M
	if av == 0 {
		goto dt
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(cy)))
	ki = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aZ = Fn3049(m, kh, ki)
	a = m.M
	if aZ == 0 {
		goto du
	}
	e4 = Fn1807(m, av, aZ, kg)
	a = m.M
	if -1 < e4 {
		goto A
	}
	bK = Fn4125(m)
	a = m.M
	if bK == 0 {
		goto dv
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	kk = *(*int32)(unsafe.Add(a, _consts[78]))
	if kk == 2 {
		goto dw
	}
	Fn8564(m, au+47)
	a = m.M
dw:
	kl = *(*int32)(unsafe.Add(a, _consts[81]))
	if kj != kl {
		goto dx
	}
	Fn8570(m, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e2
	e3 = e0
	goto dh
dj:
	kd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = kd
	nL = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = nL
	m.G0 = c + 112
	goto ds
dy:
	km = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if km != 1 {
		goto dz
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f7
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = f7
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = f6
	nR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = f5
	nS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = f4
	nT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = nT
	kn = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kn
	fa = b + 8
	cz = *(*int32)(unsafe.Add(a, uint32(fa)))
	if cz < 0 {
		goto dA
	}
	fb = e9
dB:
	switch fb {
	case 0, 2:
		goto B
	case 1:
		goto dC
	default:
	}
	ko = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if ko == 0 {
		goto B
	}
	fc = b + 16
dD:
	kp = *(*int32)(unsafe.Add(a, uint32(fc)))
	Fn12725(m, kp)
	a = m.M
B:
	goto a
du:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto ao
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto ao
	}
	Fn2144(m, aZ)
	a = m.M
ao:
	if -1 < e4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	bL = au + 8
	nM = *(*int64)(unsafe.Add(a, uint32(bL)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = nP
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e7 {
		goto C
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if e8 != 0 {
		goto C
	}
	Fn2144(m, av)
	a = m.M
C:
	m.G0 = au + 48
	goto dy
dx:
	Fn8565(m, au+8, bK)
	a = m.M
	goto A
dv:
	Fn8566(m, au+8)
	a = m.M
	goto A
dE:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = av
	goto C
dz:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kq
	nU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483627
	a0 = b + 360
	q = Fn12722(m, 72)
	a = m.M
	if q == 0 {
		goto dF
	}
	if l3 == 0 {
		cA = 1
		goto ap
	}
	bM = Fn12722(m, l3)
	a = m.M
	if bM == 0 {
		goto dG
	}
	if l3 == 0 {
		cA = bM
		goto ap
	}
	base.MemoryCopy(m, bM, l2, l3)
	cA = bM
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fd
	nW = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(a0)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(a0)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = n0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dC:
	if cz == 0 {
		goto B
	}
	fc = b + 12
	goto dD
dA:
	fb = cz ^ -2147483648
	goto dB
dG:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bV == 0 {
		goto aq
	}
	aB = b + 184
	kU = m.G0
	aC = kU - 48
	m.G0 = aC
	a4 = Fn2159(m, n, bV, 4)
	a = m.M
	if a4 != 0 {
		goto dH
	}
	bW = Fn4125(m)
	a = m.M
	if bW == 0 {
		goto dI
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	kW = *(*int32)(unsafe.Add(a, _consts[78]))
	if kW == 2 {
		goto dJ
	}
	Fn8564(m, aC+47)
	a = m.M
dJ:
	kX = *(*int32)(unsafe.Add(a, _consts[81]))
	if kV == kX {
		goto dK
	}
	Fn8565(m, aC+8, bW)
	a = m.M
dL:
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(kY)
	bX = aC + 8
	oG = *(*int64)(unsafe.Add(a, uint32(bX)+24))
	*(*int64)(unsafe.Add(a, uint32(aB)+32)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = oJ
D:
	m.G0 = aC + 48
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if kZ == 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oR
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k0
	goto a
dN:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if kB != 0 {
		goto am
	}
	fk = b + 8 | 4
	fl = 0
	kC = m.G0
	d = kC - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fl
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	fm = Fn8818(m)
	a = m.M
	fn = Fn2152(m, bN)
	a = m.M
	if fn != 0 {
		goto dO
	}
	Fn8616(m, d+72)
	a = m.M
	om = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = om
	on = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = op
	fo = 1
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fo
	kD = Fn8801(m, bN, d+24, d+12, 19618064)
	a = m.M
	if fm == 2 {
		goto dQ
	}
	Fn4821(m, fm)
	a = m.M
dQ:
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = kF + -1
	if kD == kE {
		goto dR
	}
	Fn8600(m, 20089860, 55, d+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	ax = b + 144
	kv = m.G0
	ay = kv - 48
	m.G0 = ay
	ff = Fn2163(m, a1)
	a = m.M
	if -1 < ff {
		goto dS
	}
	bQ = Fn4125(m)
	a = m.M
	if bQ == 0 {
		goto dT
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	kx = *(*int32)(unsafe.Add(a, _consts[78]))
	if kx == 2 {
		goto dU
	}
	Fn8564(m, ay+47)
	a = m.M
dU:
	ky = *(*int32)(unsafe.Add(a, _consts[81]))
	if kw == ky {
		goto dV
	}
	Fn8565(m, ay+8, bQ)
	a = m.M
dW:
	bR = ay + 8
	oa = *(*int64)(unsafe.Add(a, uint32(bR)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = od
	fh = 1
dX:
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(fh)
	m.G0 = ay + 48
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto ar
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto ar
	}
	Fn2144(m, a1)
	a = m.M
ar:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kz == 0 {
		goto dN
	}
	goto de
db:
	Fn8570(m, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	aw = b + 360
	bP = Fn12722(m, 8)
	a = m.M
	if bP != 0 {
		goto dY
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	goto dd
dY:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bP))) = 19765396
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+28)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(fe)
	goto dZ
dV:
	Fn8570(m, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(base.B2i32(ff != fg))
	fh = fg
	goto dX
dT:
	Fn8566(m, ay+8)
	a = m.M
	goto dW
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19581043
	T = b + 400
	cC = b + 328
	kH = m.G0
	az = kH - 48
	m.G0 = az
	aA = Fn1776(m)
	a = m.M
	if aA == 0 {
		goto d1
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(cC)))
	kL = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	a2 = Fn3049(m, kK, kL)
	a = m.M
	if a2 == 0 {
		goto d2
	}
	fp = Fn1807(m, aA, a2, kJ)
	a = m.M
	if -1 < fp {
		goto E
	}
	bS = Fn4125(m)
	a = m.M
	if bS == 0 {
		goto d3
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kN = *(*int32)(unsafe.Add(a, _consts[78]))
	if kN == 2 {
		goto d4
	}
	Fn8564(m, az+47)
	a = m.M
d4:
	kO = *(*int32)(unsafe.Add(a, _consts[81]))
	if kM != kO {
		goto d5
	}
	Fn8570(m, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fn
	fo = fl
	goto dP
dR:
	kG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = kG
	oq = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(fk))) = oq
	m.G0 = d + 112
	goto d0
d6:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if kP != 1 {
		goto d7
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gc
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gc
	ov = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ov
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gb
	ow = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ga
	ox = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = f9
	oy = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oy
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kQ
	fv = b + 8
	cD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if cD < 0 {
		goto d8
	}
	fw = fu
d9:
	switch fw {
	case 0, 2:
		goto F
	case 1:
		goto ea
	default:
	}
	kR = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if kR == 0 {
		goto F
	}
	fx = b + 16
eb:
	kS = *(*int32)(unsafe.Add(a, uint32(fx)))
	Fn12725(m, kS)
	a = m.M
F:
	goto a
d2:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fr
	if fr != 0 {
		goto as
	}
	Fn2144(m, a2)
	a = m.M
as:
	if -1 < fp {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	bT = az + 8
	or = *(*int64)(unsafe.Add(a, uint32(bT)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = or
	os = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = ou
	fs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fs {
		goto G
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ft
	if ft != 0 {
		goto G
	}
	Fn2144(m, aA)
	a = m.M
G:
	m.G0 = az + 48
	goto d6
d5:
	Fn8565(m, az+8, bS)
	a = m.M
	goto E
d3:
	Fn8566(m, az+8)
	a = m.M
	goto E
ec:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aA
	goto G
d7:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kT
	oz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oA
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483628
	a3 = b + 360
	r = Fn12722(m, 72)
	a = m.M
	if r == 0 {
		goto ed
	}
	if l3 == 0 {
		cE = 1
		goto at
	}
	bU = Fn12722(m, l3)
	a = m.M
	if bU == 0 {
		goto ee
	}
	if l3 == 0 {
		cE = bU
		goto at
	}
	base.MemoryCopy(m, bU, l2, l3)
	cE = bU
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = -1
	fy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fy
	oB = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(a3)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = oF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ea:
	if cD == 0 {
		goto F
	}
	fx = b + 12
	goto eb
d8:
	fw = cD ^ -2147483648
	goto d9
ee:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto f
dK:
	Fn8570(m, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn8981(m, aB, a4)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fz {
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fA
	if fA != 0 {
		goto D
	}
	Fn2144(m, a4)
	a = m.M
	goto D
dI:
	Fn8566(m, aC+8)
	a = m.M
	goto dL
dM:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if k1 != 0 {
		goto aq
	}
	fB = b + 8 | 4
	fC = 0
	k2 = m.G0
	e = k2 - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fC
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	fD = Fn8818(m)
	a = m.M
	fE = Fn2152(m, bV)
	a = m.M
	if fE != 0 {
		goto ef
	}
	Fn8616(m, e+72)
	a = m.M
	oS = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = oV
	fF = 1
eg:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fF
	k3 = Fn8801(m, bV, e+24, e+12, 19618064)
	a = m.M
	if fD == 2 {
		goto eh
	}
	Fn4821(m, fD)
	a = m.M
eh:
	k4 = 0
	k5 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = k5 + -1
	if k3 == k4 {
		goto ei
	}
	Fn8600(m, 20089860, 55, e+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 19581045
	U = b + 400
	cF = b + 328
	k7 = m.G0
	aD = k7 - 48
	m.G0 = aD
	aE = Fn1776(m)
	a = m.M
	if aE == 0 {
		goto ek
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(cF)))
	lb = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	a5 = Fn3049(m, la, lb)
	a = m.M
	if a5 == 0 {
		goto el
	}
	fG = Fn1807(m, aE, a5, k9)
	a = m.M
	if -1 < fG {
		goto H
	}
	bY = Fn4125(m)
	a = m.M
	if bY == 0 {
		goto em
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ld = *(*int32)(unsafe.Add(a, _consts[78]))
	if ld == 2 {
		goto en
	}
	Fn8564(m, aD+47)
	a = m.M
en:
	le = *(*int32)(unsafe.Add(a, _consts[81]))
	if lc != le {
		goto eo
	}
	Fn8570(m, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fE
	fF = fC
	goto eg
ei:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = k6
	oW = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(fB))) = oW
	m.G0 = e + 112
	goto ej
ep:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if lf != 1 {
		goto eq
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gg
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = gg
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = gf
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ge
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = gd
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o4
	lg = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lg
	fM = b + 8
	cG = *(*int32)(unsafe.Add(a, uint32(fM)))
	if cG < 0 {
		goto er
	}
	fN = fL
es:
	switch fN {
	case 0, 2:
		goto I
	case 1:
		goto et
	default:
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if lh == 0 {
		goto I
	}
	fO = b + 16
eu:
	li = *(*int32)(unsafe.Add(a, uint32(fO)))
	Fn12725(m, li)
	a = m.M
I:
	goto a
el:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fH {
		goto au
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	if fI != 0 {
		goto au
	}
	Fn2144(m, a5)
	a = m.M
au:
	if -1 < fG {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	bZ = aD + 8
	oX = *(*int64)(unsafe.Add(a, uint32(bZ)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = o0
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fJ {
		goto J
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fK
	if fK != 0 {
		goto J
	}
	Fn2144(m, aE)
	a = m.M
J:
	m.G0 = aD + 48
	goto ep
eo:
	Fn8565(m, aD+8, bY)
	a = m.M
	goto H
em:
	Fn8566(m, aD+8)
	a = m.M
	goto H
ev:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aE
	goto J
eq:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lj
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o6
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483629
	a6 = b + 360
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto ew
	}
	if l3 == 0 {
		cH = 1
		goto av
	}
	b0 = Fn12722(m, l3)
	a = m.M
	if b0 == 0 {
		goto ex
	}
	if l3 == 0 {
		cH = b0
		goto av
	}
	base.MemoryCopy(m, b0, l2, l3)
	cH = b0
av:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = -1
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fP
	o7 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(a6)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(a6)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = pb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
et:
	if cG == 0 {
		goto I
	}
	fO = b + 12
	goto eu
er:
	fN = cG ^ -2147483648
	goto es
ex:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var he, b, bV, aM, dz, bW, hf, bX, dA, aN, dB, bY, dC, v, G, bZ int32
	var b0, H, b1, dD, l, dE, dF, dG, h, hg, dH, dI, dJ, ai, hh, dK int32
	var hi, hj, hk, hl, hm, aO, hn, dL, ho, aP, hp, dM, dN, dO, aj, hq int32
	var dP, hr, V, hs, ht, aQ, hu, I, b2, dQ, hv, dR, b3, hw, hx, hy int32
	var hz, hA, b4, W, dS, hB, aR, hC, J, b5, dT, b6, dU, hD, dV, b7 int32
	var b8, hE, hF, hG, hH, hI, aS, b9, dW, ca, cb, dX, cc, dY, dZ, aT int32
	var cd, ce, cf, cg, hJ, d, d0, hK, d1, d2, d3, ak, hL, d4, hM, hN int32
	var hO, hP, hQ, aU, hR, d5, hS, aV, hT, d6, d7, d8, al, hU, d9, hV int32
	var X, hW, ea, aW, ch, ci, eb, cj, ec, ck, ed, ee, hX, ef, cl, am int32
	var cm, cn, an, co, hY, n, eg, cp, hZ, Y, h0, w, aX, h1, h2, aY int32
	var ao, h3, eh, cq, h4, ei, h5, aZ, h6, h7, h8, h9, ia, ib, a0, ej int32
	var cr, ic, a1, id, K, cs, ek, ie, el, ct, em, ig, ih, ii, ij, ik int32
	var cu, en, Z, eo, ep, il, a2, ap, cv, cw, eq, aq, cx, ar, cy, im int32
	var in, er, io, ip, iq, a3, ir, L, es, is, et, eu, cz, it, iu, iv int32
	var iw, ix, cA, ev, N, ew, ex, as, a4, iy, at, iz, iA, ey, iB, aa int32
	var p, cB, ez, a5, eA, eB, eC, eD, eE, eF, eG, a6, eH, eI, a7, eJ int32
	var cC, eK, eL, eM, cD, au, cE, eN, a8, eO, eP, ab, q, eQ, cF, eR int32
	var eS, eT, eU, eV, eW, eX, eY, a9, eZ, cG, e0, cH, e1, ba, e2, e3 int32
	var e4, e5, e6, iC, bb, iD, e7, iE, x, iF, iG, cI, o, iH, bc, e8 int32
	var bd, e9, fa, r, s, fb, iI, cJ, iJ, iK, iL, fc, iM, iN, iO, iP int32
	var cK, cL, be, bf, fd, iQ, iR, fe, ff, cM, A, iS, bg, iT, B, fg int32
	var bh, iU, bi, bj, fh, iV, iW, fi, iX, iY, fj, fk, fl, iZ, bk, i0 int32
	var O, cN, fm, cO, fn, i1, fo, cP, cQ, i2, i3, i4, i5, i6, cR, i7 int32
	var i8, i9, fp, bl, bm, fq, ja, jb, fr, jc, jd, fs, ft, fu, je, bn int32
	var jf, P, cS, fv, cT, fw, jg, fx, cU, cV, jh, ji, jj, jk, jl, cW int32
	var jm, jn, fy, fz, jo, jp, jq, y, jr, js, C, fA, bo, jt, bp, bq int32
	var fB, ju, jv, fC, jw, fD, jx, fE, fF, fG, jy, br, jz, Q, cX, fH int32
	var cY, fI, jA, fJ, cZ, c0, jB, jC, jD, jE, jF, c1, jG, jH, jI, fK int32
	var R, fL, jJ, fM, c2, bs, bt, fN, fO, fP, fQ, fR, fS, c3, D, jK int32
	var bu, jL, bv, bw, fT, jM, jN, fU, jO, fV, jP, fW, fX, fY, jQ, bx int32
	var jR, S, c4, fZ, c5, f0, jS, f1, c6, c7, jT, jU, jV, jW, jX, c8 int32
	var jY, jZ, f2, f3, j0, t, j1, u, av, c9, e, f4, j2, f5, f6, f7 int32
	var aw, j3, f8, j4, j5, j6, j7, j8, by, j9, f9, ka, bz, kb, ga, gb int32
	var gc, ax, kc, gd, kd, ac, ke, ge, kf, kg, gf, E, kh, gg, ki, gh int32
	var bA, gi, g, da, ay, kj, az, kk, db, dc, kl, dd, z, de, km, gj int32
	var gk, df, kn, bB, bC, ko, c, bD, gl, dg, kp, aA, dh, di, bE, ad int32
	var gm, aB, aC, dj, gn, dk, aD, bF, i, kq, gp, gq, gr, aE, kr, gs int32
	var ks, kt, ku, kv, kw, bG, kx, gt, ky, bH, kz, gu, gv, gw, aF, kA int32
	var gx, kB, ae, kC, kD, gy, bI, j, kE, gz, gA, gB, aG, kF, gC, kG int32
	var kH, kI, kJ, kK, bJ, kL, gD, kM, bK, kN, gE, gF, gG, aH, kO, gH int32
	var kP, af, kQ, gI, dl, ag, kR, aI, kS, kT, gJ, kU, dm, dn, kV, bL int32
	var kW, T, do, gK, kX, gL, dp, kY, kZ, k0, k1, k2, dq, bM, k3, gM int32
	var f, gN, k4, gO, gP, gQ, aJ, k5, gR, k6, k7, k8, k9, la, bN, lb int32
	var gS, lc, bO, ld, gT, gU, gV, aK, le, gW, lf, ah, lg, gX, gY, gZ int32
	var g0, g1, bP, bQ, bR, lh, F, dr, aL, ds, bS, li, U, dt, g2, lj int32
	var g3, du, lk, ll, lm, ln, lo, g4, bT, lp, lq, lr, g5, ls, lt, lu int32
	var g6, dv, lv, lw, k, g7, lx, dw, ly int32
	var lz, lA, lB, lC, dx, g8, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, g9, ha, lO, bU, hb, hc, lP, lQ, lR, lS, lT, lU, hd, lV, lW int64
	var lX, lY, lZ, l2, l3, l4, dy int64
	he = m.G0
	b = he - 208
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = bV * 28
	if bV != 0 {
		goto am
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = bW
	cd = dz
	ce = bW
	cf = bW + aM
	cg = hf
an:
	hJ = base.I32_div_u_s(cf-aT, int32(28))
	if cf == aT {
		aW = cd
		ch = ce
		ci = cg
		goto I
	}
	d = aT
	d0 = hJ
ao:
	Fn11599(m, d)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(d)))
	switch hK {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	}
h:
	hW = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn12726(m, hW)
	a = m.M
	ea = d0 + -1
	if ea != 0 {
		d = d + 28
		d0 = ea
		goto ao
	}
	aW = cd
	ch = ce
	ci = cg
I:
	if ci != 0 {
		Fn12726(m, ch)
		a = m.M
	}
	switch aW {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 17179869184
	am = ef
	cm = cl
	cn = 1
	an = cl
	co = 4
ax:
	hY = *(*int32)(unsafe.Add(a, uint32(am)))
	if hY != 1 {
		goto t
	}
	n = b + 112
	eg = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(am+8)))
	hZ = m.G0
	Y = hZ - 16
	m.G0 = Y
	if cp != 0 {
		goto ay
	}
	h0 = 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h0)
i:
	m.G0 = Y + 16
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ib != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 128 <= uint32(a0) {
		goto az
	}
	cr = 1
J:
	if cp != cr {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if an != ic {
		cu = co
		goto K
	}
	a1 = b + 152
	id = m.G0
	K = id - 16
	m.G0 = K
	cs = 4
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	ie = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	el = ek << 1
	if uint32(cs) < uint32(el) {
		goto aA
	}
	ct = cs
aB:
	em = 4
	Fn12063(m, K+cs, ek, ie, ct, em, em)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ig != 1 {
		goto aC
	}
	ih = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, ih, ii)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bX = Fn12723(m, aM)
	a = m.M
	if bX == 0 {
		goto aD
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = aN + aM
	bY = b + 156
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = dA
	G = aN
	bZ = bX
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b0 == -1 {
		goto aF
	}
	lz = *(*int64)(unsafe.Add(a, uint32(G+20)))
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(G+12)))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(G+4)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn12723(m, 52)
	a = m.M
	if l == 0 {
		goto aG
	}
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = dx
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	g8 = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = g8
	*(*int64)(unsafe.Add(a, uint32(l))) = g8
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = dx
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = dx
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = dF
	*(*uint8)(unsafe.Add(a, uint32(l)+50)) = uint8(dF)
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(dE)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	h = b + 152
	Fn11599(m, h)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	switch hg {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 7:
		goto aM
	}
j:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn12726(m, hs)
	a = m.M
	if b0 == 7 {
		goto aN
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v != ht {
		b4 = bZ
		goto L
	}
	aQ = b + 32
	hu = m.G0
	I = hu - 16
	m.G0 = I
	b2 = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dR = dQ << 1
	if uint32(b2) < uint32(dR) {
		goto aO
	}
	b3 = b2
aP:
	Fn12063(m, I+b2, dQ, hv, b3, 4, 28)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hw != 1 {
		goto aQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, hx, hy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8571(m, 4, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dZ = G + 28
	if dZ != dB {
		v = cc
		G = dZ
		bZ = dY
		goto aE
	}
	aW = cc
	ch = aN
	ci = dC
	goto I
aN:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(H) <= uint32(hB-v) {
		goto aR
	}
	aR = b + 32
	hC = m.G0
	J = hC - 16
	m.G0 = J
	b5 = H + v
	if uint32(H) <= uint32(b5) {
		goto aS
	}
	dT = 0
	Fn8633(m, dT, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aT = G + 28
	cd = v
	ce = aN
	cf = dB
	cg = dC
	goto an
a:
	Fn12725(m, V)
	a = m.M
	goto j
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dN == 0 {
		goto aT
	}
	dO = dN
	aj = dM
aU:
	Fn11599(m, aj)
	a = m.M
	Fn12085(m, aj)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	Fn12725(m, hq)
	a = m.M
	dP = dO + -1
	if dP != 0 {
		dO = dP
		aj = aj + 28
		goto aU
	}
aT:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hr == 0 {
		goto j
	}
	V = dM
	goto a
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dL == 0 {
		goto N
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ho == 0 {
		goto N
	}
	Fn12725(m, dL)
	a = m.M
N:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn11599(m, aP)
	a = m.M
	Fn12085(m, aP)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	Fn12725(m, hp)
	a = m.M
	V = aP
	goto a
aJ:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn11599(m, aO)
	a = m.M
	Fn12085(m, aO)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	Fn12725(m, hn)
	a = m.M
	V = aO
	goto a
aI:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hl == 0 {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = hm
	goto a
aH:
	hj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hj == 0 {
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = hk
	goto a
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dI == 0 {
		goto aV
	}
	dJ = dI
	ai = dH
aW:
	Fn11599(m, ai)
	a = m.M
	Fn12085(m, ai)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	Fn12725(m, hh)
	a = m.M
	dK = dJ + -1
	if dK != 0 {
		dJ = dK
		ai = ai + 28
		goto aW
	}
aV:
	hi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hi == 0 {
		goto j
	}
	V = dH
	goto a
L:
	W = b4 + v*28
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = lC
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	dS = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dS
	cc = dS
	dY = b4
	goto M
aX:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b4 = hA
	goto L
aO:
	b3 = dR
	goto aP
aQ:
	hz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = hz
	m.G0 = I + 16
	goto aX
u:
	dX = ca + H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dX
	if dD != 0 {
		Fn12726(m, b1)
		a = m.M
	}
	Fn12726(m, dG)
	a = m.M
	cc = dX
	dY = cb
	goto M
O:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dW = H * 28
	if dW == 0 {
		ca = aS
		cb = b9
		goto u
	}
	base.MemoryCopy(m, b9+aS*28, b1, dW)
	ca = aS
	cb = b9
	goto u
aR:
	if H == 0 {
		ca = v
		cb = bZ
		goto u
	}
	aS = v
	goto O
aY:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS = hI
	goto O
aS:
	b6 = 4
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	hD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dV = dU << 1
	if uint32(b5) < uint32(dV) {
		goto aZ
	}
	b7 = b5
a0:
	if uint32(b7) < uint32(b6) {
		goto a1
	}
	b8 = b7
a2:
	Fn12063(m, J+b6, dU, hD, b8, 4, 28)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hE != 1 {
		goto a3
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, hF, hG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	b7 = dV
	goto a0
a1:
	b8 = b6
	goto a2
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b8
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hH
	m.G0 = J + 16
	goto aY
b:
	Fn12725(m, X)
	a = m.M
	goto h
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d7 == 0 {
		goto a4
	}
	d8 = d7
	al = d6
a5:
	Fn11599(m, al)
	a = m.M
	Fn12085(m, al)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(al+24)))
	Fn12725(m, hU)
	a = m.M
	d9 = d8 + -1
	if d9 != 0 {
		d8 = d9
		al = al + 28
		goto a5
	}
a4:
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hV == 0 {
		goto h
	}
	X = d6
	goto b
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d5 == 0 {
		goto P
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hS == 0 {
		goto P
	}
	Fn12725(m, d5)
	a = m.M
P:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11599(m, aV)
	a = m.M
	Fn12085(m, aV)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	Fn12725(m, hT)
	a = m.M
	X = aV
	goto b
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11599(m, aU)
	a = m.M
	Fn12085(m, aU)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	Fn12725(m, hR)
	a = m.M
	X = aU
	goto b
aq:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hP == 0 {
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = hQ
	goto b
ap:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hN == 0 {
		goto h
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = hO
	goto b
au:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d2 == 0 {
		goto a6
	}
	d3 = d2
	ak = d1
a7:
	Fn11599(m, ak)
	a = m.M
	Fn12085(m, ak)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	Fn12725(m, hL)
	a = m.M
	d4 = d3 + -1
	if d4 != 0 {
		d3 = d4
		ak = ak + 28
		goto a7
	}
a6:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hM == 0 {
		goto h
	}
	X = d1
	goto b
q:
	m.G0 = b + 208
	return
v:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ly == 0 {
		goto q
	}
	Fn12726(m, dw)
	a = m.M
	goto q
Q:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dw = lx
	goto v
R:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	k = Fn12723(m, 52)
	a = m.M
	if k != 0 {
		goto a8
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kf != 0 {
		kg = *(*int32)(unsafe.Add(a, uint32(b)+116))
		Fn12726(m, kg)
		a = m.M
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(gf) < 2 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kh = *(*int32)(unsafe.Add(a, uint32(E)))
	if kh != 6 {
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if gg == 0 {
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gh = gf * 28
	bA = E + gh
	gi = 0
	g = gg
	da = 1
	ay = E
a9:
	if gi&1 == 0 {
		goto ba
	}
	if ay != bA {
		az = ay
		goto S
	}
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 17179869184
	gl = 4
	dg = b + 116
	kp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = bD
	dh = gh + -28
	di = E + 52
	bE = bD
	ad = E
	gm = gl
	aB = bD
	aC = gl
bc:
	dj = ad + 28
	gn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gn == -1 {
		goto bd
	}
	lP = *(*int64)(unsafe.Add(a, uint32(ad)+20))
	*(*int64)(unsafe.Add(a, uint32(dg)+16)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(ad)+4))
	*(*int64)(unsafe.Add(a, uint32(dg))) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	i = b + 112
	Fn11599(m, i)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(i)))
	switch kq {
	default:
	case 1:
		goto be
	case 2:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto bj
	}
k:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12726(m, kC)
	a = m.M
	if gn == 6 {
		goto bk
	}
	Fn8594(m, 19779544, 81, 19830776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av == 0 {
		dw = c9
		goto v
	}
	e = c9
	f4 = av
bl:
	Fn11599(m, e)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch j2 {
	default:
	case 1:
		goto bm
	case 2:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	}
l:
	ke = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Fn12726(m, ke)
	a = m.M
	ge = f4 + -1
	if ge != 0 {
		e = e + 28
		f4 = ge
		goto bl
	}
	dw = c9
	goto v
x:
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 17179869184
	Fn11583(m, b+112)
	a = m.M
	x = a2
bs:
	iF = *(*int32)(unsafe.Add(a, uint32(x)))
	if iF != 2 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if iG != 1 {
		goto bt
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	o = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if o == 0 {
		goto bu
	}
	iH = int32(*(*int8)(unsafe.Add(a, uint32(cI+o<<1+-1))))
	if iH < 0 {
		goto y
	}
bu:
	if 536870911 < uint32(o) {
		goto r
	}
	bc = o << 3
	if 2147483645 <= uint32(bc) {
		goto r
	}
	if bc != 0 {
		goto bv
	}
	bd = 4
	e9 = 0
bw:
	if o == 0 {
		goto T
	}
	fa = o & 3
	if uint32(o) < 4 {
		cL = 0
		goto bx
	}
	r = bd
	s = cI
	fb = 0
by:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	cJ = 4
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*int32)(unsafe.Add(a, uint32(r+cJ))) = iJ
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = iL
	fc = 8
	*(*int32)(unsafe.Add(a, uint32(r+fc))) = iK
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s+cJ))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*int32)(unsafe.Add(a, uint32(r+20))) = iN
	*(*int32)(unsafe.Add(a, uint32(r+16))) = iM
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = iP
	*(*int32)(unsafe.Add(a, uint32(r+24))) = iO
	cK = fb + cJ
	if o&536870908 != cK {
		r = r + 32
		s = s + fc
		fb = cK
		goto by
	}
	if fa == 0 {
		goto T
	}
	cL = cK
bx:
	be = cI + cL<<1
	bf = bd + cL<<3
	fd = fa
bz:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = iR
	*(*int32)(unsafe.Add(a, uint32(bf))) = iQ
	fe = fd + -1
	if fe != 0 {
		be = be + 2
		bf = bf + 8
		fd = fe
		goto bz
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(base.B2i32(o == 0))
	Fn11583(m, b+80)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ff == -1 {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto z
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg != A {
		goto A
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = iT
	bm = cM
	fq = A
bA:
	ja = *(*int32)(unsafe.Add(a, uint32(bl)))
	jb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ja != jb {
		goto A
	}
	fr = 4
	jc = *(*int32)(unsafe.Add(a, uint32(bl+fr)))
	jd = *(*int32)(unsafe.Add(a, uint32(bm+fr)))
	if jc != jd {
		goto A
	}
	fs = 8
	ft = fq + -1
	if ft == 0 {
		goto z
	}
	bl = bl + fs
	bm = bm + fs
	fq = ft
	goto bA
U:
	if e7 == 0 {
		goto x
	}
	Fn12726(m, cy)
	a = m.M
	goto x
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lH = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lJ
	iD = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = iD
	goto Q
av:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(eb)
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	Fn11584(m, b+152)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ck == cj {
		g6 = eb
		dv = cj
		goto R
	}
	ed = 1
	ee = -1
	hX = int32(*(*int8)(unsafe.Add(a, uint32(ec+ck<<(uint(ed)%32)+ee))))
	g6 = base.B2i32(ee < hX)
	dv = ed
	goto R
bB:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eN = Z << 3
	a8 = Fn12723(m, eN)
	a = m.M
	if a8 == 0 {
		goto bC
	}
	eO = 3
	eP = Z & eO
	if uint32(an) < uint32(eO) {
		eZ = cE
		cG = 0
		goto bD
	}
	ab = cE
	q = a8
	eQ = 0
bE:
	cF = 4
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(q+cF))) = eR
	*(*int32)(unsafe.Add(a, uint32(q))) = eR
	eS = 12
	eT = *(*int32)(unsafe.Add(a, uint32(ab+cF)))
	*(*int32)(unsafe.Add(a, uint32(q+eS))) = eT
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(q+eU))) = eT
	eV = *(*int32)(unsafe.Add(a, uint32(ab+eU)))
	*(*int32)(unsafe.Add(a, uint32(q+20))) = eV
	eW = 16
	*(*int32)(unsafe.Add(a, uint32(q+eW))) = eV
	eX = *(*int32)(unsafe.Add(a, uint32(ab+eS)))
	*(*int32)(unsafe.Add(a, uint32(q+28))) = eX
	*(*int32)(unsafe.Add(a, uint32(q+24))) = eX
	eY = ab + eW
	a9 = eQ + cF
	if Z&536870908 != a9 {
		ab = eY
		q = q + 32
		eQ = a9
		goto bE
	}
	if eP == 0 {
		e5 = a9
		goto bF
	}
	eZ = eY
	cG = a9
bD:
	e0 = 3
	cH = eZ
	e1 = cn & e0
	ba = a8 + cG<<(uint(e0)%32)
bG:
	e2 = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(ba+e2))) = e3
	*(*int32)(unsafe.Add(a, uint32(ba))) = e3
	e4 = e1 + -1
	if e4 != 0 {
		cH = cH + e2
		e1 = e4
		ba = ba + 8
		goto bG
	}
	e5 = cG + eP
bF:
	if ep != 0 {
		Fn12726(m, cE)
		a = m.M
	}
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn11583(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e6
	lF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lG
	Fn12084(m, l0, b+152)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	av = iC
	goto s
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	if ap == cv {
		goto bH
	}
	cw = a2 + ap*28
	eq = 1
	aq = a2
	cx = eq
	ar = cv
	cy = eq
bI:
	im = *(*int32)(unsafe.Add(a, uint32(aq)))
	if im == 1 {
		goto bJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e7 = in
	goto U
t:
	il = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if il == 0 {
		goto B
	}
	Fn12726(m, co)
	a = m.M
	goto B
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep == -1 {
		goto B
	}
	if uint32(an) < 268435455 {
		goto bB
	}
	goto r
ay:
	w = int32(*(*int8)(unsafe.Add(a, uint32(eg))))
	if -1 < w {
		goto bL
	}
	if uint32(w) < 4294967232 {
		goto V
	}
	if 4294967264 <= uint32(w) {
		goto bM
	}
	aX = 2
W:
	if uint32(cp) < uint32(aX) {
		goto bN
	}
	Fn8838(m, Y+4, eg, aX)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if h1 != 0 {
		goto bO
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if h2 == 0 {
		goto bP
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if ao <= -1 {
		goto bQ
	}
	aZ = ao & 255
C:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aZ
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h6)
	goto i
V:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(w)
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ia)
	goto i
bN:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(w)
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h9)
	goto i
bL:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w & 255
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h8)
	goto i
bM:
	if !(4294967280 <= uint32(w)) {
		aX = 3
		goto W
	}
	if 4294967288 <= uint32(w) {
		goto V
	}
	aX = 4
	goto W
bO:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(w)
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h7)
	goto i
bP:
	Fn8624(m, 19830808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	eh = h3 & 63
	cq = ao & 31
	if !(4294967263 < uint32(ao)) {
		aZ = cq<<6 | eh
		goto C
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	ei = eh<<6 | h4&63
	if !(4294967280 <= uint32(ao)) {
		aZ = ei | cq<<12
		goto C
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+3)))
	aZ = ei<<6 | h5&63 | cq<<18&1835008
	goto C
az:
	if !(2048 <= uint32(a0)) {
		cr = 2
		goto J
	}
	if uint32(a0) < 65536 {
		goto bR
	}
	ej = 4
bS:
	cr = ej
	goto J
bR:
	ej = 3
	goto bS
K:
	*(*int32)(unsafe.Add(a, uint32(cu+cm))) = a0
	en = 1
	Z = an + en
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	eo = am + 28
	if eo != ef+aW*28 {
		am = eo
		cm = cm + 4
		cn = cn + en
		an = Z
		co = cu
		goto ax
	}
	goto bK
bT:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cu = ik
	goto K
aA:
	ct = el
	goto aB
aC:
	ij = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ct
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ij
	m.G0 = K + 16
	goto bT
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(base.B2i32(au == 0))
	Fn11584(m, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	lD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lE
	Fn12084(m, l0, b+152)
	a = m.M
	av = ap
	goto s
bU:
	Fn8571(m, 1, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	cD = 1
	au = 0
	goto D
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ex == -1 {
		goto x
	}
	as = N << 1
	if as <= -1 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iy = m.G0
	at = iy - 16
	m.G0 = at
	if 1 <= uint32(as) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 0
	iz = Fn12730(m, at+12, 4, as)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if iz != 0 {
		goto bX
	}
	ey = iA
bY:
	aa = ey
bZ:
	m.G0 = at + 16
	if aa == 0 {
		goto bU
	}
	if uint32(ar) < 3 {
		eH = a4
		eI = 0
		goto b0
	}
	p = aa
	cB = 0
b1:
	ez = 1
	a5 = a4 + cB
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(p+ez))) = uint8(eA)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(eA)
	eB = 3
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a5+ez))))
	*(*uint8)(unsafe.Add(a, uint32(p+eB))) = uint8(eC)
	eD = 2
	*(*uint8)(unsafe.Add(a, uint32(p+eD))) = uint8(eC)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a5+eD))))
	*(*uint8)(unsafe.Add(a, uint32(p+5))) = uint8(eE)
	eF = 4
	*(*uint8)(unsafe.Add(a, uint32(p+eF))) = uint8(eE)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(a5+eB))))
	*(*uint8)(unsafe.Add(a, uint32(p+7))) = uint8(eG)
	*(*uint8)(unsafe.Add(a, uint32(p+6))) = uint8(eG)
	a6 = cB + eF
	if N&-4 != a6 {
		p = p + 8
		cB = a6
		goto b1
	}
	if N&3 == 0 {
		goto b2
	}
	eH = a4 + a6
	eI = a6
b0:
	a7 = aa + eI<<1
	eJ = cx & 3
	cC = eH
b3:
	eK = 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	*(*uint8)(unsafe.Add(a, uint32(a7+eK))) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(eL)
	eM = eJ + -1
	if eM != 0 {
		a7 = a7 + 2
		eJ = eM
		cC = cC + eK
		goto b3
	}
b2:
	if ex == 0 {
		cD = aa
		au = N
		goto D
	}
	Fn12726(m, a4)
	a = m.M
	cD = aa
	au = N
	goto D
bJ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+152))
	io = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if io != 1 {
		e7 = er
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if ar != er {
		cA = cy
		goto X
	}
	a3 = b + 152
	ir = m.G0
	L = ir - 16
	m.G0 = L
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	is = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	et = es << 1
	eu = 8
	if uint32(eu) < uint32(et) {
		goto b4
	}
	cz = eu
b5:
	Fn11123(m, L+4, es, is, cz)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if it != 1 {
		goto b6
	}
	iu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, iu, iv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*uint8)(unsafe.Add(a, uint32(cA+ar))) = uint8(iq)
	ev = 1
	N = ar + ev
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	ew = aq + 28
	if ew != cw {
		aq = ew
		cx = cx + ev
		ar = N
		cy = cA
		goto bI
	}
	goto bV
b7:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cA = ix
	goto X
b4:
	cz = et
	goto b5
b6:
	iw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cz
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = iw
	m.G0 = L + 16
	goto b7
bW:
	iB = Fn12722(m, as)
	a = m.M
	aa = iB
	goto bZ
bX:
	ey = 0
	goto bY
bC:
	Fn8571(m, 4, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jo != 0 {
		jp = *(*int32)(unsafe.Add(a, uint32(b)+116))
		Fn12726(m, jp)
		a = m.M
	}
	jq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(jq)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	Fn11584(m, b+112)
	a = m.M
	y = a2
b8:
	jr = *(*int32)(unsafe.Add(a, uint32(y)))
	if jr != 2 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if js != 1 {
		goto b9
	}
	C = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if C == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != C {
		goto E
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = jt
	bq = fA
	fB = C
ca:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if ju != jv {
		goto E
	}
	fC = 1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bp+fC))))
	fD = 255
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bq+fC))))
	if jw&fD != jx&fD {
		goto E
	}
	fE = 2
	fF = fB + -1
	if fF == 0 {
		goto m
	}
	bp = bp + fE
	bq = bq + fE
	fB = fF
	goto ca
cb:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fn12084(m, l0, b+152)
	a = m.M
	av = ap
	goto s
n:
	fz = x + 28
	if fz != cw {
		x = fz
		goto bs
	}
	goto cb
cc:
	Fn8571(m, 4, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if ff == 0 {
		goto n
	}
	Fn12726(m, cM)
	a = m.M
	goto n
A:
	fu = A << 3
	je = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(A) <= uint32(je-bg) {
		cW = bg
		goto Y
	}
	bn = b + 112
	jf = m.G0
	P = jf - 16
	m.G0 = P
	cS = A + bg
	if uint32(A) <= uint32(cS) {
		goto cd
	}
	fv = 0
	Fn8633(m, fv, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	B = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if B == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bh != B {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bi = iU
	bj = fg
	fh = B
ce:
	iV = *(*int32)(unsafe.Add(a, uint32(bi)))
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if iV != iW {
		goto F
	}
	fi = 4
	iX = *(*int32)(unsafe.Add(a, uint32(bi+fi)))
	iY = *(*int32)(unsafe.Add(a, uint32(bj+fi)))
	if iX != iY {
		goto F
	}
	fj = 8
	fk = fh + -1
	if fk == 0 {
		goto n
	}
	bi = bi + fj
	bj = bj + fj
	fh = fk
	goto ce
bv:
	e8 = Fn12723(m, bc)
	a = m.M
	if e8 == 0 {
		goto cc
	}
	bd = e8
	e9 = o
	goto bw
F:
	fl = B << 3
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(B) <= uint32(iZ-bh) {
		cR = bh
		goto Z
	}
	bk = b + 112
	i0 = m.G0
	O = i0 - 16
	m.G0 = O
	cN = B + bh
	if uint32(B) <= uint32(cN) {
		goto cf
	}
	fm = 0
	Fn8633(m, fm, fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if fl == 0 {
		goto cg
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, i7+cR<<3, fg, fl)
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR + B
	Fn11583(m, b+112)
	a = m.M
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if i9 != 0 {
		goto ch
	}
	fp = 0
ci:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(fp)
	goto n
cj:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cR = i6
	goto Z
cf:
	cO = 4
	fn = *(*int32)(unsafe.Add(a, uint32(bk)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fo = fn << 1
	if uint32(cN) < uint32(fo) {
		goto ck
	}
	cP = cN
cl:
	if uint32(cP) < uint32(cO) {
		goto cm
	}
	cQ = cP
cn:
	Fn12063(m, O+cO, fn, i1, cQ, 4, 8)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if i2 != 1 {
		goto co
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, i3, i4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	cP = fo
	goto cl
cm:
	cQ = cO
	goto cn
co:
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cQ
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = i5
	m.G0 = O + 16
	goto cj
ch:
	fp = i8
	goto ci
Y:
	if fu == 0 {
		goto cp
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, jm+cW<<3, cM, fu)
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW + A
	Fn11583(m, b+112)
	a = m.M
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if jn != 0 {
		goto cq
	}
	fy = 0
cr:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(fy)
	goto z
cs:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cW = jl
	goto Y
cd:
	cT = 4
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	jg = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fx = fw << 1
	if uint32(cS) < uint32(fx) {
		goto ct
	}
	cU = cS
cu:
	if uint32(cU) < uint32(cT) {
		goto cv
	}
	cV = cU
cw:
	Fn12063(m, P+cT, fw, jg, cV, 4, 8)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if jh != 1 {
		goto cx
	}
	ji = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, ji, jj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	cU = fx
	goto cu
cv:
	cV = cT
	goto cw
cx:
	jk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = jk
	m.G0 = P + 16
	goto cs
cq:
	fy = iS
	goto cr
cy:
	j1 = m.G0
	u = j1 - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19778780
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 207
	ha = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ha)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ha)%64) | base.I64_extend_i32_u(u)
	Fn8594(m, 16780435, u+16, 19778796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	j0 = m.G0
	t = j0 - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(t))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 19778780
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 207
	g9 = 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g9)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g9)%64) | base.I64_extend_i32_u(t)
	Fn8594(m, 16780435, t+16, 19778812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8571(m, 1, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	Fn12084(m, l0, b+152)
	a = m.M
	av = ap
	goto s
m:
	f3 = y + 28
	if f3 != cw {
		y = f3
		goto b8
	}
	goto cB
b9:
	R = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if R != 0 {
		goto cC
	}
	fR = 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(base.B2i32(R == 0))
	Fn11584(m, b+96)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fS == -1 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto G
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu != D {
		goto H
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bv = jL
	bw = c3
	fT = D
cE:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if jM != jN {
		goto H
	}
	fU = 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bv+fU))))
	fV = 255
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bw+fU))))
	if jO&fV != jP&fV {
		goto H
	}
	fW = 2
	fX = fT + -1
	if fX == 0 {
		goto G
	}
	bv = bv + fW
	bw = bw + fW
	fT = fX
	goto cE
E:
	fG = C << 1
	jy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(C) <= uint32(jy-bo) {
		c1 = bo
		goto aa
	}
	br = b + 112
	jz = m.G0
	Q = jz - 16
	m.G0 = Q
	cX = C + bo
	if uint32(C) <= uint32(cX) {
		goto cF
	}
	fH = 0
	Fn8633(m, fH, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if fG == 0 {
		goto cG
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, jG+c1<<1, fA, fG)
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1 + C
	Fn11584(m, b+112)
	a = m.M
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if jI != 0 {
		goto cH
	}
	fK = 0
cI:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(fK)
	goto m
cJ:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c1 = jF
	goto aa
cF:
	cY = 4
	fI = *(*int32)(unsafe.Add(a, uint32(br)))
	jA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fJ = fI << 1
	if uint32(cX) < uint32(fJ) {
		goto cK
	}
	cZ = cX
cL:
	if uint32(cZ) < uint32(cY) {
		goto cM
	}
	c0 = cZ
cN:
	Fn12063(m, Q+cY, fI, jA, c0, 1, 2)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jB != 1 {
		goto cO
	}
	jC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, jC, jD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	cZ = fJ
	goto cL
cM:
	c0 = cY
	goto cN
cO:
	jE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = jE
	m.G0 = Q + 16
	goto cJ
cH:
	fK = jH
	goto cI
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(y+12)))
	jJ = *(*int32)(unsafe.Add(a, uint32(fL+R<<3+-4)))
	if 127 < uint32(jJ) {
		goto w
	}
	fM = R << 1
	c2 = Fn12723(m, fM)
	a = m.M
	if c2 == 0 {
		goto cA
	}
	bs = fL
	bt = c2
	fN = R
cP:
	fO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 255 < uint32(fO) {
		goto cz
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if 255 < uint32(fP) {
		goto cy
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(fO)
	*(*uint8)(unsafe.Add(a, uint32(bt+1))) = uint8(fP)
	fQ = fN + -1
	if fQ != 0 {
		bs = bs + 8
		bt = bt + 2
		fN = fQ
		goto cP
	}
	fR = c2
	goto cD
G:
	if fS == 0 {
		goto m
	}
	Fn12726(m, c3)
	a = m.M
	goto m
H:
	fY = D << 1
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(D) <= uint32(jQ-bu) {
		c8 = bu
		goto ab
	}
	bx = b + 112
	jR = m.G0
	S = jR - 16
	m.G0 = S
	c4 = D + bu
	if uint32(D) <= uint32(c4) {
		goto cQ
	}
	fZ = 0
	Fn8633(m, fZ, fZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if fY == 0 {
		goto cR
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryCopy(m, jY+c8<<1, c3, fY)
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c8 + D
	Fn11584(m, b+112)
	a = m.M
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if jZ != 0 {
		goto cS
	}
	f2 = 0
cT:
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(f2)
	goto G
cU:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c8 = jX
	goto ab
cQ:
	c5 = 4
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	f1 = f0 << 1
	if uint32(c4) < uint32(f1) {
		goto cV
	}
	c6 = c4
cW:
	if uint32(c6) < uint32(c5) {
		goto cX
	}
	c7 = c6
cY:
	Fn12063(m, S+c5, f0, jS, c7, 1, 2)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if jT != 1 {
		goto cZ
	}
	jU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, jU, jV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	c6 = f1
	goto cW
cX:
	c7 = c5
	goto cY
cZ:
	jW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c7
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = jW
	m.G0 = S + 16
	goto cU
cS:
	f2 = jK
	goto cT
d:
	Fn12725(m, ac)
	a = m.M
	goto l
bq:
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gb == 0 {
		goto c0
	}
	gc = gb
	ax = ga
c1:
	Fn11599(m, ax)
	a = m.M
	Fn12085(m, ax)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	Fn12725(m, kc)
	a = m.M
	gd = gc + -1
	if gd != 0 {
		gc = gd
		ax = ax + 28
		goto c1
	}
c0:
	kd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if kd == 0 {
		goto l
	}
	ac = ga
	goto d
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f9 == 0 {
		goto ac
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ka == 0 {
		goto ac
	}
	Fn12725(m, f9)
	a = m.M
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11599(m, bz)
	a = m.M
	Fn12085(m, bz)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	Fn12725(m, kb)
	a = m.M
	ac = bz
	goto d
bo:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11599(m, by)
	a = m.M
	Fn12085(m, by)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(by)+24))
	Fn12725(m, j9)
	a = m.M
	ac = by
	goto d
bn:
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j7 == 0 {
		goto l
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = j8
	goto d
bm:
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j5 == 0 {
		goto l
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = j6
	goto d
br:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f6 == 0 {
		goto c2
	}
	f7 = f6
	aw = f5
c3:
	Fn11599(m, aw)
	a = m.M
	Fn12085(m, aw)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	Fn12725(m, j3)
	a = m.M
	f8 = f7 + -1
	if f8 != 0 {
		f7 = f8
		aw = aw + 28
		goto c3
	}
c2:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j4 == 0 {
		goto l
	}
	ac = f5
	goto d
ad:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g5
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l3
	ls = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lt = Fn12132(m, ls, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = lt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	lu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = lu
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l4
	goto q
c4:
	bB = 0
	bC = 19830792
	ko = m.G0
	c = ko - 32
	m.G0 = c
	if uint32(g) < uint32(bB) {
		goto c5
	}
	if uint32(g) < uint32(z) {
		goto c6
	}
	bU = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bB) <= uint32(z) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kn
	lO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lO
	goto ad
S:
	kk = *(*int32)(unsafe.Add(a, uint32(az)))
	if kk != 6 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if db == 0 {
		goto c
	}
	if uint32(g) < uint32(db) {
		goto c8
	}
	dc = db
c9:
	kl = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dd = kl
	z = 0
	de = ki
da:
	km = Fn12131(m, de, dd)
	a = m.M
	if km == 0 {
		goto db
	}
	gj = 28
	gk = z + 1
	if dc != gk {
		dd = dd + gj
		z = gk
		de = de + gj
		goto da
	}
	df = dc
dc:
	if df != 0 {
		gi = 1
		g = df
		da = 0
		ay = az + 28
		goto a9
	}
	goto c
ba:
	kj = base.I32_div_u_s(bA-ay, int32(28))
	if uint32(kj) <= uint32(da) {
		goto bb
	}
	az = ay + da*28
	goto S
c8:
	dc = g
	goto c9
db:
	if uint32(g) < uint32(z) {
		goto c4
	}
	df = z
	goto dc
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	hc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hc | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hc | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	hb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hb | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hb | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if kp != 0 {
		Fn12726(m, E)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	Fn11681(m, b+152, b+180)
	a = m.M
	if aL != dr {
		g4 = ds
		goto af
	}
	bS = b + 192
	li = m.G0
	U = li - 16
	m.G0 = U
	dt = 4
	g2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	lj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	g3 = g2 << 1
	if uint32(dt) < uint32(g3) {
		goto dd
	}
	du = dt
de:
	Fn12063(m, U+dt, g2, lj, du, 4, 28)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if lk != 1 {
		goto df
	}
	ll = *(*int32)(unsafe.Add(a, uint32(U)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, ll, lm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn8571(m, 4, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	lh = m.G0
	F = lh - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	hd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = hd | base.I64_extend_i32_u(F+12)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = hd | base.I64_extend_i32_u(F+8)
	Fn8594(m, 17041635, F+16, 19830760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if uint32(bF) < uint32(g) {
		goto dh
	}
	dl = bF - g
	ag = dl * 28
	if bF == g {
		dn = 4
		goto di
	}
	kR = m.G0
	aI = kR - 16
	m.G0 = aI
	if 4 <= uint32(ag) {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 0
	kS = Fn12730(m, aI+12, 4, ag)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if kS != 0 {
		goto dk
	}
	gJ = kT
dl:
	dm = gJ
dm:
	m.G0 = aI + 16
	if dm == 0 {
		goto dg
	}
	dn = dm
di:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dl
	if ag == 0 {
		goto dn
	}
	base.MemoryCopy(m, dn, aD+g*28, ag)
dn:
	Fn11642(m, b+152, b+140)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bE != kV {
		dq = gm
		goto ag
	}
	bL = b + 180
	kW = m.G0
	T = kW - 16
	m.G0 = T
	do = 4
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	kX = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	gL = gK << 1
	if uint32(do) < uint32(gL) {
		goto do
	}
	dp = do
dp:
	Fn12063(m, T+do, gK, kX, dp, 4, 28)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if kY != 1 {
		goto dq
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, kZ, k0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if bA == dj {
		goto dr
	}
	kD = base.I32_div_u_s(dh, int32(28))
	gy = kD
	bI = di
ds:
	j = bI + -24
	Fn11599(m, j)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(j)))
	switch kE {
	default:
	case 1:
		goto dt
	case 2:
		goto du
	case 4:
		goto dv
	case 5:
		goto dw
	case 6:
		goto dx
	case 7:
		goto dy
	}
o:
	kQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn12726(m, kQ)
	a = m.M
	gI = gy + -1
	if gI != 0 {
		gy = gI
		bI = bI + 28
		goto ds
	}
dr:
	dr = aA
	aL = aB
	ds = aC
	goto ae
e:
	Fn12725(m, ae)
	a = m.M
	goto k
bi:
	gu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gv == 0 {
		goto dz
	}
	gw = gv
	aF = gu
dA:
	Fn11599(m, aF)
	a = m.M
	Fn12085(m, aF)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	Fn12725(m, kA)
	a = m.M
	gx = gw + -1
	if gx != 0 {
		gw = gx
		aF = aF + 28
		goto dA
	}
dz:
	kB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if kB == 0 {
		goto k
	}
	ae = gu
	goto e
bh:
	gt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gt == 0 {
		goto ah
	}
	ky = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ky == 0 {
		goto ah
	}
	Fn12725(m, gt)
	a = m.M
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn11599(m, bH)
	a = m.M
	Fn12085(m, bH)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	Fn12725(m, kz)
	a = m.M
	ae = bH
	goto e
bg:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn11599(m, bG)
	a = m.M
	Fn12085(m, bG)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	Fn12725(m, kx)
	a = m.M
	ae = bG
	goto e
bf:
	kv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kv == 0 {
		goto k
	}
	kw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = kw
	goto e
be:
	kt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kt == 0 {
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = ku
	goto e
bj:
	gp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gq == 0 {
		goto dB
	}
	gr = gq
	aE = gp
dC:
	Fn11599(m, aE)
	a = m.M
	Fn12085(m, aE)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	Fn12725(m, kr)
	a = m.M
	gs = gr + -1
	if gs != 0 {
		gr = gs
		aE = aE + 28
		goto dC
	}
dB:
	ks = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ks == 0 {
		goto k
	}
	ae = gp
	goto e
f:
	Fn12725(m, af)
	a = m.M
	goto o
dx:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gF == 0 {
		goto dD
	}
	gG = gF
	aH = gE
dE:
	Fn11599(m, aH)
	a = m.M
	Fn12085(m, aH)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	Fn12725(m, kO)
	a = m.M
	gH = gG + -1
	if gH != 0 {
		gG = gH
		aH = aH + 28
		goto dE
	}
dD:
	kP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if kP == 0 {
		goto o
	}
	af = gE
	goto f
dw:
	gD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gD == 0 {
		goto ai
	}
	kM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if kM == 0 {
		goto ai
	}
	Fn12725(m, gD)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn11599(m, bK)
	a = m.M
	Fn12085(m, bK)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	Fn12725(m, kN)
	a = m.M
	af = bK
	goto f
dv:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11599(m, bJ)
	a = m.M
	Fn12085(m, bJ)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	Fn12725(m, kL)
	a = m.M
	af = bJ
	goto f
du:
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kJ == 0 {
		goto o
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = kK
	goto f
dt:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kH == 0 {
		goto o
	}
	kI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = kI
	goto f
dy:
	gz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gA == 0 {
		goto dF
	}
	gB = gA
	aG = gz
dG:
	Fn11599(m, aG)
	a = m.M
	Fn12085(m, aG)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	Fn12725(m, kF)
	a = m.M
	gC = gB + -1
	if gC != 0 {
		gB = gC
		aG = aG + 28
		goto dG
	}
dF:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if kG == 0 {
		goto o
	}
	af = gz
	goto f
dj:
	kU = Fn12722(m, ag)
	a = m.M
	dm = kU
	goto dm
dk:
	gJ = 0
	goto dl
ag:
	bM = dq + bE*28
	lS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(bM))) = lS
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = k3
	lT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(bM)+16)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = lU
	gM = bE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gM
	if aB == 0 {
		goto dH
	}
	f = aD
	gN = g
dI:
	Fn11599(m, f)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch k4 {
	default:
	case 1:
		goto dJ
	case 2:
		goto dK
	case 4:
		goto dL
	case 5:
		goto dM
	case 6:
		goto dN
	case 7:
		goto dO
	}
p:
	lg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	Fn12726(m, lg)
	a = m.M
	gX = gN + -1
	if gX != 0 {
		f = f + 28
		gN = gX
		goto dI
	}
	if dk != 0 {
		gY = aA
		gZ = aD
		g0 = aB
		g1 = aC
		goto aj
	}
	bP = aA
	bQ = aB
	bR = aC
ak:
	if dj != bA {
		aA = bP
		dh = dh + -28
		di = di + 28
		bE = gM
		ad = dj
		gm = dq
		aB = bQ
		aC = bR
		goto bc
	}
	dr = bP
	aL = bQ
	ds = bR
	goto ae
dP:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dq = k2
	goto ag
do:
	dp = gL
	goto dp
dq:
	k1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dp
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = k1
	m.G0 = T + 16
	goto dP
aj:
	Fn12726(m, gZ)
	a = m.M
	bP = gY
	bQ = g0
	bR = g1
	goto ak
dH:
	if aA == 0 {
		bP = dk
		bQ = g
		bR = aD
		goto ak
	}
	gY = dk
	gZ = aC
	g0 = g
	g1 = aD
	goto aj
g:
	Fn12725(m, ah)
	a = m.M
	goto p
dN:
	gT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gU == 0 {
		goto dQ
	}
	gV = gU
	aK = gT
dR:
	Fn11599(m, aK)
	a = m.M
	Fn12085(m, aK)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	Fn12725(m, le)
	a = m.M
	gW = gV + -1
	if gW != 0 {
		gV = gW
		aK = aK + 28
		goto dR
	}
dQ:
	lf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if lf == 0 {
		goto p
	}
	ah = gT
	goto g
dM:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gS == 0 {
		goto al
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if lc == 0 {
		goto al
	}
	Fn12725(m, gS)
	a = m.M
al:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn11599(m, bO)
	a = m.M
	Fn12085(m, bO)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	Fn12725(m, ld)
	a = m.M
	ah = bO
	goto g
dL:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn11599(m, bN)
	a = m.M
	Fn12085(m, bN)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(bN)+24))
	Fn12725(m, lb)
	a = m.M
	ah = bN
	goto g
dK:
	k9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k9 == 0 {
		goto p
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = la
	goto g
dJ:
	k7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k7 == 0 {
		goto p
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = k8
	goto g
dO:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gP == 0 {
		goto dS
	}
	gQ = gP
	aJ = gO
dT:
	Fn11599(m, aJ)
	a = m.M
	Fn12085(m, aJ)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	Fn12725(m, k5)
	a = m.M
	gR = gQ + -1
	if gR != 0 {
		gQ = gR
		aJ = aJ + 28
		goto dT
	}
dS:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k6 == 0 {
		goto p
	}
	ah = gO
	goto g
af:
	bT = g4 + aL*28
	lV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(bT))) = lV
	lp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(bT)+24)) = lp
	lW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(bT)+16)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL + 1
	Fn11642(m, b+4, b+192)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if lq == -1 {
		goto ad
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = lr
	lY = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lZ
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l2
	goto q
dU:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g4 = lo
	goto af
dd:
	du = g3
	goto de
df:
	ln = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(bS))) = du
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ln
	m.G0 = U + 16
	goto dU
a8:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = dy
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = dy
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = dy
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = g7
	*(*uint16)(unsafe.Add(a, uint32(k)+49)) = uint16(g7)
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lv
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lw
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto Q
}
func Fn12287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eX, i3, b, n, z, i4, eY, i5, i6, i7, w, eZ, r, e0, q, d int32
	var ba, bb, aG, bc, e1, e2, e3, ct, e4, e5, cu, e6, i8, s, i9, ja int32
	var cv, jb, cw, e7, bd, jc, cx, cy, jd, je, be, bf, bg, jf, jg, bh int32
	var jh, cz, ji, e8, jj, jk, e9, jl, fa, cA, A, B, bi, aj, ak, t int32
	var fb, cB, fc, bj, cC, jm, fd, fe, ff, aH, cD, cE, cF, o, aI, aJ int32
	var fg, jn, bk, fh, jo, K, cG, fi, fj, jp, fk, cH, fl, cI, jq, jr int32
	var js, jt, ju, jv, fm, f, e, aK, cJ, fn, jw, fo, fp, fq, C, fr int32
	var D, fs, cK, bl, jx, L, cL, ft, fu, jy, fv, cM, fw, cN, jz, jA int32
	var jB, jC, jD, jE, bm, cO, jF, cP, cQ, fx, aL, fy, cR, cS, al, fz int32
	var jG, aM, bn, jH, N, cT, fA, fB, jI, fC, cU, fD, cV, jJ, jK, jL int32
	var jM, jN, fE, fF, jO, fG, jP, fH, cW, fI, jQ, am, cX, fJ, cY, jR int32
	var fK, aN, cZ, fL, jS, fM, fN, fO, bo, bp, jT, g, bq, br, jU, h int32
	var E, fP, F, fQ, c0, bs, jV, O, c1, fR, fS, jW, fT, c2, fU, c3 int32
	var jX, jY, jZ, j0, j1, j2, bt, c4, j3, c5, c6, fV, aO, fW, c7, c8 int32
	var an, fX, j4, aP, bu, j5, P, c9, fY, fZ, j6, f0, da, f1, db, j7 int32
	var j8, j9, ka, kb, f2, f3, kc, f4, kd, f5, dc, f6, ke, kf, bv, kg int32
	var Q, dd, f7, f8, kh, f9, de, ga, df, ki, kj, kk, kl, km, bw, kn int32
	var dg, gb, ko, bx, kp, R, dh, gc, gd, kq, ge, di, gf, dj, kr, ks int32
	var kt, ku, kv, by, kw, dk, gg, bz, bA, kx, i, bB, bC, ky, j, dl int32
	var aQ, dm, gh, u, kz, gi, ao, kA, bD, kB, S, dn, gj, gk, kC, gl int32
	var do, gm, dp, kD, kE, kF, kG, kH, v, dq, gn, kI, gp, gq, kJ, kK int32
	var kL, dr, gr, bE, kM, bF, gs, kN, T, ds, gt, gu, kO, gv, dt, gw int32
	var du, kP, kQ, kR, kS, kT, dv, gx, gy, ap, gz, dw, dx, dy, gA, kU int32
	var bG, gB, kV, U, dz, gC, gD, kW, gE, dA, gF, dB, kX, kY, kZ, k0 int32
	var k1, dC, gG, gH, V, bH, aq, gI, dD, gJ, k2, bI, gK, k3, W, dE int32
	var gL, gM, k4, gN, dF, gO, dG, k5, k6, k7, k8, k9, dH, la, gP, dI int32
	var gQ, gR, gS, G, gT, gU, dJ, bJ, bK, dK, dL, gV, gW, bL, dM, gX int32
	var gY, gZ, ar, bM, dN, g0, bN, dO, g1, bO, dP, g2, bP, dQ, g3, bQ int32
	var dR, g4, g5, g6, dS, bR, dT, g7, dU, g8, as, bS, X, bT, dV, bU int32
	var g9, ha, aR, hb, hc, hd, he, dW, aS, hf, aT, aU, hg, hh, hi, bV int32
	var dX, hj, lb, lc, bW, hk, ld, Y, dY, hl, hm, le, hn, dZ, ho, d0 int32
	var lf, lg, lh, li, lj, bX, d1, hp, d2, aV, bY, hq, hr, lk, ll, bZ int32
	var hs, lm, Z, d3, ht, hu, ln, hv, d4, hw, d5, lo, lp, lq, lr, ls int32
	var d6, hx, hy, d7, hz, hA, lt, d8, hB, d9, hC, hD, hE, ea, lu, b0 int32
	var eb, ec, b1, ed, hF, ee, lv, H, lw, b2, lx, aa, ef, hG, hH, ly int32
	var hI, eg, hJ, eh, lz, lA, lB, lC, lD, aW, lE, b3, hK, at, au, aX int32
	var b4, b5, lF, lG, hL, lH, lI, lJ, lK, hM, lL, hN, ab, ac, p, ad int32
	var av, ae, af, aw, ax, ag, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, lX, lY, lZ, l2, ei, ej, b6, ek, hO, el, hP, hQ, em, l3, l4 int32
	var x, b7, c, b8, y, b9, ay, ca, hR, az, hS, hT, k, l5, I, l6 int32
	var l7, l8, hU, en, hV, l9, cb, hW, aA, hX, hY, eo, ep, eq, ma, mb int32
	var mc, aY, aZ, cc, md, me, mf, mg, hZ, a0, a1, h0, h1, h2, l, cd int32
	var mh, J, mi, mj, mk, h3, er, h4, ml, ce, h5, aB, h6, h7, es, et int32
	var eu, mm, mn, mo, a2, a3, cf, mp, mq, mr, ms, h8, a4, a5, h9, ia int32
	var ev, ew, cg, mt, mu, mv, ib, ex, ic, id, mw, a6, ie, aC, ig, ey int32
	var ih, mx, my, ch, ii, mz, ah, ez, ij, eA, ik, mA, il, eB, eC, mB int32
	var mC, mD, mE, mF, eD, im, in, eE, eF, aD, mG, eG, eH, io, ci, ip int32
	var eI, eJ, mH, mI, mJ, mK, mL, cj, mM, ai, eK, iq, mN, ir, eL, mO int32
	var mP, mQ, mR, mS, eM, eN, is, ck, a7, it, eO, iu, cl, cm, iv, iw int32
	var ix, iy, aE, iz, iA, mT, iB, mU, iC, mV, iD, mW, eP, iE, eQ, iF int32
	var iG, iH, eR, iI, iJ, eS, mX, iK, iL, a8, iM, iN, mY, mZ, m0, m1 int32
	var aF, m2, iO, cn, m3, eT, co, eU, eV, iP, eW, iQ, iR, iS, iT, a9 int32
	var m4, iU, cp, iV, iW, cq, iX, iY, cr, iZ, i0, cs, i1, i2, m5, m6 int64
	var m7, m8, m9, na, nb int64
	_, _, _, _, _, _ = ja, jc, jh, jk, jG, j4
	eX = 0
	i3 = m.G0
	b = i3 - 1472
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == eX {
		goto ag
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i4 == 91 {
		goto ah
	}
ag:
	Fn11197(m, b+56, n, n+z)
	a = m.M
	eY = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i5 != -1 {
		w = eY
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i6 == -1 {
		goto ai
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i7
	m4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = m4
	w = 0
v:
	eZ = 19724408
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eZ
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 19757920
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 19750972
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 19741452
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 19697284
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r
	e0 = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+242)) = uint8(e0)
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(e0)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19686468
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19684364
	iU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19692168
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 4294967296
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = r
	if d == r {
		e4 = r
		e5 = eX
		goto aj
	}
	ba = b + 1364
	bb = b + 340
	aG = r
	bc = q
ak:
	e1 = q + aG
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if uint32((e2+-97)&255) < 26 {
		e3 = bc
		goto al
	}
	if e2&255 != 46 {
		goto am
	}
	e3 = e1 + 1
al:
	ct = aG + 1
	if d != ct {
		aG = ct
		bc = e3
		goto ak
	}
	e4 = ct
	e5 = ba
aj:
	ab = l0
	ac = l1
	p = b
	ad = n
	av = e4
	ae = w
	af = q
	aw = d
	ax = e5
	ag = 0
b:
	lM = *(*int32)(unsafe.Add(a, uint32(p)+1460))
	if !(uint32(lM) < 9) {
		lN = *(*int32)(unsafe.Add(a, uint32(p)+1368))
		Fn12726(m, lN)
		a = m.M
	}
	lO = *(*int32)(unsafe.Add(a, uint32(p)+1352))
	if uint32(lO) < 254 {
		goto an
	}
	lP = *(*int32)(unsafe.Add(a, uint32(p)+344))
	Fn12726(m, lP)
	a = m.M
	if ag != 0 {
		goto w
	}
ao:
	lS = *(*int32)(unsafe.Add(a, uint32(p)+56))
	lT = *(*int32)(unsafe.Add(a, uint32(p)+324))
	if lT != 0 {
		lU = *(*int32)(unsafe.Add(a, uint32(p)+328))
		Fn12726(m, lU)
		a = m.M
	}
	x = ab
	b7 = ac
	c = p
	b8 = ad
	y = aw
	b9 = ae
	ay = af
	ca = lS
ap:
	if y != 0 {
		goto aq
	}
	cn = 0
m:
	m3 = 255
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(m3)
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(cn)
	if ca < 1 {
		eT = b7
		co = c
		eU = b8
		eV = b9
		goto x
	}
	Fn12726(m, ay)
	a = m.M
	eT = b7
	co = c
	eU = b8
	eV = b9
x:
	iP = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eV^1|base.B2i32(iP == -1) != 0 {
		a9 = co
		goto c
	}
	eW = co
	iQ = eU
	iR = iP
ar:
	if iR == 0 {
		a9 = eW
		goto c
	}
	iS = eW
	iT = iQ
as:
	Fn12726(m, iT)
	a = m.M
	a9 = iS
c:
	m.G0 = a9 + 1472
	return
y:
	l3 = *(*int32)(unsafe.Add(a, uint32(b6)+56))
	if !(l3 <= 0) {
		Fn12726(m, hP)
		a = m.M
	}
	if em != -2 {
		x = ei
		b7 = ej
		c = b6
		b8 = ek
		y = hO
		b9 = el
		ay = hQ
		ca = em
		goto ap
	}
	l4 = 511
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(l4)
	eT = ej
	co = b6
	eU = ek
	eV = el
	goto x
at:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+1460))
	if !(uint32(lV) < 9) {
		lW = *(*int32)(unsafe.Add(a, uint32(b)+1368))
		Fn12726(m, lW)
		a = m.M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if !(uint32(lX) < 254) {
		lY = *(*int32)(unsafe.Add(a, uint32(b)+344))
		Fn12726(m, lY)
		a = m.M
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ei = l0
	ej = l1
	b6 = b
	ek = n
	hO = aX
	el = w
	hP = q
	hQ = l2
	em = lZ
	goto y
ah:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(n+z+-1))))
	if lF == 93 {
		goto au
	}
	lG = 1279
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(lG)
z:
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hN == -1 {
		a9 = b
		goto c
	}
	eW = b
	iQ = n
	iR = hN
	goto ar
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	w = eY
	goto v
am:
	Fn11221(m, b+1464, b+68, d, b+336, b+1360, bc, q+d-bc)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	e6 = base.B2i32(cu != d)
	if cu == d {
		ab = l0
		ac = l1
		p = b
		ad = n
		av = aG
		ae = w
		af = q
		aw = d
		ax = ba
		ag = e6
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1469)))
	if i8&1 != 0 {
		ab = l0
		ac = l1
		p = b
		ad = n
		av = aG
		ae = w
		af = q
		aw = d
		ax = ba
		ag = e6
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ja = base.B2i32(uint32(s) < 254)
	if uint32(s) < 254 {
		goto av
	}
	cv = i9
aw:
	if cv == 0 {
		goto ax
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(s) < 254 {
		goto ay
	}
	cw = jb
az:
	e7 = cv + -1
	bd = *(*int32)(unsafe.Add(a, uint32(cw+e7<<2)))
	jc = base.B2i32(bd == 46)
	if bd == 46 {
		goto aA
	}
	cx = bb
aB:
	if bd == 46 {
		goto aC
	}
	cy = s
aD:
	if bd == 46 {
		be = cy
		bf = cx
		goto n
	}
	if 254 <= uint32(s) {
		goto A
	}
	be = cy
	bf = cx
n:
	bg = be << 2
aE:
	if bg == 0 {
		goto aF
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bf+-4+bg)))
	if jf != 46 {
		bg = bg + -4
		goto aE
	}
aF:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+1460))
	jh = base.B2i32(8 < uint32(bh))
	if 8 < uint32(bh) {
		goto aG
	}
	cz = ba
aH:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+1364))
	if 8 < uint32(bh) {
		goto aI
	}
	e8 = bh
aJ:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	jk = base.B2i32(uint32(s) < 254)
	if uint32(s) < 254 {
		goto aK
	}
	e9 = jj
aL:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(s) < 254 {
		goto aM
	}
	fa = jl
aN:
	cA = 0
	A = cA
	B = cA
	bi = cu
	aj = cz
	ak = e9
	t = fa
	fb = cA
aO:
	cB = 0
	if ak == cB {
		aH = cB
		cD = cB
		cE = t
		cF = 1
		goto B
	}
	fc = 0
	bj = fc
	cC = fc
aP:
	jm = *(*int32)(unsafe.Add(a, uint32(t+cC)))
	if jm == 46 {
		goto aQ
	}
	fd = 1
	fe = cC + 4
	if ak<<2 != fe {
		bj = bj + fd
		cC = fe
		goto aP
	}
	aH = ak
	cD = ak
	cE = t
	cF = fd
B:
	if aj == cz+e8*12 {
		goto aR
	}
	o = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fb&1 == 0 {
		f = A
		e = bi
		goto o
	}
	if B&1 != 0 {
		goto aS
	}
	fg = bi + 1
	if fg != d {
		f = A
		e = fg
		goto o
	}
	ab = l0
	ac = l1
	p = b
	ad = n
	av = A
	ae = w
	af = q
	aw = d
	ax = aJ
	ag = 0
	goto b
A:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+340))
	je = *(*int32)(unsafe.Add(a, uint32(b)+344))
	be = jd
	bf = je
	goto n
ax:
	if uint32(s) < 254 {
		be = s
		bf = bb
		goto n
	}
	goto A
av:
	cv = s
	goto aw
ay:
	cw = bb
	goto az
aA:
	cx = cw
	goto aB
aC:
	cy = e7
	goto aD
aG:
	cz = jg
	goto aH
aI:
	e8 = ji
	goto aJ
aK:
	e9 = s
	goto aL
aM:
	fa = bb
	goto aN
aQ:
	ff = bj + 1
	aH = bj
	cD = ak - ff
	cE = t + ff<<2
	cF = 0
	goto B
o:
	if aJ != 0 {
		goto aT
	}
	if o == 0 {
		goto aU
	}
	aK = 0
	cJ = o
aV:
	fn = aI + aK
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if uint32((jw+-65)&255) < 26 {
		goto aW
	}
	fo = aK + 1
	if o != fo {
		aK = fo
		cJ = cJ + -1
		goto aV
	}
aU:
	if B&1 != 0 {
		goto aX
	}
	fp = 0
	fq = e + o
	if fq != d {
		aX = f
		b4 = fp
		b5 = fq
		goto d
	}
	ab = l0
	ac = l1
	p = b
	ad = n
	av = f
	ae = w
	af = q
	aw = d
	ax = aJ
	ag = fp
	goto b
aS:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if jn != A {
		goto C
	}
	bk = b + 324
	fh = 1
	jo = m.G0
	K = jo - 16
	m.G0 = K
	cG = fh + A
	if uint32(fh) <= uint32(cG) {
		goto aY
	}
	fi = 0
	Fn8633(m, fi, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8672(m, 19631636, 43, 19697376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+328))
	jv = 46
	*(*uint8)(unsafe.Add(a, uint32(ju+A))) = uint8(jv)
	fm = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fm
	f = fm
	e = bi
	goto o
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	jp = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fk = fj << 1
	if uint32(cG) < uint32(fk) {
		goto aZ
	}
	cH = cG
a0:
	fl = 8
	if uint32(fl) < uint32(cH) {
		goto a1
	}
	cI = fl
a2:
	Fn11233(m, K+4, fj, jp, cI)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if jq != 1 {
		goto a3
	}
	jr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	js = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, jr, js)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	cH = fk
	goto a0
a1:
	cI = cH
	goto a2
a3:
	jt = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = jt
	m.G0 = K + 16
	goto C
d:
	if cF != 0 {
		goto at
	}
	A = aX
	B = b4
	bi = b5
	aj = aj + 12
	ak = cD
	t = cE
	fb = 1
	goto aO
a:
	aX = at
	b4 = 1
	b5 = au
	goto d
e:
	hK = b3 + o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hK
	at = hK
	au = e
	goto a
p:
	if o == 0 {
		b3 = aW
		goto e
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, lE+aW, aI, o)
	b3 = aW
	goto e
D:
	b2 = b + 324
	lx = m.G0
	aa = lx - 16
	m.G0 = aa
	ef = o + f
	if uint32(o) <= uint32(ef) {
		goto a4
	}
	hG = 0
	Fn8633(m, hG, hG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 3 < uint32(kM-bE) {
		dv = bE
		goto F
	}
	bF = b + 324
	gs = 4
	kN = m.G0
	T = kN - 16
	m.G0 = T
	ds = gs + bE
	if uint32(gs) <= uint32(ds) {
		goto a5
	}
	gt = 0
	Fn8633(m, gt, gt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if aH == 0 {
		at = dl
		au = e
		goto a
	}
	aQ = dl
	dm = t
	gh = am
a6:
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	kz = base.B2i32(uint32(u) < 128)
	if kz == 0 {
		goto a7
	}
	ao = 1
H:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ao) <= uint32(kA-aQ) {
		goto I
	}
	bD = b + 324
	kB = m.G0
	S = kB - 16
	m.G0 = S
	dn = ao + aQ
	if uint32(ao) <= uint32(dn) {
		goto a8
	}
	gj = 0
	Fn8633(m, gj, gj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bB = 0
	bC = 19697328
	ky = m.G0
	j = ky - 32
	m.G0 = j
	if uint32(d) < uint32(bB) {
		goto ba
	}
	if uint32(d) < uint32(E) {
		goto bb
	}
	cs = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bB) <= uint32(E) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cs | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cs | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778123, j+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bz = 0
	bA = 19697312
	kx = m.G0
	i = kx - 32
	m.G0 = i
	if uint32(d) < uint32(bz) {
		goto be
	}
	if uint32(d) < uint32(C) {
		goto bf
	}
	cr = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bz) <= uint32(C) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cr | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cr | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	am = aH << 2
	if aH == 0 {
		goto J
	}
	cX = t + am
	fJ = am
	cY = t
bh:
	jR = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 128 <= uint32(jR) {
		goto bi
	}
	fK = fJ + -4
	if fK == 0 {
		goto J
	}
	fJ = fK
	cY = cY + 4
	goto bh
aX:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(jQ-f) < uint32(o) {
		goto D
	}
	if o != 0 {
		aW = f
		goto p
	}
	b3 = f
	goto e
aW:
	if B&1 != 0 {
		fr = aI
		D = aK
		fs = e
		goto bj
	}
	C = aK + e
	if uint32(d) < uint32(C) {
		goto bd
	}
	fr = q
	D = C
	fs = C
bj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(D) <= uint32(cK-f) {
		goto bk
	}
	bl = b + 324
	jx = m.G0
	L = jx - 16
	m.G0 = L
	cL = D + f
	if uint32(D) <= uint32(cL) {
		goto bl
	}
	ft = 0
	Fn8633(m, ft, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fx = cP + D
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fx
	aL = fx
	fy = cJ
	cR = fn
	cS = cQ
bm:
	al = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	if uint32((al+-65)&255) < 26 {
		goto bn
	}
	fz = 0
bo:
	jG = base.B2i32(-1 < al)
	if -1 < al {
		goto bp
	}
	aM = 2
bq:
	if uint32(aM) <= uint32(cS-aL) {
		fE = cS
		goto K
	}
	bn = b + 324
	jH = m.G0
	N = jH - 16
	m.G0 = N
	cT = aM + aL
	if uint32(aM) <= uint32(cT) {
		goto br
	}
	fA = 0
	Fn8633(m, fA, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if D == 0 {
		cP = bm
		cQ = cO
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, jF+bm, fr, D)
	cP = bm
	cQ = cO
	goto q
bk:
	if D == 0 {
		cP = f
		cQ = cK
		goto q
	}
	bm = f
	cO = cK
	goto L
bs:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bm = jE
	cO = jD
	goto L
bl:
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	jy = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fv = fu << 1
	if uint32(cL) < uint32(fv) {
		goto bt
	}
	cM = cL
bu:
	fw = 8
	if uint32(fw) < uint32(cM) {
		goto bv
	}
	cN = fw
bw:
	Fn11233(m, L+4, fu, jy, cN)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jz != 1 {
		goto bx
	}
	jA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, jA, jB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cM = fv
	goto bu
bv:
	cN = cM
	goto bw
bx:
	jC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = jC
	m.G0 = L + 16
	goto bs
bn:
	fz = 32
	goto bo
K:
	fF = fz | al
	jO = *(*int32)(unsafe.Add(a, uint32(b)+328))
	fG = jO + aL
	if -1 < al {
		fH = fF
		goto by
	}
	jP = fF & 191
	*(*uint8)(unsafe.Add(a, uint32(fG)+1)) = uint8(jP)
	fH = int32(uint32(al&192)>>6) | -64
by:
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(fH)
	cW = aM + aL
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cW
	fI = fy + -1
	if fI != 0 {
		aL = cW
		fy = fI
		cR = cR + 1
		cS = fE
		goto bm
	}
	at = cW
	au = fs
	goto a
bp:
	aM = 1
	goto bq
bz:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	fE = jN
	goto K
br:
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	jI = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fC = fB << 1
	if uint32(cT) < uint32(fC) {
		goto bA
	}
	cU = cT
bB:
	fD = 8
	if uint32(fD) < uint32(cU) {
		goto bC
	}
	cV = fD
bD:
	Fn11233(m, N+4, fB, jI, cV)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jJ != 1 {
		goto bE
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, jK, jL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cU = fC
	goto bB
bC:
	cV = cU
	goto bD
bE:
	jM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = jM
	m.G0 = N + 16
	goto bz
bF:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(e) <= uint32(ko-f) {
		goto bG
	}
	bx = b + 324
	kp = m.G0
	R = kp - 16
	m.G0 = R
	dh = e + f
	if uint32(e) <= uint32(dh) {
		goto bH
	}
	gc = 0
	Fn8633(m, gc, gc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(e) <= uint32(kf-f) {
		goto bJ
	}
	bv = b + 324
	kg = m.G0
	Q = kg - 16
	m.G0 = Q
	dd = e + f
	if uint32(e) <= uint32(dd) {
		goto bK
	}
	f7 = 0
	Fn8633(m, f7, f7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ke-f) < uint32(o) {
		goto D
	}
	if o != 0 {
		aW = f
		goto p
	}
	b3 = f
	goto e
bM:
	if B&1 != 0 {
		fP = aI
		F = aN
		fQ = e
		goto bN
	}
	E = aN + e
	if uint32(d) < uint32(E) {
		goto a9
	}
	fP = q
	F = E
	fQ = E
bN:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(F) <= uint32(c0-f) {
		goto bO
	}
	bs = b + 324
	jV = m.G0
	O = jV - 16
	m.G0 = O
	c1 = F + f
	if uint32(F) <= uint32(c1) {
		goto bP
	}
	fR = 0
	Fn8633(m, fR, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if B&1 != 0 {
		bE = f
		goto E
	}
	if uint32(e) <= uint32(d) {
		goto bI
	}
	bq = 0
	br = 19697344
	jU = m.G0
	h = jU - 32
	m.G0 = h
	if uint32(d) < uint32(bq) {
		goto bR
	}
	if uint32(d) < uint32(e) {
		goto bS
	}
	cq = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bq) <= uint32(e) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cq | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cq | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778123, h+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if B&1 != 0 {
		dl = f
		goto G
	}
	if uint32(e) <= uint32(d) {
		goto bF
	}
	bo = 0
	bp = 19697360
	jT = m.G0
	g = jT - 32
	m.G0 = g
	if uint32(d) < uint32(bo) {
		goto bU
	}
	if uint32(d) < uint32(e) {
		goto bV
	}
	cp = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bo) <= uint32(e) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cp | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cp | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if aJ != 1 {
		goto bQ
	}
	if o == 0 {
		goto bX
	}
	aN = 0
	cZ = o
bY:
	fL = aI + aN
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if uint32((jS+-65)&255) < 26 {
		goto bM
	}
	fM = aN + 1
	if o != fM {
		aN = fM
		cZ = cZ + -1
		goto bY
	}
bX:
	if B&1 != 0 {
		goto bL
	}
	fN = 0
	fO = e + o
	if fO != d {
		aX = f
		b4 = fN
		b5 = fO
		goto d
	}
	ab = l0
	ac = l1
	p = b
	ad = n
	av = f
	ae = w
	af = q
	aw = d
	ax = aJ
	ag = fN
	goto b
bW:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cp | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cp | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	iW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = iW | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = iW | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	iV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = iV | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = iV | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cq | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cq | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	iY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = iY | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = iY | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	iX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = iX | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = iX | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fV = c5 + F
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fV
	aO = fV
	fW = cZ
	c7 = fL
	c8 = c6
bZ:
	an = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	if uint32((an+-65)&255) < 26 {
		goto b0
	}
	fX = 0
b1:
	j4 = base.B2i32(-1 < an)
	if -1 < an {
		goto b2
	}
	aP = 2
b3:
	if uint32(aP) <= uint32(c8-aO) {
		f2 = c8
		goto M
	}
	bu = b + 324
	j5 = m.G0
	P = j5 - 16
	m.G0 = P
	c9 = aP + aO
	if uint32(aP) <= uint32(c9) {
		goto b4
	}
	fY = 0
	Fn8633(m, fY, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F == 0 {
		c5 = bt
		c6 = c4
		goto r
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, j3+bt, fP, F)
	c5 = bt
	c6 = c4
	goto r
bO:
	if F == 0 {
		c5 = f
		c6 = c0
		goto r
	}
	bt = f
	c4 = c0
	goto N
b5:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bt = j2
	c4 = j1
	goto N
bP:
	fS = *(*int32)(unsafe.Add(a, uint32(bs)))
	jW = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fT = fS << 1
	if uint32(c1) < uint32(fT) {
		goto b6
	}
	c2 = c1
b7:
	fU = 8
	if uint32(fU) < uint32(c2) {
		goto b8
	}
	c3 = fU
b9:
	Fn11233(m, O+4, fS, jW, c3)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jX != 1 {
		goto ca
	}
	jY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, jY, jZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	c2 = fT
	goto b7
b8:
	c3 = c2
	goto b9
ca:
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = c3
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = j0
	m.G0 = O + 16
	goto b5
b0:
	fX = 32
	goto b1
M:
	f3 = fX | an
	kc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	f4 = kc + aO
	if -1 < an {
		f5 = f3
		goto cb
	}
	kd = f3 & 191
	*(*uint8)(unsafe.Add(a, uint32(f4)+1)) = uint8(kd)
	f5 = int32(uint32(an&192)>>6) | -64
cb:
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(f5)
	dc = aP + aO
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dc
	f6 = fW + -1
	if f6 == 0 {
		at = dc
		au = fQ
		goto a
	}
	aO = dc
	fW = f6
	c7 = c7 + 1
	c8 = f2
	goto bZ
b2:
	aP = 1
	goto b3
cc:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+324))
	f2 = kb
	goto M
b4:
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	j6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	f0 = fZ << 1
	if uint32(c9) < uint32(f0) {
		goto cd
	}
	da = c9
ce:
	f1 = 8
	if uint32(f1) < uint32(da) {
		goto cf
	}
	db = f1
cg:
	Fn11233(m, P+4, fZ, j6, db)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j7 != 1 {
		goto ch
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, j8, j9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	da = f0
	goto ce
cf:
	db = da
	goto cg
ch:
	ka = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bu))) = db
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ka
	m.G0 = P + 16
	goto cc
s:
	gb = dg + e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gb
	bE = gb
	goto E
O:
	if e == 0 {
		dg = bw
		goto s
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, kn+bw, q, e)
	dg = bw
	goto s
bJ:
	if e == 0 {
		dg = f
		goto s
	}
	bw = f
	goto O
ci:
	km = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bw = km
	goto O
bK:
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	kh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	f9 = f8 << 1
	if uint32(dd) < uint32(f9) {
		goto cj
	}
	de = dd
ck:
	ga = 8
	if uint32(ga) < uint32(de) {
		goto cl
	}
	df = ga
cm:
	Fn11233(m, Q+4, f8, kh, df)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ki != 1 {
		goto cn
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, kj, kk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	de = f9
	goto ck
cl:
	df = de
	goto cm
cn:
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(bv))) = df
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = kl
	m.G0 = Q + 16
	goto ci
t:
	gg = dk + e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gg
	dl = gg
	goto G
P:
	if e == 0 {
		dk = by
		goto t
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+328))
	base.MemoryCopy(m, kw+by, q, e)
	dk = by
	goto t
bG:
	if e == 0 {
		dk = f
		goto t
	}
	by = f
	goto P
co:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+332))
	by = kv
	goto P
bH:
	gd = *(*int32)(unsafe.Add(a, uint32(bx)))
	kq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ge = gd << 1
	if uint32(dh) < uint32(ge) {
		goto cp
	}
	di = dh
cq:
	gf = 8
	if uint32(gf) < uint32(di) {
		goto cr
	}
	dj = gf
cs:
	Fn11233(m, R+4, gd, kq, dj)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if kr != 1 {
		goto ct
	}
	ks = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, ks, kt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	di = ge
	goto cq
cr:
	dj = di
	goto cs
ct:
	ku = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dj
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ku
	m.G0 = R + 16
	goto co
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cr | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cr | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	i0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = i0 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = i0 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	iZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iZ | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iZ | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cs | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cs | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	i2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = i2 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = i2 | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778798, j+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	i1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = i1 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = i1 | base.I64_extend_i32_u(j+8)
	Fn8594(m, 16778741, j+16, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if !(2048 <= uint32(u)) {
		ao = 2
		goto H
	}
	if uint32(u) < 65536 {
		goto cu
	}
	gi = 4
cv:
	ao = gi
	goto H
cu:
	gi = 3
	goto cv
I:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	v = kH + aQ
	if uint32(u) < 128 {
		goto cw
	}
	dq = u&63 | -128
	gn = int32(uint32(u) >> 6)
	if 2048 <= uint32(u) {
		goto cx
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(dq)
	kI = gn | 192
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(kI)
u:
	dr = ao + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dr
	gr = gh + -4
	if gr == 0 {
		at = dr
		au = e
		goto a
	}
	aQ = dr
	dm = dm + 4
	gh = gr
	goto a6
a8:
	gk = *(*int32)(unsafe.Add(a, uint32(bD)))
	kC = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gl = gk << 1
	if uint32(dn) < uint32(gl) {
		goto cy
	}
	do = dn
cz:
	gm = 8
	if uint32(gm) < uint32(do) {
		goto cA
	}
	dp = gm
cB:
	Fn11233(m, S+4, gk, kC, dp)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if kD != 1 {
		goto cC
	}
	kE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, kE, kF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	do = gl
	goto cz
cA:
	dp = do
	goto cB
cC:
	kG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dp
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = kG
	m.G0 = S + 16
	goto I
cw:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
	goto u
cx:
	gp = int32(uint32(u) >> 12)
	gq = gn&63 | -128
	if !(65535 < uint32(u)) {
		*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(dq)
		*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(gq)
		kJ = gp | 224
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(kJ)
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(gq)
	kK = gp&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(kK)
	kL = int32(uint32(u)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(kL)
	goto u
F:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(gx+dv))) = 757952120
	gy = dv + 4
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gy
	ap = gy
	gz = am
	dw = t
	dx = gx
	dy = 0
cD:
	gA = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 128 <= uint32(gA) {
		V = ap
		bH = dx
		aq = dy
		goto Q
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if kU != ap {
		dC = dx
		goto R
	}
	bG = b + 324
	gB = 1
	kV = m.G0
	U = kV - 16
	m.G0 = U
	dz = gB + ap
	if uint32(gB) <= uint32(dz) {
		goto cE
	}
	gC = 0
	Fn8633(m, gC, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dv = kT
	goto F
a5:
	gu = *(*int32)(unsafe.Add(a, uint32(bF)))
	kO = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gv = gu << 1
	if uint32(ds) < uint32(gv) {
		goto cG
	}
	dt = ds
cH:
	gw = 8
	if uint32(gw) < uint32(dt) {
		goto cI
	}
	du = gw
cJ:
	Fn11233(m, T+4, gu, kO, du)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if kP != 1 {
		goto cK
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, kQ, kR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	dt = gv
	goto cH
cI:
	du = dt
	goto cJ
cK:
	kS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = du
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = kS
	m.G0 = T + 16
	goto cF
cL:
	dD = am + -4
	if 15412 < uint32(dD) {
		goto cM
	}
	gJ = int32(uint32(dD) >> 2)
	if aq == 0 {
		dI = V
		gQ = bH
		goto S
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if k2 != V {
		dH = bH
		goto T
	}
	bI = b + 324
	gK = 1
	k3 = m.G0
	W = k3 - 16
	m.G0 = W
	dE = gK + V
	if uint32(gK) <= uint32(dE) {
		goto cN
	}
	gL = 0
	Fn8633(m, gL, gL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gI = gz + -4
	if gI != 0 {
		ap = V
		gz = gI
		dw = dw + 4
		dx = bH
		dy = aq
		goto cD
	}
	goto cL
R:
	*(*uint8)(unsafe.Add(a, uint32(dC+ap))) = uint8(gA)
	gG = 1
	gH = ap + gG
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gH
	V = gH
	bH = dC
	aq = dy + gG
	goto Q
cO:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dC = k1
	goto R
cE:
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	kW = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gE = gD << 1
	if uint32(dz) < uint32(gE) {
		goto cP
	}
	dA = dz
cQ:
	gF = 8
	if uint32(gF) < uint32(dA) {
		goto cR
	}
	dB = gF
cS:
	Fn11233(m, U+4, gD, kW, dB)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if kX != 1 {
		goto cT
	}
	kY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn8633(m, kY, kZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	dA = gE
	goto cQ
cR:
	dB = dA
	goto cS
cT:
	k0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dB
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = k0
	m.G0 = U + 16
	goto cO
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19758228))
	lv = m.G0
	H = lv - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = b + 1464
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 16780024
	lw = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+28)) = uint16(lw)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19758236
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = H + 12
	Fn11145(m, H+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if uint32(gJ) < uint32(aq) {
		at = dI
		au = e
		goto a
	}
	gR = dI
	gS = 72
	G = 128
	gT = gQ
	gU = 0
	dJ = aq
cU:
	bJ = t + 4
	bK = dD
	dK = t
	dL = am
cV:
	if dL == 0 {
		goto cW
	}
	gV = -4
	gW = 4
	bL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = dK + gW
	if uint32(bL) < uint32(G) {
		bJ = bJ + gW
		bK = bK + gV
		dK = dM
		dL = dL + gV
		goto cV
	}
	if dM == cX {
		as = bL
		goto U
	}
	gX = cX - dM
	if uint32(gX) < 16 {
		g4 = 0
		g5 = bL
		goto cX
	}
	gY = 2
	gZ = 0
	ar = bJ
	bM = bL
cY:
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(bM) < uint32(dN) {
		goto cZ
	}
	g0 = dN
c0:
	if uint32(dN) < uint32(G) {
		goto c1
	}
	bN = g0
c2:
	dO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(bN) < uint32(dO) {
		goto c3
	}
	g1 = dO
c4:
	if uint32(dO) < uint32(G) {
		goto c5
	}
	bO = g1
c6:
	dP = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if uint32(bO) < uint32(dP) {
		goto c7
	}
	g2 = dP
c8:
	if uint32(dP) < uint32(G) {
		goto c9
	}
	bP = g2
da:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if uint32(bP) < uint32(dQ) {
		goto db
	}
	g3 = dQ
dc:
	if uint32(dQ) < uint32(G) {
		goto dd
	}
	bQ = g3
de:
	dR = gZ + 4
	if int32(uint32(bK)>>(uint(gY)%32))&1073741820 != dR {
		gZ = dR
		ar = ar + 16
		bM = bQ
		goto cY
	}
	if int32(uint32(gX)>>(uint(gY)%32))&3 == 0 {
		as = bQ
		goto U
	}
	g4 = dR
	g5 = bQ
cX:
	g6 = bK & 12
	dS = bJ + g4<<2
	bR = g5
df:
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if uint32(bR) < uint32(dT) {
		goto dg
	}
	g7 = dT
dh:
	if uint32(dT) < uint32(G) {
		goto di
	}
	dU = g7
dj:
	g8 = g6 + -4
	if g8 != 0 {
		g6 = g8
		dS = dS + 4
		bR = dU
		goto df
	}
	as = dU
U:
	bS = gR
	X = gS
	bT = gT
	dV = t
	bU = dJ
	g9 = (as-G)*(dJ+1) + gU
dk:
	ha = *(*int32)(unsafe.Add(a, uint32(dV)))
	aR = g9 + base.B2i32(uint32(ha) < uint32(as))
	if ha != as {
		b0 = bS
		eb = X
		ec = bT
		b1 = bU
		ed = aR
		goto V
	}
	hb = 36
	hc = 26
	hd = X + hc
	if uint32(hb) < uint32(hd) {
		goto dl
	}
	he = hc
dm:
	if uint32(X) < 36 {
		goto dn
	}
	dW = 1
do:
	if uint32(dW) <= uint32(aR) {
		goto dp
	}
	aV = bS
	bY = aR
	hq = bT
dq:
	if 26 <= uint32(bY) {
		goto dr
	}
	hr = 97
ds:
	lk = hr + bY
	ll = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ll != aV {
		d6 = hq
		goto W
	}
	bZ = b + 324
	hs = 1
	lm = m.G0
	Z = lm - 16
	m.G0 = Z
	d3 = hs + aV
	if uint32(hs) <= uint32(d3) {
		goto dt
	}
	ht = 0
	Fn8633(m, ht, ht)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	la = 45
	*(*uint8)(unsafe.Add(a, uint32(dH+V))) = uint8(la)
	gP = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gP
	dI = gP
	gQ = dH
	goto S
du:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dH = k9
	goto T
cN:
	gM = *(*int32)(unsafe.Add(a, uint32(bI)))
	k4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	gN = gM << 1
	if uint32(dE) < uint32(gN) {
		goto dv
	}
	dF = dE
dw:
	gO = 8
	if uint32(gO) < uint32(dF) {
		goto dx
	}
	dG = gO
dy:
	Fn11233(m, W+4, gM, k4, dG)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if k5 != 1 {
		goto dz
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, k6, k7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	dF = gN
	goto dw
dx:
	dG = dF
	goto dy
dz:
	k8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = k8
	m.G0 = W + 16
	goto du
cW:
	Fn8672(m, 19631636, 43, 19697436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn8594(m, 19697468, 29, 19697484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	g0 = bM
	goto c0
c1:
	bN = bM
	goto c2
c3:
	g1 = bN
	goto c4
c5:
	bO = bN
	goto c6
c7:
	g2 = bO
	goto c8
c9:
	bP = bO
	goto da
db:
	g3 = bP
	goto dc
dd:
	bQ = bP
	goto de
dg:
	g7 = bR
	goto dh
di:
	dU = bR
	goto dj
dB:
	ee = 1
	if uint32(gJ) < uint32(b1) {
		aX = b0
		b4 = ee
		b5 = e
		goto d
	}
	gR = b0
	gS = eb
	G = as + ee
	gT = ec
	gU = ed + ee
	dJ = b1
	goto cU
V:
	hF = dV + 4
	if hF != cX {
		bS = b0
		X = eb
		bT = ec
		dV = hF
		bU = b1
		g9 = ed
		goto dk
	}
	goto dB
dp:
	aS = bS
	hf = aR
	aT = 72
	aU = dW
	hg = bT
dC:
	if aU == 36 {
		goto dD
	}
	hh = hf - aU
	hi = 36 - aU
	bV = base.I32_div_u_s(hh, hi)
	dX = hh - bV*hi + aU
	if 26 <= uint32(dX) {
		goto dE
	}
	hj = 97
dF:
	lb = hj + dX
	lc = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if aS != lc {
		bX = hg
		goto X
	}
	bW = b + 324
	hk = 1
	ld = m.G0
	Y = ld - 16
	m.G0 = Y
	dY = hk + aS
	if uint32(hk) <= uint32(dY) {
		goto dG
	}
	hl = 0
	Fn8633(m, hl, hl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	he = hb - X
	goto dm
dn:
	dW = he
	goto do
dH:
	Fn8594(m, 19697468, 29, 19697484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	if 36 <= uint32(dX) {
		goto dH
	}
	hj = 22
	goto dF
dD:
	Fn8594(m, 19631972, 115, 19697452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*uint8)(unsafe.Add(a, uint32(bX+aS))) = uint8(lb)
	d1 = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d1
	if uint32(aT) < uint32(hd) {
		goto dI
	}
	hp = 26
dJ:
	if uint32(X) < uint32(aT) {
		goto dK
	}
	d2 = 1
dL:
	if uint32(bV) < uint32(d2) {
		aV = d1
		bY = bV
		hq = bX
		goto dq
	}
	aS = d1
	hf = bV
	aT = aT + 36
	aU = d2
	hg = bX
	goto dC
dM:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bX = lj
	goto X
dG:
	hm = *(*int32)(unsafe.Add(a, uint32(bW)))
	le = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	hn = hm << 1
	if uint32(dY) < uint32(hn) {
		goto dN
	}
	dZ = dY
dO:
	ho = 8
	if uint32(ho) < uint32(dZ) {
		goto dP
	}
	d0 = ho
dQ:
	Fn11233(m, Y+4, hm, le, d0)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if lf != 1 {
		goto dR
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, lg, lh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	dZ = hn
	goto dO
dP:
	d0 = dZ
	goto dQ
dR:
	li = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(bW))) = d0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = li
	m.G0 = Y + 16
	goto dM
dI:
	hp = 0 - X + aT
	goto dJ
dK:
	d2 = hp
	goto dL
dr:
	if 36 <= uint32(bY) {
		goto dA
	}
	hr = 22
	goto ds
W:
	*(*uint8)(unsafe.Add(a, uint32(d6+aV))) = uint8(lk)
	hx = 1
	hy = aV + hx
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hy
	d7 = bU + hx
	if d7 == 0 {
		goto dS
	}
	if bU == aq {
		goto dT
	}
	hz = 2
dU:
	hA = base.I32_div_u_s(aR, hz)
	lt = base.I32_div_u_s(hA, d7)
	d8 = hA + lt
	if 456 <= uint32(d8) {
		goto dV
	}
	hE = 0
	ea = d8
dW:
	lu = base.I32_div_u_s(ea*36&65532, (ea+38)&65535)
	b0 = hy
	eb = hE + lu
	ec = d6
	b1 = d7
	ed = 0
	goto V
dX:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d6 = ls
	goto W
dt:
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ln = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hv = hu << 1
	if uint32(d3) < uint32(hv) {
		goto dY
	}
	d4 = d3
dZ:
	hw = 8
	if uint32(hw) < uint32(d4) {
		goto d0
	}
	d5 = hw
d1:
	Fn11233(m, Z+4, hu, ln, d5)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if lo != 1 {
		goto d2
	}
	lp = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn8633(m, lp, lq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	d4 = hv
	goto dZ
d0:
	d5 = d4
	goto d1
d2:
	lr = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d5
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = lr
	m.G0 = Z + 16
	goto dX
dV:
	hB = 0
	d9 = d8
d3:
	hC = hB + 36
	hD = base.I32_div_u_s(d9, int32(35))
	if 15959 < uint32(d9) {
		hB = hC
		d9 = hD
		goto d3
	}
	hE = hC
	ea = hD
	goto dW
dS:
	Fn8594(m, 19762028, 51, 19758128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	hz = 700
	goto dU
d4:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aW = lD
	goto p
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(b2)))
	ly = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	hI = hH << 1
	if uint32(ef) < uint32(hI) {
		goto d5
	}
	eg = ef
d6:
	hJ = 8
	if uint32(hJ) < uint32(eg) {
		goto d7
	}
	eh = hJ
d8:
	Fn11233(m, aa+4, hH, ly, eh)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lz != 1 {
		goto d9
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn8633(m, lA, lB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	eg = hI
	goto d6
d7:
	eh = eg
	goto d8
d9:
	lC = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(b2))) = eh
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = lC
	m.G0 = aa + 16
	goto d4
au:
	hL = z + -1
	if hL == 0 {
		goto ea
	}
	lH = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if lH <= -65 {
		goto eb
	}
	Fn12299(m, b+336, n+1, z+-2)
	a = m.M
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	if lI == 0 {
		goto ec
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+337)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(lJ)
	lK = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lK)
	goto z
eb:
	Fn11158(m, n, z, 1, hL, 20105528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Fn11158(m, n, z, 1, 0, 20105528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	hM = b + 337
	m5 = *(*int64)(unsafe.Add(a, uint32(hM)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(hM)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = m6
	lL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(lL)
	goto z
w:
	lQ = *(*int32)(unsafe.Add(a, uint32(p)+324))
	if lQ != 0 {
		lR = *(*int32)(unsafe.Add(a, uint32(p)+328))
		Fn12726(m, lR)
		a = m.M
	}
	ei = ab
	ej = ac
	b6 = p
	ek = ad
	hO = av
	el = ae
	hP = af
	hQ = ax
	em = -2
	goto y
an:
	if ag == 0 {
		goto ao
	}
	goto w
aq:
	hR = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(hR)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = y
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = az
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(hR)
	hS = 46
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = hS
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = hS
	hT = c + 48
	k = c + 336
	l5 = m.G0
	I = l5 - 16
	m.G0 = I
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+37)))
	if l6 == az {
		goto ed
	}
	a0 = az
	a1 = az
f:
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(hT))) = a0
	m.G0 = I + 16
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h0 == 0 {
		goto ee
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h1 != 0 {
		ev = h0
		ew = h1
		goto ef
	}
	h2 = c + 40
	l = c + 336
	cd = 0
	mh = m.G0
	J = mh - 16
	m.G0 = J
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+37)))
	if mi == cd {
		goto eg
	}
	a4 = cd
	a5 = cd
g:
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(h2))) = a4
	m.G0 = J + 16
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h9 == 0 {
		goto Y
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ia == 0 {
		goto Y
	}
	ev = h9
	ew = ia
ef:
	cg = 0
eh:
	if ew == cg {
		goto Z
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(ev+cg))))
	if uint32((mt+-48)&255) < 10 {
		cg = cg + 1
		goto eh
	}
	Fn12301(m, c+32, ev, ew)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if mu != 2 {
		goto Z
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ca
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mv)
aa:
	m2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	iO = 0
	if b9&base.B2i32(iO < m2) == iO {
		a9 = c
		goto c
	}
	iS = c
	iT = b8
	goto as
ed:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if l7 != 0 {
		goto ei
	}
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(l8)
	Fn12300(m, I+8, k)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hU == 0 {
		hV = az
		goto ej
	}
	en = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if en != 0 {
		a0 = hU
		a1 = en
		goto f
	}
	hV = en
ej:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+37)))
	if l9 == 1 {
		a0 = 0
		a1 = hV
		goto f
	}
ei:
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(hW) < uint32(aA) {
		goto h
	}
	hX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hY = c + 356
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	ep = eo + -1
	eq = hW
ek:
	if uint32(hX) < uint32(eq) {
		goto h
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(hY+ep))))
	Fn11171(m, I, ma, cb+aA, eq-aA)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(I)))
	if mb != 1 {
		goto el
	}
	mc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aY = mc + aA
	if uint32(aY) < uint32(ep) {
		goto i
	}
	aZ = aY - ep
	cc = aZ + eo
	if uint32(cc) < uint32(aZ) {
		goto i
	}
	if uint32(hX) < uint32(cc) {
		goto i
	}
	md = Fn12675(m, cb+aZ, hY, eo)
	a = m.M
	if md != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aZ
	me = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aZ
	a0 = cb + cc
	a1 = me - cc
	goto f
h:
	mf = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+37)) = uint8(mf)
	mg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a0 = cb + hZ
	a1 = mg - hZ
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aY
	if uint32(aA) <= uint32(aY) {
		eq = aY
		goto ek
	}
	goto h
el:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA
	goto h
em:
	if eF == 0 {
		cn = eE
		goto m
	}
	Fn12726(m, aD)
	a = m.M
	cn = eE
	goto m
ab:
	m1 = m.G0
	aF = m1 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(aF))) = 20106488
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aF)
	Fn8594(m, 16780778, aF+8, 20106516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if mZ != 0 {
		m0 = *(*int32)(unsafe.Add(a, uint32(c)+340))
		Fn12726(m, m0)
		a = m.M
	}
	cn = 3
	goto m
ac:
	if eF != 0 {
		Fn12726(m, aD)
		a = m.M
	}
	if ck == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	it = -1
	eO = ck + it
	iu = eO << 2
	cl = *(*int32)(unsafe.Add(a, uint32(a7+iu)))
	if uint32(int32(uint32(it)>>(uint(eO<<3)%32))) < uint32(cl) {
		goto j
	}
	cm = 0
en:
	if iu != cm {
		goto eo
	}
	if eO == 0 {
		a8 = cl
		goto ad
	}
	iv = (ck + 1073741822) & 1073741823
	iw = iv + 1
	ix = 3
	iy = iw & ix
	if uint32(ix) <= uint32(iv) {
		goto ep
	}
	iF = a7
	iG = cl
	iH = 0
eq:
	eR = iF
	iI = iG
	iJ = iy
	eS = 24 - iH<<3
er:
	mX = *(*int32)(unsafe.Add(a, uint32(eR)))
	iK = int32(int64(mX<<(uint(eS&24)%32)) + int64(iI))
	iL = iJ + -1
	if iL != 0 {
		eR = eR + 4
		iI = iK
		iJ = iL
		eS = eS + -8
		goto er
	}
	a8 = iK
ad:
	Fn12726(m, a7)
	a = m.M
	iM = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(iM)
	iN = 8
	*(*int32)(unsafe.Add(a, uint32(x)+1)) = int32(uint32((a8^base.I32_rotr(a8, int32(16)))&-16711936)>>(uint(iN)%32)) ^ base.I32_rotr(a8, iN)
	if ca < iM {
		goto aa
	}
	Fn12726(m, ay)
	a = m.M
	goto aa
es:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn8672(m, 19631636, 43, 20106580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ib = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(ib)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ex
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ib)
	ic = 46
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ic
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ic
	Fn9372(m, c+24, c+68)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if id == ex {
		goto ab
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = Fn12723(m, 32)
	a = m.M
	if a6 == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = mw
	*(*int32)(unsafe.Add(a, uint32(a6))) = id
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1368)) = ie
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 4
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = nb
	aC = ie
	ig = a6
	ey = 12
et:
	Fn9372(m, c+16, c+336)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ih == 0 {
		goto eu
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	my = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	if aC != my {
		eD = ig
		goto ae
	}
	ch = c + 1360
	ii = 1
	mz = m.G0
	ah = mz - 16
	m.G0 = ah
	ez = ii + aC
	if uint32(ii) <= uint32(ez) {
		goto ev
	}
	ij = 0
	Fn8633(m, ij, ij)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if mj != 0 {
		goto ew
	}
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(mk)
	Fn12300(m, J+8, l)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h3 == 0 {
		h4 = cd
		goto ex
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if er != 0 {
		a4 = h3
		a5 = er
		goto g
	}
	h4 = er
ex:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l)+37)))
	if ml == 1 {
		a4 = 0
		a5 = h4
		goto g
	}
ew:
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(h5) < uint32(aB) {
		goto k
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	h7 = c + 356
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	et = es + -1
	eu = h5
ey:
	if uint32(h6) < uint32(eu) {
		goto k
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(h7+et))))
	Fn11171(m, J, mm, ce+aB, eu-aB)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(J)))
	if mn != 1 {
		goto ez
	}
	mo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a2 = mo + aB
	if uint32(a2) < uint32(et) {
		goto l
	}
	a3 = a2 - et
	cf = a3 + es
	if uint32(cf) < uint32(a3) {
		goto l
	}
	if uint32(h6) < uint32(cf) {
		goto l
	}
	mp = Fn12675(m, ce+a3, h7, es)
	a = m.M
	if mp != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a3
	mq = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = a3
	a4 = ce + cf
	a5 = mq - cf
	goto g
k:
	mr = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+37)) = uint8(mr)
	ms = *(*int32)(unsafe.Add(a, uint32(l)+32))
	h8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	a4 = ce + h8
	a5 = ms - h8
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a2
	if uint32(aB) <= uint32(a2) {
		eu = a2
		goto ey
	}
	goto k
ez:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	goto k
eu:
	eE = 3
	eF = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	mG = *(*int32)(unsafe.Add(a, uint32(aD+aC<<(uint(eE)%32)+-4)))
	eG = aC - base.B2i32(mG == 0)
	if 4 < uint32(eG) {
		goto em
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eH
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 17179869184
	if eG == eH {
		ck = eH
		goto ac
	}
	io = 0
	ci = aD
	ip = 4
	eI = io
	eJ = io
eA:
	mH = *(*int32)(unsafe.Add(a, uint32(ci)))
	mI = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	Fn12301(m, c+8, mH, mI)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch mJ {
	case 0, 2:
		goto eB
	default:
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if eJ != mL {
		eM = ip
		goto af
	}
	cj = c + 336
	mM = m.G0
	ai = mM - 16
	m.G0 = ai
	eK = 4
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	mN = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ir = iq << 1
	if uint32(eK) < uint32(ir) {
		goto eC
	}
	eL = eK
eD:
	Fn11199(m, ai+eK, iq, mN, eL)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if mO != 1 {
		goto eE
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	Fn8633(m, mP, mQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	im = eD + ey
	*(*int32)(unsafe.Add(a, uint32(im))) = mx
	*(*int32)(unsafe.Add(a, uint32(im+-4))) = ih
	in = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1368)) = in
	aC = in
	ig = eD
	ey = ey + 8
	goto et
eF:
	mF = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	eD = mF
	goto ae
ev:
	eA = 4
	ik = *(*int32)(unsafe.Add(a, uint32(ch)))
	mA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	il = ik << 1
	if uint32(ez) < uint32(il) {
		goto eG
	}
	eB = ez
eH:
	if uint32(eB) < uint32(eA) {
		goto eI
	}
	eC = eB
eJ:
	Fn12274(m, ah+eA, ik, mA, eC, 4, 8)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if mB != 1 {
		goto eK
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Fn8633(m, mC, mD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	eB = il
	goto eH
eI:
	eC = eA
	goto eJ
eK:
	mE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(ch))) = eC
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = mE
	m.G0 = ah + 16
	goto eF
eB:
	if eF == 0 {
		goto j
	}
	Fn12726(m, aD)
	a = m.M
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(eM+eI))) = mK
	eN = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eN
	is = ci + 8
	if is != aD+eG<<3 {
		ci = is
		ip = eM
		eI = eI + 4
		eJ = eN
		goto eA
	}
	ck = eN
	goto ac
eL:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+340))
	eM = mS
	goto af
eC:
	eL = ir
	goto eD
eE:
	mR = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eL
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = mR
	m.G0 = ai + 16
	goto eL
eo:
	mY = *(*int32)(unsafe.Add(a, uint32(a7+cm)))
	if uint32(mY) <= 255 {
		cm = cm + 4
		goto en
	}
	goto j
ep:
	aE = a7
	iz = cl
	iA = 0
eM:
	mT = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	iB = 8
	mU = *(*int32)(unsafe.Add(a, uint32(aE+iB)))
	iC = 4
	mV = *(*int32)(unsafe.Add(a, uint32(aE+iC)))
	iD = 16
	mW = *(*int32)(unsafe.Add(a, uint32(aE)))
	eP = mT + (mU<<(uint(iB)%32) + (mV<<(uint(iD)%32) + (mW<<24 + iz)))
	iE = aE + iD
	eQ = iA + iC
	if iw&2147483644 != eQ {
		aE = iE
		iz = eP
		iA = eQ
		goto eM
	}
	if iy == 0 {
		a8 = eP
		goto ad
	}
	iF = iE
	iG = eP
	iH = eQ
	goto eq
}
