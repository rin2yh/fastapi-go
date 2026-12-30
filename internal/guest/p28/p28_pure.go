//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p27"
	"math"
	"unsafe"
)

func Fn2975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jk, b, jl, jm, ea, aD, jn, jo, jp, jq, jr, js, jt, ju, cg, eb int32
	var jv, ec, ed, jw, h, jx, jy, ee, jz, jA, ef, jB, jC, jD, eg, eh int32
	var ei, bi, jE, ej, jF, ch, jG, jH, ci, ek, cj, ck, bj, f, p, jI int32
	var bk, jJ, jK, jL, cl, bl, cm, el, cn, co, cp, cq, bm, jM, jN, jO int32
	var cr, em, en, eo, ep, jP, aE, bn, jQ, jR, eq, er, es, et, eu, ev int32
	var bo, ew, ex, cs, jS, ey, jT, ez, eA, jU, jV, eB, jW, eC, jX, ct int32
	var jY, jZ, j0, an, j1, j2, eD, j3, j4, ao, cu, j5, j6, j7, j8, cv int32
	var eE, j9, ka, kb, kc, D, eF, eG, E, cw, cx, cy, cz, kd, ke, kf int32
	var aF, eH, eI, eJ, eK, eL, ap, bp, kg, cA, kh, ki, eM, aG, bq, kj int32
	var eN, eO, eP, eQ, eR, aq, eS, eT, kk, eU, eV, eW, kl, eX, km, br int32
	var x, kn, cB, eY, eZ, ko, e0, kp, e1, kq, kr, ks, kt, e2, cC, e int32
	var ar, cD, e3, cE, cF, ku, bs, cG, cH, cI, cJ, kv, kw, kx, aH, e4 int32
	var cK, ky, e5, e6, e7, e8, cL, bt, bu, aI, kz, kA, aJ, e9, kB, kC int32
	var cM, fa, kD, kE, kF, kG, kH, kI, q, kJ, kK, kL, kM, kN, fb, fc int32
	var kO, kP, kQ, kR, kS, bv, kT, fd, fe, ff, fg, kU, cN, cO, fh, kV int32
	var bw, fi, fj, kW, fk, K, fl, kX, fm, kY, fn, fo, kZ, k0, fp, k1 int32
	var fq, k2, k3, k4, k5, fr, fs, k6, k7, k8, k9, la, ft, fu, lb, lc int32
	var fv, fw, fx, fy, ld, cP, bx, cQ, le, lf, lg, lh, by, cR, fz, cS int32
	var cT, li, as, bz, cU, cV, cW, lj, lk, ll, F, fA, lm, ln, lo, fB int32
	var fC, bA, y, S, r, cX, fD, T, at, lp, fE, lq, lr, ls, au, lt int32
	var lu, lv, lw, bB, cY, aK, lx, ly, fF, fG, lz, lA, U, lB, lC, lD int32
	var lE, lF, fH, fI, lG, lH, lI, bC, lJ, lK, lL, aL, fJ, lM, fK, lN int32
	var fL, fM, lO, lP, fN, lQ, fO, lR, lS, lT, lU, fP, fQ, lV, lW, fR int32
	var fS, lX, cZ, bD, c0, lY, lZ, l2, l3, bE, c1, fT, c2, bF, bG, av int32
	var c3, c4, l4, l5, l6, G, l7, l8, l9, fU, fV, fW, fX, V, W, l int32
	var fY, bH, c5, ma, mb, mc, md, bI, d, c6, me, aM, bJ, bK, fZ, mf int32
	var mg, mh, mi, mj, mk, c7, c, ml, mm, f0, c8, mn, f1, mo, c9, X int32
	var mp, aw, f2, f3, mq, da, f4, f5, aN, f6, db, dc, bL, bM, mr, ms int32
	var mt, mu, Y, f7, f8, mv, mw, mx, dd, my, f9, L, ga, gb, de, mz int32
	var df, mA, gc, gd, ge, dg, gf, gg, gh, mB, mC, gi, mD, gj, mE, mF int32
	var mG, mH, gk, gl, mI, mJ, mK, mL, mM, gm, gn, mN, mO, dh, mP, n int32
	var mQ, bN, mR, mS, mT, gp, mU, mV, mW, gq, mX, gr, gs, mY, mZ, gt int32
	var m0, gu, gv, m1, gw, Z, gx, gy, m2, gz, N, di, m3, o, m4, bO int32
	var m5, m6, m7, gA, m8, m9, na, gB, nb, gC, gD, nc, nd, gE, ne, gF int32
	var gG, nf, gH, aO, ng, gI, aa, gJ, gK, gL, gM, nh, ni, bP, aP, dj int32
	var gN, nj, nk, nl, gO, nm, nn, no, gP, np, nq, nr, ns, nt, nu, gQ int32
	var gR, nv, nw, gS, nx, ny, gT, gU, ab, bQ, nz, gV, gW, gX, gY, gZ int32
	var nA, dk, dl, g0, nB, bR, g1, g2, bS, g3, g4, aQ, g5, nC, g6, nD int32
	var g7, bT, g8, nE, nF, g9, nG, ha, nH, nI, nJ, nK, hb, hc, nL, nM int32
	var nN, nO, nP, hd, he, nQ, nR, H, j, nS, nT, hf, nU, nV, ax, dm int32
	var nW, nX, dn, hg, nY, nZ, hh, z, aR, hi, n0, hj, n1, ac, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, hk, od, oe, hl, of, hm, og int32
	var oh, oi, ay, hn, ho, i, hp, O, P, bU, ad, ae, hq, hr, hs, ht int32
	var hu, do, oj, ok, hv, ol, om, on, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, oo, hG, hH, op, oq, hI, hJ, hK, or, hL, os, ot, hM, hN int32
	var ou, hO, ov, hP, dp, hQ, hR, hS, af, aS, hT, ow, bV, bW, hU, ox int32
	var oy, oz, bX, aT, k, az, ag, A, B, I, Q, hV, hW, hX, hY, hZ int32
	var aA, h0, h1, h2, h3, h4, h5, dq, oA, h6, h7, h8, h9, ia, dr, ib int32
	var ds, oB, dt, du, J, dv, ah, aU, aV, ic, oC, dw, oD, id, ie, aB int32
	var aW, oE, oF, oG, oH, dx, ig, bY, bZ, dy, dz, dA, ih, ii, dB, b0 int32
	var ij, dC, ik, b1, dD, il, im, b2, in, s, aX, oI, oJ, oK, oL, io int32
	var dE, dF, ip, iq, dG, oM, oN, oO, oP, b3, dH, b4, dI, aY, aZ, b5 int32
	var ir, dJ, b6, is, dK, it, b7, dL, iu, iv, C, v, iw, oQ, dM, a0 int32
	var ix, b8, oR, oS, oT, iy, oU, oV, b9, a1, dN, oW, oX, dO, iz, aC int32
	var iA, a2, a3, oY, oZ, o0, o1, o2, a4, a5, dP, o3, o4, dQ, iB, iC int32
	var iD, iE, dR, ai, t, R, a6, aj, dS, o5, o6, iF, dT, iG, dU, iH int32
	var iI, dV, iJ, dW, iK, a7, ca, a8, dX, o7, o8, dY, a9, ba, o9, pa int32
	var pb, pc, pd, bb, bc, dZ, pe, pf, d0, iL, bd, pg, ph, pi, pj, iM int32
	var be, ak, d1, pk, pl, iN, d2, iO, d3, pm, iP, iQ, d4, iR, d5, iS int32
	var bf, cb, iT, iU, pn, po, pp, pq, iV, iW, u, iX, iY, iZ, i0, d6 int32
	var pr, i1, i2, bg, cc, ps, i3, i4, pt, pu, g, cd, i5, i6, bh, pv int32
	var d7, i7, i8, pw, d8, i9, ja, w, d9, jb, jc, px, jd, py, pz, je int32
	var jf, jg, jh, pA, ce, al, am int32
	var cf int64
	var ji, jj float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jp, ju, kc, kr, kt, kA, kC, kM, kO, kP, k4, k6, k7, k9, lb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lc, lo, lv, lA, lE, lG, lH, lT, lV, lW, l9, mm, mG, mI, mJ, mL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mN, mO, mW, mY, mZ, na, nc, nd, nt, nv, nw, nJ, nL, nM, nO, nQ
	_, _, _, _, _, _, _, _, _, _ = nR, n4, n7, oa, og, oh, oV, pi, ps, pu
	jk = m.G0
	b = jk - 864
	m.G0 = b
	if l0 == 0 {
		goto bf
	}
	if l1 != 0 {
		goto bg
	}
bf:
	jl = 0
	jm = m.G0
	ea = 16
	aD = jm - ea
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = 16961124
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1036
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	jp = Fn4108(m, jn, jo, 16879944, aD)
	a = m.M
	m.G0 = aD + ea
	al = 0
	am = b
i:
	m.G0 = am + 864
	return al
bg:
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+87))))
	if jr&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		js = 0
		jt = *(*int32)(unsafe.Add(a, _consts[2]))
		ju = Fn4103(m, jt, 16974082, b)
		a = m.M
		al = js
		am = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = l0
	cg = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cg&32 == 0 {
		goto bh
	}
	if cg&64 != 0 {
		goto bi
	}
	eb = 28
bj:
	ec = l0 + eb
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = ec
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = int32(uint32(cg)>>2) & 7
	jw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = jw
	h = b + 792
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ed
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(h))) = cf
	*(*int32)(unsafe.Add(a, uint32(b+820))) = 127
	jx = *(*int32)(unsafe.Add(a, uint32(b)+776))
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = jx + 100
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(jy)
	ee = 4
	jz = *(*int32)(unsafe.Add(a, uint32(l1+ee)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+87))))
	if jA&ee != 0 {
		goto bl
	}
	eh = -2
	ei = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = ei
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = bi
	if l1 == bi {
		ch = bi
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(jE+56)))
	if ej == 0 {
		ch = bi
		goto T
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ej+4)))
	ch = base.B2i32(jF != 0)
T:
	if ch == 0 {
		goto bn
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+87))))
	if jH&20 == 0 {
		ci = l1
		goto bo
	}
bn:
	ci = 0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = ci
	ek = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cj = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cj
	if cj < 0 {
		i1 = ci
		goto bp
	}
	ck = cj
	bj = ek
bq:
	f = *(*int32)(unsafe.Add(a, uint32(b)+780))
	p = *(*int32)(unsafe.Add(a, uint32(b)+784))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bk = jI + -1
	switch bk {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	jL = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
	cl = jL
U:
	bl = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bl
	if cl == 37 {
		goto bt
	}
	cm = 1
	el = 2
	cn = ck + cm
	co = p + cm
	cp = p + f<<(uint(cm)%32) + el
	cq = p + f<<(uint(el)%32) + 4
	bm = 0
bu:
	switch bk {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = jO
V:
	if cr == 37 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cn + -2
	em = 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + bm + em
	en = 1
	eo = bm + en
	ep = cn + -1
	if 0 < ep {
		cn = ep
		co = co + en
		cp = cp + em
		cq = cq + 4
		bm = eo
		goto bu
	}
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + eo
bx:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+788))
	bn = f + bm + 1
	if f != 0 {
		goto W
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if bn != jQ {
		goto W
	}
	jR = Fn3003(m, h, aE)
	a = m.M
	ct = jR
X:
	if ct < 0 {
		g = b
		goto b
	}
m:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+776))
	i0 = -1
	d6 = iZ + i0
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = d6
	if i0 < d6 {
		ck = d6
		bj = iZ
		goto bq
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+768))
	i1 = pr
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+764))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bg <= i2 {
		goto Y
	}
	if i1 != 0 {
		goto Y
	}
	cc = 0
	ps = base.B2i32(bg < cc)
	if bg < cc {
		goto by
	}
	i3 = i2
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i3
	if bg < cc {
		goto bA
	}
	i4 = bg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i4
	pt = *(*int32)(unsafe.Add(a, _consts[2]))
	pu = Fn4103(m, pt, 17033674, b+16)
	a = m.M
	g = b
b:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i6
	if i6 != 0 {
		goto C
	}
	Fn2144(m, cd)
	a = m.M
C:
	bh = 0
	pv = *(*int32)(unsafe.Add(a, uint32(g)+756))
	if pv == bh {
		al = bh
		am = g
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+752))
	i7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < i7 {
		al = bh
		am = g
		goto i
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = i8
	if i8 != 0 {
		al = bh
		am = g
		goto i
	}
	Fn2144(m, d7)
	a = m.M
	al = bh
	am = g
	goto i
bh:
	jv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ec = jv
	goto bk
bi:
	eb = 20
	goto bj
bl:
	ef = 4
	jB = *(*int32)(unsafe.Add(a, uint32(l1+ef)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+87))))
	if jC&ef != 0 {
		goto bC
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	eg = -1
bD:
	eh = 0
	ei = eg
	goto bm
bC:
	jD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eg = jD
	goto bD
Y:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if pw == 0 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	i9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < i9 {
		goto D
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ja
	if ja != 0 {
		goto D
	}
	Fn2144(m, d8)
	a = m.M
D:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d9 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if d9 != 0 {
		goto bE
	}
	if w == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jb {
		goto E
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jc
	if jc != 0 {
		goto E
	}
	Fn2144(m, w)
	a = m.M
E:
	px = Fn3036(m)
	a = m.M
	ce = px
F:
	al = ce
	am = b
	goto i
bs:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	cl = jK
	goto U
br:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	cl = jJ
	goto U
bt:
	switch bk {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(p+bl<<2)))
	an = j0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = an
	if an != 37 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bj + -2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = f + 2
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	if uint32(j1) < 37 {
		goto bI
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if 0 < j2-eD {
		ao = eD
		goto bJ
	}
bI:
	j3 = Fn2996(m, h, 1, 37)
	a = m.M
	if j3 < 0 {
		g = b
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	ao = j4
bJ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+796))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch j5 + -1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu+ao<<2))) = 37
	cv = ao
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = cv + 1
	goto m
bw:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = jN
	goto V
bv:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(co+f))))
	cr = jM
	goto V
W:
	if bn == f {
		goto ab
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if eq&64 != 0 {
		ev = 127
		goto bM
	}
	er = 2
	es = int32(uint32(eq)>>(uint(er)%32)) & 7
	if es == er {
		goto bN
	}
	et = 1114111
bO:
	if es == 1 {
		goto bP
	}
	eu = et
bQ:
	ev = eu
bM:
	bo = bn - f
	ew = b + 804
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(ev) <= uint32(ex) {
		ey = ex
		goto bR
	}
	cs = Fn3059(m, aE, f, bn)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(jS) < uint32(cs) {
		eA = cs
		goto bS
	}
	ey = cs
bR:
	jT = *(*int32)(unsafe.Add(a, uint32(b+808)))
	ez = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if bo <= jT-ez {
		eB = ez
		goto ac
	}
	eA = ey
bS:
	jU = Fn2996(m, h, bo, eA)
	a = m.M
	if 0 <= jU {
		goto bT
	}
	ct = -1
	goto X
ab:
	ct = 0
	goto X
bN:
	et = 65535
	goto bO
bP:
	eu = 255
	goto bQ
ac:
	jW = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn3044(m, jW, eB, aE, f, bo)
	a = m.M
	eC = b + 812
	jX = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = jX + bo
	goto ab
bT:
	jV = *(*int32)(unsafe.Add(a, uint32(b+812)))
	eB = jV
	goto ac
bG:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(p+bl<<1))))
	an = jZ
	goto Z
bF:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	an = jY
	goto Z
bH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = eE
	if an != 40 {
		goto bU
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if j9 != 0 {
		goto bV
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	kb = *(*int32)(unsafe.Add(a, _consts[2]))
	kc = Fn4103(m, kb, 16975465, b+32)
	a = m.M
	g = b
	goto b
bL:
	j8 = 37
	*(*uint16)(unsafe.Add(a, uint32(cu+ao<<1))) = uint16(j8)
	cv = ao
	goto aa
bK:
	j6 = 37
	*(*uint8)(unsafe.Add(a, uint32(cu+ao))) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	cv = j7
	goto aa
ad:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iX {
		g = b
		goto b
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iY
	if iY != 0 {
		g = b
		goto b
	}
	Fn2144(m, u)
	a = m.M
	g = b
	goto b
ae:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cD
	e3 = 0
	if cD < e3 {
		bt = e2
		bu = cD
		aI = e3
		goto bW
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+784))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bs = cC
	cG = cE
	cH = cE << 1
	cI = cF + cE<<2
	cJ = 0
bX:
	switch ku + -1 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cI)))
	aH = kx
af:
	e4 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = e4
	cK = aH + -32
	if 16 < uint32(cK) {
		goto ag
	}
	if int32(base.Ui32(int32(75785))>>(uint(cK)%32))&1 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bs + -2
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[3]))))
	e5 = cJ | ky
	e6 = -1
	e7 = bs + e6
	if 0 < e7 {
		bs = e7
		cG = e4
		cH = cH + 2
		cI = cI + 4
		cJ = e5
		goto bX
	}
	e8 = e6
	cL = e5
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = aH
	bt = aH
	bu = e8
	aI = cL
bW:
	if bt != 42 {
		goto b1
	}
	if -2 < ar {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	kz = *(*int32)(unsafe.Add(a, _consts[4]))
	kA = Fn4103(m, kz, 16938247, b+64)
	a = m.M
a:
	if e == 0 {
		g = b
		goto b
	}
	u = e
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	ks = *(*int32)(unsafe.Add(a, _consts[4]))
	kt = Fn4103(m, ks, 16938137, b+48)
	a = m.M
	g = b
	goto b
bU:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if -2 < e1 {
		e2 = an
		cC = ck
		e = 0
		ar = e1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = f
	kq = *(*int32)(unsafe.Add(a, _consts[4]))
	kr = Fn4103(m, kq, 16938187, b+736)
	a = m.M
	g = b
	goto b
bV:
	D = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = D
	eF = bj + -3
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = eF
	if eF < 0 {
		goto ah
	}
	eG = 1
	E = D
	cw = bj + -2
	cx = f<<(uint(eG)%32) + 4
	cy = p + f<<2 + 8
	cz = eG
b3:
	switch bk {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = kf
ai:
	switch aF + -40 {
	case 0:
		goto b6
	case 1:
		eH = -1
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = E + 1
	eJ = cz
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cw + -2
	eK = 1
	eL = cw + -1
	if eL < eK {
		goto ah
	}
	E = E + eK
	cw = eL
	cx = cx + 2
	cy = cy + 4
	cz = eJ
	goto b3
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = aF
	ap = *(*int32)(unsafe.Add(a, uint32(b)+788))
	bp = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if D != 0 {
		goto ak
	}
	if E < bp {
		goto ak
	}
	kg = Fn3182(m, ap)
	a = m.M
	x = kg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = x
	if x == 0 {
		g = b
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if kn == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+752))
	eY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = eZ
	if eZ != 0 {
		goto G
	}
	Fn2144(m, cB)
	a = m.M
G:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+768))
	e0 = Fn504(m, ko, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = e0
	if e0 == 0 {
		u = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = -4
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = -12884901887
	kp = *(*int32)(unsafe.Add(a, uint32(b)+776))
	e2 = aF
	cC = kp
	e = x
	ar = -3
	goto ae
b5:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(p+cx))))
	aF = ke
	goto ai
b4:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	aF = kd
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = E + 1
	eI = eH + cz
	if eI <= 0 {
		goto b8
	}
	eJ = eI
	goto b7
b6:
	eH = 1
	goto aj
ak:
	if D < 0 {
		goto b9
	}
	if E < bp {
		goto ca
	}
	cA = bp
cb:
	if -1 < cA {
		goto cc
	}
b9:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ki, 16929449)
	a = m.M
	x = kh
	goto n
cc:
	eM = 20275416
	if E < D {
		br = eM
		goto r
	}
	if bp <= D {
		br = eM
		goto r
	}
	aG = cA - D
	bq = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	if bq&64 == 0 {
		goto cd
	}
	if bq&32 == 0 {
		goto ce
	}
	eN = ap + 20
cf:
	eO = eN + D
	if aG != 1 {
		goto cg
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	eQ = eP & 255
	if eP < 0 {
		goto ch
	}
	eR = eQ*24 + 20302276
ci:
	x = eR
	goto n
ca:
	cA = E
	goto cb
r:
	x = br
	goto n
cd:
	eV = ap + 28
	eW = int32(uint32(bq)>>2) & 7
	if bq&32 != 0 {
		eX = eV
		goto cj
	}
	kl = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = kl
cj:
	km = Fn3056(m, eW, eX+eW*D, aG)
	a = m.M
	br = km
	goto r
ce:
	kj = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	eN = kj
	goto cf
cg:
	aq = Fn3042(m, aG, 127)
	a = m.M
	if aq != 0 {
		goto ck
	}
	x = 0
	goto n
ch:
	eR = eQ<<5 + 20301252
	goto ci
ck:
	eS = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if eS&32 == 0 {
		goto cl
	}
	if eS&64 != 0 {
		goto cm
	}
	eT = 28
cn:
	eU = aq + eT
co:
	if aG == 0 {
		br = aq
		goto r
	}
	base.MemoryCopy(m, eU, eO, aG)
	x = aq
	goto n
cl:
	kk = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	eU = kk
	goto co
cm:
	eT = 20
	goto cn
cp:
	e8 = bs + -1
	cL = cJ
	goto b0
bZ:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(cF+cH))))
	aH = kw
	goto af
bY:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cF+cG))))
	aH = kv
	goto af
ag:
	goto cp
o:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if pn == 0 {
		goto al
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+764))
	pp = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if pp <= po {
		goto al
	}
	pq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, pq, 16901188)
	a = m.M
	goto a
s:
	iT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iT {
		goto am
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iU
	if iU != 0 {
		goto am
	}
	Fn2144(m, i)
	a = m.M
am:
	if cb != 0 {
		goto a
	}
	goto o
t:
	if b9 == 0 {
		aC = I
		goto an
	}
	if bU != 0 {
		goto cq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+796))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch oW + -1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dN+a1<<2))) = B
	dO = a1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dO + 1
cq:
	if I <= k {
		aC = I
		goto an
	}
	iz = I + -1
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = iz
	aC = iz
an:
	iA = r & 8
	if iA == 0 {
		ai = aC
		t = k
		R = A
		goto H
	}
	switch d + -111 {
	case 0, 9:
		goto ct
	case 1, 2, 3, 4, 5, 6, 7, 8:
		ai = aC
		t = k
		R = A
		goto H
	default:
	}
	if d != 88 {
		ai = aC
		t = k
		R = A
		goto H
	}
ct:
	if bU != 0 {
		iC = A
		goto cu
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch oY + -1 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a3+a2<<2))) = 48
	a4 = a2
	a5 = a3
ap:
	dP = a4 + 1
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o3 + -1 {
	case 0:
		goto cx
	case 1:
		goto cy
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a5+dP<<2))) = d
	dQ = a4
aq:
	iB = 2
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dQ + iB
	iC = A | iB
cu:
	iD = aC + -2
	iE = 0
	if iE < iD {
		goto cz
	}
	dR = iE
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = dR
	ai = dR
	t = k + -2
	R = iC
H:
	if ai <= t {
		ca = ai
		goto ar
	}
	if hV != 0 {
		ca = ai
		goto ar
	}
	a6 = ai - t
	aj = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o5 + -1 {
	default:
	case 1:
		goto cB
	case 2:
		goto ad
	case 3:
		goto cC
	}
	if a6 == 0 {
		goto cD
	}
	base.MemoryFill(m, dS+aj, O, a6)
cD:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	a7 = o6
u:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = a7 + a6
	ca = t
ar:
	if bU == 0 {
		bd = R
		goto v
	}
	if ag == 0 {
		goto cE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o7 + -1 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dX+a8<<2))) = B
	dY = a8
as:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = dY + 1
cE:
	if iA == 0 {
		bd = R
		goto v
	}
	switch d + -111 {
	case 0, 9:
		goto cH
	case 1, 2, 3, 4, 5, 6, 7, 8:
		bd = R
		goto v
	default:
	}
	if d != 88 {
		bd = R
		goto v
	}
cH:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+796))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch o9 + -1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ba+a9<<2))) = 48
	bb = ba
	bc = a9
at:
	dZ = bc + 1
	pe = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch pe + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bb+dZ<<2))) = d
	d0 = bc
au:
	iL = 2
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = d0 + iL
	bd = R + iL
v:
	if t == 0 {
		goto cM
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+792))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+812))
	pi = Fn3043(m, pg, ph, i, bd, t, 0)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = pj + t
cM:
	iM = 0
	if ca <= t {
		cb = iM
		goto s
	}
	be = ca - t
	ak = *(*int32)(unsafe.Add(a, uint32(b)+812))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch pk + -1 {
	default:
	case 1:
		goto cN
	case 2:
		goto ad
	case 3:
		goto cO
	}
	if be == 0 {
		goto cP
	}
	base.MemoryFill(m, d1+ak, int32(32), be)
cP:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+812))
	bf = pl
w:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = bf + be
	cb = iM
	goto s
cQ:
	if bJ < 0 {
		goto cR
	}
	iy = bJ
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iy
	oU = *(*int32)(unsafe.Add(a, _consts[2]))
	oV = Fn4103(m, oU, 17033452, b+512)
	a = m.M
	goto a
av:
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y == -1 {
		goto cT
	}
	if ad < y {
		goto I
	}
cT:
	if base.B2i32(l == -1)|base.B2i32(ad <= l) != 1 {
		goto I
	}
	if r&6 != 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ae != 0 {
		goto cU
	}
	dp = 0
aw:
	cb = base.B2i32(dp == -1)
	goto s
ax:
	ho = 1
	i = hn
	hp = ho
	O = 32
	P = 0
	bU = ho
	goto av
x:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ay
	if ay == 0 {
		goto a
	}
	hn = ay
	goto ax
cV:
	oi = Fn2152(m, c)
	a = m.M
	ay = oi
	goto x
cW:
	if 127 < uint32(d) {
		goto J
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[6]))))
	if n2&3 == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f
	n3 = *(*int32)(unsafe.Add(a, _consts[4]))
	n4 = Fn4103(m, n3, 16938599, b+256)
	a = m.M
	goto a
cY:
	nh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+87))))
	if ni&16 == 0 {
		goto cZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bP != 1 {
		goto c0
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dj = aP & 32
	switch int32(uint32(aP)>>2)&7 + -1 {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
	}
	if dj == 0 {
		goto c3
	}
	if aP&64 != 0 {
		goto c4
	}
	gP = 28
c5:
	np = *(*int32)(unsafe.Add(a, uint32(c+gP)))
	H = np
g:
	if H == -1 {
		goto a
	}
	j = H
y:
	if y != -1 {
		goto ay
	}
	if l != -1 {
		goto ay
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b+804)))
	if uint32(nS) < uint32(j) {
		goto c6
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b+808)))
	hf = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if 0 < nT-hf {
		ax = hf
		goto az
	}
c6:
	nU = Fn2996(m, h, 1, j)
	a = m.M
	if 0 <= nU {
		goto c7
	}
	hg = -1
c8:
	if -1 < hg {
		goto o
	}
	goto a
aA:
	gL = r & 16
	gM = 0
	i = gK
	hp = gM
	O = gL | 32
	P = 1
	bU = base.B2i32(gL == gM)
	goto av
c9:
	if y != -1 {
		goto K
	}
	if l != -1 {
		goto K
	}
	if r&6 != 0 {
		goto K
	}
	dh = b + 832
	mP = m.G0
	n = mP - 48
	m.G0 = n
	ji = Fn1341(m, c)
	a = m.M
	if base.F64_ne(ji, float64(-1)) != 0 {
		goto aB
	}
	mQ = Fn4117(m)
	a = m.M
	if mQ == 0 {
		goto aB
	}
	bN = -1
	mR = 0
	mS = *(*int32)(unsafe.Add(a, _consts[2]))
	mT = Fn4122(m, mS)
	a = m.M
	if mT == mR {
		N = bN
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b+856)))
	if gp == 0 {
		goto da
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = gp
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = mU
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = c
	mV = *(*int32)(unsafe.Add(a, _consts[2]))
	mW = Fn4103(m, mV, 16975170, n+32)
	a = m.M
	N = bN
h:
	m.G0 = n + 48
	if N != -1 {
		goto o
	}
	goto a
db:
	db = 0
	if c == db {
		Y = db
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(dc+48)))
	if bL == 0 {
		Y = db
		goto j
	}
	bM = 1
	mr = *(*int32)(unsafe.Add(a, uint32(bL+132)))
	if mr != 0 {
		Y = bM
		goto j
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bL+64)))
	if ms != 0 {
		Y = bM
		goto j
	}
	if dc == 20158236 {
		Y = bM
		goto j
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bL+72)))
	if mt != 0 {
		Y = bM
		goto j
	}
	mu = Fn2627(m, dc, 20158236)
	a = m.M
	Y = base.B2i32(mu != 0)
j:
	if Y == 0 {
		goto aC
	}
	f7 = c + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(f8+87))))
	if mv&1 != 0 {
		goto dc
	}
	if d == 111 {
		goto dd
	}
	if d&223 != 88 {
		goto de
	}
dd:
	mw = Fn507(m, c)
	a = m.M
	dd = mw
df:
	if dd == 0 {
		goto dg
	}
	my = *(*int32)(unsafe.Add(a, uint32(f7)))
	L = dd
	ga = my
dh:
	if ga != 20189268 {
		goto p
	}
	if y != -1 {
		goto p
	}
	if l != -1 {
		goto p
	}
	if r&6 != 0 {
		goto p
	}
	if d == 88 {
		goto p
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	if gb != 10 {
		goto di
	}
	de = 0
	mz = Fn1682(m, c, de, h, de, de)
	a = m.M
	gc = mz
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		goto aD
	}
	Fn2144(m, L)
	a = m.M
aD:
	if gc != -1 {
		goto o
	}
	goto a
dk:
	f0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f0 != 20189268 {
		goto dl
	}
	if y != -1 {
		goto z
	}
	if l != -1 {
		goto z
	}
	c8 = 0
	mn = Fn1682(m, c, c8, h, c8, c8)
	a = m.M
	if mn != -1 {
		goto o
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f
	ml = *(*int32)(unsafe.Add(a, _consts[4]))
	mm = Fn4103(m, ml, 16938881, b+528)
	a = m.M
	goto a
A:
	switch V + -104 {
	case 0, 4:
		goto dm
	case 1, 2, 3:
		d = V
		c6 = W
		goto aE
	default:
	}
	if V != 76 {
		d = V
		c6 = W
		goto aE
	}
dm:
	fY = W + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fY
	if W == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+780))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+784))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch ma + -1 {
	case 0:
		goto dn
	case 1:
		goto do
	default:
	}
	md = *(*int32)(unsafe.Add(a, uint32(c5+bH<<2)))
	bI = md
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bH + 1
	d = bI
	c6 = fY
aE:
	if c6 != 0 {
		goto dp
	}
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+824)) = uint8(me)
dp:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+764))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bJ <= aM {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aM + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if bJ < 0 {
		c = bK
		goto dq
	}
	fZ = 4
	mf = *(*int32)(unsafe.Add(a, uint32(bK+fZ)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf+87))))
	if mg&fZ != 0 {
		goto dr
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	c7 = 0
aG:
	c = c7
dq:
	if c == 0 {
		goto a
	}
	switch d + -69 {
	case 0, 1, 2, 32, 33, 34:
		goto c9
	default:
		goto cW
	case 19, 31, 36, 42, 48, 51:
		goto db
	case 28, 45, 46:
		goto dk
	case 30:
		goto cY
	}
ds:
	fX = -1
	if S <= fX {
		goto f
	}
	V = bA
	W = S
	l = fX
	goto A
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = fW
	goto f
L:
	if bA != 46 {
		goto ds
	}
	cX = S + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cX
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fD
	if cX < fD {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+780))
	at = *(*int32)(unsafe.Add(a, uint32(b)+784))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+772))
	fE = lp + -1
	switch fE {
	case 0:
		goto dt
	case 1:
		goto du
	default:
	}
	ls = *(*int32)(unsafe.Add(a, uint32(at+T<<2)))
	au = ls
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = au
	if au != 42 {
		goto dv
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if -2 < lt {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	lu = *(*int32)(unsafe.Add(a, _consts[4]))
	lv = Fn4103(m, lu, 16938247, b+128)
	a = m.M
	goto a
b1:
	cR = bt + -48
	if uint32(cR) <= 9 {
		goto dx
	}
	bA = bt
	y = -1
	S = bu
	r = aI
	goto L
b2:
	if ar == -1 {
		goto dy
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if aJ < ar {
		goto dz
	}
dy:
	if ar == -1 {
		goto dA
	}
	e9 = ar
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e9
	kB = *(*int32)(unsafe.Add(a, _consts[2]))
	kC = Fn4103(m, kB, 17033452, b+704)
	a = m.M
	goto a
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aJ + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+752))
	fa = 4
	kD = *(*int32)(unsafe.Add(a, uint32(cM+fa)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+87))))
	if kE&fa != 0 {
		goto dC
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	q = 0
aJ:
	if q == 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+87))))
	if kK&1 != 0 {
		goto dD
	}
	if e == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kL = *(*int32)(unsafe.Add(a, _consts[2]))
	kM = Fn4103(m, kL, 16972988, b+112)
	a = m.M
	u = e
	goto c
dA:
	e9 = 1
	goto dB
dC:
	if aJ < 0 {
		goto dF
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	if aJ < kF {
		goto dG
	}
dF:
	kG = 0
	kH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, kH, 16929500)
	a = m.M
	q = kG
	goto aJ
dG:
	kI = *(*int32)(unsafe.Add(a, uint32(cM+aJ<<2+16)))
	q = kI
	goto aJ
dD:
	if q != 0 {
		goto dH
	}
	Fn4147(m, 16960771, 714)
	a = m.M
aK:
	fk = -1
dI:
	K = fk
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = K
	if K != -1 {
		goto dJ
	}
	fl = 0
	kX = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*int32)(unsafe.Add(a, uint32(kX+88)))
	if fm == fl {
		fn = fl
		goto dK
	}
	kY = *(*int32)(unsafe.Add(a, uint32(fm+4)))
	fn = kY
dK:
	if fn == 0 {
		goto aM
	}
	fo = 0
	kZ = *(*int32)(unsafe.Add(a, _consts[8]))
	k0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*int32)(unsafe.Add(a, uint32(k0+88)))
	if fp == fo {
		fq = fo
		goto dL
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp+4)))
	fq = k1
dL:
	k2 = Fn4118(m, fq, kZ)
	a = m.M
	if k2 == 0 {
		goto a
	}
	if e == 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 17063712
	k3 = *(*int32)(unsafe.Add(a, _consts[8]))
	k4 = Fn4103(m, k3, 16856896, b+640)
	a = m.M
	u = e
	goto c
dE:
	kN = 0
	fb = *(*int32)(unsafe.Add(a, _consts[2]))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fc < kN) {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
		kO = Fn4103(m, fb, 16972944, b+80)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	kP = Fn4103(m, fb, 16972904, b+96)
	a = m.M
	g = b
	goto b
dH:
	kQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+87))))
	if kR&1 == 0 {
		kS = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, kS, 16951298)
		a = m.M
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if !(15 < uint32(bv)) {
		kT = *(*int32)(unsafe.Add(a, uint32(q+12)))
		K = kT * (1 - bv&3)
		goto aL
	}
	fd = 3
	fe = int32(uint32(bv) >> (uint(fd) % 32))
	ff = bv & fd
	fg = fe<<2 + q
	kU = *(*int32)(unsafe.Add(a, uint32(fg+8)))
	cN = kU
	cO = fg + 4
	fh = fe + -1
dN:
	if 3 < uint32(cN) {
		goto M
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cO)))
	bw = kV | cN<<30
	fi = fh + -1
	if 0 < fi {
		cN = bw
		cO = cO + -4
		fh = fi
		goto dN
	}
	if bw < 0 {
		goto dO
	}
	K = bw * (1 - ff)
	goto aL
M:
	kW = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, kW, 16803312)
	a = m.M
	goto aK
dO:
	if uint32(ff) < 2 {
		goto M
	}
	fj = -2147483648
	if bw == fj {
		fk = fj
		goto dI
	}
	goto M
aN:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cP = ld + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cP
	if cP < 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+784))
	le = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch le + -1 {
	case 0:
		goto dP
	case 1:
		goto dQ
	default:
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cQ+bx<<2)))
	by = lh
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bx + 1
	bA = by
	y = fx
	S = cP
	r = fy
	goto L
aM:
	fv = 0 - K
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = fv
	fw = aI | 1
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = fw
	fx = fv
	fy = fw
	goto aN
dJ:
	if -1 < K {
		fx = K
		fy = aI
		goto aN
	}
	if K != -2147483648 {
		goto aM
	}
	if e == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 17063712
	k8 = *(*int32)(unsafe.Add(a, _consts[8]))
	k9 = Fn4103(m, k8, 16856896, b+688)
	a = m.M
	u = e
	goto c
dM:
	k5 = 0
	fr = *(*int32)(unsafe.Add(a, _consts[8]))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fs < k5) {
		*(*int32)(unsafe.Add(a, uint32(b)+612)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+608)) = fs
		k6 = Fn4103(m, fr, 16856855, b+608)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 17063712
	k7 = Fn4103(m, fr, 16856818, b+624)
	a = m.M
	g = b
	goto b
dR:
	la = 0
	ft = *(*int32)(unsafe.Add(a, _consts[8]))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fu < la) {
		*(*int32)(unsafe.Add(a, uint32(b)+660)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+656)) = fu
		lb = Fn4103(m, ft, 16856855, b+656)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 17063712
	lc = Fn4103(m, ft, 16856818, b+672)
	a = m.M
	g = b
	goto b
dQ:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(cQ+bx<<1))))
	by = lg
	goto aO
dP:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+bx))))
	by = lf
	goto aO
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = cR
	fz = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fz
	if fz < 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+784))
	li = *(*int32)(unsafe.Add(a, uint32(b)+772))
	as = cR
	bz = bu
	cU = cS
	cV = cS << 1
	cW = cT + cS<<2
dS:
	switch li + -1 {
	case 0:
		goto dT
	case 1:
		goto dU
	default:
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cW)))
	F = ll
aP:
	fA = cU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = fA
	if uint32(F+-58) < 4294967286 {
		goto dV
	}
	lm = base.I32_div_u_s(-2147483601-F, int32(10))
	if as <= lm {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = f
	ln = *(*int32)(unsafe.Add(a, _consts[4]))
	lo = Fn4103(m, ln, 16938535, b+720)
	a = m.M
	goto a
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = fB
	fW = F
	goto aH
dU:
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(cT+cV))))
	F = lk
	goto aP
dT:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU))))
	F = lj
	goto aP
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bz + -2
	fB = as*10 + F + -48
	fC = bz + -1
	if 0 < fC {
		as = fB
		bz = fC
		cU = fA
		cV = cV + 2
		cW = cW + 4
		goto dS
	}
	goto dX
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = F
	bA = F
	y = as
	S = bz + -1
	r = aI
	goto L
du:
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(at+T<<1))))
	au = lr
	goto aI
dt:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(at+T))))
	au = lq
	goto aI
dv:
	c1 = au + -48
	if 9 < uint32(c1) {
		V = au
		W = cX
		l = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = c1
	fT = S + -2
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = fT
	if fT < 0 {
		goto f
	}
	c2 = 2
	bF = T + c2
	bG = S + -1
	av = c1
	c3 = T<<1 + c2
	c4 = at + T<<(uint(c2)%32) + 4
dY:
	switch fE {
	case 0:
		goto dZ
	case 1:
		goto d0
	default:
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	G = l6
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bF
	if uint32(G+-58) < 4294967286 {
		goto d1
	}
	l7 = base.I32_div_u_s(-2147483601-G, int32(10))
	if av <= l7 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = f
	l8 = *(*int32)(unsafe.Add(a, _consts[4]))
	l9 = Fn4103(m, l8, 16938501, b+592)
	a = m.M
	goto a
dw:
	lw = m.G0
	bB = lw - 16
	m.G0 = bB
	cY = *(*int32)(unsafe.Add(a, uint32(b+764)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+760)))
	if aK <= cY {
		goto N
	}
	if aK < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+764))) = cY + 1
	if aK < 0 {
		goto N
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b+752)))
	ly = Fn2569(m, lx, cY)
	a = m.M
	U = ly
d3:
	m.G0 = bB + 16
	if U == 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(U+4)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lB+87))))
	if lC&1 != 0 {
		goto d4
	}
	if e == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = U
	lD = *(*int32)(unsafe.Add(a, _consts[2]))
	lE = Fn4103(m, lD, 16972988, b+176)
	a = m.M
	u = e
	goto c
N:
	fF = 0
	if aK < fF {
		goto d6
	}
	fG = aK
d7:
	*(*int32)(unsafe.Add(a, uint32(bB))) = fG
	lz = *(*int32)(unsafe.Add(a, _consts[2]))
	lA = Fn4103(m, lz, 17033452, bB)
	a = m.M
	U = fF
	goto d3
d6:
	fG = 1
	goto d7
d4:
	lI = m.G0
	bC = lI - 16
	m.G0 = bC
	lJ = Fn1653(m, U, bC+12)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if lK == 0 {
		aL = lJ
		goto d8
	}
	lL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, lL, 16791302)
	a = m.M
	aL = -1
d8:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = aL
	if aL != -1 {
		goto d9
	}
	fJ = 0
	lM = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = *(*int32)(unsafe.Add(a, uint32(lM+88)))
	if fK == fJ {
		fL = fJ
		goto ea
	}
	lN = *(*int32)(unsafe.Add(a, uint32(fK+4)))
	fL = lN
ea:
	if fL == 0 {
		goto aR
	}
	fM = 0
	lO = *(*int32)(unsafe.Add(a, _consts[8]))
	lP = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(lP+88)))
	if fN == fM {
		fO = fM
		goto eb
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fN+4)))
	fO = lQ
eb:
	lR = Fn4118(m, fO, lO)
	a = m.M
	if lR == 0 {
		goto a
	}
	if e == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 17063712
	lS = *(*int32)(unsafe.Add(a, _consts[8]))
	lT = Fn4103(m, lS, 16856727, b+576)
	a = m.M
	u = e
	goto c
d5:
	lF = 0
	fH = *(*int32)(unsafe.Add(a, _consts[2]))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fI < lF) {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
		lG = Fn4103(m, fH, 16972944, b+144)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	lH = Fn4103(m, fH, 16972904, b+160)
	a = m.M
	g = b
	goto b
aS:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+776))
	cZ = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = cZ
	if cZ < 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+780))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+784))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+772))
	switch lY + -1 {
	case 0:
		goto ed
	case 1:
		goto ee
	default:
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c0+bD<<2)))
	bE = l3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bD + 1
	V = bE
	W = cZ
	l = fS
	goto A
aR:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fR
	fS = fR
	goto aS
d9:
	if -1 < aL {
		fS = aL
		goto aS
	}
	goto aR
ec:
	lU = 0
	fP = *(*int32)(unsafe.Add(a, _consts[8]))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(fQ < lU) {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+544)) = fQ
		lV = Fn4103(m, fP, 16856682, b+544)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 17063712
	lW = Fn4103(m, fP, 16856641, b+560)
	a = m.M
	g = b
	goto b
ee:
	l2 = int32(*(*uint16)(unsafe.Add(a, uint32(c0+bD<<1))))
	bE = l2
	goto aT
ed:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c0+bD))))
	bE = lZ
	goto aT
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = fU
	fW = G
	goto aH
d0:
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(at+c3))))
	G = l5
	goto aQ
dZ:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+bF+-1))))
	G = l4
	goto aQ
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = bG + -2
	fU = av*10 + G + -48
	fV = bG + -1
	if 0 < fV {
		bF = bF + 1
		bG = fV
		av = fU
		c3 = c3 + 2
		c4 = c4 + 4
		goto dY
	}
	goto ef
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = G
	V = G
	W = bG + -1
	l = av
	goto A
do:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(c5+bH<<1))))
	bI = mc
	goto aF
dn:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c5+bH))))
	bI = mb
	goto aF
dr:
	if aM < 0 {
		goto eg
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	if aM < mh {
		goto eh
	}
eg:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, mj, 16929500)
	a = m.M
	c7 = mi
	goto aG
eh:
	mk = *(*int32)(unsafe.Add(a, uint32(bK+aM<<2+16)))
	c7 = mk
	goto aG
z:
	switch d + -114 {
	case 0:
		goto ei
	case 1:
		goto cV
	default:
	}
	c9 = 0
	X = Fn2153(m, c)
	a = m.M
	if X == c9 {
		aN = c9
		goto q
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if mp&64 == 0 {
		goto ej
	}
	f6 = X
ek:
	ay = f6
	goto x
dl:
	if d != 115 {
		goto z
	}
	if f0 != 20225472 {
		goto z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = c
	hn = c
	goto ax
ei:
	mo = Fn2153(m, c)
	a = m.M
	ay = mo
	goto x
q:
	f6 = aN
	goto ek
ej:
	aw = Fn3103(m, X, 16936819)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto aU
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto aU
	}
	Fn2144(m, X)
	a = m.M
aU:
	if aw == 0 {
		aN = c9
		goto q
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	da = Fn3082(m, aw+16, mq, 0)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f4 {
		aN = da
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f5
	if f5 != 0 {
		aN = da
		goto q
	}
	Fn2144(m, aw)
	a = m.M
	aN = da
	goto q
aC:
	switch d + -111 {
	case 0, 9:
		goto em
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aV
	default:
	}
	if d != 88 {
		goto aV
	}
em:
	if e == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	mF = *(*int32)(unsafe.Add(a, _consts[2]))
	mG = Fn4103(m, mF, 16974975, b+352)
	a = m.M
	u = e
	goto c
dg:
	gh = 0
	mB = *(*int32)(unsafe.Add(a, _consts[2]))
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = *(*int32)(unsafe.Add(a, uint32(mC+88)))
	if gi == gh {
		gj = gh
		goto eo
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gi+4)))
	gj = mD
eo:
	mE = Fn4118(m, gj, mB)
	a = m.M
	if mE == 0 {
		goto a
	}
	goto aC
dc:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f9 + 1
ep:
	L = c
	ga = f8
	goto dh
de:
	mx = Fn561(m, c)
	a = m.M
	dd = mx
	goto df
p:
	dg = Fn2974(m, L, r&8, l, d)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto aW
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto aW
	}
	Fn2144(m, L)
	a = m.M
aW:
	if dg == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = dg
	gK = dg
	goto aA
di:
	df = 0
	mA = Fn1683(m, c, gb, r&8, df, h, df, df)
	a = m.M
	gc = mA
	goto dj
aV:
	if e == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	mK = *(*int32)(unsafe.Add(a, _consts[2]))
	mL = Fn4103(m, mK, 16975170, b+304)
	a = m.M
	u = e
	goto c
en:
	mH = 0
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gl < mH) {
		*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = gl
		mI = Fn4103(m, gk, 16974921, b+320)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	mJ = Fn4103(m, gk, 16974871, b+336)
	a = m.M
	g = b
	goto b
eq:
	mM = 0
	gm = *(*int32)(unsafe.Add(a, _consts[2]))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gn < mM) {
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = gn
		mN = Fn4103(m, gm, 16975113, b+272)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	mO = Fn4103(m, gm, 16975060, b+288)
	a = m.M
	g = b
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 1
	di = b + 832
	m3 = m.G0
	o = m3 - 48
	m.G0 = o
	jj = Fn1341(m, c)
	a = m.M
	if base.F64_ne(jj, float64(-1)) != 0 {
		goto aX
	}
	m4 = Fn4117(m)
	a = m.M
	if m4 == 0 {
		goto aX
	}
	bO = -1
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m7 = Fn4122(m, m6)
	a = m.M
	if m7 == m5 {
		aa = bO
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+856)))
	if gA == 0 {
		goto er
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = gA
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = m8
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = c
	m9 = *(*int32)(unsafe.Add(a, _consts[2]))
	na = Fn4103(m, m9, 16975170, o+32)
	a = m.M
	aa = bO
k:
	m.G0 = o + 48
	if aa == -1 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if gJ == 0 {
		goto a
	}
	gK = gJ
	goto aA
aB:
	gt = -1
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	gu = *(*int32)(unsafe.Add(a, uint32(b+844)))
	if gu < 0 {
		goto es
	}
	gv = gu
et:
	m1 = *(*int32)(unsafe.Add(a, uint32(b+836)))
	gw = 0
	Z = Fn5197(m, ji, m0, gv, int32(uint32(m1)>>1)&4, gw)
	a = m.M
	if Z == gw {
		N = gt
		goto h
	}
	gx = Fn12685(m, Z)
	a = m.M
	if h == 0 {
		goto eu
	}
	gy = -1
	m2 = Fn3006(m, h, Z, gx)
	a = m.M
	if gy < m2 {
		goto aY
	}
	Fn2365(m, Z)
	a = m.M
	N = gy
	goto h
da:
	gq = *(*int32)(unsafe.Add(a, uint32(dh)))
	mX = 0
	gr = *(*int32)(unsafe.Add(a, _consts[2]))
	gs = *(*int32)(unsafe.Add(a, uint32(b+764)))
	if !(gs < mX) {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = gq
		*(*int32)(unsafe.Add(a, uint32(n))) = gs
		mY = Fn4103(m, gr, 16975113, n)
		a = m.M
		N = bN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gq
	mZ = Fn4103(m, gr, 16975060, n+16)
	a = m.M
	N = bN
	goto h
es:
	gv = 6
	goto et
aY:
	Fn2365(m, Z)
	a = m.M
	N = 0
	goto h
eu:
	gz = Fn3055(m, Z, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, 0)) = gz
	if gz != 0 {
		goto aY
	}
	Fn2365(m, Z)
	a = m.M
	N = gt
	goto h
aX:
	gE = -1
	ne = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	gF = *(*int32)(unsafe.Add(a, uint32(b+844)))
	if gF < 0 {
		goto ev
	}
	gG = gF
ew:
	nf = *(*int32)(unsafe.Add(a, uint32(b+836)))
	gH = 0
	aO = Fn5197(m, jj, ne, gG, int32(uint32(nf)>>1)&4, gH)
	a = m.M
	if aO == gH {
		aa = gE
		goto k
	}
	ng = Fn12685(m, aO)
	a = m.M
	gI = Fn3055(m, aO, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+828))) = gI
	if gI != 0 {
		goto ex
	}
	Fn2365(m, aO)
	a = m.M
	aa = gE
	goto k
er:
	gB = *(*int32)(unsafe.Add(a, uint32(di)))
	nb = 0
	gC = *(*int32)(unsafe.Add(a, _consts[2]))
	gD = *(*int32)(unsafe.Add(a, uint32(b+764)))
	if !(gD < nb) {
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = gB
		*(*int32)(unsafe.Add(a, uint32(o))) = gD
		nc = Fn4103(m, gC, 16975113, o)
		a = m.M
		aa = bO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gB
	nd = Fn4103(m, gC, 16975060, o+16)
	a = m.M
	aa = bO
	goto k
ev:
	gG = 6
	goto ew
ex:
	Fn2365(m, aO)
	a = m.M
	aa = 0
	goto k
cZ:
	gS = b + 860
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	if c != 0 {
		goto ey
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aQ = -1
aZ:
	if aQ != -1 {
		goto ez
	}
	g5 = 0
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = *(*int32)(unsafe.Add(a, uint32(nC+88)))
	if g6 == g5 {
		g7 = g5
		goto eA
	}
	nD = *(*int32)(unsafe.Add(a, uint32(g6+4)))
	g7 = nD
eA:
	if g7 == 0 {
		goto a0
	}
	bT = -1
	g8 = 0
	nE = *(*int32)(unsafe.Add(a, _consts[2]))
	nF = *(*int32)(unsafe.Add(a, _consts[0]))
	g9 = *(*int32)(unsafe.Add(a, uint32(nF+88)))
	if g9 == g8 {
		ha = g8
		goto eB
	}
	nG = *(*int32)(unsafe.Add(a, uint32(g9+4)))
	ha = nG
eB:
	nH = Fn4118(m, ha, nE)
	a = m.M
	if nH == 0 {
		H = bT
		goto g
	}
	if e == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = c
	nI = *(*int32)(unsafe.Add(a, _consts[2]))
	nJ = Fn4103(m, nI, 16974708, b+448)
	a = m.M
	H = bT
	goto g
c0:
	if e == 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bP
	ns = *(*int32)(unsafe.Add(a, _consts[2]))
	nt = Fn4103(m, ns, 16940547, b+496)
	a = m.M
	u = e
	goto c
c2:
	if dj == 0 {
		goto eE
	}
	if aP&64 != 0 {
		goto eF
	}
	gO = 28
eG:
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(c+gO))))
	j = nm
	goto y
c1:
	if dj == 0 {
		goto eH
	}
	if aP&64 != 0 {
		goto eI
	}
	gN = 28
eJ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+gN))))
	j = nj
	goto y
eH:
	nk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	j = nl
	goto y
eI:
	gN = 20
	goto eJ
eE:
	nn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(nn))))
	j = no
	goto y
eF:
	gO = 20
	goto eG
c3:
	nq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	H = nr
	goto g
c4:
	gP = 20
	goto c5
eD:
	nu = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[2]))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(gR < nu) {
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = gR
		nv = Fn4103(m, gQ, 16940451, b+464)
		a = m.M
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bP
	nw = Fn4103(m, gQ, 16940359, b+480)
	a = m.M
	g = b
	goto b
a0:
	if e == 0 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 17063712
	nN = *(*int32)(unsafe.Add(a, _consts[8]))
	nO = Fn4103(m, nN, 16857493, b+400)
	a = m.M
a1:
	H = -1
	goto g
ez:
	if uint32(aQ) < 1114112 {
		H = aQ
		goto g
	}
	goto a0
ey:
	nx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx+84)))
	gT = ny & 16777216
	if gT != 0 {
		ab = c
		goto a2
	}
	gU = Fn507(m, c)
	a = m.M
	if gU != 0 {
		ab = gU
		goto a2
	}
	aQ = -1
	goto aZ
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if 15 < uint32(bQ) {
		goto eL
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	bS = nz * (1 - bQ&3)
O:
	if gT != 0 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g4
	if g4 != 0 {
		goto P
	}
	Fn2144(m, ab)
	a = m.M
P:
	aQ = bS
	goto aZ
eL:
	gV = 3
	gW = int32(uint32(bQ) >> (uint(gV) % 32))
	gX = bQ & gV
	gY = 1 - gX
	gZ = gW<<2 + ab
	nA = *(*int32)(unsafe.Add(a, uint32(gZ+8)))
	dk = nA
	dl = gZ + 4
	g0 = gW + -1
eM:
	if 4 <= uint32(dk) {
		goto Q
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dl)))
	bR = nB | dk<<30
	g1 = g0 + -1
	if 0 < g1 {
		dk = bR
		dl = dl + -4
		g0 = g1
		goto eM
	}
	if bR < 0 {
		goto eN
	}
	bS = bR * gY
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(gS))) = gY
	bS = -1
	goto O
eN:
	if uint32(gX) < 2 {
		goto Q
	}
	g2 = -2147483648
	if bR == g2 {
		bS = g2
		goto O
	}
	goto Q
eC:
	nK = 0
	hb = *(*int32)(unsafe.Add(a, _consts[2]))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(hc < nK) {
		*(*int32)(unsafe.Add(a, uint32(b)+420)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = hc
		nL = Fn4103(m, hb, 16974632, b+416)
		a = m.M
		H = bT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = c
	nM = Fn4103(m, hb, 16974560, b+432)
	a = m.M
	H = bT
	goto g
eK:
	nP = 0
	hd = *(*int32)(unsafe.Add(a, _consts[8]))
	he = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if !(he < nP) {
		*(*int32)(unsafe.Add(a, uint32(b)+372)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = he
		nQ = Fn4103(m, hd, 16857434, b+368)
		a = m.M
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 17063712
	nR = Fn4103(m, hd, 16857379, b+384)
	a = m.M
	goto a1
ay:
	if uint32(j) < 1114112 {
		goto eO
	}
	nY = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, nZ, 17038727)
	a = m.M
	ac = nY
l:
	ay = ac
	goto x
az:
	dm = *(*int32)(unsafe.Add(a, uint32(b+796)))
	nW = *(*int32)(unsafe.Add(a, uint32(b+800)))
	switch nW + -1 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dm+ax<<2))) = j
	dn = ax
a3:
	*(*int32)(unsafe.Add(a, uint32(b+812))) = dn + 1
	hg = 0
	goto c8
c7:
	nV = *(*int32)(unsafe.Add(a, uint32(b+812)))
	ax = nV
	goto az
eQ:
	*(*uint16)(unsafe.Add(a, uint32(dm+ax<<1))) = uint16(j)
	dn = ax
	goto a3
eP:
	*(*uint8)(unsafe.Add(a, uint32(dm+ax))) = uint8(j)
	nX = *(*int32)(unsafe.Add(a, uint32(b+812)))
	dn = nX
	goto a3
eO:
	if 255 < uint32(j) {
		goto eR
	}
	if uint32(j) < 128 {
		goto eS
	}
	hh = j<<5 + 20301252
eT:
	ac = hh
	goto l
eR:
	z = Fn3042(m, 1, j)
	a = m.M
	if z != 0 {
		goto eU
	}
	ac = 0
	goto l
eS:
	hh = j*24 + 20302276
	goto eT
eU:
	aR = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if aR&28 != 8 {
		goto eV
	}
	if aR&32 == 0 {
		goto eW
	}
	if aR&64 != 0 {
		goto eX
	}
	hi = 28
eY:
	*(*uint16)(unsafe.Add(a, uint32(z+hi))) = uint16(j)
	ac = z
	goto l
eV:
	if aR&32 == 0 {
		goto eZ
	}
	if aR&64 != 0 {
		goto e0
	}
	hj = 28
e1:
	*(*int32)(unsafe.Add(a, uint32(z+hj))) = j
	ac = z
	goto l
eW:
	n0 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*uint16)(unsafe.Add(a, uint32(n0))) = uint16(j)
	ac = z
	goto l
eX:
	hi = 20
	goto eY
eZ:
	n1 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = j
	ac = z
	goto l
e0:
	hj = 20
	goto e1
J:
	if 1114111 < uint32(d) {
		hk = 0
		goto e2
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[9]))))
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ob<<8|d&127<<1)+uint32(_consts[10]))))
	hk = oc
e2:
	od = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<4)+uint32(_consts[11]))))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+780))
	hl = oe + -1
	of = 0
	hm = *(*int32)(unsafe.Add(a, _consts[4]))
	if int32(uint32(od)>>10)&1 == of {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	og = Fn4103(m, hm, 16938718, b+240)
	a = m.M
	goto a
cX:
	if d == 39 {
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
		n5 = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = n5 + -1
		n6 = *(*int32)(unsafe.Add(a, _consts[4]))
		n7 = Fn4103(m, n6, 16938906, b+192)
		a = m.M
		goto a
	}
	if uint32(d) < 32 {
		goto J
	}
	if d == 127 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+780))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = n8 + -1
	n9 = *(*int32)(unsafe.Add(a, _consts[4]))
	oa = Fn4103(m, n9, 16938804, b+208)
	a = m.M
	goto a
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f
	oh = Fn4103(m, hm, 16938639, b+224)
	a = m.M
	goto a
I:
	hQ = d + -97
	if 18 < uint32(hQ) {
		af = ad
		goto a4
	}
	if int32(1)<<(uint(hQ)%32)&393217 == 0 {
		af = ad
		goto a4
	}
	if ad < l {
		goto e4
	}
	hR = l
e5:
	if l < 0 {
		goto e6
	}
	hS = hR
e7:
	af = hS
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aS&32 == 0 {
		goto e8
	}
	if aS&64 != 0 {
		goto e9
	}
	hT = 28
fa:
	bV = i + hT
fb:
	bW = 0
	if hp == bW {
		goto fc
	}
	hU = 0
	k = af
	az = hU
	ag = P
	A = bW
	B = hU
B:
	if k <= y {
		I = y
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = k
	I = k
fd:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+804))
	hV = r & 1
	if hV != 0 {
		aA = Q
		goto a5
	}
	if az == 0 {
		goto fe
	}
	if uint32(O) < uint32(Q) {
		goto ff
	}
	hW = O
fg:
	if k < I+-1 {
		goto fh
	}
	hX = Q
fi:
	aA = hX
a5:
	if aS&64 != 0 {
		h4 = 127
		goto fj
	}
	h0 = 2
	h1 = int32(uint32(aS)>>(uint(h0)%32)) & 7
	if h1 == h0 {
		goto fk
	}
	h2 = 1114111
fl:
	if h1 == 1 {
		goto fm
	}
	h3 = h2
fn:
	h4 = h3
fj:
	if uint32(h4) <= uint32(aA) {
		dM = aA
		a0 = az
		ix = Q
		goto fo
	}
	h5 = 0
	dq = k + A
	oA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if dq != oA {
		goto fp
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if h6&64 == 0 {
		goto fq
	}
	v = 127
e:
	if uint32(v) < uint32(aA) {
		goto fr
	}
	iw = v
fs:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+804))
	dM = iw
	a0 = ag
	ix = oQ
fo:
	b8 = I + a0&base.B2i32(k == I)
	if uint32(ix) < uint32(dM) {
		goto ft
	}
	if b8 == 0 {
		b9 = a0
		goto t
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+808))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if oR-oS < b8 {
		goto a6
	}
	b9 = a0
	goto t
cU:
	hq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if hq&64 != 0 {
		do = 127
		goto fu
	}
	hr = 2
	hs = int32(uint32(hq)>>(uint(hr)%32)) & 7
	if hs == hr {
		goto fv
	}
	ht = 1114111
fw:
	if hs == 1 {
		goto fx
	}
	hu = ht
fy:
	do = hu
fu:
	oj = *(*int32)(unsafe.Add(a, uint32(b+804)))
	if uint32(oj) < uint32(do) {
		goto fz
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b+808)))
	hv = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if ae <= ok-hv {
		hM = hv
		goto a7
	}
fz:
	ol = *(*int32)(unsafe.Add(a, uint32(h)))
	if ol != 0 {
		goto a8
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(b+824))))
	if om != 0 {
		goto a8
	}
	on = 1
	*(*uint8)(unsafe.Add(a, uint32(b+825))) = uint8(on)
	hw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hw {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hw + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	hx = i + 16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hy&64 != 0 {
		hD = 127
		goto fB
	}
	hz = 2
	hA = int32(uint32(hy)>>(uint(hz)%32)) & 7
	if hA == hz {
		goto fC
	}
	hB = 1114111
fD:
	if hA == 1 {
		goto fE
	}
	hC = hB
fF:
	hD = hC
fB:
	*(*int32)(unsafe.Add(a, uint32(b+804))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hE&32 == 0 {
		goto fG
	}
	if hE&64 != 0 {
		goto fH
	}
	hF = 28
fI:
	hG = i + hF
fJ:
	*(*int32)(unsafe.Add(a, uint32(b+796))) = hG
	hH = 0
	op = int32(*(*uint8)(unsafe.Add(a, uint32(b+825))))
	if op != 0 {
		hI = hH
		hJ = hH
		goto fK
	}
	oq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hI = int32(uint32(oq)>>2) & 7
	hJ = ae
fK:
	*(*int32)(unsafe.Add(a, uint32(b+808))) = hJ
	*(*int32)(unsafe.Add(a, uint32(b+800))) = hI
	hK = b + 812
	or = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = or + ae
	dp = 0
	goto aw
fv:
	ht = 65535
	goto fw
fx:
	hu = 255
	goto fy
a9:
	dp = hP
	goto aw
a7:
	hN = 0
	ou = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn3044(m, ou, hM, i, hN, ae)
	a = m.M
	hO = b + 812
	ov = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ov + ae
	hP = hN
	goto a9
a8:
	hL = -1
	os = Fn2996(m, h, ae, do)
	a = m.M
	if os == hL {
		hP = hL
		goto a9
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b+812)))
	hM = ot
	goto a7
fC:
	hB = 65535
	goto fD
fE:
	hC = 255
	goto fF
fG:
	oo = *(*int32)(unsafe.Add(a, uint32(i+28)))
	hG = oo
	goto fJ
fH:
	hF = 20
	goto fI
e4:
	hR = ad
	goto e5
e6:
	hS = ad
	goto e7
e8:
	ow = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bV = ow
	goto fb
e9:
	hT = 20
	goto fa
fc:
	switch int32(uint32(aS)>>2)&7 + -1 {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = oz
ba:
	switch bX + -43 {
	case 0, 2:
		goto fN
	default:
	}
	if r&2 == 0 {
		goto fO
	}
	k = af
	az = P
	ag = P
	A = bW
	B = 43
	goto B
fM:
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bX = oy
	goto ba
fL:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bX = ox
	goto ba
fN:
	k = af + -1
	az = P
	ag = P
	A = 1
	B = bX
	goto B
fO:
	if r&4 != 0 {
		k = af
		az = P
		ag = P
		A = bW
		B = 32
		goto B
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = aT
	k = af
	az = aT
	ag = aT
	A = aT
	B = aT
	goto B
fe:
	if uint32(O) < uint32(Q) {
		goto fP
	}
	hY = O
fQ:
	if k < I {
		goto fR
	}
	hZ = Q
fS:
	aA = hZ
	goto a5
ff:
	hW = Q
	goto fg
fh:
	hX = hW
	goto fi
fP:
	hY = Q
	goto fQ
fR:
	hZ = hY
	goto fS
fk:
	h2 = 65535
	goto fl
fm:
	h3 = 255
	goto fn
fp:
	if h5 != dq {
		goto fT
	}
	v = 127
	goto e
fq:
	h7 = 2
	h8 = int32(uint32(h6)>>(uint(h7)%32)) & 7
	if h8 == h7 {
		goto fU
	}
	h9 = 1114111
fV:
	if h8 == 1 {
		goto fW
	}
	ia = h9
fX:
	v = ia
	goto e
fU:
	h9 = 65535
	goto fV
fW:
	ia = 255
	goto fX
fT:
	dr = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if dr&64 != 0 {
		v = 127
		goto e
	}
	ib = i + 28
	ds = int32(uint32(dr)>>2) & 7
	if dr&32 != 0 {
		dt = ib
		goto fY
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ib)))
	dt = oB
fY:
	du = ds * h5
	J = dt + du
	dv = ds * dq
	ah = dt + dv
	switch ds + -1 {
	default:
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	}
	aU = J
f2:
	if uint32(aU) < uint32(ah) {
		goto f3
	}
	v = 127
	goto e
d:
	v = C
	goto e
fZ:
	b2 = J + (dv-du)&-8
	if uint32(J) < uint32(b2) {
		goto f4
	}
	aY = 127
	aZ = J
	b5 = -128
R:
	if uint32(ah) <= uint32(aZ) {
		C = aY
		goto d
	}
	ir = aY
	dJ = aZ
	b6 = b5
f5:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	if b6&is == 0 {
		dL = ir
		iu = b6
		goto bb
	}
	dK = b6
f6:
	if dK != -128 {
		goto f7
	}
	it = 255
	b7 = -256
f8:
	if b7&is == 0 {
		dL = it
		iu = b7
		goto bb
	}
	dK = b7
	goto f6
f1:
	id = J + (dv-du)&-16
	if uint32(J) < uint32(id) {
		goto f9
	}
	dz = 127
	dA = J
	ih = -128
ga:
	if uint32(ah) <= uint32(dA) {
		C = dz
		goto d
	}
	ii = dz
	dB = dA
	b0 = ih
gb:
	ij = *(*int32)(unsafe.Add(a, uint32(dB)))
	if ij&b0 == 0 {
		dD = ii
		il = b0
		goto bc
	}
	dC = b0
gc:
	if dC != -128 {
		goto gd
	}
	ik = 255
	b1 = -256
ge:
	if b1&ij == 0 {
		dD = ik
		il = b1
		goto bc
	}
	dC = b1
	goto gc
f0:
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	if aU&3 == 0 {
		goto gf
	}
	dw = aU
gg:
	oD = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	if -1 < oD {
		aU = dw + 1
		goto f2
	}
	C = 255
	goto d
gf:
	aV = aU
gh:
	ic = aV + 4
	if uint32(ah) < uint32(ic) {
		goto gi
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if oC&-2139062144 == 0 {
		aV = ic
		goto gh
	}
	v = 255
	goto e
gi:
	if aV != ah {
		dw = aV
		goto gg
	}
	v = 127
	goto e
f9:
	ie = 127
	aB = J
	aW = -128
gj:
	oE = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	oF = *(*int32)(unsafe.Add(a, uint32(aB)))
	oG = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	oH = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dx = oE | oF | oG | oH
	if dx&aW == 0 {
		bY = ie
		bZ = aW
		goto bd
	}
	ig = 1114111
	if aW == -128 {
		goto gk
	}
	if aW == -65536 {
		C = ig
		goto d
	}
gl:
	if 65536 <= uint32(dx) {
		C = ig
		goto d
	}
	bY = 65535
	bZ = -65536
bd:
	dy = aB + 16
	if uint32(dy) < uint32(id) {
		ie = bY
		aB = dy
		aW = bZ
		goto gj
	}
	dz = bY
	dA = dy
	ih = bZ
	goto ga
gk:
	if 256 <= uint32(dx) {
		goto gl
	}
	bY = 255
	bZ = -256
	goto bd
bc:
	im = dB + 4
	if uint32(ah) <= uint32(im) {
		C = dD
		goto d
	}
	ii = dD
	dB = im
	b0 = il
	goto gb
gm:
	C = 1114111
	goto d
gd:
	if dC == -65536 {
		goto gm
	}
	ik = 65535
	b1 = -65536
	goto ge
f4:
	in = 127
	s = J
	aX = -128
gn:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(s+4))))
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	io = oI | oJ | oK | oL
	if io&aX&65535 == 0 {
		b3 = in
		dH = s
		b4 = aX
		goto S
	}
	if aX == -128 {
		goto gp
	}
	if aX != -256 {
		goto gq
	}
	v = 65535
	goto e
gr:
	aY = b3
	aZ = dI
	b5 = b4
	goto R
S:
	dI = dH + 8
	if uint32(dI) < uint32(b2) {
		in = b3
		s = dI
		aX = b4
		goto gn
	}
	goto gr
gs:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(s+10))))
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(s+8))))
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(s+12))))
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(s+14))))
	if 256 <= uint32(oM|oN|oO|oP) {
		C = dE
		goto d
	}
	b3 = 255
	dH = dF
	b4 = -256
	goto S
gq:
	ip = 65535
	iq = -65536
	dG = s + 8
	if uint32(b2) <= uint32(dG) {
		aY = ip
		aZ = dG
		b5 = iq
		goto R
	}
	b3 = ip
	dH = dG
	b4 = iq
	goto S
gp:
	dE = 65535
	if 256 <= uint32(io&dE) {
		C = dE
		goto d
	}
	dF = s + 8
	if uint32(dF) < uint32(b2) {
		goto gs
	}
	aY = 255
	aZ = dF
	b5 = -256
	goto R
gt:
	C = dL
	goto d
bb:
	iv = dJ + 2
	if uint32(iv) < uint32(ah) {
		ir = dL
		dJ = iv
		b6 = iu
		goto f5
	}
	goto gt
gu:
	v = 65535
	goto e
f7:
	if dK == -256 {
		goto gu
	}
	it = 65535
	b7 = -65536
	goto f8
fr:
	iw = aA
	goto fs
a6:
	oT = Fn2996(m, h, b8, dM)
	a = m.M
	if oT != -1 {
		b9 = ag
		goto t
	}
	cb = 1
	goto s
ft:
	if b8 == 0 {
		b9 = a0
		goto t
	}
	goto a6
cR:
	iy = 1
	goto cS
cs:
	*(*uint16)(unsafe.Add(a, uint32(dN+a1<<1))) = uint16(B)
	dO = a1
	goto ao
cr:
	*(*uint8)(unsafe.Add(a, uint32(dN+a1))) = uint8(B)
	oX = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dO = oX
	goto ao
cw:
	o2 = 48
	*(*uint16)(unsafe.Add(a, uint32(a3+a2<<1))) = uint16(o2)
	a4 = a2
	a5 = a3
	goto ap
cv:
	oZ = 48
	*(*uint8)(unsafe.Add(a, uint32(a3+a2))) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+796))
	a4 = o0
	a5 = o1
	goto ap
cy:
	*(*uint16)(unsafe.Add(a, uint32(a5+dP<<1))) = uint16(d)
	dQ = a4
	goto aq
cx:
	*(*uint8)(unsafe.Add(a, uint32(a5+dP))) = uint8(d)
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dQ = o4
	goto aq
cz:
	dR = iD
	goto cA
cC:
	iI = 2
	dV = dS + aj<<(uint(iI)%32)
	iJ = dV + a6<<(uint(iI)%32)
	if uint32(iJ) <= uint32(dV) {
		a7 = aj
		goto u
	}
	dW = dV
gv:
	*(*int32)(unsafe.Add(a, uint32(dW))) = O
	iK = dW + 4
	if uint32(iK) < uint32(iJ) {
		dW = iK
		goto gv
	}
	a7 = aj
	goto u
cB:
	iF = 1
	dT = dS + aj<<(uint(iF)%32)
	iG = dT + a6<<(uint(iF)%32)
	if uint32(iG) <= uint32(dT) {
		a7 = aj
		goto u
	}
	dU = dT
gw:
	*(*uint16)(unsafe.Add(a, uint32(dU))) = uint16(O)
	iH = dU + 2
	if uint32(iH) < uint32(iG) {
		dU = iH
		goto gw
	}
	a7 = aj
	goto u
cG:
	*(*uint16)(unsafe.Add(a, uint32(dX+a8<<1))) = uint16(B)
	dY = a8
	goto as
cF:
	*(*uint8)(unsafe.Add(a, uint32(dX+a8))) = uint8(B)
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dY = o8
	goto as
cJ:
	pd = 48
	*(*uint16)(unsafe.Add(a, uint32(ba+a9<<1))) = uint16(pd)
	bb = ba
	bc = a9
	goto at
cI:
	pa = 48
	*(*uint8)(unsafe.Add(a, uint32(ba+a9))) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(b)+812))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+796))
	bb = pc
	bc = pb
	goto at
cL:
	*(*uint16)(unsafe.Add(a, uint32(bb+dZ<<1))) = uint16(d)
	d0 = bc
	goto au
cK:
	*(*uint8)(unsafe.Add(a, uint32(bb+dZ))) = uint8(d)
	pf = *(*int32)(unsafe.Add(a, uint32(b)+812))
	d0 = pf
	goto au
cO:
	iQ = 2
	d4 = d1 + ak<<(uint(iQ)%32)
	iR = d4 + be<<(uint(iQ)%32)
	if uint32(iR) <= uint32(d4) {
		bf = ak
		goto w
	}
	d5 = d4
gx:
	*(*int32)(unsafe.Add(a, uint32(d5))) = 32
	iS = d5 + 4
	if uint32(iS) < uint32(iR) {
		d5 = iS
		goto gx
	}
	bf = ak
	goto w
cN:
	iN = 1
	d2 = d1 + ak<<(uint(iN)%32)
	iO = d2 + be<<(uint(iN)%32)
	if uint32(iO) <= uint32(d2) {
		bf = ak
		goto w
	}
	d3 = d2
gy:
	pm = 32
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(pm)
	iP = d3 + 2
	if uint32(iP) < uint32(iO) {
		d3 = iP
		goto gy
	}
	bf = ak
	goto w
al:
	if e == 0 {
		goto m
	}
	iV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iV {
		goto m
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iW
	if iW != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
	goto m
by:
	i3 = cc
	goto bz
bA:
	i4 = 1
	goto bB
bE:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = jd
	py = int32(*(*uint8)(unsafe.Add(a, uint32(h+33))))
	if py != jd {
		ce = w
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if pz != d9 {
		goto gz
	}
	jh = w
gA:
	pA = Fn3040(m, jh)
	a = m.M
	ce = pA
	goto F
gz:
	je = Fn3041(m, w, d9)
	a = m.M
	if je != 0 {
		jh = je
		goto gA
	}
	jf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jg
	if jg != 0 {
		goto be
	}
	Fn2144(m, w)
	a = m.M
be:
	ce = 0
	goto F
}
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, b1, ft, s, Y, b2, fu, bj, b3, fv, fw, fx, fy, fz, bL, fA int32
	var fB, b4, fC, fD, bk, fE, h, b5, G, b6, fF, fG, b7, b8, fH, Z int32
	var fI, fJ, b9, ca, fK, aa, fL, fM, cb, cc, fN, ab, fO, fP, cd, ce int32
	var fQ, ac, fR, fS, cf, cg, ch, H, ci, fT, fU, cj, ck, fV, ad, fW int32
	var fX, cl, cm, bl, fY, i, cn, I, co, fZ, f0, cp, cq, f1, ae, f2 int32
	var f3, cr, cs, f4, af, f5, f6, ct, cu, f7, ag, f8, f9, cv, cw, ga int32
	var ah, gb, gc, cx, cy, cz, J, cA, gd, ge, cB, cC, gf, ai, gg, gh int32
	var cD, cE, bm, gi, j, cF, K, cG, gj, gk, cH, cI, gl, aj, gm, gn int32
	var cJ, cK, gp, ak, gq, gr, cL, cM, gs, al, gt, gu, cN, cO, gv, am int32
	var gw, gx, cP, cQ, gy, an, gz, gA, cR, cS, bn, gB, S, gC, ao, gD int32
	var gE, cT, cU, bo, gF, T, gG, ap, gH, gI, cV, cW, bp, gJ, z, gK int32
	var aq, gL, gM, cX, cY, gN, ar, gO, gP, cZ, c0, c1, L, c2, gQ, gR int32
	var c3, c4, bq, gS, u, gT, as, gU, gV, c5, c6, gW, at, gX, gY, c7 int32
	var c8, gZ, au, g0, g1, c9, da, br, g2, v, g3, av, g4, g5, db, dc int32
	var g6, bM, dd, bN, de, bO, df, bP, dg, bQ, dh, bR, di, bS, dj, bT int32
	var dk, bU, dl, bV, dm, bW, dn, bX, do, bY, dp, t, w, k, g7, g8 int32
	var dq, dr, g9, aw, ha, hb, ds, dt, bs, hc, o, hd, ax, he, hf, du int32
	var dv, hg, ay, hh, hi, dw, dx, hj, az, hk, hl, dy, dz, hm, aA, hn int32
	var ho, dA, dB, bt, hp, l, hq, aB, hr, hs, dC, dD, ht, aC, hu, hv int32
	var dE, dF, hw, aD, hx, hy, dG, dH, hz, aE, hA, hB, dI, dJ, dK, N int32
	var dL, hC, hD, dM, dN, bu, hE, n, hF, aF, hG, hH, dO, dP, hI, aG int32
	var hJ, hK, dQ, dR, hL, aH, hM, hN, dS, dT, hO, aI, hP, hQ, dU, dV int32
	var dW, O, dX, hR, hS, dY, dZ, bv, hT, x, hU, aJ, hV, hW, d0, d1 int32
	var hX, aK, hY, hZ, d2, d3, h0, aL, h1, h2, d4, d5, bw, h3, y, h4 int32
	var aM, h5, h6, d6, d7, h7, aN, h8, h9, d8, d9, ia, aO, ib, ic, ea int32
	var eb, bx, id, A, ie, aP, ig, ih, ec, ed, ii, aQ, ij, ik, ee, ef int32
	var eg, P, eh, il, im, ei, ej, by, in, B, io, aR, ip, iq, ek, el int32
	var ir, aS, is, it, em, en, eo, Q, ep, iu, iv, eq, er, bz, iw, C int32
	var ix, aT, iy, iz, es, et, iA, aU, iB, iC, eu, ev, bA, iD, D, iE int32
	var aV, iF, iG, ew, ex, iH, aW, iI, iJ, ey, ez, bB, iK, p, iL, aX int32
	var iM, iN, eA, eB, iO, aY, iP, iQ, eC, eD, iR, aZ, iS, iT, eE, eF int32
	var iU, a0, iV, iW, eG, eH, bC, iX, q, iY, a1, iZ, i0, eI, eJ, i1 int32
	var a2, i2, i3, eK, eL, i4, a3, i5, i6, eM, eN, i7, a4, i8, i9, eO int32
	var eP, bD, ja, E, jb, a5, jc, jd, eQ, eR, je, a6, jf, jg, eS, eT int32
	var bE, jh, F, ji, a7, jj, jk, eU, eV, jl, a8, jm, jn, eW, eX, bF int32
	var jo, r, eY, R, eZ, jp, jq, e0, e1, jr, a9, js, jt, e2, e3, ju int32
	var ba, jv, jw, e4, e5, jx, bb, jy, jz, e6, e7, bG, jA, U, jB, bc int32
	var jC, jD, e8, e9, bH, jE, V, jF, bd, jG, jH, fa, fb, bI, jI, W int32
	var jJ, be, jK, jL, fc, fd, f, g, bZ, jM, fe, bJ, jN, ff, bK, jO int32
	var fg, e, jP, bf, jQ, jR, fh, fi, jS, bg, jT, jU, fj, fk, jV, bh int32
	var jW, jX, fl, fm, jY, bi, jZ, j0, fn, fo, b, c, d, fp, fq, X int32
	var fr, fs int32
	_, _ = fy, fC
	if l1 == 0 {
		return 20198636
	}
	b0 = 16879720
	b1 = 0
	ft = m.G0
	s = ft - 112
	m.G0 = s
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y+788)))
	if uint32(b2) <= uint32(s) {
		bL = b1
		goto i
	}
	if uint32(s) < uint32(b2+-16384) {
		bL = b1
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Y+792)))
	if uint32(s) < uint32(fu) {
		goto aq
	}
	bj = Y + 44
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if b3 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1
	fv = *(*int32)(unsafe.Add(a, uint32(Y+784)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b0
	fw = base.I32_div_s(fv-s, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, _consts[12]))
	fy = Fn4108(m, Y, fx, 16857192, s+16)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + -1
ar:
	bL = base.B2i32(b3 == 0)
i:
	m.G0 = s + 112
	if bL != 0 {
		return 0
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch fD + -1 {
	case 0:
		goto as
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
	case 11:
		goto aD
	case 12:
		goto aE
	case 13:
		goto aF
	case 14:
		goto aG
	case 15:
		goto aH
	case 16:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	case 20:
		goto aM
	case 21:
		goto aN
	case 22:
		goto aO
	case 23:
		goto aP
	case 24:
		goto aQ
	case 25:
		goto aR
	case 26:
		goto aS
	case 27:
		goto aT
	default:
		e = 0
	}
c:
	jP = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bf = Fn1648(m, jP)
	a = m.M
	if bf != 0 {
		goto aU
	}
	b = e
a:
	X = b
g:
	if X == 0 {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fr {
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fs
	if fs != 0 {
		goto h
	}
	Fn2144(m, X)
	a = m.M
h:
	return 0
aq:
	fA = *(*int32)(unsafe.Add(a, uint32(Y+784)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b0
	fB = base.I32_div_s(fA-s, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	b4 = s + 32
	fC = Fn12657(m, b4, 80, 16857148, s)
	a = m.M
	Fn4734(m, 16893317, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		X = c
		goto g
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		X = c
		goto g
	}
	Fn2144(m, d)
	a = m.M
	X = c
	goto g
aR:
	bK = 0
	jO = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	fg = Fn2626(m, jO, bK, bK)
	a = m.M
	if fg == bK {
		b = bK
		goto a
	}
	e = fg
	goto c
aT:
	bJ = 0
	jN = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	ff = Fn2626(m, jN, bJ, bJ)
	a = m.M
	if ff == bJ {
		b = bJ
		goto a
	}
	e = ff
	goto c
aS:
	bZ = 0
	jM = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	fe = Fn2626(m, jM, bZ, bZ)
	a = m.M
	if fe != 0 {
		e = fe
		goto c
	}
	b = bZ
	goto a
d:
	Fn2144(m, g)
	a = m.M
	e = f
	goto c
aQ:
	bI = 0
	jI = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	W = Fn2626(m, jI, bI, bI)
	a = m.M
	if W == bI {
		b = bI
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	be = Fn3540(m, l0, jJ)
	a = m.M
	if be != 0 {
		goto aV
	}
	b = W
	goto a
aP:
	bH = 0
	jE = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	V = Fn2626(m, jE, bH, bH)
	a = m.M
	if V == bH {
		b = bH
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bd = Fn3539(m, l0, jF, 1598)
	a = m.M
	if bd != 0 {
		goto aW
	}
	b = V
	goto a
aO:
	bG = 0
	jA = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	U = Fn2626(m, jA, bG, bG)
	a = m.M
	if U == bG {
		b = bG
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = Fn3539(m, l0, jB, 1598)
	a = m.M
	if bc != 0 {
		goto aX
	}
	b = U
	goto a
aN:
	bF = 0
	jo = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	r = Fn2626(m, jo, bF, bF)
	a = m.M
	if r == bF {
		b = bF
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if eY != 0 {
		goto aY
	}
	R = 20198636
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eZ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eZ + 1
a0:
	jp = *(*int32)(unsafe.Add(a, uint32(l0+844)))
	jq = Fn2171(m, r, jp, R)
	a = m.M
	if jq == -1 {
		c = r
		d = R
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e0 {
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e1
	if e1 != 0 {
		goto j
	}
	Fn2144(m, R)
	a = m.M
j:
	jr = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a9 = Fn3539(m, l0, jr, 1597)
	a = m.M
	if a9 != 0 {
		goto a1
	}
	b = r
	goto a
aM:
	bE = 0
	jh = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	F = Fn2626(m, jh, bE, bE)
	a = m.M
	if F == bE {
		b = bE
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a7 = Fn3539(m, l0, ji, 1597)
	a = m.M
	if a7 != 0 {
		goto a2
	}
	b = F
	goto a
aL:
	bD = 0
	ja = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	E = Fn2626(m, ja, bD, bD)
	a = m.M
	if E == bD {
		b = bD
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a5 = Fn3540(m, l0, jb)
	a = m.M
	if a5 != 0 {
		goto a3
	}
	b = E
	goto a
aK:
	bC = 0
	iX = *(*int32)(unsafe.Add(a, uint32(l0+500)))
	q = Fn2626(m, iX, bC, bC)
	a = m.M
	if q == bC {
		b = bC
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = Fn3539(m, l0, iY, 1590)
	a = m.M
	if a1 != 0 {
		goto a4
	}
	b = q
	goto a
aJ:
	bB = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	p = Fn2626(m, iK, bB, bB)
	a = m.M
	if p == bB {
		b = bB
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = Fn3539(m, l0, iL, 1590)
	a = m.M
	if aX != 0 {
		goto a5
	}
	b = p
	goto a
aI:
	bA = 0
	iD = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	D = Fn2626(m, iD, bA, bA)
	a = m.M
	if D == bA {
		b = bA
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn3540(m, l0, iE)
	a = m.M
	if aV != 0 {
		goto a6
	}
	b = D
	goto a
aH:
	bz = 0
	iw = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	C = Fn2626(m, iw, bz, bz)
	a = m.M
	if C == bz {
		b = bz
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = Fn3540(m, l0, ix)
	a = m.M
	if aT != 0 {
		goto a7
	}
	b = C
	goto a
aG:
	by = 0
	in = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = Fn2626(m, in, by, by)
	a = m.M
	if B == by {
		b = by
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aR = Fn3539(m, l0, io, 1594)
	a = m.M
	if aR != 0 {
		goto a8
	}
	b = B
	goto a
aF:
	bx = 0
	id = *(*int32)(unsafe.Add(a, uint32(l0+552)))
	A = Fn2626(m, id, bx, bx)
	a = m.M
	if A == bx {
		b = bx
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = Fn3539(m, l0, ie, 1594)
	a = m.M
	if aP != 0 {
		goto a9
	}
	b = A
	goto a
aE:
	bw = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	y = Fn2626(m, h3, bw, bw)
	a = m.M
	if y == bw {
		b = bw
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aM = Fn3540(m, l0, h4)
	a = m.M
	if aM != 0 {
		goto ba
	}
	b = y
	goto a
aD:
	bv = 0
	hT = *(*int32)(unsafe.Add(a, uint32(l0+548)))
	x = Fn2626(m, hT, bv, bv)
	a = m.M
	if x == bv {
		b = bv
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = Fn3540(m, l0, hU)
	a = m.M
	if aJ != 0 {
		goto bb
	}
	b = x
	goto a
aC:
	bu = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	n = Fn2626(m, hE, bu, bu)
	a = m.M
	if n == bu {
		b = bu
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = Fn3540(m, l0, hF)
	a = m.M
	if aF != 0 {
		goto bc
	}
	b = n
	goto a
aB:
	bt = 0
	hp = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	l = Fn2626(m, hp, bt, bt)
	a = m.M
	if l == bt {
		b = bt
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = Fn3540(m, l0, hq)
	a = m.M
	if aB != 0 {
		goto bd
	}
	b = l
	goto a
aA:
	bs = 0
	hc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	o = Fn2626(m, hc, bs, bs)
	a = m.M
	if o == bs {
		b = bs
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ax = Fn3540(m, l0, hd)
	a = m.M
	if ax != 0 {
		goto be
	}
	b = o
	goto a
az:
	br = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	v = Fn2626(m, g2, br, br)
	a = m.M
	if v == br {
		b = br
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = Fn3540(m, l0, g3)
	a = m.M
	if av != 0 {
		goto bf
	}
	b = v
	goto a
ay:
	bq = 0
	gS = *(*int32)(unsafe.Add(a, uint32(l0+512)))
	u = Fn2626(m, gS, bq, bq)
	a = m.M
	if u == bq {
		b = bq
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = Fn3540(m, l0, gT)
	a = m.M
	if as != 0 {
		goto bg
	}
	b = u
	goto a
ax:
	bp = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	z = Fn2626(m, gJ, bp, bp)
	a = m.M
	if z == bp {
		b = bp
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = Fn3539(m, l0, gK, 1591)
	a = m.M
	if aq != 0 {
		goto bh
	}
	b = z
	goto a
aw:
	bo = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	T = Fn2626(m, gF, bo, bo)
	a = m.M
	if T == bo {
		b = bo
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = Fn3539(m, l0, gG, 1591)
	a = m.M
	if ap != 0 {
		goto bi
	}
	b = T
	goto a
av:
	bn = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	S = Fn2626(m, gB, bn, bn)
	a = m.M
	if S == bn {
		b = bn
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = Fn3540(m, l0, gC)
	a = m.M
	if ao != 0 {
		goto bj
	}
	b = S
	goto a
au:
	bm = 0
	gi = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	j = Fn2626(m, gi, bm, bm)
	a = m.M
	if j == bm {
		b = bm
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cF != 0 {
		goto bk
	}
	K = 20198636
bl:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cG + 1
bm:
	gj = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	gk = Fn2171(m, j, gj, K)
	a = m.M
	if gk == -1 {
		c = j
		d = K
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cI
	if cI != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	gl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aj = Fn3539(m, l0, gl, 1591)
	a = m.M
	if aj != 0 {
		goto bn
	}
	b = j
	goto a
at:
	bl = 0
	fY = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	i = Fn2626(m, fY, bl, bl)
	a = m.M
	if i == bl {
		b = bl
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cn != 0 {
		goto bo
	}
	I = 20198636
bp:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = co + 1
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	f0 = Fn2171(m, i, fZ, I)
	a = m.M
	if f0 == -1 {
		c = i
		d = I
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto l
	}
	Fn2144(m, I)
	a = m.M
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = Fn3564(m, l0, f1)
	a = m.M
	if ae != 0 {
		goto br
	}
	b = i
	goto a
as:
	bk = 0
	fE = *(*int32)(unsafe.Add(a, uint32(l0+184)))
	h = Fn2626(m, fE, bk, bk)
	a = m.M
	if h == bk {
		b = bk
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b5 != 0 {
		goto bs
	}
	G = 20198636
bt:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b6 + 1
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	fG = Fn2171(m, h, fF, G)
	a = m.M
	if fG == -1 {
		c = h
		d = G
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto m
	}
	Fn2144(m, G)
	a = m.M
m:
	fH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Z = Fn3564(m, l0, fH)
	a = m.M
	if Z != 0 {
		goto bv
	}
	b = h
	goto a
bs:
	G = b5
	goto bt
bv:
	fI = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	fJ = Fn2171(m, h, fI, Z)
	a = m.M
	if fJ == -1 {
		c = h
		d = Z
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto n
	}
	Fn2144(m, Z)
	a = m.M
n:
	fK = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aa = Fn3539(m, l0, fK, 1590)
	a = m.M
	if aa == 0 {
		b = h
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	fM = Fn2171(m, h, fL, aa)
	a = m.M
	if fM == -1 {
		c = h
		d = aa
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto o
	}
	Fn2144(m, aa)
	a = m.M
o:
	fN = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = Fn3539(m, l0, fN, 1591)
	a = m.M
	if ab == 0 {
		b = h
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	fP = Fn2171(m, h, fO, ab)
	a = m.M
	if fP == -1 {
		c = h
		d = ab
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto p
	}
	Fn2144(m, ab)
	a = m.M
p:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = Fn3540(m, l0, fQ)
	a = m.M
	if ac == 0 {
		b = h
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	fS = Fn2171(m, h, fR, ac)
	a = m.M
	if fS == -1 {
		c = h
		d = ac
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto q
	}
	Fn2144(m, ac)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ch != 0 {
		goto bw
	}
	H = 20198636
bx:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci + 1
by:
	fT = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	fU = Fn2171(m, h, fT, H)
	a = m.M
	if fU == -1 {
		c = h
		d = H
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ck
	if ck != 0 {
		goto r
	}
	Fn2144(m, H)
	a = m.M
r:
	fV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = Fn3539(m, l0, fV, 1592)
	a = m.M
	if ad != 0 {
		goto bz
	}
	b = h
	goto a
bw:
	H = ch
	goto bx
bz:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	fX = Fn2171(m, h, fW, ad)
	a = m.M
	if fX == -1 {
		c = h
		d = ad
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		e = h
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm == 0 {
		f = h
		g = ad
		goto d
	}
	e = h
	goto c
bo:
	I = cn
	goto bp
br:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	f3 = Fn2171(m, i, f2, ae)
	a = m.M
	if f3 == -1 {
		c = i
		d = ae
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto s
	}
	Fn2144(m, ae)
	a = m.M
s:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	af = Fn3539(m, l0, f4, 1590)
	a = m.M
	if af == 0 {
		b = i
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	f6 = Fn2171(m, i, f5, af)
	a = m.M
	if f6 == -1 {
		c = i
		d = af
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto t
	}
	Fn2144(m, af)
	a = m.M
t:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ag = Fn3539(m, l0, f7, 1591)
	a = m.M
	if ag == 0 {
		b = i
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	f9 = Fn2171(m, i, f8, ag)
	a = m.M
	if f9 == -1 {
		c = i
		d = ag
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto u
	}
	Fn2144(m, ag)
	a = m.M
u:
	ga = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ah = Fn3540(m, l0, ga)
	a = m.M
	if ah == 0 {
		b = i
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0+904)))
	gc = Fn2171(m, i, gb, ah)
	a = m.M
	if gc == -1 {
		c = i
		d = ah
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto v
	}
	Fn2144(m, ah)
	a = m.M
v:
	cz = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cz != 0 {
		goto bA
	}
	J = 20198636
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
bC:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	ge = Fn2171(m, i, gd, J)
	a = m.M
	if ge == -1 {
		c = i
		d = J
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto w
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto w
	}
	Fn2144(m, J)
	a = m.M
w:
	gf = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ai = Fn3539(m, l0, gf, 1592)
	a = m.M
	if ai != 0 {
		goto bD
	}
	b = i
	goto a
bA:
	J = cz
	goto bB
bD:
	gg = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gh = Fn2171(m, i, gg, ai)
	a = m.M
	if gh == -1 {
		c = i
		d = ai
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		e = i
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE == 0 {
		f = i
		g = ai
		goto d
	}
	e = i
	goto c
bk:
	K = cF
	goto bl
bn:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+632)))
	gn = Fn2171(m, j, gm, aj)
	a = m.M
	if gn == -1 {
		c = j
		d = aj
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		goto x
	}
	Fn2144(m, aj)
	a = m.M
x:
	gp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ak = Fn3539(m, l0, gp, 1593)
	a = m.M
	if ak == 0 {
		b = j
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	gr = Fn2171(m, j, gq, ak)
	a = m.M
	if gr == -1 {
		c = j
		d = ak
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM
	if cM != 0 {
		goto y
	}
	Fn2144(m, ak)
	a = m.M
y:
	gs = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	al = Fn3539(m, l0, gs, 1590)
	a = m.M
	if al == 0 {
		b = j
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	gu = Fn2171(m, j, gt, al)
	a = m.M
	if gu == -1 {
		c = j
		d = al
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto z
	}
	Fn2144(m, al)
	a = m.M
z:
	gv = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	am = Fn3539(m, l0, gv, 1591)
	a = m.M
	if am == 0 {
		b = j
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+688)))
	gx = Fn2171(m, j, gw, am)
	a = m.M
	if gx == -1 {
		c = j
		d = am
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto A
	}
	Fn2144(m, am)
	a = m.M
A:
	gy = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	an = Fn3539(m, l0, gy, 1592)
	a = m.M
	if an == 0 {
		b = j
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gA = Fn2171(m, j, gz, an)
	a = m.M
	if gA == -1 {
		c = j
		d = an
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		e = j
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS == 0 {
		f = j
		g = an
		goto d
	}
	e = j
	goto c
bj:
	gD = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gE = Fn2171(m, S, gD, ao)
	a = m.M
	if gE == -1 {
		c = S
		d = ao
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		e = S
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU == 0 {
		f = S
		g = ao
		goto d
	}
	e = S
	goto c
bi:
	gH = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	gI = Fn2171(m, T, gH, ap)
	a = m.M
	if gI == -1 {
		c = T
		d = ap
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		e = T
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW == 0 {
		f = T
		g = ap
		goto d
	}
	e = T
	goto c
bh:
	gL = *(*int32)(unsafe.Add(a, uint32(l0+944)))
	gM = Fn2171(m, z, gL, aq)
	a = m.M
	if gM == -1 {
		c = z
		d = aq
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto B
	}
	Fn2144(m, aq)
	a = m.M
B:
	gN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn3540(m, l0, gN)
	a = m.M
	if ar == 0 {
		b = z
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	gP = Fn2171(m, z, gO, ar)
	a = m.M
	if gP == -1 {
		c = z
		d = ar
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto C
	}
	Fn2144(m, ar)
	a = m.M
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c1 != 0 {
		goto bE
	}
	L = 20198636
bF:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + 1
bG:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	gR = Fn2171(m, z, gQ, L)
	a = m.M
	if gR == -1 {
		c = z
		d = L
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		e = z
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 == 0 {
		f = z
		g = L
		goto d
	}
	e = z
	goto c
bE:
	L = c1
	goto bF
bg:
	gU = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	gV = Fn2171(m, u, gU, as)
	a = m.M
	if gV == -1 {
		c = u
		d = as
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto D
	}
	Fn2144(m, as)
	a = m.M
D:
	gW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = Fn3539(m, l0, gW, 1592)
	a = m.M
	if at == 0 {
		b = u
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0+972)))
	gY = Fn2171(m, u, gX, at)
	a = m.M
	if gY == -1 {
		c = u
		d = at
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto E
	}
	Fn2144(m, at)
	a = m.M
E:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	au = Fn3540(m, l0, gZ)
	a = m.M
	if au == 0 {
		b = u
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	g1 = Fn2171(m, u, g0, au)
	a = m.M
	if g1 == -1 {
		c = u
		d = au
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		e = u
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da == 0 {
		f = u
		g = au
		goto d
	}
	e = u
	goto c
bf:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	g5 = Fn2171(m, v, g4, av)
	a = m.M
	if g5 == -1 {
		c = v
		d = av
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dc
	if dc != 0 {
		goto F
	}
	Fn2144(m, av)
	a = m.M
F:
	g6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch g6 + -1 {
	default:
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 9:
		goto bP
	case 10:
		goto bQ
	case 11:
		goto bR
	case 12:
		goto bS
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if dd < 1073741824 {
		t = bM
		w = dd
		goto e
	}
	k = bM
f:
	if k == 0 {
		b = v
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	g8 = Fn2171(m, v, g7, k)
	a = m.M
	if g8 == -1 {
		c = v
		d = k
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto G
	}
	Fn2144(m, k)
	a = m.M
G:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aw = Fn3540(m, l0, g9)
	a = m.M
	if aw != 0 {
		goto bT
	}
	b = v
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
	k = t
	goto f
bS:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	dp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dp {
		k = bY
		goto f
	}
	t = bY
	w = dp
	goto e
bR:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if do < 1073741824 {
		t = bX
		w = do
		goto e
	}
	k = bX
	goto f
bQ:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	dn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dn < 1073741824 {
		t = bW
		w = dn
		goto e
	}
	k = bW
	goto f
bP:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dm < 1073741824 {
		t = bV
		w = dm
		goto e
	}
	k = bV
	goto f
bO:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	dl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dl < 1073741824 {
		t = bU
		w = dl
		goto e
	}
	k = bU
	goto f
bN:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+276)))
	dk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dk < 1073741824 {
		t = bT
		w = dk
		goto e
	}
	k = bT
	goto f
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+436)))
	dj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dj < 1073741824 {
		t = bS
		w = dj
		goto e
	}
	k = bS
	goto f
bL:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	di = *(*int32)(unsafe.Add(a, uint32(bR)))
	if di < 1073741824 {
		t = bR
		w = di
		goto e
	}
	k = bR
	goto f
bK:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	dh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dh < 1073741824 {
		t = bQ
		w = dh
		goto e
	}
	k = bQ
	goto f
bJ:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	dg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dg < 1073741824 {
		t = bP
		w = dg
		goto e
	}
	k = bP
	goto f
bI:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+376)))
	df = *(*int32)(unsafe.Add(a, uint32(bO)))
	if df < 1073741824 {
		t = bO
		w = df
		goto e
	}
	k = bO
	goto f
bH:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+484)))
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if de < 1073741824 {
		t = bN
		w = de
		goto e
	}
	k = bN
	goto f
bT:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hb = Fn2171(m, v, ha, aw)
	a = m.M
	if hb == -1 {
		c = v
		d = aw
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		e = v
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt == 0 {
		f = v
		g = aw
		goto d
	}
	e = v
	goto c
be:
	he = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hf = Fn2171(m, o, he, ax)
	a = m.M
	if hf == -1 {
		c = o
		d = ax
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto H
	}
	Fn2144(m, ax)
	a = m.M
H:
	hg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = Fn3540(m, l0, hg)
	a = m.M
	if ay == 0 {
		b = o
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	hi = Fn2171(m, o, hh, ay)
	a = m.M
	if hi == -1 {
		c = o
		d = ay
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto I
	}
	Fn2144(m, ay)
	a = m.M
I:
	hj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	az = Fn3540(m, l0, hj)
	a = m.M
	if az == 0 {
		b = o
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	hl = Fn2171(m, o, hk, az)
	a = m.M
	if hl == -1 {
		c = o
		d = az
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto J
	}
	Fn2144(m, az)
	a = m.M
J:
	hm = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aA = Fn1648(m, hm)
	a = m.M
	if aA == 0 {
		b = o
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0+912)))
	ho = Fn2171(m, o, hn, aA)
	a = m.M
	if ho == -1 {
		c = o
		d = aA
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		e = o
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB == 0 {
		f = o
		g = aA
		goto d
	}
	e = o
	goto c
bd:
	hr = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hs = Fn2171(m, l, hr, aB)
	a = m.M
	if hs == -1 {
		c = l
		d = aB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto K
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto K
	}
	Fn2144(m, aB)
	a = m.M
K:
	ht = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = Fn3540(m, l0, ht)
	a = m.M
	if aC == 0 {
		b = l
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	hv = Fn2171(m, l, hu, aC)
	a = m.M
	if hv == -1 {
		c = l
		d = aC
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto L
	}
	Fn2144(m, aC)
	a = m.M
L:
	hw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aD = Fn3539(m, l0, hw, 1590)
	a = m.M
	if aD == 0 {
		b = l
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hy = Fn2171(m, l, hx, aD)
	a = m.M
	if hy == -1 {
		c = l
		d = aD
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto M
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto M
	}
	Fn2144(m, aD)
	a = m.M
M:
	hz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aE = Fn3539(m, l0, hz, 1590)
	a = m.M
	if aE == 0 {
		b = l
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	hB = Fn2171(m, l, hA, aE)
	a = m.M
	if hB == -1 {
		c = l
		d = aE
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto N
	}
	Fn2144(m, aE)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if dK != 0 {
		goto bU
	}
	N = 20198636
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dL {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dL + 1
bW:
	hC = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	hD = Fn2171(m, l, hC, N)
	a = m.M
	if hD == -1 {
		c = l
		d = N
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		e = l
		goto c
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN == 0 {
		f = l
		g = N
		goto d
	}
	e = l
	goto c
bU:
	N = dK
	goto bV
bc:
	hG = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	hH = Fn2171(m, n, hG, aF)
	a = m.M
	if hH == -1 {
		c = n
		d = aF
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto O
	}
	Fn2144(m, aF)
	a = m.M
O:
	hI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn3540(m, l0, hI)
	a = m.M
	if aG == 0 {
		b = n
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	hK = Fn2171(m, n, hJ, aG)
	a = m.M
	if hK == -1 {
		c = n
		d = aG
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto P
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto P
	}
	Fn2144(m, aG)
	a = m.M
P:
	hL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aH = Fn3539(m, l0, hL, 1590)
	a = m.M
	if aH == 0 {
		b = n
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hN = Fn2171(m, n, hM, aH)
	a = m.M
	if hN == -1 {
		c = n
		d = aH
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		goto Q
	}
	Fn2144(m, aH)
	a = m.M
Q:
	hO = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aI = Fn3539(m, l0, hO, 1590)
	a = m.M
	if aI == 0 {
		b = n
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	hQ = Fn2171(m, n, hP, aI)
	a = m.M
	if hQ == -1 {
		c = n
		d = aI
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dV
	if dV != 0 {
		goto R
	}
	Fn2144(m, aI)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if dW != 0 {
		goto bX
	}
	O = 20198636
bY:
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dX + 1
bZ:
	hR = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	hS = Fn2171(m, n, hR, O)
	a = m.M
	if hS == -1 {
		c = n
		d = O
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dY {
		e = n
		goto c
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dZ
	if dZ == 0 {
		f = n
		g = O
		goto d
	}
	e = n
	goto c
bX:
	O = dW
	goto bY
bb:
	hV = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	hW = Fn2171(m, x, hV, aJ)
	a = m.M
	if hW == -1 {
		c = x
		d = aJ
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		goto S
	}
	Fn2144(m, aJ)
	a = m.M
S:
	hX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aK = Fn3539(m, l0, hX, 1590)
	a = m.M
	if aK == 0 {
		b = x
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	hZ = Fn2171(m, x, hY, aK)
	a = m.M
	if hZ == -1 {
		c = x
		d = aK
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		goto T
	}
	Fn2144(m, aK)
	a = m.M
T:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aL = Fn3539(m, l0, h0, 1590)
	a = m.M
	if aL == 0 {
		b = x
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	h2 = Fn2171(m, x, h1, aL)
	a = m.M
	if h2 == -1 {
		c = x
		d = aL
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		e = x
		goto c
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 == 0 {
		f = x
		g = aL
		goto d
	}
	e = x
	goto c
ba:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	h6 = Fn2171(m, y, h5, aM)
	a = m.M
	if h6 == -1 {
		c = y
		d = aM
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto U
	}
	Fn2144(m, aM)
	a = m.M
U:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aN = Fn3539(m, l0, h7, 1590)
	a = m.M
	if aN == 0 {
		b = y
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	h9 = Fn2171(m, y, h8, aN)
	a = m.M
	if h9 == -1 {
		c = y
		d = aN
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d8 {
		goto V
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d9
	if d9 != 0 {
		goto V
	}
	Fn2144(m, aN)
	a = m.M
V:
	ia = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aO = Fn3539(m, l0, ia, 1590)
	a = m.M
	if aO == 0 {
		b = y
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	ic = Fn2171(m, y, ib, aO)
	a = m.M
	if ic == -1 {
		c = y
		d = aO
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ea {
		e = y
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb
	if eb == 0 {
		f = y
		g = aO
		goto d
	}
	e = y
	goto c
a9:
	ig = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	ih = Fn2171(m, A, ig, aP)
	a = m.M
	if ih == -1 {
		c = A
		d = aP
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto W
	}
	Fn2144(m, aP)
	a = m.M
W:
	ii = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aQ = Fn3539(m, l0, ii, 1590)
	a = m.M
	if aQ == 0 {
		b = A
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	ik = Fn2171(m, A, ij, aQ)
	a = m.M
	if ik == -1 {
		c = A
		d = aQ
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ef
	if ef != 0 {
		goto X
	}
	Fn2144(m, aQ)
	a = m.M
X:
	eg = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if eg != 0 {
		goto b0
	}
	P = 20198636
b1:
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eh + 1
b2:
	il = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	im = Fn2171(m, A, il, P)
	a = m.M
	if im == -1 {
		c = A
		d = P
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ei {
		e = A
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ej
	if ej == 0 {
		f = A
		g = P
		goto d
	}
	e = A
	goto c
b0:
	P = eg
	goto b1
a8:
	ip = *(*int32)(unsafe.Add(a, uint32(l0+772)))
	iq = Fn2171(m, B, ip, aR)
	a = m.M
	if iq == -1 {
		c = B
		d = aR
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto Y
	}
	Fn2144(m, aR)
	a = m.M
Y:
	ir = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aS = Fn3539(m, l0, ir, 1590)
	a = m.M
	if aS == 0 {
		b = B
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	it = Fn2171(m, B, is, aS)
	a = m.M
	if it == -1 {
		c = B
		d = aS
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto Z
	}
	Fn2144(m, aS)
	a = m.M
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if eo != 0 {
		goto b3
	}
	Q = 20198636
b4:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep + 1
b5:
	iu = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	iv = Fn2171(m, B, iu, Q)
	a = m.M
	if iv == -1 {
		c = B
		d = Q
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		e = B
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er == 0 {
		f = B
		g = Q
		goto d
	}
	e = B
	goto c
b3:
	Q = eo
	goto b4
a7:
	iy = *(*int32)(unsafe.Add(a, uint32(l0+932)))
	iz = Fn2171(m, C, iy, aT)
	a = m.M
	if iz == -1 {
		c = C
		d = aT
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto aa
	}
	Fn2144(m, aT)
	a = m.M
aa:
	iA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aU = Fn3539(m, l0, iA, 1595)
	a = m.M
	if aU == 0 {
		b = C
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0+648)))
	iC = Fn2171(m, C, iB, aU)
	a = m.M
	if iC == -1 {
		c = C
		d = aU
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eu {
		e = C
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ev
	if ev == 0 {
		f = C
		g = aU
		goto d
	}
	e = C
	goto c
a6:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+716)))
	iG = Fn2171(m, D, iF, aV)
	a = m.M
	if iG == -1 {
		c = D
		d = aV
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ex
	if ex != 0 {
		goto ab
	}
	Fn2144(m, aV)
	a = m.M
ab:
	iH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aW = Fn3540(m, l0, iH)
	a = m.M
	if aW == 0 {
		b = D
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0+652)))
	iJ = Fn2171(m, D, iI, aW)
	a = m.M
	if iJ == -1 {
		c = D
		d = aW
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		e = D
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez
	if ez == 0 {
		f = D
		g = aW
		goto d
	}
	e = D
	goto c
a5:
	iM = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	iN = Fn2171(m, p, iM, aX)
	a = m.M
	if iN == -1 {
		c = p
		d = aX
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eA {
		goto ac
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eB
	if eB != 0 {
		goto ac
	}
	Fn2144(m, aX)
	a = m.M
ac:
	iO = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aY = Fn3539(m, l0, iO, 1596)
	a = m.M
	if aY == 0 {
		b = p
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	iQ = Fn2171(m, p, iP, aY)
	a = m.M
	if iQ == -1 {
		c = p
		d = aY
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eC {
		goto ad
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eD
	if eD != 0 {
		goto ad
	}
	Fn2144(m, aY)
	a = m.M
ad:
	iR = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aZ = Fn3539(m, l0, iR, 1590)
	a = m.M
	if aZ == 0 {
		b = p
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	iT = Fn2171(m, p, iS, aZ)
	a = m.M
	if iT == -1 {
		c = p
		d = aZ
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eE {
		goto ae
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eF
	if eF != 0 {
		goto ae
	}
	Fn2144(m, aZ)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a0 = Fn3539(m, l0, iU, 1590)
	a = m.M
	if a0 == 0 {
		b = p
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	iW = Fn2171(m, p, iV, a0)
	a = m.M
	if iW == -1 {
		c = p
		d = a0
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		e = p
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH == 0 {
		f = p
		g = a0
		goto d
	}
	e = p
	goto c
a4:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	i0 = Fn2171(m, q, iZ, a1)
	a = m.M
	if i0 == -1 {
		c = q
		d = a1
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eI {
		goto af
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eJ
	if eJ != 0 {
		goto af
	}
	Fn2144(m, a1)
	a = m.M
af:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a2 = Fn3539(m, l0, i1, 1596)
	a = m.M
	if a2 == 0 {
		b = q
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	i3 = Fn2171(m, q, i2, a2)
	a = m.M
	if i3 == -1 {
		c = q
		d = a2
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto ag
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	if eL != 0 {
		goto ag
	}
	Fn2144(m, a2)
	a = m.M
ag:
	i4 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	a3 = Fn3539(m, l0, i4, 1590)
	a = m.M
	if a3 == 0 {
		b = q
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	i6 = Fn2171(m, q, i5, a3)
	a = m.M
	if i6 == -1 {
		c = q
		d = a3
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		goto ah
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		goto ah
	}
	Fn2144(m, a3)
	a = m.M
ah:
	i7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a4 = Fn3539(m, l0, i7, 1590)
	a = m.M
	if a4 == 0 {
		b = q
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+732)))
	i9 = Fn2171(m, q, i8, a4)
	a = m.M
	if i9 == -1 {
		c = q
		d = a4
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		e = q
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP == 0 {
		f = q
		g = a4
		goto d
	}
	e = q
	goto c
a3:
	jc = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	jd = Fn2171(m, E, jc, a5)
	a = m.M
	if jd == -1 {
		c = E
		d = a5
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eR
	if eR != 0 {
		goto ai
	}
	Fn2144(m, a5)
	a = m.M
ai:
	je = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a6 = Fn3540(m, l0, je)
	a = m.M
	if a6 == 0 {
		b = E
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0+848)))
	jg = Fn2171(m, E, jf, a6)
	a = m.M
	if jg == -1 {
		c = E
		d = a6
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eS {
		e = E
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eT
	if eT == 0 {
		f = E
		g = a6
		goto d
	}
	e = E
	goto c
a2:
	jj = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jk = Fn2171(m, F, jj, a7)
	a = m.M
	if jk == -1 {
		c = F
		d = a7
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eV
	if eV != 0 {
		goto aj
	}
	Fn2144(m, a7)
	a = m.M
aj:
	jl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a8 = Fn1648(m, jl)
	a = m.M
	if a8 == 0 {
		b = F
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	jn = Fn2171(m, F, jm, a8)
	a = m.M
	if jn == -1 {
		c = F
		d = a8
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eW {
		e = F
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eX
	if eX == 0 {
		f = F
		g = a8
		goto d
	}
	e = F
	goto c
aY:
	R = eY
	goto aZ
a1:
	js = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jt = Fn2171(m, r, js, a9)
	a = m.M
	if jt == -1 {
		c = r
		d = a9
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		goto ak
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3
	if e3 != 0 {
		goto ak
	}
	Fn2144(m, a9)
	a = m.M
ak:
	ju = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ba = Fn1648(m, ju)
	a = m.M
	if ba == 0 {
		b = r
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0+824)))
	jw = Fn2171(m, r, jv, ba)
	a = m.M
	if jw == -1 {
		c = r
		d = ba
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e5
	if e5 != 0 {
		goto al
	}
	Fn2144(m, ba)
	a = m.M
al:
	jx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bb = Fn1648(m, jx)
	a = m.M
	if bb == 0 {
		b = r
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l0+768)))
	jz = Fn2171(m, r, jy, bb)
	a = m.M
	if jz == -1 {
		c = r
		d = bb
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e6 {
		e = r
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	if e7 == 0 {
		f = r
		g = bb
		goto d
	}
	e = r
	goto c
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jD = Fn2171(m, U, jC, bc)
	a = m.M
	if jD == -1 {
		c = U
		d = bc
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		e = U
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 == 0 {
		f = U
		g = bc
		goto d
	}
	e = U
	goto c
aW:
	jG = *(*int32)(unsafe.Add(a, uint32(l0+856)))
	jH = Fn2171(m, V, jG, bd)
	a = m.M
	if jH == -1 {
		c = V
		d = bd
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		e = V
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb == 0 {
		f = V
		g = bd
		goto d
	}
	e = V
	goto c
aV:
	jK = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	jL = Fn2171(m, W, jK, be)
	a = m.M
	if jL == -1 {
		c = W
		d = be
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fc {
		e = W
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fd
	if fd != 0 {
		e = W
		goto c
	}
	f = W
	g = be
	goto d
aU:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	jR = Fn2171(m, e, jQ, bf)
	a = m.M
	if jR < 0 {
		c = e
		d = bf
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fi
	if fi != 0 {
		goto am
	}
	Fn2144(m, bf)
	a = m.M
am:
	jS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bg = Fn1648(m, jS)
	a = m.M
	if bg == 0 {
		b = e
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	jU = Fn2171(m, e, jT, bg)
	a = m.M
	if jU < 0 {
		c = e
		d = bg
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto an
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto an
	}
	Fn2144(m, bg)
	a = m.M
an:
	jV = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	bh = Fn1648(m, jV)
	a = m.M
	if bh == 0 {
		b = e
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	jX = Fn2171(m, e, jW, bh)
	a = m.M
	if jX < 0 {
		c = e
		d = bh
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fl {
		goto ao
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fm
	if fm != 0 {
		goto ao
	}
	Fn2144(m, bh)
	a = m.M
ao:
	jY = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	bi = Fn1648(m, jY)
	a = m.M
	if bi == 0 {
		b = e
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	j0 = Fn2171(m, e, jZ, bi)
	a = m.M
	if j0 < 0 {
		c = e
		d = bi
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto ap
	}
	Fn2144(m, bi)
	a = m.M
ap:
	return e
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, c, q, G, cw, cx, d, b, aR, r, aS, f, aT, aU, y, cy int32
	var h, H, i, al, aV, cz, cA, aW, cB, am, z, cC, j, O, cD, an int32
	var aX, cE, cF, cG, aY, aZ, ao, a0, cH, cI, s, A, a1, cJ, a2, a3 int32
	var cK, cL, a4, cM, B, a5, cN, k, P, cO, ap, a6, cP, cQ, cR, a7 int32
	var a8, aq, a9, cS, cT, t, ar, ba, C, Q, as, bb, cU, cV, g, bc int32
	var bd, be, R, bf, bg, at, au, S, T, I, J, av, cW, cX, cY, aw int32
	var cZ, c0, ax, U, bh, bi, bj, bk, ay, bl, c1, bm, c2, bn, az, u int32
	var aA, c3, c4, c5, bo, bp, c6, aB, bq, br, bs, c7, aC, aD, bt, bu int32
	var v, l, aE, w, c8, c9, V, W, da, db, bv, bw, aF, K, bx, by int32
	var bz, bA, bB, aG, bC, dc, bD, dd, e, bE, bF, bG, bH, X, Y, bI int32
	var Z, bJ, aa, bK, bL, aH, aI, ab, bM, aJ, de, aK, aL, aM, bN, df int32
	var bO, dg, bP, bQ, dh, bR, bS, bT, bU, di, dj, bV, bW, bX, D, E int32
	var o, bY, bZ, b0, ac, ad, ae, b1, b2, dk, dl, af, b3, b4, dm, dn int32
	var ag, b5, b6, aN, aO, b7, ah, b8, b9, ca, do, dp, cb, cc, ai, cd int32
	var ce, cf, dq, dr, cg, ds, F, ch, dt, n, aj, du, aP, ci, dv, dw int32
	var dx, cj, ck, aQ, cl, dy, dz, x, cm, cn, co, L, N, p, cp, cq int32
	var cr, cs, ct, cu, ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cx, cE, cF, cH, cI, cP, cQ, cS, cT, cV, dj, dv, dw, dy, dz
	cv = m.G0
	c = cv - 80
	m.G0 = c
	q = l2 & 2147483647
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G <= q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	cw = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = Fn4103(m, cw, 16937882, c)
	a = m.M
	ak = 0
h:
	m.G0 = c + 80
	return ak
D:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 1
E:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
G:
	aU = 8
	y = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	if l3 != 0 {
		goto H
	}
	h = 0
I:
	H = r + 16
	i = *(*int32)(unsafe.Add(a, uint32(r+aU)))
	if y != 0 {
		ar = h
		goto i
	}
	al = 0
	if q != al-h {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aV+85))))
	if cz&8 == 0 {
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+cA)))
	if aW != 0 {
		goto L
	}
K:
	cB = Fn850(m, d, b, H, i&2147483647, 0)
	a = m.M
	p = cB
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if cq != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto p
	}
	Fn2144(m, r)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		ak = p
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		ak = p
		goto h
	}
	Fn2144(m, f)
	a = m.M
	ak = p
	goto h
H:
	cy = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = cy
	goto I
i:
	ba = h + y
	C = q - G + i
	Q = ba + C
	as = ar + Q
	if as < 11 {
		g = c + 32
		goto q
	}
	bb = Fn2362(m, as<<2)
	a = m.M
	if bb != 0 {
		g = bb
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = Fn1132(m, cU)
	a = m.M
	p = 0
	goto b
J:
	if -1 < l2 {
		ar = al
		goto i
	}
	if i != 1 {
		ar = al
		goto i
	}
	A = l1 + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	a2 = q + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a3+85))))
	if cK&8 == 0 {
		goto M
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+cL)))
	if a4 != 0 {
		goto N
	}
M:
	cM = Fn850(m, d, b, A, a2&2147483647, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	p = cM
	goto b
L:
	am = 0
	z = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, H, i, am)
	a = m.M
	cC = m.G0
	j = cC - 64
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if z != 0 {
		goto O
	}
	if O == 0 {
		goto P
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cD != 0 {
		s = 0
		goto c
	}
P:
	an = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	cE = Fn4108(m, d, aX, 16878702, j+16)
	a = m.M
	s = an
c:
	m.G0 = j + 64
	p = s
	goto b
O:
	if O == 0 {
		s = z
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cG == 0 {
		s = z
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto r
	}
	Fn2144(m, z)
	a = m.M
r:
	ao = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = b
	cH = Fn4133(m, d, a0, 16797469, j+48)
	a = m.M
	s = ao
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	cF = Fn4108(m, d, aX, 16878656, j)
	a = m.M
	s = an
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = am
	cI = Fn4133(m, d, a0, 16797426, j+32)
	a = m.M
	s = ao
	goto c
N:
	B = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, A, a2, l3)
	a = m.M
	a5 = 0
	cN = m.G0
	k = cN - 64
	m.G0 = k
	P = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if B != 0 {
		goto S
	}
	if P == 0 {
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if cO != 0 {
		t = 0
		goto d
	}
T:
	ap = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	cP = Fn4108(m, d, a6, 16878702, k+16)
	a = m.M
	t = ap
d:
	m.G0 = k + 64
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	p = t
	goto b
S:
	if P == 0 {
		t = B
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if cR == 0 {
		t = B
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto s
	}
	Fn2144(m, B)
	a = m.M
s:
	aq = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = b
	cS = Fn4133(m, d, a9, 16797469, k+48)
	a = m.M
	t = aq
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	cQ = Fn4108(m, d, a6, 16878656, k)
	a = m.M
	t = ap
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = a5
	cT = Fn4133(m, d, a9, 16797426, k+32)
	a = m.M
	t = aq
	goto d
q:
	if y != 0 {
		goto W
	}
	if h == 0 {
		D = l3
		goto f
	}
	bc = h << 2
	if bc == 0 {
		D = l3
		goto f
	}
	bd = 2
	base.MemoryCopy(m, g+C<<(uint(bd)%32), l1+q<<(uint(bd)%32), bc)
	D = l3
f:
	E = D
	o = g
X:
	if G == 0 {
		goto Y
	}
	if 1 <= i {
		goto Z
	}
	ai = 0
t:
	if q <= G {
		goto g
	}
	cd = (l2 - ai) << 2
	if cd == 0 {
		goto g
	}
	ce = 2
	base.MemoryCopy(m, o+i<<(uint(ce)%32), l1+ai<<(uint(ce)%32), cd)
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(cf+85))))
	if dq&8 == 0 {
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+dr)))
	if cg != 0 {
		goto ab
	}
aa:
	ds = Fn850(m, d, b, o, C&2147483647, E)
	a = m.M
	cm = ds
ac:
	if y == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		goto j
	}
	Fn2144(m, E)
	a = m.M
j:
	L = cm
	N = o
k:
	if N == c+32 {
		p = L
		goto b
	}
	Fn2365(m, N)
	a = m.M
	p = L
	goto b
W:
	if 1 <= h {
		goto ad
	}
	be = 0
	v = be
	l = be
ae:
	aE = h - v
	w = ba - aE
	if w != 0 {
		goto af
	}
	e = 20309452
l:
	if e == 0 {
		goto ag
	}
	if v < 1 {
		goto u
	}
	bE = 2
	bF = g + Q<<(uint(bE)%32)
	bG = e + y<<(uint(bE)%32)
	if v == 1 {
		aI = 0
		goto ah
	}
	bH = 0
	X = bG + 20
	Y = bF
	bI = bH
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(X+-4))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	bL = 8
	aH = bI + -2
	if bH-v&2147483646 != aH {
		X = X + bL
		Y = Y + bL
		bI = aH
		goto ai
	}
	if v&1 == 0 {
		goto u
	}
	aI = 0 - aH
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(bF+aI<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(bG+16+aI<<2))) = ab
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if h == v {
		goto am
	}
	aJ = l
an:
	de = Fn1785(m, aJ, c+20, c+28, c+24, 0)
	a = m.M
	if de == 0 {
		goto ao
	}
	aK = e + 16
	aL = g + C<<2
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aL))) = df
	bO = 4
	dg = Fn1785(m, aJ, c+20, c+28, c+24, 0)
	a = m.M
	if dg != 0 {
		aK = aK + bO
		aL = aL + bO
		goto ap
	}
ao:
	if l == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	dh = base.I32_div_s(as, int32(10))
	if g == c+32 {
		D = e
		goto f
	}
	bR = aE + h
	if bR < 7 {
		D = e
		goto f
	}
	if bR <= dh {
		D = e
		goto f
	}
	bS = Fn2364(m, g, (Q-aE)<<2)
	a = m.M
	if bS != 0 {
		E = e
		o = bS
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto v
	}
	Fn2144(m, e)
	a = m.M
v:
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = Fn1132(m, di)
	a = m.M
	L = 0
	N = g
	goto k
a:
	L = 0
	N = g
	goto k
w:
	Fn2144(m, bX)
	a = m.M
	L = 0
	N = g
	goto k
ad:
	R = 2
	bf = 0
	bg = h
	at = l3 + 16
	au = l1 + q<<(uint(R)%32)
	S = bf
	T = bf
ar:
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av == 20193232 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if cW&536870912 != 0 {
		goto n
	}
	cX = Fn2627(m, av, 20193232)
	a = m.M
	if cX != 0 {
		goto n
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	aw = -1
as:
	if aw < 0 {
		goto a
	}
	if aw != 1 {
		goto at
	}
	if T != 0 {
		u = T
		goto au
	}
	if f == 0 {
		goto av
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&32 != 0 {
		goto aw
	}
av:
	Fn4147(m, 16960634, 4552)
	a = m.M
	az = 0
ax:
	if az == 0 {
		goto a
	}
	u = az
au:
	aA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if c3&32 != 0 {
		goto ay
	}
	if aA == 20193232 {
		goto az
	}
	c4 = Fn2627(m, aA, 20193232)
	a = m.M
	if c4 == 0 {
		goto aA
	}
az:
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, c5, 16792923)
	a = m.M
	aB = -1
x:
	if -1 < aB {
		aC = S
		aD = u
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br == 0 {
		bX = u
		goto w
	}
	goto a
aB:
	v = aC
	l = aD
	goto ae
n:
	cY = Fn1831(m, f, I)
	a = m.M
	aw = cY
	goto as
y:
	bt = 4
	bu = bg + -1
	if bu != 0 {
		bg = bu
		at = at + bt
		au = au + bt
		S = aC
		T = aD
		goto ar
	}
	goto aB
at:
	bs = S << 2
	*(*int32)(unsafe.Add(a, uint32(g+C<<(uint(R)%32)+y<<(uint(R)%32)+bs))) = J
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(g+Q<<(uint(R)%32)+bs))) = c7
	aC = S + 1
	aD = T
	goto y
aw:
	ax = 0
	U = Fn1844(m, f, ax)
	a = m.M
	if U == ax {
		bn = ax
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+3836)))
	bj = bi + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ay = U + -8
	*(*int32)(unsafe.Add(a, uint32(bk))) = ay
	bl = U + -4
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk | c1&3
	bm = bh + 3824
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	bn = U
aC:
	az = bn
	goto ax
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bo + 1
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bp + 1
aE:
	c6 = Fn1792(m, u, I, J)
	a = m.M
	aB = c6
	goto x
aA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aB = -1
	goto x
ag:
	if l == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto a
	}
	bX = l
	goto w
af:
	if !(-1 < w) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto l
	}
	if 20 < uint32(w) {
		goto aF
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	V = c9 + w<<3
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	if W == c8 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))) = da
	db = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15]))) = db + -1
	Fn2197(m, W)
	a = m.M
	aF = W
aG:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = -1
	K = aF
aH:
	bx = w << 2
	if bx == 0 {
		goto aI
	}
	base.MemoryFill(m, K+16, int32(0), bx)
aI:
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+3836)))
	bA = bz + 4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = K + -8
	*(*int32)(unsafe.Add(a, uint32(bB))) = aG
	bC = K + -4
	dc = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB | dc&3
	bD = by + 3824
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dd + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA))) = aG
	e = K
	goto l
A:
	e = 0
	goto l
aJ:
	bw = Fn4137(m)
	a = m.M
	if bw != 0 {
		K = bw
		goto aH
	}
	goto A
z:
	bv = Fn4222(m, 20216096, w)
	a = m.M
	if bv != 0 {
		aF = bv
		goto aG
	}
	goto A
aF:
	if 536870907 < uint32(w) {
		goto aJ
	}
	goto z
am:
	aJ = f
	goto an
B:
	b9 = b8 << 2
	ca = *(*int32)(unsafe.Add(a, uint32(H+b9)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ca != do {
		cb = ca
		cc = ah
		goto aK
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1+ah<<2)))
	cb = dp
	cc = ah + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(o+b9))) = cb
	ai = cc
	goto t
aL:
	if i&1 == 0 {
		ai = ag
		goto t
	}
	ah = ag
	b8 = aN
	goto B
Y:
	aO = i << 2
	if aO == 0 {
		goto aM
	}
	base.MemoryCopy(m, o, H, aO)
aM:
	b7 = l2 << 2
	if b7 == 0 {
		goto g
	}
	base.MemoryCopy(m, o+aO, l1, b7)
	goto g
Z:
	bY = 0
	if i == 1 {
		ah = bY
		b8 = bY
		goto B
	}
	bZ = 0
	b0 = l0 + 28
	ac = r + 20
	ad = o
	ae = bZ
	b1 = bZ
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac+-4)))
	dk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b2 == dk {
		goto aO
	}
	af = ae
	b3 = b2
aP:
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b4 == dm {
		goto aQ
	}
	ag = af
	b5 = b4
aR:
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = b5
	b6 = 8
	aN = b1 + 2
	if i&2147483646 == aN {
		goto aL
	}
	ac = ac + b6
	ad = ad + b6
	ae = ag
	b1 = aN
	goto aN
aO:
	dl = *(*int32)(unsafe.Add(a, uint32(l1+ae<<2)))
	af = ae + 1
	b3 = dl
	goto aP
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(l1+af<<2)))
	ag = af + 1
	b5 = dn
	goto aR
ab:
	F = m.T0[cg].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, o, C, E)
	a = m.M
	ch = 0
	dt = m.G0
	n = dt - 64
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if F != 0 {
		goto aS
	}
	if aj == 0 {
		goto aT
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if du != 0 {
		x = 0
		goto e
	}
aT:
	aP = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == aP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b
	dv = Fn4108(m, d, ci, 16878702, n+16)
	a = m.M
	x = aP
e:
	m.G0 = n + 64
	cm = x
	goto ac
aS:
	if aj == 0 {
		x = F
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if dx == 0 {
		x = F
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto C
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto C
	}
	Fn2144(m, F)
	a = m.M
C:
	aQ = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == aQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b
	dy = Fn4133(m, d, cl, 16797469, n+48)
	a = m.M
	x = aQ
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	dw = Fn4108(m, d, ci, 16878656, n)
	a = m.M
	x = aP
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ch
	dz = Fn4133(m, d, cl, 16797426, n+32)
	a = m.M
	x = aQ
	goto e
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var fa, b, x, fb, bE, O, j, D, ao, v, y, k, l, e, s, t int32
	var f, i, c, u, ap, aq, V, W, ar, z, as, E, A, X, bF, Y int32
	var bG, at, F, bH, au, bI, bJ, bK, fc, bL, bM, bN, bO, fd, fe, av int32
	var aw, bP, bQ, bR, n, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ax, ff int32
	var P, G, b1, b2, fg, ay, fh, fi, az, fj, h, fk, b3, Z, fl, b4 int32
	var fm, fn, fo, b5, aA, fp, fq, b6, b7, b8, b9, aa, fr, fs, ft, fu int32
	var fv, fw, ca, fx, cb, fy, fz, fA, fB, ab, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, cc, cd, fM, ce, cf, H, cg, ch, ci, fN, fO, w int32
	var I, cj, fP, fQ, fR, ck, cl, fS, cm, fT, fU, cn, co, aB, fV, fW int32
	var cp, cq, cr, fX, fY, fZ, f0, f1, f2, cs, f3, ct, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, cu, gd, ge, gf, gg, gh, gi, cv, gj, cw, gk int32
	var gl, gm, aC, aD, cx, aE, cy, o, gn, gp, gq, gr, cz, gs, gt, gu int32
	var gv, gw, gx, aF, gy, gz, gA, gB, cA, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, cB, cC, cD, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var aG, gW, cE, Q, aH, B, cF, cG, gX, cH, gY, cI, aI, gZ, g0, g1 int32
	var cJ, p, g2, g3, g4, q, cK, g5, cL, g6, g7, cM, g8, cN, g9, cO int32
	var cP, aJ, ac, ha, cQ, aK, hb, hc, hd, he, aL, cR, hf, hg, cS, cT int32
	var ad, hh, hi, hj, hk, cU, cV, hl, hm, hn, ho, hp, cW, cX, aM, hq int32
	var hr, cY, cZ, c0, hs, ht, hu, hv, hw, hx, c1, hy, c2, hz, hA, hB int32
	var hC, hD, hE, hF, aN, c3, R, aO, c4, aP, c5, c6, hG, hH, aQ, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, c7, hQ, c8, hR, hS, hT, aR, c9, da int32
	var db, hU, hV, ae, aS, dc, dd, de, af, hW, J, aT, df, aU, dg, dh int32
	var di, hX, hY, K, aV, hZ, h0, h1, h2, h3, dj, dk, dl, h4, h5, h6 int32
	var h7, h8, dm, dn, do, dp, aW, h9, ia, dq, dr, ds, ib, ic, id, ie int32
	var ig, ih, dt, ii, du, ij, ik, il, im, in, io, ip, iq, ir, aX, is int32
	var it, aY, iu, iv, iw, ix, iy, iz, iA, aZ, dv, S, a0, dw, a1, dx int32
	var a2, a3, dy, iB, L, a4, dz, a5, dA, dB, dC, iC, iD, N, a6, iE int32
	var iF, iG, iH, iI, dD, dE, dF, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, r, iT, iU, a7, iV, a8, iW, iX, a9, ba, bb, dG, dH, dI, dJ int32
	var dK, bc, iY, iZ, i0, bd, i1, be, i2, i3, dL, dM, bf, dN, bg, dO int32
	var dP, dQ, T, i4, bh, i5, dR, dS, bi, dT, bj, dU, dV, dW, ag, i6 int32
	var i7, bk, i8, i9, ja, jb, dX, dY, bl, jc, jd, dZ, d0, d1, je, jf int32
	var jg, jh, ji, jj, d2, jk, d3, jl, jm, jn, jo, jp, jq, jr, bm, d4 int32
	var C, d5, js, jt, ju, jv, jw, jx, d6, bn, bo, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, g, d7, jI, jJ, U, bp, jK, jL, d8, d9, jM int32
	var jN, jO, bq, br, jP, jQ, jR, jS, bs, ah, jT, ea, eb, bt, jU, jV int32
	var ec, ed, ee, jW, jX, jY, jZ, j0, j1, ef, j2, eg, j3, j4, j5, j6 int32
	var j7, j8, j9, eh, ka, ei, kb, kc, kd, ej, bu, ke, kf, ek, el, em int32
	var kg, kh, ki, kj, kk, kl, en, km, eo, kn, ko, kp, kq, kr, ks, kt int32
	var ep, ku, kv, kw, eq, bv, kx, ky, er, es, et, kz, kA, kB, kC, kD int32
	var kE, eu, kF, ev, kG, kH, kI, kJ, kK, kL, kM, ew, kN, kO, ex, kP int32
	var ey, kQ, kR, kS, kT, ai, kU, kV, ez, kW, kX, kY, aj, kZ, k0, eA int32
	var k1, eB, bw, k2, k3, eC, eD, eE, eF, ak, k4, k5, k6, k7, k8, k9 int32
	var eG, la, eH, lb, lc, ld, le, al, lf, lg, lh, li, bx, lj, eI, lk int32
	var ll, lm, ln, lo, lp, eJ, lq, eK, lr, ls, lt, lu, lv, lw, eL, lx int32
	var eM, by, ly, lz, eN, eO, eP, lA, lB, lC, lD, lE, lF, eQ, lG, eR int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, eS, bz, lS, lT, eT int32
	var eU, eV, lU, lV, lW, lX, lY, lZ, eW, l8, eX, l9, ma, mb, mc, md int32
	var me, mf, eY, mg, mh, eZ, mi, e0, mj, mk, bA, d int32
	var e1, e2, e3, bB, e4, ml, bC, am, e5, bD, an, e6 int64
	var e7, mm, e8, e9 float32
	_, _, _, _ = fj, fR, g3, kT
	fa = m.G0
	b = fa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l3
	x = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l2 != fb {
		goto L
	}
	O = l0 + 312
	j = l0 + 308
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = l3
	D = x + 92
	ao = x + 80
	v = l0 + 468
	y = l0 + 456
	k = l0 + 312
	l = l0 + 308
	e = l0 + 100
	s = l2 + 68
	t = l0 + 164
	f = l0 + 64
	i = l2 + 56
	c = l0 + 636
	u = l0 + 320
	ap = l0 + 520
	aq = l0 + 632
	V = l0 + 396
	W = l0 + 392
	ar = l2 + 28
	z = l0 + 340
	as = l0 + 72
	E = l0 + 460
	A = l0 + 472
	X = l0 + 464
	bF = l0 + 420
	Y = l0 + 76
	bG = l0 + 300
	at = l0 + 124
	F = l0 + 404
	bH = x + 88
	au = x + 96
	bI = l0 + 132
	bJ = l0 + 140
N:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	fc = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bL = m.T0[fc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, bK, l4, b+80)
	a = m.M
	bM = bL + 5
	switch bM {
	case 0, 2:
		goto O
	default:
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = fd
	aw = fe
P:
	bP = 1
	bQ = bL + 4
	if base.B2i32(uint32(bQ) < 5)&int32(base.Ui32(int32(29))>>(uint(bQ&255)%32)) != 0 {
		P = bP
		goto c
	}
	if l7 == 2 {
		P = bP
		goto c
	}
	bR = -1
	n = l0
Q:
	bS = bR + 1
	bT = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if bT != 0 {
		bR = bS
		n = bT
		goto Q
	}
	bU = 0
	bV = base.B2i32(l7 == bU) & base.B2i32(l0 == n)
	if bV != 0 {
		goto R
	}
	bW = 568
S:
	e1 = *(*int64)(unsafe.Add(a, uint32(n+bW)))
	bX = aw - av
	e2 = base.I64_extend_i32_s(bX)
	if uint64(e2^-1) < uint64(e1) {
		P = bU
		goto c
	}
	bY = n + 560
	bZ = n + 568
	if bV != 0 {
		goto T
	}
	b0 = bZ
U:
	*(*int64)(unsafe.Add(a, uint32(b0))) = e1 + e2
	e3 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	bB = *(*int64)(unsafe.Add(a, uint32(bY)))
	e4 = e3 + bB
	if bB == 0 {
		goto V
	}
	e7 = base.F32_div(base.F32_convert_i64_u(e4), base.F32_convert_i64_u(bB))
W:
	ml = *(*int64)(unsafe.Add(a, uint32(n+584)))
	if uint64(e4) < uint64(ml) {
		ax = 1
		goto X
	}
	mm = *(*float32)(unsafe.Add(a, uint32(n+580)))
	ax = base.F32_le(e7, mm)
X:
	ff = *(*int32)(unsafe.Add(a, uint32(n+576)))
	if uint32(ff) < 2 {
		P = ax
		goto c
	}
	Fn8345(m, n, 17063712)
	a = m.M
	Fn8346(m, n, bS, av, aw, bX, 3604, l7)
	a = m.M
	P = ax
c:
	if P != 0 {
		goto Y
	}
	G = l0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(G+516)))
	if b1 != 0 {
		G = b1
		goto Z
	}
	b2 = 43
	fg = *(*int32)(unsafe.Add(a, uint32(G+576)))
	if fg == 0 {
		d = b2
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(G+568)))
	am = *(*int64)(unsafe.Add(a, uint32(G+560)))
	if am == 0 {
		goto aa
	}
	e8 = base.F32_div(base.F32_convert_i64_u(bC+am), base.F32_convert_i64_u(am))
ab:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(e8)
	ay = 16
	*(*int64)(unsafe.Add(a, uint32(b+ay))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	fh = *(*int32)(unsafe.Add(a, _consts[16]))
	fi = m.G0
	az = fi - ay
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b
	fj = Fn12717(m, fh, 16856936, b)
	a = m.M
	m.G0 = az + ay
	d = b2
a:
	m.G0 = b + 96
	return d
L:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	O = bE + 4
	j = bE
	goto M
O:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l6 != 0 {
		goto ac
	}
	bO = l4
ad:
	av = bN
	aw = bO
	goto P
ac:
	bO = bN
	goto ad
Y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	switch bM {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6, 7:
		goto ak
	case 8, 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 16:
		goto as
	case 17:
		d = 17
		goto a
	case 18:
		goto at
	default:
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)))
	if eS == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if lS != 0 {
		goto au
	}
	lT = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == lT {
		eU = l
		eV = k
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	eU = eT
	eV = eT + 4
o:
	lU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	lW = *(*int32)(unsafe.Add(a, uint32(i)))
	lX = m.T0[lW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, h, b+92, lV)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eV))) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = lZ + eW
	l8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ma].(func(*base.Module, int32, int32, int32))(m, l8, eX, l9-eX)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eU))) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mc + -1
	if uint32(eW) < uint32(lX) {
		goto o
	}
b:
	mh = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch mh + -1 {
	case 0:
		goto av
	case 1:
		goto f
	case 2:
		goto aw
	default:
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bA = mk
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	goto N
R:
	bW = 560
	goto S
T:
	b0 = bY
	goto U
V:
	e7 = base.F32_div(base.F32_convert_i64_u(e3+22), float32(22))
	goto W
aa:
	e8 = base.F32_div(base.F32_convert_i64_u(bC+22), float32(22))
	goto ab
av:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if mj == 0 {
		bA = e0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = e0
	d = 0
	goto a
f:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(j))) = mi
	d = 35
	goto a
ay:
	eY = 0
	mg = Fn8342(m, l0, o, eY, eY)
	a = m.M
	if mg != 0 {
		d = aD
		goto a
	}
	goto b
at:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lR = Fn8341(m, l0, l2, lQ, h)
	a = m.M
	if lR != 0 {
		goto b
	}
	d = 1
	goto a
as:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lP = Fn8340(m, l0, l2, lO, h)
	a = m.M
	if lP != 0 {
		goto b
	}
	d = 1
	goto a
an:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if bx == 0 {
		goto az
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if lj != 0 {
		goto aA
	}
	eI = h
aB:
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	ln = m.T0[lm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+84, eI, b+52, ll)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(O))) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = lp + eJ
	lq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, lq, eK, lr-eK)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ls + -1
	if uint32(ln) <= uint32(eJ) {
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(j))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eI = lu
	goto aB
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	d = 0
	goto a
ae:
	if l6 == 0 {
		goto aC
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l5))) = kO
	d = 0
	goto a
ap:
	ep = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ep == 0 {
		goto aD
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ku + 1
	kv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ep].(func(*base.Module, int32))(m, kv)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kw + -1
g:
	ew = Fn8359(m, l0, l2, b+80, l4, l5, l6, l7)
	a = m.M
	if ew != 0 {
		d = ew
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if kN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4474
	d = 0
	goto a
ao:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if eh == 0 {
		goto aE
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ka + ei
	kb = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(kb)
	kc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[eh].(func(*base.Module, int32, int32, int32))(m, kc, b+52, ei)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kd + -1
	goto b
ar:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jH = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	g = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, l2, jG)
	a = m.M
	if 0 <= g {
		goto aF
	}
	d = 14
	goto a
am:
	iS = *(*int32)(unsafe.Add(a, uint32(z)))
	if iS != l1 {
		goto aG
	}
	d = 13
	goto a
al:
	hG = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aQ = hH + hG
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	hJ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, l2, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	hK = *(*int32)(unsafe.Add(a, uint32(v)))
	if hK != 0 {
		goto q
	}
	hL = Fn8251(m, y)
	a = m.M
	if hL == 0 {
		goto aH
	}
q:
	hM = *(*int32)(unsafe.Add(a, uint32(X)))
	hN = *(*int32)(unsafe.Add(a, uint32(i)))
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+92, aQ+hJ, v, hM)
	a = m.M
	if uint32(hO) < 2 {
		goto aI
	}
	hP = Fn8251(m, y)
	a = m.M
	if hP != 0 {
		goto q
	}
aH:
	d = 1
	goto a
ak:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG == 0 {
		goto aJ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(V))) = gW
	q = aG
aK:
	cK = q + 44
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = g5
	cL = q + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g7 = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	cM = g6 + g7
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	g8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	cN = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l2, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = cN
	g9 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g9 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	cP = cO + cN
	aJ = q + 12
	ac = q + 36
	ha = *(*int32)(unsafe.Add(a, uint32(ac)))
	cQ = ha
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	aK = q + 40
	hb = *(*int32)(unsafe.Add(a, uint32(aK)))
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	hd = m.T0[hc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, cP, b+88, hb+-1)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	cR = he - aL
	hf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(cP) <= uint32(hf) {
		goto r
	}
	if hd == 1 {
		goto r
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aK)))
	cS = hg - aL
	if cS < 0 {
		goto s
	}
	cT = cS << 1
	ad = Fn8338(m, l0, aL, cT, 3790)
	a = m.M
	if ad == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad + cT
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	cQ = ad + cR
	goto aL
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cc = l2 + 64
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	fM = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	ce = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, l2, fL+cd, h-cd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ce)
	if ce&255 == 0 {
		goto aM
	}
	cf = -1
	H = l0
aN:
	cg = cf + 1
	ch = *(*int32)(unsafe.Add(a, uint32(H+516)))
	if ch != 0 {
		cf = cg
		H = ch
		goto aN
	}
	ci = H + 568
	e5 = *(*int64)(unsafe.Add(a, uint32(ci)))
	if e5 == -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(ci))) = e5 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(H+576)))
	if uint32(fN) < 2 {
		goto t
	}
	fO = m.G0
	w = fO - 48
	m.G0 = w
	I = H
aO:
	cj = *(*int32)(unsafe.Add(a, uint32(I+516)))
	if cj != 0 {
		I = cj
		goto aO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(I+576)))
	if fP == 0 {
		goto aP
	}
	bD = *(*int64)(unsafe.Add(a, uint32(I+568)))
	an = *(*int64)(unsafe.Add(a, uint32(I+560)))
	if an == 0 {
		goto aQ
	}
	e9 = base.F32_div(base.F32_convert_i64_u(bD+an), base.F32_convert_i64_u(an))
aR:
	*(*int32)(unsafe.Add(a, uint32(w+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(w+24))) = base.F64_promote_f32(e9)
	*(*int64)(unsafe.Add(a, uint32(w+16))) = bD
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	fQ = *(*int32)(unsafe.Add(a, _consts[16]))
	fR = Fn12634(m, fQ, 16856936, w)
	a = m.M
aP:
	m.G0 = w + 48
	ck = 1
	Fn8346(m, H, cg, b+88, b+89, ck, 3672, ck)
	a = m.M
t:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if cl == 0 {
		goto aS
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS + cm
	fT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[cl].(func(*base.Module, int32, int32, int32))(m, fT, b+88, cm)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + -1
	goto b
ah:
	if l6 != 0 {
		goto aT
	}
	d = 6
	goto a
ai:
	if l6 != 0 {
		goto aU
	}
	d = 5
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	d = 4
	goto a
af:
	if l6 == 0 {
		goto aV
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fG
	d = 0
	goto a
ag:
	if l6 != 0 {
		fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l5))) = fk
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l4
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if b3 == 0 {
		goto aW
	}
	Z = l0 + 636
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fl + b4
	fm = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(fm)
	fn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[b3].(func(*base.Module, int32, int32, int32))(m, fn, b+52, b4)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo + -1
h:
	if l1 != 0 {
		goto aX
	}
	d = 3
	goto a
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if b5 == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l2+68))))
	if fp != 0 {
		goto aY
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l2 == fq {
		b7 = k
		b8 = l
		goto aZ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	b7 = b6 + 4
	b8 = b6
aZ:
	b9 = l0 + 64
	aa = l0 + 636
a0:
	fr = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ft = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	fu = m.T0[ft].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, l4, b+92, fs)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fw + ca
	fx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fz = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[fz].(func(*base.Module, int32, int32, int32))(m, fx, cb, fy-cb)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b8))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = fB + -1
	if uint32(ca) < uint32(fu) {
		goto a0
	}
	goto h
aY:
	ab = l0 + 636
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[b5].(func(*base.Module, int32, int32, int32))(m, fD, aA, l4-aA)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE + -1
	goto h
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	if fF == l1 {
		goto p
	}
	d = 13
	goto a
aV:
	if !(1 <= l1) {
		d = 3
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	if fH != l1 {
		d = 13
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fI
	d = 0
	goto a
aU:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fJ
	d = 0
	goto a
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fK
	d = 0
	goto a
aM:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cu = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gc + cu
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if gd != 0 {
		goto u
	}
	ge = Fn8251(m, ao)
	a = m.M
	if ge == 0 {
		goto a1
	}
u:
	gf = *(*int32)(unsafe.Add(a, uint32(bH)))
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	gh = m.T0[gg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, gb-cu, D, gf)
	a = m.M
	if uint32(gh) < 2 {
		goto a2
	}
	gi = Fn8251(m, ao)
	a = m.M
	if gi != 0 {
		goto u
	}
a1:
	d = 1
	goto a
aQ:
	e9 = base.F32_div(base.F32_convert_i64_u(bD+22), float32(22))
	goto aR
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if fV != 0 {
		goto a3
	}
	fW = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == fW {
		cq = l
		cr = k
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	cq = cp
	cr = cp + 4
v:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)))
	f0 = m.T0[fZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, co, b+92, fY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cr))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f2 + cs
	f3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[f5].(func(*base.Module, int32, int32, int32))(m, f3, ct, f4-ct)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cq))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + -1
	if uint32(cs) < uint32(f0) {
		goto v
	}
	goto b
a3:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[cn].(func(*base.Module, int32, int32, int32))(m, f9, aB, co-aB)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + -1
	goto b
a2:
	cv = 1
	gj = *(*int32)(unsafe.Add(a, uint32(au)))
	if gj == 0 {
		d = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	gk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if cw != gk {
		aC = cw
		goto a4
	}
	gl = Fn8251(m, ao)
	a = m.M
	if gl == 0 {
		d = cv
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(D)))
	aC = gm
a4:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + aD
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(cx)
	aE = *(*int32)(unsafe.Add(a, uint32(au)))
	if aE == cx {
		d = aD
		goto a
	}
	cy = 0
	o = Fn8252(m, l0, x, aE, cy)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(D))) = gn
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(x+129))))
	if gp == cy {
		goto a5
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(x+130))))
	if gq == 0 {
		goto a6
	}
a5:
	if o != 0 {
		goto a7
	}
	d = 11
	goto a
w:
	aF = o + 32
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gy == 0 {
		goto a8
	}
	d = 12
	goto a
a6:
	if o != 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cz == 0 {
		goto a9
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
	gt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[cz].(func(*base.Module, int32, int32, int32))(m, gt, aE, 0)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gu + -1
	goto b
a7:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(o+35))))
	if gr != 0 {
		goto w
	}
	d = 24
	goto a
a9:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if gv == 0 {
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8314(m, l0, l2, gw, gx)
	a = m.M
	goto b
a8:
	gz = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if gz != 0 {
		d = 15
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if gA == 0 {
		goto ba
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+336))))
	if gB != 0 {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cA == 0 {
		goto bb
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gC + 1
	gD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[cA].(func(*base.Module, int32, int32, int32))(m, gD, gE, 0)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gF + -1
	goto b
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if gJ == 0 {
		goto bc
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cB)
	cC = Fn8356(m, l0)
	a = m.M
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cD)
	if cC == cD {
		d = cB
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gK + 1
	gL = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	gM = *(*int32)(unsafe.Add(a, uint32(o+20)))
	gN = *(*int32)(unsafe.Add(a, uint32(o+16)))
	gO = *(*int32)(unsafe.Add(a, uint32(o+24)))
	gP = *(*int32)(unsafe.Add(a, uint32(bI)))
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, gL, cC, gM, gN, gO)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gR + -1
	if gQ != 0 {
		goto bd
	}
	d = 21
	goto a
bb:
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if gG == 0 {
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8314(m, l0, l2, gH, gI)
	a = m.M
	goto b
bc:
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	if gT == 0 {
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8314(m, l0, l2, gU, gV)
	a = m.M
	goto b
bd:
	gS = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(v))) = gS
	goto b
aJ:
	cE = 1
	Q = Fn8243(m, l0, 48, 3754)
	a = m.M
	if Q == 0 {
		d = cE
		goto a
	}
	aH = Fn8243(m, l0, 32, 3757)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q+36))) = aH
	if aH != 0 {
		goto be
	}
	B = l0
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(B+516)))
	if cF != 0 {
		B = cF
		goto bf
	}
	cG = B + 592
	gX = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = Q + -8
	gY = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = gY + 8
	aI = gX - cI
	*(*int32)(unsafe.Add(a, uint32(cG))) = aI
	gZ = *(*int32)(unsafe.Add(a, uint32(B+600)))
	if !(uint32(gZ) < 2) {
		g0 = *(*int32)(unsafe.Add(a, uint32(B+596)))
		g1 = m.G0
		cJ = 48
		p = g1 - cJ
		m.G0 = p
		e6 = *(*int64)(unsafe.Add(a, uint32(B+560)))
		*(*int32)(unsafe.Add(a, uint32(p+40))) = 3759
		*(*int32)(unsafe.Add(a, uint32(p+28))) = g0
		*(*int32)(unsafe.Add(a, uint32(p+24))) = aI
		*(*int32)(unsafe.Add(a, uint32(p+20))) = cI
		*(*int32)(unsafe.Add(a, uint32(p+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(p+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aI), base.F32_convert_i64_u(e6)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = e6
		*(*int32)(unsafe.Add(a, uint32(p))) = B
		g2 = *(*int32)(unsafe.Add(a, _consts[16]))
		g3 = Fn12634(m, g2, 17058643, p)
		a = m.M
		m.G0 = p + cJ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[g4].(func(*base.Module, int32))(m, cH)
	a = m.M
	d = cE
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(Q+40))) = aH + 32
	q = Q
	goto aK
s:
	d = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(q+24))) = cR
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(hj)
	hk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cU = Fn8357(m, l0, l2, hk, aJ, cK, l7)
	a = m.M
	if cU != 0 {
		d = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if cV == 0 {
		goto bg
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hl + 1
	hm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ho = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.T0[cV].(func(*base.Module, int32, int32, int32))(m, hm, hn, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hp + -1
i:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c3 != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
x:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = c6
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	goto b
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if hq != 0 {
		goto bi
	}
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == hr {
		cZ = l
		c0 = k
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	cZ = cY
	c0 = cY + 4
y:
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	hu = *(*int32)(unsafe.Add(a, uint32(i)))
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, cX, b+92, ht)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c0))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hx + c1
	hy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[hA].(func(*base.Module, int32, int32, int32))(m, hy, c2, hz-c2)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hC + -1
	if uint32(c1) < uint32(hv) {
		goto y
	}
	goto i
bi:
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hD + 1
	hE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[cW].(func(*base.Module, int32, int32, int32))(m, hE, aM, cX-aM)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hF + -1
	goto i
bh:
	if aN == 0 {
		goto x
	}
	aO = aN
	aP = c3
	R = aO
	c4 = aP
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c4
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	if c5 != 0 {
		aO = c5
		aP = R
		R = aO
		c4 = aP
		goto bj
	}
	goto x
aI:
	c7 = 1
	hQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if hQ == 0 {
		d = c7
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	hR = *(*int32)(unsafe.Add(a, uint32(X)))
	if c8 != hR {
		aR = c8
		goto bk
	}
	hS = Fn8251(m, y)
	a = m.M
	if hS == 0 {
		d = c7
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = hT
bk:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + c9
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	if db == da {
		d = c9
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(A))) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ae = Fn8357(m, l0, l2, hV, b+52, b+76, 2)
	a = m.M
	if ae == 0 {
		goto bl
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == 0 {
		d = ae
		goto a
	}
	dc = l0 + 124
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd == 0 {
		goto bm
	}
	de = l0 + 404
	af = l0 + 636
	K = aS
	aV = dd
bn:
	if aV == 0 {
		goto bo
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = hZ + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(K)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.T0[aV].(func(*base.Module, int32, int32))(m, h0, h2)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = h3 + -1
bo:
	dj = 4
	dk = K + dj
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	h4 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = h4
	*(*int32)(unsafe.Add(a, uint32(de))) = K
	h5 = *(*int32)(unsafe.Add(a, uint32(K)))
	h6 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	*(*int32)(unsafe.Add(a, uint32(h5+dj))) = h6
	if dl == 0 {
		d = ae
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dc)))
	K = dl
	aV = h7
	goto bn
bl:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h8
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if dm != 0 {
		goto bp
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dn != 0 {
		aY = dn
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if do == 0 {
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if h9 != 0 {
		goto bq
	}
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == ia {
		dr = l
		ds = k
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	dr = dq
	ds = dq + 4
z:
	ib = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	id = *(*int32)(unsafe.Add(a, uint32(i)))
	ie = m.T0[id].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+92, dp, b+88, ic)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ds))) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ih + dt
	ii = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ik = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ik].(func(*base.Module, int32, int32, int32))(m, ii, du, ij-du)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(dr))) = il
	im = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = im + -1
	if uint32(dt) < uint32(ie) {
		goto z
	}
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if dv != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
A:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 == a2 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if dy != 0 {
		goto bs
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = a3
	a5 = iB
	L = a4
	dz = a5
bt:
	dA = 4
	dB = L + dA
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dz
	iC = *(*int32)(unsafe.Add(a, uint32(L)))
	iD = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(iC+dA))) = iD
	if dC != 0 {
		a4 = dC
		a5 = L
		L = a4
		dz = a5
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = L
B:
	iN = *(*int32)(unsafe.Add(a, uint32(z)))
	if iN != 0 {
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch iO + -1 {
	case 0:
		goto bu
	case 1:
		goto f
	case 2:
		goto C
	default:
	}
bv:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iR = Fn8358(m, l0, iQ, l4, l5)
	a = m.M
	d = iR
	goto a
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	aT = aS
	aU = hW
	J = aT
	df = aU
bw:
	dg = 4
	dh = J + dg
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = df
	hX = *(*int32)(unsafe.Add(a, uint32(J)))
	hY = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(hX+dg))) = hY
	if di != 0 {
		aT = di
		aU = J
		J = aT
		df = aU
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+404))) = J
	d = ae
	goto a
bq:
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iy + 1
	iz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[do].(func(*base.Module, int32, int32, int32))(m, iz, aW, dp-aW)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + -1
	goto d
j:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
	iv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.T0[aY].(func(*base.Module, int32, int32))(m, iv, iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ix + -1
	goto d
bp:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = in + 1
	io = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iq = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.T0[dm].(func(*base.Module, int32, int32, int32))(m, io, ip, iq)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ir + -1
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aX == 0 {
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(as)))
	if is == 0 {
		aY = aX
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(j))) = it
	aY = aX
	goto j
br:
	if aZ == 0 {
		goto A
	}
	a0 = aZ
	a1 = dv
	S = a0
	dw = a1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	if dx != 0 {
		a0 = dx
		a1 = S
		S = a0
		dw = a1
		goto bx
	}
	goto A
bs:
	N = a3
	a6 = dy
by:
	if a6 == 0 {
		goto bz
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iE + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	iG = *(*int32)(unsafe.Add(a, uint32(N)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.T0[a6].(func(*base.Module, int32, int32))(m, iF, iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iI + -1
bz:
	dD = 4
	dE = N + dD
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	iJ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = iJ
	*(*int32)(unsafe.Add(a, uint32(F))) = N
	iK = *(*int32)(unsafe.Add(a, uint32(N)))
	iL = *(*int32)(unsafe.Add(a, uint32(N+8)))
	*(*int32)(unsafe.Add(a, uint32(iK+dD))) = iL
	if dF == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(at)))
	N = dF
	a6 = iM
	goto by
C:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 4473
	goto b
bu:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if iP == 0 {
		goto bv
	}
	goto C
aG:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iU = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	a7 = iT + iU<<1
	iV = *(*int32)(unsafe.Add(a, uint32(ar)))
	a8 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l2, a7)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if a8 != iW {
		goto bA
	}
	iX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a9 = 0
	if a8 == a9 {
		bc = a9
		goto D
	}
	ba = iX
	bb = a7
	dG = a8
bB:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dH != dI {
		goto bC
	}
	dJ = 1
	dK = dG + -1
	if dK != 0 {
		ba = ba + dJ
		bb = bb + dJ
		dG = dK
		goto bB
	}
	bc = a9
D:
	if bc == 0 {
		goto bD
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	d = 7
	goto a
bD:
	iY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(W))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i0 + -1
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bd == 0 {
		goto bE
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if i1 == 0 {
		bk = bd
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if be == 0 {
		bk = bd
		goto E
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	i3 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	dL = i2 + i3
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if dM == 0 {
		T = dL
		goto bF
	}
	bf = dL
	dN = dM
	bg = be + 1
bG:
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dN)
	dO = 1
	dP = bf + dO
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dQ != 0 {
		bf = dP
		dN = dQ
		bg = bg + dO
		goto bG
	}
	T = dP
bF:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+253))))
	if i4 == 0 {
		ag = T
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if bh == 0 {
		ag = T
		goto k
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+512))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(i5)
	dR = T + 1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dS == 0 {
		ag = dR
		goto k
	}
	bi = dR
	dT = dS
	bj = bh + 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dT)
	dU = 1
	dV = bi + dU
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if dW != 0 {
		bi = dV
		dT = dW
		bj = bj + dU
		goto bH
	}
	ag = dV
k:
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(i6)
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bk = i7
E:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i8 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(r+12)))
	m.T0[bk].(func(*base.Module, int32, int32))(m, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jb + -1
l:
	bm = r + 44
	d4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if d4 == 0 {
		goto bI
	}
	C = d4
bJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if d5 == 0 {
		d6 = C
		goto bK
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
	jt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ju = *(*int32)(unsafe.Add(a, uint32(C)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	m.T0[d5].(func(*base.Module, int32, int32))(m, jt, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jw + -1
	jx = *(*int32)(unsafe.Add(a, uint32(bm)))
	d6 = jx
bK:
	bn = 4
	bo = *(*int32)(unsafe.Add(a, uint32(d6+bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	jy = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(C+bn))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(C)))
	jA = *(*int32)(unsafe.Add(a, uint32(C+8)))
	*(*int32)(unsafe.Add(a, uint32(jz+bn))) = jA
	if bo != 0 {
		C = bo
		goto bJ
	}
bI:
	jB = *(*int32)(unsafe.Add(a, uint32(z)))
	if jB != 0 {
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch jC + -1 {
	case 0:
		goto bL
	case 1:
		goto f
	case 2:
		goto F
	default:
	}
bM:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jF = Fn8358(m, l0, jE, l4, l5)
	a = m.M
	d = jF
	goto a
bC:
	bc = dH - dI
	goto D
bE:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if dX == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if jc != 0 {
		goto bN
	}
	jd = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == jd {
		d0 = l
		d1 = k
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	d0 = dZ
	d1 = dZ + 4
G:
	je = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	jg = *(*int32)(unsafe.Add(a, uint32(i)))
	jh = m.T0[jg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, dY, b+92, jf)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jj + d2
	jk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jm = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[jm].(func(*base.Module, int32, int32, int32))(m, jk, d3, jl-d3)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(d0))) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jo + -1
	if uint32(d2) < uint32(jh) {
		goto G
	}
	goto l
bN:
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jp + 1
	jq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[dX].(func(*base.Module, int32, int32, int32))(m, jq, bl, dY-bl)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jr + -1
	goto l
F:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 4473
	goto b
bL:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if jD == 0 {
		goto bM
	}
	goto F
aF:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if d7 == 0 {
		goto bO
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jI + 1
	jJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = b + 52
	bp = 0
	if g < bp {
		bs = bp
		goto m
	}
	if 127 < uint32(g) {
		goto bP
	}
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(g)
	ah = 1
n:
	m.T0[d7].(func(*base.Module, int32, int32, int32))(m, jJ, U, ah)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = jT + -1
	goto b
bO:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if ea == 0 {
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if jU != 0 {
		goto bQ
	}
	jV = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == jV {
		ed = l
		ee = k
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	ed = ec
	ee = ec + 4
H:
	jW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	jY = *(*int32)(unsafe.Add(a, uint32(i)))
	jZ = m.T0[jY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, eb, b+92, jX)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ee))) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j1 + ef
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[j4].(func(*base.Module, int32, int32, int32))(m, j2, eg, j3-eg)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ed))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + -1
	if uint32(ef) < uint32(jZ) {
		goto H
	}
	goto b
m:
	ah = bs
	goto n
bP:
	if !(2047 < uint32(g)) {
		jK = g&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b+53))) = uint8(jK)
		jL = int32(uint32(g)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jL)
		ah = 2
		goto n
	}
	if !(65535 < uint32(g)) {
		d8 = 63
		d9 = 128
		jM = g&d8 | d9
		*(*uint8)(unsafe.Add(a, uint32(b+54))) = uint8(jM)
		jN = int32(uint32(g)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jN)
		jO = int32(uint32(g)>>6)&d8 | d9
		*(*uint8)(unsafe.Add(a, uint32(b+53))) = uint8(jO)
		ah = 3
		goto n
	}
	if 1114111 < uint32(g) {
		bs = bp
		goto m
	}
	bq = 63
	br = 128
	jP = g&bq | br
	*(*uint8)(unsafe.Add(a, uint32(b+55))) = uint8(jP)
	jQ = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jQ)
	jR = int32(uint32(g)>>6)&bq | br
	*(*uint8)(unsafe.Add(a, uint32(b+54))) = uint8(jR)
	jS = int32(uint32(g)>>12)&bq | br
	*(*uint8)(unsafe.Add(a, uint32(b+53))) = uint8(jS)
	bs = 4
	goto m
bQ:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j7 + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ea].(func(*base.Module, int32, int32, int32))(m, j8, bt, eb-bt)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j9 + -1
	goto b
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if ej == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ke != 0 {
		goto bR
	}
	kf = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == kf {
		el = l
		em = k
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	el = ek
	em = ek + 4
I:
	kg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ki = *(*int32)(unsafe.Add(a, uint32(i)))
	kj = m.T0[ki].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, h, b+92, kh)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(em))) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(c)))
	en = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = kl + en
	km = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ko = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ko].(func(*base.Module, int32, int32, int32))(m, km, eo, kn-eo)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(el))) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kq + -1
	if uint32(en) < uint32(kj) {
		goto I
	}
	goto b
bR:
	kr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ej].(func(*base.Module, int32, int32, int32))(m, ks, bu, h-bu)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kt + -1
	goto b
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if kx != 0 {
		goto bS
	}
	ky = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == ky {
		es = l
		et = k
		goto J
	}
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	es = er
	et = er + 4
J:
	kz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	kB = *(*int32)(unsafe.Add(a, uint32(i)))
	kC = m.T0[kB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, h, b+92, kA)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(et))) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = kE + eu
	kF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kH = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[kH].(func(*base.Module, int32, int32, int32))(m, kF, ev, kG-ev)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(es))) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kJ + -1
	if uint32(eu) < uint32(kC) {
		goto J
	}
	goto g
bS:
	kK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kK + 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[eq].(func(*base.Module, int32, int32, int32))(m, kL, bv, h-bv)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kM + -1
	goto g
aC:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if ex == 0 {
		goto bT
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+68))))
	if kP != 0 {
		goto bU
	}
	ey = l0 + 64
	kQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	kS = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	kT = m.T0[kS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+84, l4, b+52, kR)
	a = m.M
	ai = l0 + 636
	kU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = kU + 1
	kV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kX = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	m.T0[kX].(func(*base.Module, int32, int32, int32))(m, kV, ez, kW-ez)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = kY + -1
e:
	if l1 != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l4
	d = 3
	goto a
bT:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if eB == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+68))))
	if k2 != 0 {
		goto bW
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l2 == k3 {
		eD = k
		eE = l
		goto bX
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	eD = eC + 4
	eE = eC
bX:
	eF = l0 + 64
	ak = l0 + 636
bY:
	k4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	k6 = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	k7 = m.T0[k6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, l4, b+92, k5)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eD))) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k9 + eG
	la = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(eF)))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lc = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[lc].(func(*base.Module, int32, int32, int32))(m, la, eH, lb-eH)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eE))) = ld
	le = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = le + -1
	if uint32(eG) < uint32(k7) {
		goto bY
	}
	goto e
bU:
	aj = l0 + 636
	kZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = kZ + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.T0[ex].(func(*base.Module, int32, int32, int32))(m, k0, eA, l4-eA)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = k1 + -1
	goto e
bW:
	al = l0 + 636
	lf = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = lf + 1
	lg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[eB].(func(*base.Module, int32, int32, int32))(m, lg, bw, l4-bw)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = lh + -1
	goto e
bV:
	li = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	if li == l1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l4
	d = 13
	goto a
az:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if eM == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ly != 0 {
		goto bZ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 == lz {
		eO = l
		eP = k
		goto K
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	eO = eN
	eP = eN + 4
K:
	lA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	lC = *(*int32)(unsafe.Add(a, uint32(i)))
	lD = m.T0[lC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+52, h, b+92, lB)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eP))) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = lF + eQ
	lG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lI = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[lI].(func(*base.Module, int32, int32, int32))(m, lG, eR, lH-eR)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eO))) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lK + -1
	if uint32(eQ) < uint32(lD) {
		goto K
	}
	goto b
aA:
	lv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lv + 1
	lw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, lw, eL, h-eL)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lx + -1
	goto b
bZ:
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lL + 1
	lM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[eM].(func(*base.Module, int32, int32, int32))(m, lM, by, h-by)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = lN + -1
	goto b
au:
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = md + 1
	me = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[eS].(func(*base.Module, int32, int32, int32))(m, me, bz, h-bz)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mf + -1
	goto b
aw:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	*(*int32)(unsafe.Add(a, uint32(l5))) = eZ
	d = 0
	goto a
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var lY, b, lZ, ma, mb, mc, au, md, av, me, s, bU, eR, mf, eS, bV int32
	var mg, mh, mi, mj, eT, eU, mk, T, al, am, ml, aw, ax, bW, eV, eW int32
	var eX, eY, eZ, e0, bX, e1, e2, bY, ay, mm, az, mn, mo, mp, mq, bZ int32
	var mr, ms, t, b0, e3, mt, e4, b1, mu, mv, mw, mx, my, e5, e6, e7 int32
	var e8, e9, fa, b2, b3, b4, c, fb, fc, fd, g, aA, mz, b5, j, U int32
	var aB, fe, b6, ff, fg, h, aC, mA, b7, k, V, aD, fh, b8, fi, fj int32
	var i, aE, mB, b9, l, W, aF, fk, ca, fl, fm, mC, mD, mE, mF, cb int32
	var mG, mH, u, cc, fn, mI, fo, cd, mJ, mK, mL, mM, mN, aG, ce, mO int32
	var mP, v, cf, fp, mQ, fq, cg, mR, mS, mT, mU, mV, ch, ci, mW, cj int32
	var ck, cl, cm, cn, co, aH, X, aI, cp, aJ, cq, fr, aK, fs, an, mX int32
	var mY, cr, cs, ct, ft, fu, fv, fw, fx, cu, fy, mZ, m0, fz, m1, n int32
	var aL, aM, cv, fA, cw, fB, fC, fD, fE, m2, fF, aN, fG, cx, Y, m3 int32
	var fH, m4, m5, cy, fI, m6, aO, Z, aP, cz, aQ, cA, fJ, aR, fK, ao int32
	var m7, m8, cB, cC, cD, fL, fM, fN, fO, fP, cE, fQ, m9, na, fR, nb int32
	var o, aS, aT, cF, fS, cG, fT, fU, fV, fW, nc, fX, aU, fY, cH, aa int32
	var nd, fZ, ne, nf, cI, f0, ng, aV, ab, aW, cJ, aX, cK, f1, aY, f2 int32
	var ap, nh, ni, cL, cM, cN, f3, f4, f5, f6, f7, cO, f8, nj, nk, f9 int32
	var nl, p, aZ, a0, cP, ga, cQ, gb, gc, gd, ge, nm, gf, a1, gg, cR int32
	var ac, nn, gh, no, np, cS, gi, nq, gj, gk, aq, cT, a2, nr, w, cU int32
	var gl, ns, gm, cV, nt, nu, nv, nw, nx, gn, cW, gp, gq, gr, gs, ny int32
	var gt, cX, nz, a3, nA, x, cY, gu, nB, gv, cZ, nC, nD, nE, nF, nG int32
	var gw, ar, gx, c0, a4, nH, y, c1, gy, nI, gz, c2, nJ, nK, nL, nM int32
	var nN, gA, c3, c4, gB, gC, gD, nO, gE, c5, nP, a5, nQ, z, c6, gF int32
	var nR, gG, c7, nS, nT, nU, nV, nW, gH, a6, a7, gI, gJ, gK, a8, nX int32
	var gL, nY, nZ, gM, a9, gN, c8, c9, gO, ad, gP, da, n0, gQ, db, dc int32
	var dd, r, n1, n2, ba, n3, gR, de, n4, A, df, gS, dg, gT, n5, gU int32
	var dh, di, n6, n7, n8, n9, oa, dj, dk, ob, gV, oc, od, gW, oe, gX int32
	var bb, of, B, dl, gY, og, gZ, dm, oh, oi, oj, ok, ol, g0, dn, bc int32
	var g1, bd, g2, be, om, C, do, g3, on, g4, dp, oo, op, oq, or, os int32
	var g5, dq, dr, g6, g7, g8, g9, ds, ot, bf, ou, D, dt, ha, ov, hb int32
	var du, ow, ox, oy, oz, oA, hc, dv, oB, dw, oC, bg, oD, E, dx, hd int32
	var oE, he, dy, oF, oG, oH, oI, oJ, hf, oK, hg, dz, oL, oM, dA, oN int32
	var bh, oO, F, dB, hh, oP, hi, dC, oQ, oR, oS, oT, oU, hj, hk, G int32
	var dD, dE, hl, oV, oW, bi, oX, H, dF, hm, oY, hn, dG, oZ, o0, o1 int32
	var o2, o3, ho, dH, o4, o5, o6, o7, bj, o8, I, dI, hp, o9, hq, dJ int32
	var pa, pb, pc, pd, pe, hr, dK, pf, pg, bk, ph, J, dL, hs, pi, ht int32
	var dM, pj, pk, pl, pm, pn, hu, hv, ae, po, pp, pq, dN, pr, ps, pt int32
	var hw, pu, hx, bl, pv, K, dO, hy, pw, hz, dP, px, py, pz, pA, dQ int32
	var pB, hA, hB, as, pC, dR, dS, hC, hD, hE, hF, bm, pD, hG, hH, hI int32
	var L, pE, hJ, pF, hK, pG, hL, pH, hM, pI, at, pJ, bn, pK, N, dT int32
	var hN, pL, hO, dU, pM, pN, pO, pP, pQ, hP, hQ, e, f, pR, hR, bo int32
	var bp, pS, hS, hT, hU, pT, hV, pU, hW, pV, hX, pW, hY, pX, hZ, pY int32
	var h0, h1, bq, h2, h3, h4, h5, h6, dV, af, br, pZ, h7, bs, p0, O int32
	var h8, ag, p1, h9, ia, p2, ib, p3, bt, p4, P, ic, bu, bv, p5, p6 int32
	var p7, p8, q, id, ie, ig, ah, ih, ii, dW, ai, p9, bw, ij, qa, ik int32
	var qb, qc, il, bx, qd, qe, qf, qg, aj, im, in, qh, qi, qj, qk, by int32
	var io, ql, ip, d, qm, ak, bz, iq, bA, ir, is, bB, qn, qo, it, iu int32
	var qp, qq, qr, qs, qt, qu, dX, iv, qv int32
	var qw, qx, iw, qy, ix, dY, iy, qz, qA, qB, dZ, qC, d0, qD, iz, d1 int64
	var iA, d2, iB, d3, iC, d4, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, qE, d5, qF, d6, qG, iP, d7, iQ, d8, iR, d9, iS, ea, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, qH, eb, qI, ec, qJ int64
	var i5, ed, i6, ee, i7, ef, i8, eg, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk, qK, qL, jl, eh, jm, jn, jo, jp, jq, jr, js, jt int64
	var ju, jv, jw, jx, jy, jz, jA, jB, ei, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, ej, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, ek, el, em, en, qM, eo, qN int64
	var ep, qO, eq, bC, er, es, et, j7, Q, j8, j9, ka, bD, kb, kc, bE int64
	var kd, ke, bF, kf, kg, kh, bG, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, eu, kB, kC, bH, kD, qP int64
	var kE, qQ, kF, kG, qR, qS, ev, ew, ex, ey, qT, ez, qU, eA, qV, eB int64
	var bI, eC, eD, eE, kH, kI, bJ, kJ, kK, bK, kL, R, kM, kN, bL, kO int64
	var kP, kQ, kR, bM, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, eF, lb, lc, bN, ld, qW, le, qX, lf int64
	var lg, qY, qZ, eG, eH, eI, eJ, q0, eK, q1, eL, q2, eM, bO, eN, eO int64
	var eP, lh, li, bP, lj, lk, bQ, ll, S, lm, ln, bR, lo, lp, lq, lr int64
	var bS, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG int64
	var lH, lI, lJ, lK, eQ, lL, lM, bT, lN, q3, lO, q4, lP, lQ, q5, q6 int64
	var lR, lS, lT, lU, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, lV, lW int64
	var rh, ri, lX, rj, rk, rl, rm, rn, ro, rp, rq int64
	_, _, _, _, _ = ma, mb, m0, na, nk
	lY = m.G0
	b = lY - 480
	m.G0 = b
	lZ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if lZ != 1 {
		goto ak
	}
	ma = 0
	qw = *(*int64)(unsafe.Add(a, _consts[18]))
	qx = *(*int64)(unsafe.Add(a, _consts[19]))
	ix = qw
	dY = qx
al:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	au = 0
	*(*int64)(unsafe.Add(a, _consts[19])) = dY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = au
	iy = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+211)) = au
	qz = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qz
	qA = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qA
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if md == au {
		goto q
	}
	av = b + 152
	me = m.G0
	s = me - 16
	m.G0 = s
	bU = 4
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	mf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eS = eR << 1
	if uint32(bU) < uint32(eS) {
		goto am
	}
	bV = bU
an:
	Fn11412(m, s+bU, eR, mf, bV, 4, 8)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if mg != 1 {
		goto ao
	}
	mh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, mh, mi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10624(m, b+112)
	a = m.M
	mb = 0
	mc = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(mc)
	iw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, _consts[18])) = iw
	qy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ix = iw
	dY = qy
	goto al
q:
	eU = 4
	base.MemoryCopy(m, b+8|eU, b+112|eU, int32(100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	if l6 == 0 {
		goto ap
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mk | 1024
ap:
	T = b + 60
	al = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l7)))
	ml = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	aw = b + 72
	ax = b + 48
	bW = ml
r:
	switch bW {
	case 0:
		goto aq
	case 1:
		goto s
	default:
	}
ar:
	base.MemoryCopy(m, b+112, b+8, int32(104))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 17179869184
	aq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aq
	lR = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lR
	cT = base.I32_wrap_i64(lR)
	if aq == gk {
		goto as
	}
	if aq != cT {
		gn = cT
		goto t
	}
	a2 = b + 336
	nr = m.G0
	w = nr - 16
	m.G0 = w
	cU = 4
	gl = *(*int32)(unsafe.Add(a, uint32(a2)))
	ns = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gm = gl << 1
	if uint32(cU) < uint32(gm) {
		goto at
	}
	cV = cU
au:
	Fn11412(m, w+cU, gl, ns, cV, 4, 16)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if nt != 1 {
		goto av
	}
	nu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, nu, nv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(eT))) = 56
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	goto q
am:
	bV = eS
	goto an
ao:
	mj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = bV
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = mj
	m.G0 = s + 16
	goto aw
e:
	c = b3
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = fb + -2
	if uint32(fb) < uint32(fc) {
		goto ay
	}
	fd = fc
az:
	switch fd {
	default:
	case 1:
		goto c
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cb != mG {
		goto u
	}
	mH = m.G0
	u = mH - 16
	m.G0 = u
	cc = 4
	fn = *(*int32)(unsafe.Add(a, uint32(T)))
	mI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fo = fn << 1
	if uint32(cc) < uint32(fo) {
		goto aE
	}
	cd = cc
aF:
	Fn11412(m, u+cc, fn, mI, cd, 4, 16)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if mJ != 1 {
		goto aG
	}
	mK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, mK, mL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if e9 == 0 {
		goto ar
	}
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	b2 = fa + e9*28
	b3 = fa
	b4 = 2
	goto e
v:
	ay = e2
aI:
	mm = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	switch az + -51 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	case 14:
		goto aK
	default:
	}
	if az == 5 {
		goto aL
	}
	if az == 90 {
		goto aM
	}
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bZ != mr {
		goto w
	}
	ms = m.G0
	t = ms - 16
	m.G0 = t
	b0 = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	mt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	e4 = e3 << 1
	if uint32(b0) < uint32(e4) {
		goto aN
	}
	b1 = b0
aO:
	Fn11412(m, t+b0, e3, mt, b1, 4, 8)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if mu != 1 {
		goto aP
	}
	mv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, mv, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if eZ == 0 {
		goto aH
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bX = al
	e1 = e0 + eZ<<3
	e2 = e0
	bY = 2
	goto v
aq:
	eV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(am)+8))
		bX = am
		e1 = eW + eV<<3
		e2 = eW
		bY = 1
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if eX == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = eY + eX*28
	b3 = eY
	b4 = 1
	goto e
aQ:
	e7 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if e7 == 0 {
		bW = bY
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	b2 = e8 + e7*28
	b3 = e8
	b4 = bY
	goto e
aJ:
	mq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(mq)
	goto d
aM:
	mp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(mp)
	goto d
aL:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(mo)
	goto d
aK:
	mn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(mn)
	goto d
w:
	my = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e5 = my + bZ<<3
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = mm
	*(*int32)(unsafe.Add(a, uint32(e5))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ + 1
	e6 = ay + 8
	if e6 != e1 {
		ay = e6
		goto aI
	}
	goto aQ
aN:
	b1 = e4
	goto aO
aP:
	mx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = mx
	m.G0 = t + 16
	goto w
c:
	gj = c + 28
	if gj == b2 {
		bW = b4
		goto r
	}
	c = gj
	goto ax
f:
	lh = eN | base.I64_extend_i32_u(g+4)<<56
	li = lh ^ eM
	bP = 16
	lj = li + eO
	lk = base.I64_rotl(li, bP) ^ lj
	bQ = 21
	ll = bO + eP
	S = 32
	lm = lk + base.I64_rotl(ll, S)
	ln = base.I64_rotl(lk, bQ) ^ lm
	bR = 13
	lo = base.I64_rotl(bO, bR) ^ ll
	lp = lj + lo
	lq = ln + (base.I64_rotl(lp, S) ^ 255)
	lr = base.I64_rotl(ln, bP) ^ lq
	bS = 17
	ls = lp ^ base.I64_rotl(lo, bS)
	lt = lm ^ lh + ls
	lu = lr + base.I64_rotl(lt, S)
	lv = base.I64_rotl(lr, bQ) ^ lu
	lw = lt ^ base.I64_rotl(ls, bR)
	lx = lw + lq
	ly = lv + base.I64_rotl(lx, S)
	lz = base.I64_rotl(lv, bP) ^ ly
	lA = lx ^ base.I64_rotl(lw, bS)
	lB = lA + lu
	lC = lz + base.I64_rotl(lB, S)
	lD = base.I64_rotl(lz, bQ) ^ lC
	lE = base.I64_rotl(lA, bR) ^ lB
	lF = lE + ly
	lG = lD + base.I64_rotl(lF, S)
	lH = base.I64_rotl(lE, bS) ^ lF
	lI = base.I64_rotl(lH, bR) ^ (lH + lC)
	lJ = lI + lG
	lK = base.I64_rotl(base.I64_rotl(lD, bP)^lG, bQ) ^ base.I64_rotl(lI, bS) ^ int64(uint64(lJ)>>(uint(S)%64)) ^ lJ
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cK = base.I32_wrap_i64(lK)
	f1 = aX & cK
	aY = f1
	f2 = 0
aR:
	eQ = *(*int64)(unsafe.Add(a, uint32(cJ+aY)))
	lL = eQ ^ int64(uint64(lK)>>25)&127*72340172838076673
	lM = (lL ^ -1) & (lL + -72340172838076673) & -9187201950435737472
	if lM == 0 {
		goto aS
	}
	bT = lM
aT:
	ap = cJ + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bT)))>>3)+aY)&aX)*28
	nh = *(*int32)(unsafe.Add(a, uint32(ap+-24)))
	if nh != g {
		goto aU
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ap+-28)))
	cL = 0
	if g == cL {
		cO = cL
		goto x
	}
	cM = ni
	cN = j
	f3 = g
aV:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if f4 != f5 {
		goto aW
	}
	f6 = 1
	f7 = f3 + -1
	if f7 != 0 {
		cM = cM + f6
		cN = cN + f6
		f3 = f7
		goto aV
	}
	cO = cL
x:
	if cO == 0 {
		goto aX
	}
aU:
	lN = (bT + -1) & bT
	if lN != 0 {
		bT = lN
		goto aT
	}
aS:
	if eQ&(eQ<<1)&-9187201950435737472 != 0 {
		goto aY
	}
	f8 = f2 + 8
	aY = (aY + f8) & aX
	f2 = f8
	goto aR
y:
	if 4 <= uint32(b6) {
		goto aZ
	}
	ab = 0
	eK = 0
a0:
	if uint32(b6) <= uint32(ab|1) {
		aW = ab
		eL = eK
		goto a1
	}
	q1 = int64(*(*uint16)(unsafe.Add(a, uint32(j+aV+ab))))
	aW = ab | 2
	eL = q1<<(uint(base.I64_extend_i32_u(ab<<3))%64) | eK
a1:
	if uint32(b6) <= uint32(aW) {
		eM = eG
		bO = eH
		eN = eL
		eO = eI
		eP = eJ
		goto f
	}
	q2 = int64(*(*uint8)(unsafe.Add(a, uint32(j+(aW+aV)))))
	eM = eG
	bO = eH
	eN = q2<<(uint(base.I64_extend_i32_u(aW<<3))%64) | eL
	eO = eI
	eP = eJ
	goto f
g:
	kH = eC | base.I64_extend_i32_u(h+4)<<56
	kI = kH ^ eB
	bJ = 16
	kJ = kI + eD
	kK = base.I64_rotl(kI, bJ) ^ kJ
	bK = 21
	kL = bI + eE
	R = 32
	kM = kK + base.I64_rotl(kL, R)
	kN = base.I64_rotl(kK, bK) ^ kM
	bL = 13
	kO = base.I64_rotl(bI, bL) ^ kL
	kP = kJ + kO
	kQ = kN + (base.I64_rotl(kP, R) ^ 255)
	kR = base.I64_rotl(kN, bJ) ^ kQ
	bM = 17
	kS = kP ^ base.I64_rotl(kO, bM)
	kT = kM ^ kH + kS
	kU = kR + base.I64_rotl(kT, R)
	kV = base.I64_rotl(kR, bK) ^ kU
	kW = kT ^ base.I64_rotl(kS, bL)
	kX = kW + kQ
	kY = kV + base.I64_rotl(kX, R)
	kZ = base.I64_rotl(kV, bJ) ^ kY
	k0 = kX ^ base.I64_rotl(kW, bM)
	k1 = k0 + kU
	k2 = kZ + base.I64_rotl(k1, R)
	k3 = base.I64_rotl(kZ, bK) ^ k2
	k4 = base.I64_rotl(k0, bL) ^ k1
	k5 = k4 + kY
	k6 = k3 + base.I64_rotl(k5, R)
	k7 = base.I64_rotl(k4, bM) ^ k5
	k8 = base.I64_rotl(k7, bL) ^ (k7 + k2)
	k9 = k8 + k6
	la = base.I64_rotl(base.I64_rotl(k3, bJ)^k6, bK) ^ base.I64_rotl(k8, bM) ^ int64(uint64(k9)>>(uint(R)%64)) ^ k9
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cA = base.I32_wrap_i64(la)
	fJ = aQ & cA
	aR = fJ
	fK = 0
a2:
	eF = *(*int64)(unsafe.Add(a, uint32(cz+aR)))
	lb = eF ^ int64(uint64(la)>>25)&127*72340172838076673
	lc = (lb ^ -1) & (lb + -72340172838076673) & -9187201950435737472
	if lc == 0 {
		goto a3
	}
	bN = lc
a4:
	ao = cz + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bN)))>>3)+aR)&aQ)*28
	m7 = *(*int32)(unsafe.Add(a, uint32(ao+-24)))
	if m7 != h {
		goto a5
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ao+-28)))
	cB = 0
	if h == cB {
		cE = cB
		goto z
	}
	cC = m8
	cD = k
	fL = h
a6:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if fM != fN {
		goto a7
	}
	fO = 1
	fP = fL + -1
	if fP != 0 {
		cC = cC + fO
		cD = cD + fO
		fL = fP
		goto a6
	}
	cE = cB
z:
	if cE == 0 {
		goto a8
	}
a5:
	ld = (bN + -1) & bN
	if ld != 0 {
		bN = ld
		goto a4
	}
a3:
	if eF&(eF<<1)&-9187201950435737472 != 0 {
		goto a9
	}
	fQ = fK + 8
	aR = (aR + fQ) & aQ
	fK = fQ
	goto a2
A:
	if 4 <= uint32(b8) {
		goto ba
	}
	Z = 0
	ez = 0
bb:
	if uint32(b8) <= uint32(Z|1) {
		aP = Z
		eA = ez
		goto bc
	}
	qU = int64(*(*uint16)(unsafe.Add(a, uint32(k+aO+Z))))
	aP = Z | 2
	eA = qU<<(uint(base.I64_extend_i32_u(Z<<3))%64) | ez
bc:
	if uint32(b8) <= uint32(aP) {
		eB = ev
		bI = ew
		eC = eA
		eD = ex
		eE = ey
		goto g
	}
	qV = int64(*(*uint8)(unsafe.Add(a, uint32(k+(aP+aO)))))
	eB = ev
	bI = ew
	eC = qV<<(uint(base.I64_extend_i32_u(aP<<3))%64) | eA
	eD = ex
	eE = ey
	goto g
h:
	j7 = et + bC
	Q = 32
	j8 = er | base.I64_extend_i32_u(i+4)<<56
	j9 = j8 ^ eq
	ka = es + j9
	bD = 16
	kb = ka ^ base.I64_rotl(j9, bD)
	kc = base.I64_rotl(j7, Q) + kb
	bE = 13
	kd = j7 ^ base.I64_rotl(bC, bE)
	ke = kd + ka
	bF = 17
	kf = ke ^ base.I64_rotl(kd, bF)
	kg = kc ^ j8 + kf
	kh = kg ^ base.I64_rotl(kf, bE)
	bG = 21
	ki = kc ^ base.I64_rotl(kb, bG)
	kj = base.I64_rotl(ke, Q) ^ 255 + ki
	kk = kh + kj
	kl = kk ^ base.I64_rotl(kh, bF)
	km = kj ^ base.I64_rotl(ki, bD)
	kn = km + base.I64_rotl(kg, Q)
	ko = kl + kn
	kp = base.I64_rotl(kl, bE) ^ ko
	kq = base.I64_rotl(km, bG) ^ kn
	kr = kq + base.I64_rotl(kk, Q)
	ks = kp + kr
	kt = base.I64_rotl(kp, bF) ^ ks
	ku = base.I64_rotl(kq, bD) ^ kr
	kv = ku + base.I64_rotl(ko, Q)
	kw = base.I64_rotl(kt, bE) ^ (kt + kv)
	kx = base.I64_rotl(ku, bG) ^ kv
	ky = kx + base.I64_rotl(ks, Q)
	kz = kw + ky
	kA = base.I64_rotl(kw, bF) ^ base.I64_rotl(base.I64_rotl(kx, bD)^ky, bG) ^ int64(uint64(kz)>>(uint(Q)%64)) ^ kz
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = base.I32_wrap_i64(kA)
	fr = aJ & cq
	aK = fr
	fs = 0
bd:
	eu = *(*int64)(unsafe.Add(a, uint32(cp+aK)))
	kB = eu ^ int64(uint64(kA)>>25)&127*72340172838076673
	kC = (kB ^ -1) & (kB + -72340172838076673) & -9187201950435737472
	if kC == 0 {
		goto be
	}
	bH = kC
bf:
	an = cp + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3)+aK)&aJ)*28
	mX = *(*int32)(unsafe.Add(a, uint32(an+-24)))
	if mX != i {
		goto bg
	}
	mY = *(*int32)(unsafe.Add(a, uint32(an+-28)))
	cr = 0
	if i == cr {
		cu = cr
		goto B
	}
	cs = mY
	ct = l
	ft = i
bh:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if fu != fv {
		goto bi
	}
	fw = 1
	fx = ft + -1
	if fx != 0 {
		cs = cs + fw
		ct = ct + fw
		ft = fx
		goto bh
	}
	cu = cr
B:
	if cu == 0 {
		goto bj
	}
bg:
	kD = (bH + -1) & bH
	if kD != 0 {
		bH = kD
		goto bf
	}
be:
	if eu&(eu<<1)&-9187201950435737472 != 0 {
		goto bk
	}
	fy = fs + 8
	aK = (aK + fy) & aJ
	fs = fy
	goto bd
C:
	if 4 <= uint32(ca) {
		goto bl
	}
	X = 0
	eo = 0
bm:
	if uint32(ca) <= uint32(X|1) {
		aI = X
		ep = eo
		goto bn
	}
	qN = int64(*(*uint16)(unsafe.Add(a, uint32(l+aH+X))))
	aI = X | 2
	ep = qN<<(uint(base.I64_extend_i32_u(X<<3))%64) | eo
bn:
	if uint32(ca) <= uint32(aI) {
		eq = ek
		bC = el
		er = ep
		es = em
		et = en
		goto h
	}
	qO = int64(*(*uint8)(unsafe.Add(a, uint32(l+(aI+aH)))))
	eq = ek
	bC = el
	er = qO<<(uint(base.I64_extend_i32_u(aI<<3))%64) | ep
	es = em
	et = en
	goto h
bo:
	cn = fl
	jR = ji
	ej = je
	jS = jj
	jT = jk
bp:
	jU = *(*int64)(unsafe.Add(a, uint32(l+cn)))
	jV = jU ^ jR
	jW = jV + jS
	jX = jT + ej
	jY = jX ^ base.I64_rotl(ej, int64(13))
	jZ = jW + jY
	j0 = jZ ^ base.I64_rotl(jY, int64(17))
	j1 = jW ^ base.I64_rotl(jV, int64(16))
	j2 = 32
	j3 = j1 + base.I64_rotl(jX, j2)
	j4 = base.I64_rotl(j1, int64(21)) ^ j3
	j5 = base.I64_rotl(jZ, j2)
	j6 = j3 ^ jU
	co = cn + 8
	if uint32(co) < uint32(fm) {
		cn = co
		jR = j4
		ej = j0
		jS = j5
		jT = j6
		goto bp
	}
	aH = co
	ek = j4
	el = j0
	em = j5
	en = j6
	goto C
bq:
	cl = fi
	jB = i2
	ei = iY
	jC = i3
	jD = i4
br:
	jE = *(*int64)(unsafe.Add(a, uint32(k+cl)))
	jF = jE ^ jB
	jG = jF + jC
	jH = jD + ei
	jI = jH ^ base.I64_rotl(ei, int64(13))
	jJ = jG + jI
	jK = jJ ^ base.I64_rotl(jI, int64(17))
	jL = jG ^ base.I64_rotl(jF, int64(16))
	jM = 32
	jN = jL + base.I64_rotl(jH, jM)
	jO = base.I64_rotl(jL, int64(21)) ^ jN
	jP = base.I64_rotl(jJ, jM)
	jQ = jN ^ jE
	cm = cl + 8
	if uint32(cm) < uint32(fj) {
		cl = cm
		jB = jO
		ei = jK
		jC = jP
		jD = jQ
		goto br
	}
	aO = cm
	ev = jO
	ew = jK
	ex = jP
	ey = jQ
	goto A
bs:
	cj = ff
	jl = iM
	eh = iI
	jm = iN
	jn = iO
bt:
	jo = *(*int64)(unsafe.Add(a, uint32(j+cj)))
	jp = jo ^ jl
	jq = jp + jm
	jr = jn + eh
	js = jr ^ base.I64_rotl(eh, int64(13))
	jt = jq + js
	ju = jt ^ base.I64_rotl(js, int64(17))
	jv = jq ^ base.I64_rotl(jp, int64(16))
	jw = 32
	jx = jv + base.I64_rotl(jr, jw)
	jy = base.I64_rotl(jv, int64(21)) ^ jx
	jz = base.I64_rotl(jt, jw)
	jA = jx ^ jo
	ck = cj + 8
	if uint32(ck) < uint32(fg) {
		cj = ck
		jl = jy
		eh = ju
		jm = jz
		jn = jA
		goto bt
	}
	aV = ck
	eG = jy
	eH = ju
	eI = jz
	eJ = jA
	goto y
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ce != mO {
		goto D
	}
	mP = m.G0
	v = mP - 16
	m.G0 = v
	cf = 4
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	mQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fq = fp << 1
	if uint32(cf) < uint32(fq) {
		goto bu
	}
	cg = cf
bv:
	Fn11412(m, v+cf, fp, mQ, cg, 4, 20)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if mR != 1 {
		goto bw
	}
	mS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, mS, mT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = 4
	mB = base.B2i32(uint32(i) < uint32(aE))
	if uint32(i) < uint32(aE) {
		goto bx
	}
	b9 = aE
by:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mB == 0 {
		goto bz
	}
	W = 0
	eb = 0
bA:
	if uint32(b9) <= uint32(W|1) {
		aF = W
		ec = eb
		goto bB
	}
	qI = int64(*(*uint16)(unsafe.Add(a, uint32(l+W))))
	aF = W | 2
	ec = qI<<(uint(base.I64_extend_i32_u(W<<3))%64) | eb
bB:
	if uint32(b9) <= uint32(aF) {
		i5 = ec
		goto bC
	}
	qJ = int64(*(*uint8)(unsafe.Add(a, uint32(l+aF))))
	i5 = qJ<<(uint(base.I64_extend_i32_u(aF<<3))%64) | ec
bC:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	i6 = ed ^ 8387220255154660723
	ee = *(*int64)(unsafe.Add(a, uint32(b)+32))
	i7 = ee ^ 7816392313619706465
	ef = ed ^ 7237128888997146477
	i8 = ee ^ 8317987319222330741
	eg = i5<<32 | base.I64_extend_i32_u(i)
	if uint32(i) < uint32(aE) {
		eq = i6
		bC = ef
		er = eg
		es = i7
		et = i8
		goto h
	}
	i9 = eg ^ i6
	ja = i9 + i7
	jb = ef + i8
	jc = base.I64_rotl(ef, int64(13)) ^ jb
	jd = ja + jc
	je = jd ^ base.I64_rotl(jc, int64(17))
	jf = ja ^ base.I64_rotl(i9, int64(16))
	jg = 32
	jh = jf + base.I64_rotl(jb, jg)
	ji = base.I64_rotl(jf, int64(21)) ^ jh
	jj = base.I64_rotl(jd, jg)
	jk = jh ^ eg
	fk = i + -4
	ca = fk & 7
	fl = 4
	fm = fk & -8
	if fm != 0 {
		goto bo
	}
	aH = fl
	ek = ji
	el = je
	em = jj
	en = jk
	goto C
aB:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = 4
	mA = base.B2i32(uint32(h) < uint32(aC))
	if uint32(h) < uint32(aC) {
		goto bD
	}
	b7 = aC
bE:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mA == 0 {
		goto bF
	}
	V = 0
	d5 = 0
bG:
	if uint32(b7) <= uint32(V|1) {
		aD = V
		d6 = d5
		goto bH
	}
	qF = int64(*(*uint16)(unsafe.Add(a, uint32(k+V))))
	aD = V | 2
	d6 = qF<<(uint(base.I64_extend_i32_u(V<<3))%64) | d5
bH:
	if uint32(b7) <= uint32(aD) {
		iP = d6
		goto bI
	}
	qG = int64(*(*uint8)(unsafe.Add(a, uint32(k+aD))))
	iP = qG<<(uint(base.I64_extend_i32_u(aD<<3))%64) | d6
bI:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	iQ = d7 ^ 8387220255154660723
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iR = d8 ^ 7816392313619706465
	d9 = d7 ^ 7237128888997146477
	iS = d8 ^ 8317987319222330741
	ea = iP<<32 | base.I64_extend_i32_u(h)
	if uint32(h) < uint32(aC) {
		eB = iQ
		bI = d9
		eC = ea
		eD = iR
		eE = iS
		goto g
	}
	iT = ea ^ iQ
	iU = iT + iR
	iV = d9 + iS
	iW = base.I64_rotl(d9, int64(13)) ^ iV
	iX = iU + iW
	iY = iX ^ base.I64_rotl(iW, int64(17))
	iZ = iU ^ base.I64_rotl(iT, int64(16))
	i0 = 32
	i1 = iZ + base.I64_rotl(iV, i0)
	i2 = base.I64_rotl(iZ, int64(21)) ^ i1
	i3 = base.I64_rotl(iX, i0)
	i4 = i1 ^ ea
	fh = h + -4
	b8 = fh & 7
	fi = 4
	fj = fh & -8
	if fj != 0 {
		goto bq
	}
	aO = fi
	ev = i2
	ew = iY
	ex = i3
	ey = i4
	goto A
aA:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = 4
	mz = base.B2i32(uint32(g) < uint32(aA))
	if uint32(g) < uint32(aA) {
		goto bJ
	}
	b5 = aA
bK:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mz == 0 {
		goto bL
	}
	U = 0
	dZ = 0
bM:
	if uint32(b5) <= uint32(U|1) {
		aB = U
		d0 = dZ
		goto bN
	}
	qC = int64(*(*uint16)(unsafe.Add(a, uint32(j+U))))
	aB = U | 2
	d0 = qC<<(uint(base.I64_extend_i32_u(U<<3))%64) | dZ
bN:
	if uint32(b5) <= uint32(aB) {
		iz = d0
		goto bO
	}
	qD = int64(*(*uint8)(unsafe.Add(a, uint32(j+aB))))
	iz = qD<<(uint(base.I64_extend_i32_u(aB<<3))%64) | d0
bO:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	iA = d1 ^ 8387220255154660723
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iB = d2 ^ 7816392313619706465
	d3 = d1 ^ 7237128888997146477
	iC = d2 ^ 8317987319222330741
	d4 = iz<<32 | base.I64_extend_i32_u(g)
	if uint32(g) < uint32(aA) {
		eM = iA
		bO = d3
		eN = d4
		eO = iB
		eP = iC
		goto f
	}
	iD = d4 ^ iA
	iE = iD + iB
	iF = d3 + iC
	iG = base.I64_rotl(d3, int64(13)) ^ iF
	iH = iE + iG
	iI = iH ^ base.I64_rotl(iG, int64(17))
	iJ = iE ^ base.I64_rotl(iD, int64(16))
	iK = 32
	iL = iJ + base.I64_rotl(iF, iK)
	iM = base.I64_rotl(iJ, int64(21)) ^ iL
	iN = base.I64_rotl(iH, iK)
	iO = iL ^ d4
	fe = g + -4
	b6 = fe & 7
	ff = 4
	fg = fe & -8
	if fg != 0 {
		goto bs
	}
	aV = ff
	eG = iM
	eH = iI
	eI = iN
	eJ = iO
	goto y
ay:
	fd = 0
	goto az
bJ:
	b5 = g
	goto bK
bL:
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	U = 4
	dZ = qB
	goto bM
bD:
	b7 = h
	goto bE
bF:
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	V = 4
	d5 = qE
	goto bG
bx:
	b9 = i
	goto by
bz:
	qH = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	W = 4
	eb = qH
	goto bA
u:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aG = mN + cb<<4
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = mC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = mE
	*(*int32)(unsafe.Add(a, uint32(aG))) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb + 1
	goto c
aE:
	cd = fo
	goto aF
aG:
	mM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = mM
	m.G0 = u + 16
	goto u
D:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ch = mV + ce*20
	ci = c + 4
	qK = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = qL
	mW = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = mW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce + 1
	goto c
bu:
	cg = fq
	goto bv
bw:
	mU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = mU
	m.G0 = v + 16
	goto D
bl:
	qM = int64(*(*uint32)(unsafe.Add(a, uint32(l+aH))))
	X = 4
	eo = qM
	goto bm
E:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fI+-4))) = m6
	goto c
F:
	qS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cy+-20))) = qS
	fI = cy
	goto E
bj:
	m5 = *(*int32)(unsafe.Add(a, uint32(an+-20)))
	if m5 != 0 {
		fI = an
		goto E
	}
	cy = an
	goto F
bk:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mZ != 0 {
		n = cp
		aL = aJ
		aM = fr
		goto bP
	}
	m0 = Fn11425(m, b+16, ee, ed)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = m1
	aL = fz
	aM = fz & cq
bP:
	qP = *(*int64)(unsafe.Add(a, uint32(n+aM)))
	kE = qP & -9187201950435737472
	if kE != 0 {
		kG = kE
		fB = aM
		goto bQ
	}
	cv = 8
	fA = aM
bR:
	cw = (fA + cv) & aL
	qQ = *(*int64)(unsafe.Add(a, uint32(n+cw)))
	kF = qQ & -9187201950435737472
	if kF == 0 {
		cv = cv + 8
		fA = cw
		goto bR
	}
	kG = kF
	fB = cw
bQ:
	fC = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(kG)))>>3) + fB) & aL
	fD = int32(*(*int8)(unsafe.Add(a, uint32(n+fC))))
	if fD < 0 {
		fF = fD
		aN = fC
		goto bS
	}
	qR = *(*int64)(unsafe.Add(a, uint32(n)))
	fE = int32(uint32(base.I32_wrap_i64(base.I64_ctz(qR&-9187201950435737472))) >> 3)
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+fE))))
	fF = m2
	aN = fE
bS:
	fG = int32(uint32(cq) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(n+aN))) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(n+(aN+-8)&aL+8))) = uint8(fG)
	cx = 0
	Y = n + (cx-aN)*28
	*(*int32)(unsafe.Add(a, uint32(Y+-4))) = cx
	*(*int64)(unsafe.Add(a, uint32(Y+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(Y+-20))) = cx
	*(*int32)(unsafe.Add(a, uint32(Y+-24))) = i
	*(*int32)(unsafe.Add(a, uint32(Y+-28))) = l
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = m3 + fH
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = m4 - fF&fH
	cy = Y
	goto F
bi:
	cu = fu - fv
	goto B
ba:
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(k+aO))))
	Z = 4
	ez = qT
	goto bb
G:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f0+-8))) = ng
	goto c
H:
	qZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cI+-20))) = qZ
	f0 = cI
	goto G
a8:
	nf = *(*int32)(unsafe.Add(a, uint32(ao+-20)))
	if nf != 0 {
		f0 = ao
		goto G
	}
	cI = ao
	goto H
a9:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if m9 != 0 {
		o = cz
		aS = aQ
		aT = fJ
		goto bT
	}
	na = Fn11425(m, b+16, d8, d7)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = nb
	aS = fR
	aT = fR & cA
bT:
	qW = *(*int64)(unsafe.Add(a, uint32(o+aT)))
	le = qW & -9187201950435737472
	if le != 0 {
		lg = le
		fT = aT
		goto bU
	}
	cF = 8
	fS = aT
bV:
	cG = (fS + cF) & aS
	qX = *(*int64)(unsafe.Add(a, uint32(o+cG)))
	lf = qX & -9187201950435737472
	if lf == 0 {
		cF = cF + 8
		fS = cG
		goto bV
	}
	lg = lf
	fT = cG
bU:
	fU = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(lg)))>>3) + fT) & aS
	fV = int32(*(*int8)(unsafe.Add(a, uint32(o+fU))))
	if fV < 0 {
		fX = fV
		aU = fU
		goto bW
	}
	qY = *(*int64)(unsafe.Add(a, uint32(o)))
	fW = int32(uint32(base.I32_wrap_i64(base.I64_ctz(qY&-9187201950435737472))) >> 3)
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(o+fW))))
	fX = nc
	aU = fW
bW:
	fY = int32(uint32(cA) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(o+aU))) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(o+(aU+-8)&aS+8))) = uint8(fY)
	cH = 0
	aa = o + (cH-aU)*28
	*(*int32)(unsafe.Add(a, uint32(aa+-4))) = cH
	*(*int64)(unsafe.Add(a, uint32(aa+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa+-20))) = cH
	*(*int32)(unsafe.Add(a, uint32(aa+-24))) = h
	*(*int32)(unsafe.Add(a, uint32(aa+-28))) = k
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nd + fZ
	ne = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ne - fX&fZ
	cI = aa
	goto H
a7:
	cE = fM - fN
	goto z
aZ:
	q0 = int64(*(*uint32)(unsafe.Add(a, uint32(j+aV))))
	ab = 4
	eK = q0
	goto a0
I:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+-12))) = nq
	goto c
J:
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cS+-20))) = q6
	gi = cS
	goto I
aX:
	np = *(*int32)(unsafe.Add(a, uint32(ap+-20)))
	if np != 0 {
		gi = ap
		goto I
	}
	cS = ap
	goto J
aY:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nj != 0 {
		p = cJ
		aZ = aX
		a0 = f1
		goto bX
	}
	nk = Fn11425(m, b+16, d2, d1)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = nl
	aZ = f9
	a0 = f9 & cK
bX:
	q3 = *(*int64)(unsafe.Add(a, uint32(p+a0)))
	lO = q3 & -9187201950435737472
	if lO != 0 {
		lQ = lO
		gb = a0
		goto bY
	}
	cP = 8
	ga = a0
bZ:
	cQ = (ga + cP) & aZ
	q4 = *(*int64)(unsafe.Add(a, uint32(p+cQ)))
	lP = q4 & -9187201950435737472
	if lP == 0 {
		cP = cP + 8
		ga = cQ
		goto bZ
	}
	lQ = lP
	gb = cQ
bY:
	gc = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(lQ)))>>3) + gb) & aZ
	gd = int32(*(*int8)(unsafe.Add(a, uint32(p+gc))))
	if gd < 0 {
		gf = gd
		a1 = gc
		goto b0
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(p)))
	ge = int32(uint32(base.I32_wrap_i64(base.I64_ctz(q5&-9187201950435737472))) >> 3)
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(p+ge))))
	gf = nm
	a1 = ge
b0:
	gg = int32(uint32(cK) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(p+a1))) = uint8(gg)
	*(*uint8)(unsafe.Add(a, uint32(p+(a1+-8)&aZ+8))) = uint8(gg)
	cR = 0
	ac = p + (cR-a1)*28
	*(*int32)(unsafe.Add(a, uint32(ac+-4))) = cR
	*(*int64)(unsafe.Add(a, uint32(ac+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac+-20))) = cR
	*(*int32)(unsafe.Add(a, uint32(ac+-24))) = g
	*(*int32)(unsafe.Add(a, uint32(ac+-28))) = j
	nn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nn + gh
	no = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = no - gf&gh
	cS = ac
	goto J
aW:
	cO = f4 - f5
	goto x
i:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 17179869184
	ar = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lT
	c0 = base.I32_wrap_i64(lT)
	if ar == gx {
		goto b1
	}
	if ar != c0 {
		gA = c0
		goto K
	}
	a4 = b + 352
	nH = m.G0
	y = nH - 16
	m.G0 = y
	c1 = 4
	gy = *(*int32)(unsafe.Add(a, uint32(a4)))
	nI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gz = gy << 1
	if uint32(c1) < uint32(gz) {
		goto b2
	}
	c2 = c1
b3:
	Fn11412(m, y+c1, gy, nI, c2, 4, 20)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if nJ != 1 {
		goto b4
	}
	nK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, nK, nL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cX != nz {
		goto M
	}
	a3 = b + 152
	nA = m.G0
	x = nA - 16
	m.G0 = x
	cY = 4
	gu = *(*int32)(unsafe.Add(a, uint32(a3)))
	nB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gv = gu << 1
	if uint32(cY) < uint32(gv) {
		goto b5
	}
	cZ = cY
b6:
	Fn11412(m, x+cY, gu, nB, cZ, 4, 8)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if nC != 1 {
		goto b7
	}
	nD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, nD, nE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if cT == 0 {
		goto i
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn12726(m, ny)
	a = m.M
	goto i
t:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+340))
	gp = cW + aq<<4
	lS = 0
	*(*int64)(unsafe.Add(a, uint32(gp))) = lS
	*(*int64)(unsafe.Add(a, uint32(gp)+8)) = lS
	gq = aq + 1
	if uint32(gn) <= uint32(gq) {
		gt = cW
		goto L
	}
	gr = gq << 4
	gs = Fn12728(m, cW, gr)
	a = m.M
	if gs != 0 {
		gt = gs
		goto L
	}
	Fn8571(m, 4, gr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+336))
	gn = nx
	goto t
at:
	cV = gm
	goto au
av:
	nw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = nw
	m.G0 = w + 16
	goto b8
M:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gw = nG + cX<<3
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(gw))) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX + 1
	goto i
b5:
	cZ = gv
	goto b6
b7:
	nF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = nF
	m.G0 = x + 16
	goto M
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 536870911 < uint32(a6) {
		goto k
	}
	a7 = a6 << 3
	if 2147483645 <= uint32(a7) {
		goto k
	}
	if a7 != 0 {
		goto b9
	}
	gJ = 0
	gK = 4
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a8
	nX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a8 + nX + gL
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a8 + 8
	q7 = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = (q7 ^ -1) & -9187201950435737472
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 364
	Fn11470(m, b+428, b+376)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if nY != gL {
		goto cb
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gM = nZ + 1
	if gM != 0 {
		goto cc
	}
	a9 = -1
cd:
	if 107374183 <= uint32(a9) {
		goto k
	}
	gN = 4
	if uint32(gN) < uint32(a9) {
		goto ce
	}
	c8 = gN
cf:
	c9 = c8 * 20
	if c9 != 0 {
		goto cg
	}
	ad = 4
	gP = 0
ch:
	da = b + 432
	n0 = *(*int32)(unsafe.Add(a, uint32(da)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = n0
	q8 = *(*int64)(unsafe.Add(a, uint32(da)+8))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = q9
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gP
	ra = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = re
	db = b + 456
	dc = ad
	dd = 20
	r = gQ
ci:
	Fn11470(m, b+452, b+216)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if n1 != 1 {
		goto cj
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if r != n2 {
		dj = dc
		goto N
	}
	ba = b + 416
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	gR = n3 + 1
	if gR != 0 {
		goto ck
	}
	de = -1
cl:
	n4 = m.G0
	A = n4 - 16
	m.G0 = A
	df = de + r
	if uint32(de) <= uint32(df) {
		goto cm
	}
	gS = 0
	Fn8633(m, gS, gS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c5 != nP {
		goto P
	}
	a5 = b + 152
	nQ = m.G0
	z = nQ - 16
	m.G0 = z
	c6 = 4
	gF = *(*int32)(unsafe.Add(a, uint32(a5)))
	nR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gG = gF << 1
	if uint32(c6) < uint32(gG) {
		goto cn
	}
	c7 = c6
co:
	Fn11412(m, z+c6, gF, nR, c7, 4, 8)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if nS != 1 {
		goto cp
	}
	nT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, nT, nU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	if c0 == 0 {
		goto j
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn12726(m, nO)
	a = m.M
	goto j
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	c4 = c3 + ar*20
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(c4))) = lU
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = lU
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = 0
	gB = ar + 1
	if uint32(gA) <= uint32(gB) {
		gE = c3
		goto O
	}
	gC = gB * 20
	gD = Fn12728(m, c3, gC)
	a = m.M
	if gD != 0 {
		gE = gD
		goto O
	}
	Fn8571(m, 4, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gA = nN
	goto K
b2:
	c2 = gz
	goto b3
b4:
	nM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = nM
	m.G0 = y + 16
	goto cq
P:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gH = nW + c5<<3
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(gH))) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5 + 1
	goto j
cn:
	c7 = gG
	goto co
cp:
	nV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = c7
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = nV
	m.G0 = z + 16
	goto P
l:
	if dz&1 != 0 {
		goto cr
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+213)))
	if oL&1 != 0 {
		goto cs
	}
cr:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	G = oM
ct:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+364))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != oW {
		goto Q
	}
	bi = b + 152
	oX = m.G0
	H = oX - 16
	m.G0 = H
	dF = 4
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	oY = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hn = hm << 1
	if uint32(dF) < uint32(hn) {
		goto cu
	}
	dG = dF
cv:
	Fn11412(m, H+dF, hm, oY, dG, 4, 8)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if oZ != 1 {
		goto cw
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, o0, o1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn8571(m, 4, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if dv != 0 {
		dz = dv
		goto l
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if oB&1 == 0 {
		dz = dv
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dw != oC {
		hf = 0
		goto S
	}
	bg = b + 152
	oD = m.G0
	E = oD - 16
	m.G0 = E
	dx = 4
	hd = *(*int32)(unsafe.Add(a, uint32(bg)))
	oE = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	he = hd << 1
	if uint32(dx) < uint32(he) {
		goto cy
	}
	dy = dx
cz:
	Fn11412(m, E+dx, hd, oE, dy, 4, 8)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if oF != 1 {
		goto cA
	}
	oG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, oG, oH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bd != g2 {
		g5 = g2
		goto U
	}
	be = b + 416
	om = m.G0
	C = om - 16
	m.G0 = C
	do = 4
	g3 = *(*int32)(unsafe.Add(a, uint32(be)))
	on = *(*int32)(unsafe.Add(a, uint32(be)+4))
	g4 = g3 << 1
	if uint32(do) < uint32(g4) {
		goto cB
	}
	dp = do
cC:
	Fn11412(m, C+do, g3, on, dp, 4, 20)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if oo != 1 {
		goto cD
	}
	op = *(*int32)(unsafe.Add(a, uint32(C)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, op, oq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn8571(m, 4, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn8571(m, 4, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gI = Fn12723(m, a7)
	a = m.M
	if gI == 0 {
		goto cF
	}
	gJ = a6
	gK = gI
	goto ca
V:
	bc = g0 + dn*20
	*(*int64)(unsafe.Add(a, uint32(bc)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 395
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 394
	*(*int32)(unsafe.Add(a, uint32(bc))) = 16964425
	g1 = dn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g1
	bd = g1
	goto T
W:
	bb = b + 416
	of = m.G0
	B = of - 16
	m.G0 = B
	dl = 4
	gY = *(*int32)(unsafe.Add(a, uint32(bb)))
	og = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gZ = gY << 1
	if uint32(dl) < uint32(gZ) {
		goto cG
	}
	dm = dl
cH:
	Fn11412(m, B+dl, gY, og, dm, 4, 20)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if oh != 1 {
		goto cI
	}
	oi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, oi, oj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	oe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oe == 2 {
		goto R
	}
	gX = gW
	goto W
cc:
	a9 = gM
	goto cd
cg:
	gO = Fn12723(m, c9)
	a = m.M
	if gO == 0 {
		goto cE
	}
	ad = gO
	gP = c8
	goto ch
ce:
	c8 = a9
	goto cf
cj:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oc == 2 {
		bd = r
		goto T
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if r == od {
		gX = r
		goto W
	}
	g0 = dc
	dn = r
	goto V
N:
	dk = dj + dd
	rf = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = rf
	ob = *(*int32)(unsafe.Add(a, uint32(db)+16))
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = ob
	rg = *(*int64)(unsafe.Add(a, uint32(db)+8))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = rg
	gV = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	dc = dj
	dd = dd + 20
	r = gV
	goto ci
ck:
	de = gR
	goto cl
cJ:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dj = oa
	goto N
cm:
	dg = 4
	gT = *(*int32)(unsafe.Add(a, uint32(ba)))
	n5 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gU = gT << 1
	if uint32(df) < uint32(gU) {
		goto cK
	}
	dh = df
cL:
	if uint32(dh) < uint32(dg) {
		goto cM
	}
	di = dh
cN:
	Fn11412(m, A+dg, gT, n5, di, 4, 20)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if n6 != 1 {
		goto cO
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, n7, n8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	dh = gU
	goto cL
cM:
	di = dg
	goto cN
cO:
	n9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = di
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = n9
	m.G0 = A + 16
	goto cJ
cP:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+420))
	g0 = ol
	dn = gX
	goto V
cG:
	dm = gZ
	goto cH
cI:
	ok = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dm
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ok
	m.G0 = B + 16
	goto cP
U:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dr = dq + bd*20
	lV = 0
	*(*int64)(unsafe.Add(a, uint32(dr))) = lV
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = lV
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = 0
	g6 = bd + 1
	if uint32(g5) <= uint32(g6) {
		g9 = dq
		goto cQ
	}
	g7 = g6 * 20
	g8 = Fn12728(m, dq, g7)
	a = m.M
	if g8 == 0 {
		goto cx
	}
	g9 = g8
cQ:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ds != ot {
		goto X
	}
	bf = b + 152
	ou = m.G0
	D = ou - 16
	m.G0 = D
	dt = 4
	ha = *(*int32)(unsafe.Add(a, uint32(bf)))
	ov = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hb = ha << 1
	if uint32(dt) < uint32(hb) {
		goto cR
	}
	du = dt
cS:
	Fn11412(m, D+dt, ha, ov, du, 4, 8)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ow != 1 {
		goto cT
	}
	ox = *(*int32)(unsafe.Add(a, uint32(D)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, ox, oy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	os = *(*int32)(unsafe.Add(a, uint32(b)+416))
	g5 = os
	goto U
cB:
	dp = g4
	goto cC
cD:
	or = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = dp
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = or
	m.G0 = C + 16
	goto cU
X:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hc = oA + ds<<3
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(hc))) = 73
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds + 1
	goto R
cR:
	du = hb
	goto cS
cT:
	oz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = du
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = oz
	m.G0 = D + 16
	goto X
S:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hg = oK + dw<<3
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = 4628
	*(*int32)(unsafe.Add(a, uint32(hg))) = 44
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw + 1
	dz = hf
	goto l
cV:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	hf = oJ
	goto S
cy:
	dy = he
	goto cz
cA:
	oI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dy
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = oI
	m.G0 = E + 16
	goto cV
cs:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dA != oN {
		goto Y
	}
	bh = b + 152
	oO = m.G0
	F = oO - 16
	m.G0 = F
	dB = 4
	hh = *(*int32)(unsafe.Add(a, uint32(bh)))
	oP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hi = hh << 1
	if uint32(dB) < uint32(hi) {
		goto cW
	}
	dC = dB
cX:
	Fn11412(m, F+dB, hh, oP, dC, 4, 8)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if oQ != 1 {
		goto cY
	}
	oR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, oR, oS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hj = oU + dA<<3
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = 4629
	*(*int32)(unsafe.Add(a, uint32(hj))) = 39
	hk = dA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hk
	G = hk
	goto ct
cW:
	dC = hi
	goto cX
cY:
	oT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dC
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = oT
	m.G0 = F + 16
	goto Y
Q:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = o3 + G<<3
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = oV
	*(*int32)(unsafe.Add(a, uint32(ho))) = 48
	dH = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dH
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if o4 != 0 {
		goto cZ
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o5 | 128
cZ:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dH != o7 {
		goto Z
	}
	bj = b + 152
	o8 = m.G0
	I = o8 - 16
	m.G0 = I
	dI = 4
	hp = *(*int32)(unsafe.Add(a, uint32(bj)))
	o9 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hq = hp << 1
	if uint32(dI) < uint32(hq) {
		goto c0
	}
	dJ = dI
c1:
	Fn11412(m, I+dI, hp, o9, dJ, 4, 8)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if pa != 1 {
		goto c2
	}
	pb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, pb, pc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	goto Q
cu:
	dG = hn
	goto cv
cw:
	o2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dG
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = o2
	m.G0 = H + 16
	goto c3
Z:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hr = pe + dH<<3
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(hr))) = 52
	dK = G + 2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dK
	pf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dK != pg {
		goto aa
	}
	bk = b + 152
	ph = m.G0
	J = ph - 16
	m.G0 = J
	dL = 4
	hs = *(*int32)(unsafe.Add(a, uint32(bk)))
	pi = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ht = hs << 1
	if uint32(dL) < uint32(ht) {
		goto c4
	}
	dM = dL
c5:
	Fn11412(m, J+dL, hs, pi, dM, 4, 8)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if pj != 1 {
		goto c6
	}
	pk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, pk, pl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	goto Z
c0:
	dJ = hq
	goto c1
c2:
	pd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = pd
	m.G0 = I + 16
	goto c7
aa:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hu = 3
	hv = pn + dK<<(uint(hu)%32)
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = pf
	*(*int32)(unsafe.Add(a, uint32(hv))) = 71
	ae = G + hu
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	po = int32(*(*uint8)(unsafe.Add(a, uint32(b)+214)))
	if po != 0 {
		as = ae
		goto ab
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if pp != 2 {
		goto c8
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dN = *(*int32)(unsafe.Add(a, uint32(pq)+96))
	if dN == 0 {
		as = ae
		goto ab
	}
	pr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+214)) = uint8(pr)
	ps = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ae == ps {
		hx = dN
		goto ac
	}
	dQ = dN
ad:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hA = pB + ae<<3
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(hA))) = 51
	hB = G + 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hB
	as = hB
ab:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if pC == 0 {
		at = as
		goto ae
	}
	if as != 0 {
		goto c9
	}
	at = 0
ae:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if at != pJ {
		goto af
	}
	bn = b + 152
	pK = m.G0
	N = pK - 16
	m.G0 = N
	dT = 4
	hN = *(*int32)(unsafe.Add(a, uint32(bn)))
	pL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hO = hN << 1
	if uint32(dT) < uint32(hO) {
		goto da
	}
	dU = dT
db:
	Fn11412(m, N+dT, hN, pL, dU, 4, 8)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if pM != 1 {
		goto dc
	}
	pN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, pN, pO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	goto aa
c4:
	dM = ht
	goto c5
c6:
	pm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dM
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = pm
	m.G0 = J + 16
	goto dd
ac:
	bl = b + 152
	pv = m.G0
	K = pv - 16
	m.G0 = K
	dO = 4
	hy = *(*int32)(unsafe.Add(a, uint32(bl)))
	pw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hz = hy << 1
	if uint32(dO) < uint32(hz) {
		goto de
	}
	dP = dO
df:
	Fn11412(m, K+dO, hy, pw, dP, 4, 8)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if px != 1 {
		goto dg
	}
	py = *(*int32)(unsafe.Add(a, uint32(K)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, py, pz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	pt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+214)) = uint8(pt)
	hw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ae != pu {
		dQ = hw
		goto ad
	}
	hx = hw
	goto ac
dh:
	dQ = hx
	goto ad
de:
	dP = hz
	goto df
dg:
	pA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = pA
	m.G0 = K + 16
	goto dh
c9:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dS = 3
	hC = as << (uint(dS) % 32)
	hD = hC + -8
	hE = (int32(uint32(hD)>>(uint(dS)%32)) + 1) & dS
	if hE == 0 {
		hI = dR
		goto di
	}
	hF = hE << 3
	bm = dR
dj:
	pD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if pD != 91 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 45
dk:
	hG = bm + 8
	hH = hF + -8
	if hH != 0 {
		hF = hH
		bm = hG
		goto dj
	}
	hI = hG
di:
	if uint32(hD) < 24 {
		goto dl
	}
	L = hI
dm:
	pE = *(*int32)(unsafe.Add(a, uint32(L)))
	if pE != 91 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 45
dn:
	hJ = L + 8
	pF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if pF != 91 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 45
do:
	hK = L + 16
	pG = *(*int32)(unsafe.Add(a, uint32(hK)))
	if pG != 91 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = 45
dp:
	hL = L + 24
	pH = *(*int32)(unsafe.Add(a, uint32(hL)))
	if pH != 91 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = 45
dq:
	hM = L + 32
	if hM != dR+hC {
		L = hM
		goto dm
	}
dl:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	at = pI
	goto ae
af:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(pQ+at<<3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = l8
	if l10 != 0 {
		goto dr
	}
	hP = 8
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hP
	if l10 != 0 {
		goto dt
	}
	hQ = 19765724
du:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hQ
	lW = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lW | base.I64_extend_i32_u(b+428)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lW | base.I64_extend_i32_u(b+452)
	Fn8591(m, b+376, 16777397, b+216)
	a = m.M
	rh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rh
	e = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 7 < uint32(e) {
		goto dv
	}
	if e == 0 {
		goto a
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if pR != 0 {
		goto dw
	}
	q = 0
b:
	id = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ig == -1 {
		dW = id
		ai = ie
		goto ag
	}
	ah = Fn12723(m, 16)
	a = m.M
	if ah != 0 {
		goto dx
	}
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	goto af
da:
	dU = hO
	goto db
dc:
	pP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dU
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = pP
	m.G0 = N + 16
	goto dy
dr:
	hP = l11
	goto ds
dt:
	hQ = l10
	goto du
dz:
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if qp != 0 {
		qq = *(*int32)(unsafe.Add(a, uint32(b)+156))
		Fn12726(m, qq)
		a = m.M
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if qr != 0 {
		qs = *(*int32)(unsafe.Add(a, uint32(b)+168))
		Fn12726(m, qs)
		a = m.M
	}
	qt = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if qt != 0 {
		qu = *(*int32)(unsafe.Add(a, uint32(b)+180))
		Fn12726(m, qu)
		a = m.M
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dX == 0 {
		goto dA
	}
	iv = dX * 28 & -8
	if iv+dX != -41 {
		qv = *(*int32)(unsafe.Add(a, uint32(b)+120))
		Fn12726(m, qv-iv+-32)
		a = m.M
	}
dA:
	m.G0 = b + 480
	return
ah:
	Fn12726(m, iu)
	a = m.M
	goto m
n:
	if dD == 0 {
		goto dB
	}
	is = dD
	bB = dE
dC:
	qn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if !(uint32(qn) < 2) {
		qo = *(*int32)(unsafe.Add(a, uint32(bB+4)))
		Fn12726(m, qo)
		a = m.M
	}
	it = is + -1
	if it != 0 {
		is = it
		bB = bB + 8
		goto dC
	}
dB:
	if hl == 0 {
		goto m
	}
	iu = dE
	goto ah
ag:
	ri = int64(*(*uint32)(unsafe.Add(a, uint32(b)+204)))
	lX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l12
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 96
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 262237
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 99
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 262239
	bw = 0
	ij = Fn2642(m, b+216, bw, bw, bw, bw)
	a = m.M
	if ij == 0 {
		goto dD
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+210)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(qa)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ij
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hl
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ik
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ik)
	if dW != 0 {
		iu = ai
		goto ah
	}
	goto m
dE:
	q = br + af
	goto b
a:
	bs = b + 216
	p0 = m.G0
	O = p0 - 16
	m.G0 = O
	h8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if h8 != ag {
		goto dF
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	h9 = 1
	ia = ag + h9
	Fn11123(m, O+4, ag, p1, ia)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if p2 == h9 {
		goto dG
	}
	ib = *(*int32)(unsafe.Add(a, uint32(O)+8))
	p3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ib+ag))) = uint8(p3)
	bu = ib
	bv = ia
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	m.G0 = O + 16
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)))
	dW = p7
	ai = p8
	goto ag
p:
	if e == af {
		goto a
	}
	br = 0
dH:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+af+br))))
	if pZ == 0 {
		goto dE
	}
	h7 = br + 1
	if e-af != h7 {
		br = h7
		goto dH
	}
	goto a
ai:
	bq = h1
dI:
	h2 = 16843008
	h3 = f + bq
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	h6 = -2139062144
	if (h2-h4|h4)&(h2-h5|h5)&h6 != h6 {
		af = bq
		goto p
	}
	dV = bq + 8
	if uint32(dV) <= uint32(h0) {
		bq = dV
		goto dI
	}
	af = dV
	goto p
dJ:
	h0 = e + -8
	h1 = 0
	goto ai
dw:
	hU = 1
	if e == hU {
		goto a
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if pT == 0 {
		q = hU
		goto b
	}
	hV = 2
	if e == hV {
		goto a
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if pU == 0 {
		q = hV
		goto b
	}
	hW = 3
	if e == hW {
		goto a
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if pV == 0 {
		q = hW
		goto b
	}
	hX = 4
	if e == hX {
		goto a
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pW == 0 {
		q = hX
		goto b
	}
	hY = 5
	if e == hY {
		goto a
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if pX == 0 {
		q = hY
		goto b
	}
	hZ = 6
	if e == hZ {
		goto a
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if pY == 0 {
		q = hZ
		goto b
	}
	goto a
dv:
	hR = (f + 3) & -4
	if hR == f {
		goto dJ
	}
	bo = hR - f
	bp = 0
dK:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f+bp))))
	if pS == 0 {
		q = bp
		goto b
	}
	hS = bp + 1
	if bo != hS {
		bp = hS
		goto dK
	}
	hT = e + -8
	if uint32(hT) < uint32(bo) {
		af = bo
		goto p
	}
	h0 = hT
	h1 = bo
	goto ai
dL:
	Fn8633(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	p5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, p5, p6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+ag))) = uint8(p4)
	P = ag + 1
	if uint32(h8) <= uint32(P) {
		bu = bt
		bv = P
		goto o
	}
	if P == 0 {
		Fn12725(m, bt)
		a = m.M
		bu = 1
		bv = P
		goto o
	}
	ic = Fn12728(m, bt, P)
	a = m.M
	if ic == 0 {
		goto dL
	}
	bu = ic
	bv = P
	goto o
dx:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(ah))) = ig
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766256
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ii
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ih
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii
	goto n
dD:
	qb = 0
	qc = *(*int32)(unsafe.Add(a, _consts[0]))
	il = qc + 88
	bx = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(il))) = qb
	if bx == 0 {
		goto dM
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	qe = *(*int32)(unsafe.Add(a, _consts[22]))
	if qe == 2 {
		goto dN
	}
	qf = 0
	qg = m.G0
	aj = qg - 16
	m.G0 = aj
	im = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = qf
	in = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = in
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = b + 479
	qh = *(*int32)(unsafe.Add(a, _consts[22]))
	if qh != 2 {
		goto dO
	}
	Fn4273(m, in)
	a = m.M
	qi = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = im
	qj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if qj == qi {
		goto aj
	}
	Fn8563(m)
	a = m.M
aj:
	m.G0 = aj + 16
dN:
	qk = *(*int32)(unsafe.Add(a, _consts[25]))
	if qd == qk {
		goto dz
	}
	by = b + 304
	io = 0
	ql = m.G0
	ip = 48
	d = ql - ip
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(io)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(io)
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(qm)
	Fn11411(m, d+36, d+47)
	a = m.M
	rj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(by)+24)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(by))) = rm
	m.G0 = d + ip
dP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bA = b + 304
	rn = *(*int64)(unsafe.Add(a, uint32(bA)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rq
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ir)
	if dW == ir {
		goto n
	}
	Fn12726(m, ai)
	a = m.M
	goto n
dM:
	ak = b + 304
	bz = Fn12722(m, 8)
	a = m.M
	if bz != 0 {
		goto dQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn11406(m, aj+4)
	a = m.M
	goto aj
dQ:
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bz))) = 19765396
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+28)) = uint8(iq)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(iq)
	goto dP
}
func Fn10007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cM, h9, b, ia, ib, cN, ic, id, ad, cO, cP, ie, ig, ih, ii, cQ int32
	var aR, A, ca, ij, ae, cb, ik, il, im, cR, cS, ax, in, cT, cU, io int32
	var cV, ip, cW, cX, iq, cY, cZ, c0, ir, aS, c1, c2, c3, aZ, a0, aT int32
	var P, aU, is, it, iu, c4, iv, iw, af, c5, c6, ix, iy, iz, iA, c7 int32
	var iB, iC, iD, c8, iE, iF, ag, c9, da, iG, iH, iI, iJ, db, iK, iL int32
	var iM, iN, iO, dc, a1, iP, iQ, iR, iS, ay, dd, de, iT, iU, iV, iW int32
	var a2, df, iX, dg, s, iY, az, a3, dh, iZ, i0, i1, i2, cc, i3, i4 int32
	var i5, Q, di, cd, dj, dk, i6, ce, a4, i7, i8, i9, ja, a5, jb, dl int32
	var dm, dn, do, jc, jd, dp, aV, S, je, cf, a6, jf, jg, jh, ji, dq int32
	var dr, ds, jj, cg, a7, jk, jl, jm, dt, jn, jo, jp, jq, jr, aA, a8 int32
	var du, js, T, dv, dw, t, jt, Y, ju, jv, dx, dy, a9, dz, dA, dB int32
	var ch, ah, ba, ci, cj, dC, dD, jw, aB, ck, jx, bb, jy, dE, jz, jA int32
	var jB, dF, dG, dH, dI, jC, jD, jE, B, Z, ai, jF, jG, jH, dJ, jI int32
	var jJ, aj, dK, dL, jK, jL, jM, jN, dM, jO, d, jP, jQ, dN, bc, jR int32
	var jS, jT, jU, aC, dO, dP, jV, jW, jX, jY, bd, dQ, jZ, dR, u, j0 int32
	var aD, be, dS, j1, j2, j3, dT, j4, j5, ak, dU, dV, j6, j7, j8, j9 int32
	var dW, ka, e, kb, cl, bf, kc, kd, ke, aE, bg, dX, kf, kg, kh, dY int32
	var ki, kj, al, dZ, d0, kk, kl, km, kn, d1, ko, v, kp, cm, bh, kq int32
	var kr, ks, aF, bi, d2, d3, d4, d5, d6, kt, ku, d7, kv, cn, bj, kw int32
	var kx, ky, aG, bk, d8, bl, kz, kA, d9, ea, eb, ec, ed, co, ee, ef int32
	var kB, aH, kC, kD, kE, eg, kF, kG, kH, eh, ei, kI, kJ, bm, kK, kL int32
	var kM, ej, ek, aI, el, cp, kN, aW, bn, bo, kO, em, en, eo, aJ, bp int32
	var kP, aK, ep, bq, kQ, kR, kS, br, eq, er, es, kT, et, eu, ev, ew int32
	var ex, ey, ez, kU, eA, eB, kV, kW, aL, kX, kY, kZ, eC, k0, k1, k2 int32
	var eD, eE, k3, k4, cq, bs, cr, cs, k5, k6, k7, eF, eG, eH, eI, eJ int32
	var k8, k9, aM, eK, ct, la, aX, bt, bu, lb, eL, eM, eN, lc, ld, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, aY, cu, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, cv, cw, e5, e6, C, e7, e8, le, e9, fa, fb, lf, lg, fc int32
	var fd, fe, ff, lh, li, lj, lk, fg, ll, lm, am, fh, fi, ln, lo, lp int32
	var lq, fj, lr, ls, lt, fk, lu, lv, an, fl, fm, lw, lx, ly, lz, fn int32
	var lA, w, lB, fo, lC, f, fp, bv, lD, lE, lF, bw, lG, lH, lI, bx int32
	var lJ, fq, fr, fs, ft, lK, lL, lM, lN, lO, x, lP, fu, lQ, g, fv int32
	var by, lR, lS, lT, bz, lU, lV, lW, bA, lX, fw, fx, fy, fz, lY, lZ int32
	var fA, l3, fB, fC, l4, fD, l5, l6, l7, fE, l8, l9, ao, fF, fG, ma int32
	var mb, mc, md, fH, me, mf, mg, fI, mh, mi, ap, fJ, fK, mj, mk, ml int32
	var mm, fL, mn, y, mo, fM, mp, h, fN, bB, mq, mr, ms, bC, mt, mu int32
	var mv, bD, mw, fO, fP, fQ, fR, mx, my, mz, mA, mB, z, mC, fS, mD int32
	var i, fT, bE, mE, mF, mG, bF, mH, mI, mJ, bG, mK, fU, fV, fW, fX int32
	var mL, mM, fY, mN, fZ, f0, mO, f1, mP, mQ, mR, f2, mS, mT, aq, f3 int32
	var f4, mU, mV, mW, mX, f5, mY, mZ, m0, f6, m1, m2, ar, f7, f8, m3 int32
	var m4, m5, m6, f9, m7, D, m8, ga, m9, j, gb, bH, na, bI, nb, nc int32
	var nd, ne, bJ, nf, ng, gc, gd, ge, nh, cx, ni, E, nj, gf, nk, k int32
	var gg, bK, nl, bL, nm, nn, no, np, bM, nq, nr, gh, gi, gj, ns, nt int32
	var cy, nu, nv, nw, gk, nx, ny, as, gl, gm, nz, nA, nB, nC, gn, nD int32
	var nE, nF, gp, nG, nH, at, gq, gr, nI, nJ, nK, nL, gs, nM, F, nN int32
	var gt, nO, l, gu, bN, nP, bO, nQ, nR, nS, nT, bP, nU, nV, gv, gw int32
	var gx, nW, cz, G, nX, gy, nY, n, gz, bQ, nZ, bR, n0, n1, n2, n3 int32
	var bS, n4, n5, gA, gB, gC, n6, n7, cA, n8, n9, oa, gD, ob, oc, au int32
	var gE, gF, od, oe, of, og, gG, oh, oi, oj, gH, ok, ol, av, gI, gJ int32
	var om, on, oo, op, gK, oq, H, or, gL, os, o, gM, bT, ot, bU, ou int32
	var ov, ow, ox, bV, oy, oz, gN, gO, gP, oA, cB, I, oB, gQ, oC, p int32
	var gR, bW, oD, bX, oE, oF, oG, oH, bY, oI, oJ, gS, gT, gU, oK, oL int32
	var bZ, U, oM, oN, aN, oO, oP, gV, gW, oQ, V, oR, oS, gX, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, gY, W, o1, o2, aO, o3, o4, gZ, g0, o5 int32
	var X, o6, o7, g1, o8, o9, pa, pb, pc, pd, pe, pf, g2, aP, pg, ph int32
	var c, pi, pj, g3, pk, g4, pl, g5, pm, pn, po, b0, g6, g7, g8, pp int32
	var pq, pr, ps, pt, g9, ha, cC, cD, cE, cF, cG, pu, pv, pw, px, hb int32
	var py, pz, aw, hc, hd, pA, pB, pC, pD, he, J, hf, hg, pE, q, hh int32
	var b1, pF, b2, pG, pH, pI, pJ, b3, pK, pL, hi, hj, hk, pM, R, pN int32
	var cH, K, pO, hl, pP, r, hm, b4, pQ, b5, pR, pS, pT, pU, b6, pV int32
	var pW, hn, ho, hp, pX, pY, cI, pZ, p0, hq, hr, p1, aQ, p2, p3, p4 int32
	var hs, ht, p5, cJ, p6, p7, p8, b7, p9, qa, hu, hv, hw, qb, qc, qd int32
	var b8, qe, qf, hx, hy, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int32
	var qr, hz, qs, qt, L, N, O, hA, qu, qv, b9, qw, qx, hB, hC, hD int32
	var hE, qy, qz, qA, qB, hF, hG, hH, hI, aa, ab, ac, hJ int32
	var qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR int64
	var qS, qT, qU, hK, qV, qW, qX, qY, qZ, q0, q1, q2, hL, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, hM, rs, rt, ru, rv, rw, rx, ry, rz, rA int64
	var rB, rC, hN, rD, rE, rF, rG, rH, rI, rJ, rK, rL, hO, rM, rN, rO int64
	var rP, rQ, cK, hP, hQ, hR, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, hS, hT, r4, r5, r6, hU, hV, hW, hX, hY, r7, r8, r9 int64
	var sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp int64
	var sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF int64
	var sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV int64
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int64
	var tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr int64
	var ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH int64
	var tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX int64
	var tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud int64
	var ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut int64
	var hZ, h0, h1, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG int64
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, cL int64
	var h2, h3, h4, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, h5 int64
	var h6, h7, h8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iq, is, iB, jF, j1, kf, kD, kY, li, lr, l5, me, mP, mY, nu, nD
	_, _, _, _, _, _ = n8, oh, oM, o1, pg, pv
	cM = 0
	h9 = m.G0
	b = h9 - 800
	m.G0 = b
	qC = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = qC
	ia = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if ia == 2 {
		cQ = 20505460
		goto aM
	}
	ib = 20505456
	cN = b + 752
	ic = 0
	id = m.G0
	ad = id - 32
	m.G0 = ad
	cO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ic
	cP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = cP
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = cO
	ie = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ie
	qD = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = qD
	ig = *(*int32)(unsafe.Add(a, _consts[27]))
	if ig != 2 {
		goto aN
	}
	Fn4273(m, cP)
	a = m.M
	ih = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cO
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ii == ih {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = ad + 32
	cQ = 20505460
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 0
	ca = b + 752
	ij = m.G0
	ae = ij - 16
	m.G0 = ae
	cb = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cb == 20193232 {
		goto u
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cb+84)))
	if ik&536870912 != 0 {
		goto u
	}
	il = Fn2627(m, cb, 20193232)
	a = m.M
	if il != 0 {
		goto u
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	aT = -1
H:
	m.G0 = ae + 16
	if aT < 0 {
		goto aO
	}
	if aT == 0 {
		goto aP
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+752))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
	if aU == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	if aU != 0 {
		goto v
	}
	Fn2144(m, P)
	a = m.M
v:
	is = 0
	qE = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = qE
	it = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if it == 2 {
		c7 = 20503980
		goto aQ
	}
	iu = 20503976
	c4 = b + 752
	iv = 0
	iw = m.G0
	af = iw - 32
	m.G0 = af
	c5 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = iv
	c6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = c6
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c5
	ix = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ix
	qF = *(*int64)(unsafe.Add(a, uint32(c4)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = qF
	iy = *(*int32)(unsafe.Add(a, _consts[29]))
	if iy != 2 {
		goto aR
	}
	Fn4273(m, c6)
	a = m.M
	iz = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = c5
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if iA == iz {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = af + 32
	c7 = 20503980
aQ:
	iB = 0
	qG = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = qG
	iC = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if iC == 2 {
		db = 20503996
		goto aS
	}
	iD = 20503992
	c8 = b + 752
	iE = 0
	iF = m.G0
	ag = iF - 32
	m.G0 = ag
	c9 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = iE
	da = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = c9
	iG = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = iG
	qH = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = qH
	iH = *(*int32)(unsafe.Add(a, _consts[31]))
	if iH != 2 {
		goto aT
	}
	Fn4273(m, da)
	a = m.M
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = c9
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if iJ == iI {
		goto J
	}
	Fn8563(m)
	a = m.M
J:
	m.G0 = ag + 32
	db = 20503996
aS:
	iK = *(*int32)(unsafe.Add(a, uint32(db)))
	iL = *(*int32)(unsafe.Add(a, uint32(c7)))
	Fn9339(m, b+752, A, iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if iM != 1 {
		goto aU
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qL
aV:
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u5
w:
	hD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hD {
		goto K
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hE
	if hE != 0 {
		goto K
	}
	Fn2144(m, P)
	a = m.M
K:
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u7
	qy = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	qA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hF = qz
	hG = qA
	hH = qB
aW:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h6
	hI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	aa = hF
	ab = hG
	ac = hH
c:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h8
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hJ
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hJ
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h8
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 800
	return
aN:
	Fn8670(m, ib, ad+8)
	a = m.M
	goto G
g:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fc
	sa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = sa
	lh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ff
	li = 0
	sb = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sb
	lj = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if lj == 2 {
		fj = 20505636
		goto aX
	}
	lk = 20505632
	fg = b + 752
	ll = 0
	lm = m.G0
	am = lm - 32
	m.G0 = am
	fh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ll
	fi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = fh
	ln = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = ln
	sc = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = sc
	lo = *(*int32)(unsafe.Add(a, _consts[33]))
	if lo != 2 {
		goto aY
	}
	Fn4273(m, fi)
	a = m.M
	lp = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fh
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if lq == lp {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	m.G0 = am + 32
	fj = 20505636
aX:
	lr = 0
	sd = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sd
	ls = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if ls == 2 {
		fn = 20505476
		goto aZ
	}
	lt = 20505472
	fk = b + 752
	lu = 0
	lv = m.G0
	an = lv - 32
	m.G0 = an
	fl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = lu
	fm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = fm
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = fl
	lw = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = lw
	se = *(*int64)(unsafe.Add(a, uint32(fk)))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = se
	lx = *(*int32)(unsafe.Add(a, _consts[35]))
	if lx != 2 {
		goto a0
	}
	Fn4273(m, fm)
	a = m.M
	ly = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fl
	lz = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if lz == ly {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	m.G0 = an + 32
	fn = 20505476
aZ:
	lA = *(*int32)(unsafe.Add(a, uint32(fn)))
	w = b + 752
	lB = *(*int32)(unsafe.Add(a, uint32(fj)))
	fo = 0
	lC = m.G0
	f = lC - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fo
	fp = Fn1799(m, A, lB, f+8)
	a = m.M
	if fp < fo {
		goto a1
	}
	if fp == 0 {
		goto a2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn8860(m, f+8, bv)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lD == 0 {
		goto a3
	}
	sf = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = sh
	lE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fq = lF
	fr = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fq
	fs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fs {
		goto h
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	if ft != 0 {
		goto h
	}
	Fn2144(m, bv)
	a = m.M
h:
	m.G0 = f + 96
	lK = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if lK != 1 {
		goto a5
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+772))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+780))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = so
	lL = *(*int32)(unsafe.Add(a, uint32(b)+788))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(b)+760))
	fA = lM
a6:
	sw = *(*int64)(unsafe.Add(a, uint32(b)+732))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+740))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sx
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	hz = fA
a7:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+728))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+724))
	L = hz
	N = qt
	O = qs
e:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hA == -1 {
		aa = L
		ab = N
		ac = O
		goto c
	}
	if hA != 0 {
		qu = *(*int32)(unsafe.Add(a, uint32(b)+144))
		Fn12726(m, qu)
		a = m.M
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if qv == 0 {
		goto a8
	}
	Fn9786(m, b+152)
	a = m.M
	aa = L
	ab = N
	ac = O
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = P
	jc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+87)))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = b + 604
	if jd&16 != 0 {
		goto a9
	}
	dp = 0
	aV = Fn3050(m, 19778194, 7, 1, dp, dp)
	a = m.M
	if aV == 0 {
		goto ba
	}
	S = Fn2167(m, P, aV)
	a = m.M
	if S != 0 {
		goto P
	}
	je = m.G0
	cf = je - 16
	m.G0 = cf
	a6 = Fn4125(m)
	a = m.M
	if a6 == 0 {
		hK = 0
		goto bb
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	jg = *(*int32)(unsafe.Add(a, _consts[22]))
	if jg == 2 {
		goto bc
	}
	Fn8564(m, cf+15)
	a = m.M
bc:
	jh = *(*int32)(unsafe.Add(a, _consts[25]))
	if jf == jh {
		goto bd
	}
	Fn8565(m, b+760, a6)
	a = m.M
	hK = 1
bb:
	*(*int64)(unsafe.Add(a, uint32(b+752))) = hK
	m.G0 = cf + 16
	ji = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if ji == 0 {
		goto be
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qY
P:
	dv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw
	if dw != 0 {
		goto Q
	}
	Fn2144(m, aV)
	a = m.M
Q:
	if S != 0 {
		goto bf
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q6
bg:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+744))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+740))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+656)
	Fn8591(m, b+752, 16779695, b+680)
	a = m.M
	bb = Fn12723(m, 12)
	a = m.M
	if bb == 0 {
		goto bh
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = jy
	rb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(bb))) = rb
	if jx == 0 {
		goto f
	}
	if ck == 0 {
		goto bi
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dE == 0 {
		goto bj
	}
	m.T0[dE].(func(*base.Module, int32))(m, ck)
	a = m.M
bj:
	jz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if jz != 0 {
		Fn12726(m, ck)
		a = m.M
	}
f:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bb
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dI
i:
	cv = 1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+604))
	e5 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e5 {
		C = cv
		goto b
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = e6
	if e6 != 0 {
		C = cv
		goto b
	}
	Fn2144(m, cw)
	a = m.M
	C = cv
b:
	if Q == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e8
	if e8 != 0 {
		goto x
	}
	Fn2144(m, Q)
	a = m.M
x:
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r8
	le = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = le
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if C != 0 {
		hF = e9
		hG = fa
		hH = fb
		goto aW
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lg
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r9
	fc = e9
	fd = fa
	fe = fb
	ff = lf
	goto L
bk:
	dk = b + 568
	i6 = m.G0
	ce = i6 - 16
	m.G0 = ce
	a4 = Fn4125(m)
	a = m.M
	if a4 == 0 {
		goto bl
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	i8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if i8 == 2 {
		goto bm
	}
	Fn8564(m, ce+15)
	a = m.M
bm:
	i9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if i7 == i9 {
		goto bn
	}
	Fn8565(m, dk, a4)
	a = m.M
bo:
	m.G0 = ce + 16
	ja = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ja
	a5 = b + 572
	qS = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = qU
	jb = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jb
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dm
	if dm != 0 {
		goto w
	}
	Fn2144(m, Q)
	a = m.M
	goto w
bp:
	Fn8570(m, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fc = aT
	fd = cM
	fe = cM
	ff = -1
	goto L
aU:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if l2 == 0 {
		Q = cc
		goto R
	}
	if cc != 0 {
		Q = cc
		goto R
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9339(m, b+712, i3, iK)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if i4 != 0 {
		goto aV
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+716))
	Q = i5
R:
	if Q != 0 {
		goto bq
	}
	dn = 19581905
	do = 10
	goto O
aO:
	iN = 0
	iO = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = iO + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = iN
	if a1 == 0 {
		goto br
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if iQ == 2 {
		goto bs
	}
	iR = 0
	iS = m.G0
	ay = iS - 16
	m.G0 = ay
	dd = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = iR
	de = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = b + 799
	iT = *(*int32)(unsafe.Add(a, _consts[22]))
	if iT != 2 {
		goto bt
	}
	Fn4273(m, de)
	a = m.M
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dd
	iV = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if iV == iU {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = ay + 16
bs:
	iW = *(*int32)(unsafe.Add(a, _consts[25]))
	if iP == iW {
		goto bp
	}
	a2 = b + 528
	df = 0
	iX = m.G0
	dg = 48
	s = iX - dg
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(df)
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+47)) = uint8(iY)
	Fn11411(m, s+36, s+47)
	a = m.M
	qM = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(a2))) = qP
	m.G0 = s + dg
bu:
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qR
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+532))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+536))
	aa = i0
	ab = i1
	ac = i2
	goto c
u:
	im = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if im != 20225472 {
		goto bv
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if cR != -1 {
		c0 = cR
		goto T
	}
bv:
	cS = Fn2165(m, aR)
	a = m.M
	if cS != -1 {
		c0 = cS
		goto T
	}
	ax = Fn4125(m)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	if in == cT {
		goto bw
	}
	Fn4105(m, ax)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	aT = -1
	goto H
T:
	ir = Fn1781(m, A, aR, c0, ae+12)
	a = m.M
	if ir != -3 {
		goto bx
	}
	aZ = 0
	a0 = -1
z:
	*(*int32)(unsafe.Add(a, uint32(ca))) = aZ
	aT = a0
	goto H
bw:
	cU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cU != 20193232 {
		goto by
	}
	cW = 17036955
	cX = cT
bz:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ax
	iq = Fn4103(m, cX, cW, ae)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cZ
	if cZ != 0 {
		goto y
	}
	Fn2144(m, ax)
	a = m.M
	goto y
by:
	io = Fn2627(m, cU, 20193232)
	a = m.M
	if io != 0 {
		goto bA
	}
	cV = 17036996
bB:
	ip = *(*int32)(unsafe.Add(a, _consts[2]))
	cW = cV
	cX = ip
	goto bz
bA:
	cV = 17036955
	goto bB
bx:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aS == 0 {
		c1 = 0
		aZ = c1
		a0 = c1
		goto z
	}
	c2 = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c3 {
		aZ = aS
		a0 = c2
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c3 + 1
	aZ = aS
	a0 = c2
	goto z
aR:
	Fn8670(m, iu, af+8)
	a = m.M
	goto I
aT:
	Fn8670(m, iD, ag+8)
	a = m.M
	goto J
br:
	az = b + 528
	a3 = Fn12722(m, 8)
	a = m.M
	if a3 != 0 {
		goto bC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn11406(m, ay+4)
	a = m.M
	goto S
bC:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a3))) = 19765396
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+28)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dh)
	goto bu
bq:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = di
	cd = Fn3114(m, Q, b+752)
	a = m.M
	if cd == di {
		goto bk
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	dn = cd
	do = dj
	goto O
bn:
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn8566(m, dk)
	a = m.M
	goto bo
A:
	Fn12726(m, Z)
	a = m.M
	goto i
B:
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e0
	if e0 != 0 {
		goto U
	}
	Fn2144(m, v)
	a = m.M
U:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto V
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	if e2 != 0 {
		goto V
	}
	Fn2144(m, e)
	a = m.M
V:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto W
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		goto W
	}
	Fn2144(m, d)
	a = m.M
W:
	if ai == 0 {
		goto i
	}
	goto A
X:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eR {
		goto Y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eS
	if eS != 0 {
		goto Y
	}
	Fn2144(m, v)
	a = m.M
Y:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eU
	if eU != 0 {
		goto Z
	}
	Fn2144(m, e)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eV {
		goto aa
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eW
	if eW != 0 {
		goto aa
	}
	Fn2144(m, d)
	a = m.M
aa:
	aY = 0
	if eO == aY {
		C = aY
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+604))
	eX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eX {
		C = aY
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = eY
	if eY != 0 {
		C = aY
		goto b
	}
	Fn2144(m, cu)
	a = m.M
	C = aY
	goto b
bD:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = k9
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r5
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = base.I64_extend_i32_u(int32(4890))<<32 | base.I64_extend_i32_u(b+656)
	aM = b + 616
	eK = 16780778
	ct = b + 672
	la = m.G0
	aX = la - 16
	m.G0 = aX
	if ct&1 == 0 {
		goto bE
	}
	bt = Fn12722(m, 8)
	a = m.M
	if bt == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eK
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = int32(uint32(ct) >> 1)
	eL = 19578008
	eM = bt
bG:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+28)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = eL
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eN)
	m.G0 = aX + 16
	lc = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if !(lc < 1) {
		ld = *(*int32)(unsafe.Add(a, uint32(b)+660))
		Fn12726(m, ld)
		a = m.M
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto B
bH:
	Fn8570(m, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	jF = 0
	rc = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = rc
	jG = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if jG == 2 {
		dM = 20505804
		goto bI
	}
	jH = 20505800
	dJ = b + 752
	jI = 0
	jJ = m.G0
	aj = jJ - 32
	m.G0 = aj
	dK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = jI
	dL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = dK
	jK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = jK
	rd = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = rd
	jL = *(*int32)(unsafe.Add(a, _consts[37]))
	if jL != 2 {
		goto bJ
	}
	Fn4273(m, dL)
	a = m.M
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dK
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if jN == jM {
		goto ac
	}
	Fn8563(m)
	a = m.M
ac:
	m.G0 = aj + 32
	dM = 20505804
bI:
	jO = *(*int32)(unsafe.Add(a, uint32(dM)))
	d = Fn4396(m, jO)
	a = m.M
	if d != 0 {
		goto bK
	}
	jP = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = jQ + 88
	bc = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = jP
	if bc == 0 {
		goto bL
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jS = *(*int32)(unsafe.Add(a, _consts[22]))
	if jS == 2 {
		goto bM
	}
	jT = 0
	jU = m.G0
	aC = jU - 16
	m.G0 = aC
	dO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = jT
	dP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b + 799
	jV = *(*int32)(unsafe.Add(a, _consts[22]))
	if jV != 2 {
		goto bN
	}
	Fn4273(m, dP)
	a = m.M
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dO
	jX = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if jX == jW {
		goto ad
	}
	Fn8563(m)
	a = m.M
ad:
	m.G0 = aC + 16
bM:
	jY = *(*int32)(unsafe.Add(a, _consts[25]))
	if jR == jY {
		goto bH
	}
	bd = b + 760
	dQ = 0
	jZ = m.G0
	dR = 48
	u = jZ - dR
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(dQ)
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(j0)
	Fn11411(m, u+36, u+47)
	a = m.M
	re = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(bd))) = rh
	m.G0 = u + dR
	ri = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rl
bO:
	rm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rp
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	if ai != 0 {
		goto A
	}
	goto i
bP:
	js = m.G0
	T = js - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(T))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 799
	hL = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(hL)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(hL)%64) | base.I64_extend_i32_u(T)
	Fn8594(m, 16780435, T+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aA = b + 616
	a8 = Fn12722(m, 8)
	a = m.M
	if a8 != 0 {
		goto bQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 4294967296
	dr = Fn2152(m, P)
	a = m.M
	if dr != 0 {
		goto bR
	}
	ds = b + 760
	jj = m.G0
	cg = jj - 16
	m.G0 = cg
	a7 = Fn4125(m)
	a = m.M
	if a7 == 0 {
		goto bS
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jl = *(*int32)(unsafe.Add(a, _consts[22]))
	if jl == 2 {
		goto bT
	}
	Fn8564(m, cg+15)
	a = m.M
bT:
	jm = *(*int32)(unsafe.Add(a, _consts[25]))
	if jk == jm {
		goto bU
	}
	Fn8565(m, ds, a7)
	a = m.M
bV:
	m.G0 = cg + 16
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q2
	dt = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = dt
	jn = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jo = Fn8801(m, jn, b+712, b+680, 19618064)
	a = m.M
	if jo != 0 {
		goto bP
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+688))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+684))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+680))
	B = jp
	Z = jq
	ai = jr
	goto ab
bd:
	Fn8570(m, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dr
	dt = dq
	goto bW
bU:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8566(m, ds)
	a = m.M
	goto bV
bQ:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a8))) = 19765396
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+28)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(du)
	goto P
bX:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+724))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+720))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+716))
	B = jC
	Z = jD
	ai = jE
	goto ab
bf:
	t = b + 712
	jt = m.G0
	Y = jt - 48
	m.G0 = Y
	ju = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+87)))
	if jv&16 != 0 {
		goto bY
	}
	dx = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dx {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dx + 1
bZ:
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dy + 1
b0:
	a9 = Fn12722(m, 8)
	a = m.M
	if a9 == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(a9))) = S
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = a9
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = dA
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dz)
	cj = dA
ae:
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	m.G0 = Y + 48
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto af
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto af
	}
	Fn2144(m, S)
	a = m.M
af:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if jw != 1 {
		goto bX
	}
	goto bg
b2:
	Fn8633(m, 1, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = 0
	dB = Fn3114(m, S, Y+44)
	a = m.M
	if dB == 0 {
		Fn8616(m, Y+8)
		a = m.M
		q7 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = q7
		ch = Y + 16
		q8 = *(*int64)(unsafe.Add(a, uint32(ch)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = q8
		q9 = *(*int64)(unsafe.Add(a, uint32(ch)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = q9
		ra = *(*int64)(unsafe.Add(a, uint32(ch)+16))
		*(*int64)(unsafe.Add(a, uint32(t)+32)) = ra
		cj = 1
		goto ae
	}
	ah = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	if ah != 0 {
		goto b3
	}
	ci = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ah
	cj = 0
	goto ae
b3:
	ba = Fn12722(m, ah)
	a = m.M
	if ba == 0 {
		goto b2
	}
	if ah == 0 {
		ci = ba
		goto ag
	}
	base.MemoryCopy(m, ba, dB, ah)
	ci = ba
	goto ag
bi:
	jA = 0
	jB = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(jA < jB) {
		Fn8601(m, aB)
		a = m.M
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto f
	}
	Fn2144(m, aB)
	a = m.M
	goto f
bJ:
	Fn8670(m, jH, aj+8)
	a = m.M
	goto ac
bK:
	j1 = 0
	rq = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = rq
	j2 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if j2 == 2 {
		dW = 20505836
		goto b4
	}
	j3 = 20505832
	dT = b + 752
	j4 = 0
	j5 = m.G0
	ak = j5 - 32
	m.G0 = ak
	dU = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = j4
	dV = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = dV
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = dU
	j6 = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = j6
	rr = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = rr
	j7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if j7 != 2 {
		goto b5
	}
	Fn4273(m, dV)
	a = m.M
	j8 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dU
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if j9 == j8 {
		goto ah
	}
	Fn8563(m)
	a = m.M
ah:
	m.G0 = ak + 32
	dW = 20505836
b4:
	ka = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = Fn2167(m, d, ka)
	a = m.M
	if e != 0 {
		goto b6
	}
	kb = m.G0
	cl = kb - 16
	m.G0 = cl
	bf = Fn4125(m)
	a = m.M
	if bf == 0 {
		hM = 0
		goto b7
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	kd = *(*int32)(unsafe.Add(a, _consts[22]))
	if kd == 2 {
		goto b8
	}
	Fn8564(m, cl+15)
	a = m.M
b8:
	ke = *(*int32)(unsafe.Add(a, _consts[25]))
	if kc == ke {
		goto b9
	}
	Fn8565(m, b+760, bf)
	a = m.M
	hM = 1
b7:
	*(*int64)(unsafe.Add(a, uint32(b+752))) = hM
	m.G0 = cl + 16
	rs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if rs != 1 {
		goto ca
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rw
cb:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rA
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto ai
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto ai
	}
	Fn2144(m, d)
	a = m.M
ai:
	if ai != 0 {
		goto A
	}
	goto i
bL:
	aD = b + 712
	be = Fn12722(m, 8)
	a = m.M
	if be != 0 {
		goto cc
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn11406(m, aC+4)
	a = m.M
	goto ad
cc:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(be))) = 19765396
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+28)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dS)
	goto bO
b5:
	Fn8670(m, j3, ak+8)
	a = m.M
	goto ah
cd:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+604))
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = Fn586(m, ku, kt, v)
	a = m.M
	if -1 < d7 {
		goto ce
	}
	kv = m.G0
	cn = kv - 16
	m.G0 = cn
	bj = Fn4125(m)
	a = m.M
	if bj == 0 {
		hO = 0
		goto cf
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	kx = *(*int32)(unsafe.Add(a, _consts[22]))
	if kx == 2 {
		goto cg
	}
	Fn8564(m, cn+15)
	a = m.M
cg:
	ky = *(*int32)(unsafe.Add(a, _consts[25]))
	if kw == ky {
		goto ch
	}
	Fn8565(m, b+760, bj)
	a = m.M
	hO = 1
cf:
	*(*int64)(unsafe.Add(a, uint32(b+752))) = hO
	m.G0 = cn + 16
	rM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if rM != 1 {
		goto ci
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rQ
cj:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = cK
	hP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+622)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+630)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+638)) = cK
	hR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto B
b6:
	kf = 0
	rB = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = rB
	kg = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if kg == 2 {
		d1 = 20505820
		goto ck
	}
	kh = 20505816
	dY = b + 752
	ki = 0
	kj = m.G0
	al = kj - 32
	m.G0 = al
	dZ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ki
	d0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = dZ
	kk = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = kk
	rC = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = rC
	kl = *(*int32)(unsafe.Add(a, _consts[42]))
	if kl != 2 {
		goto cl
	}
	Fn4273(m, d0)
	a = m.M
	km = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dZ
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if kn == km {
		goto aj
	}
	Fn8563(m)
	a = m.M
aj:
	m.G0 = al + 32
	d1 = 20505820
ck:
	ko = *(*int32)(unsafe.Add(a, uint32(d1)))
	v = Fn2167(m, d, ko)
	a = m.M
	if v != 0 {
		goto cd
	}
	kp = m.G0
	cm = kp - 16
	m.G0 = cm
	bh = Fn4125(m)
	a = m.M
	if bh == 0 {
		hN = 0
		goto cm
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kr = *(*int32)(unsafe.Add(a, _consts[22]))
	if kr == 2 {
		goto cn
	}
	Fn8564(m, cm+15)
	a = m.M
cn:
	ks = *(*int32)(unsafe.Add(a, _consts[25]))
	if kq == ks {
		goto co
	}
	Fn8565(m, b+760, bh)
	a = m.M
	hN = 1
cm:
	*(*int64)(unsafe.Add(a, uint32(b+752))) = hN
	m.G0 = cm + 16
	rD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if rD != 1 {
		goto cp
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rH
cq:
	rI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rL
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto C
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d4
	if d4 != 0 {
		goto C
	}
	Fn2144(m, e)
	a = m.M
	goto C
b9:
	Fn8570(m, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	aE = b + 712
	bg = Fn12722(m, 8)
	a = m.M
	if bg != 0 {
		goto cr
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	goto cb
cr:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bg))) = 19765396
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+28)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dX)
	goto cs
cl:
	Fn8670(m, kh, al+8)
	a = m.M
	goto aj
co:
	Fn8570(m, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	aF = b + 712
	bi = Fn12722(m, 8)
	a = m.M
	if bi != 0 {
		goto ct
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	goto cq
ct:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bi))) = 19765396
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+28)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(d2)
	goto cu
ce:
	if d7 == 1 {
		goto cv
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+608))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+612))
	switch kz + -9 {
	case 0:
		goto cw
	case 1:
		goto cx
	default:
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+608)
	aI = b + 248
	el = 16779892
	cp = b + 752
	kN = m.G0
	aW = kN - 16
	m.G0 = aW
	if cp&1 == 0 {
		goto cy
	}
	bn = Fn12722(m, 8)
	a = m.M
	if bn == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = el
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = int32(uint32(cp) >> 1)
	em = 19578008
	en = bn
cA:
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+28)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = em
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = en
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(eo)
	m.G0 = aW + 16
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto B
ch:
	Fn8570(m, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	aG = b + 680
	bk = Fn12722(m, 8)
	a = m.M
	if bk != 0 {
		goto cB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	goto cj
cB:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bk))) = 19765396
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+28)) = uint8(d8)
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(d8)
	goto cC
al:
	k8 = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(k8)
	r4 = *(*int64)(unsafe.Add(a, uint32(eH)+8))
	eO = 1
	hY = r4
	eP = eI
	eQ = eJ
	goto X
cD:
	eB = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eB)
	Fn10094(m, b+680, Z, B)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if kV == eB {
		goto bD
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hS
	kW = m.G0
	aL = kW - 16
	m.G0 = aL
	kX = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if kX == 3 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 20504288
	Fn10202(m, aL+8)
	a = m.M
cE:
	kY = 0
	kZ = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	eC = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eC)
	if kZ != eC {
		goto am
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = k0
	k2 = Fn4272(m)
	a = m.M
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	eE = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(aL)+15)) = uint8(eD)
	if eD == eE {
		goto cF
	}
	Fn4273(m, k2)
	a = m.M
	k3 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = k1
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if k4 == k3 {
		goto am
	}
	Fn8563(m)
	a = m.M
am:
	m.G0 = aL + 16
	cq = b + 712
	if B != 0 {
		goto cG
	}
	cr = 1
an:
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(cq))) = B
	cs = Fn10095(m, b+712, b+752)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn10093(m, b+8, k5)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG + 1
	if eG <= -1 {
		goto g
	}
	eH = cs
	eI = k6
	eJ = k7
	goto al
cH:
	aJ = b + 752
	bp = *(*int32)(unsafe.Add(a, uint32(b)+604))
	kP = m.G0
	aK = kP - 48
	m.G0 = aK
	ep = Fn862(m, e, bp)
	a = m.M
	if ep == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ep
	eq = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < er {
		goto ao
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = es
	if es != 0 {
		goto ao
	}
	Fn2144(m, bp)
	a = m.M
ao:
	m.G0 = aK + 48
	kT = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if kT != 1 {
		goto cK
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto ap
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto ap
	}
	Fn2144(m, v)
	a = m.M
ap:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto aq
	}
	Fn2144(m, e)
	a = m.M
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto ar
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ey
	if ey != 0 {
		goto ar
	}
	Fn2144(m, d)
	a = m.M
ar:
	ez = 1
	if ai == 0 {
		C = ez
		goto b
	}
	Fn12726(m, Z)
	a = m.M
	C = ez
	goto b
cw:
	rT = *(*int64)(unsafe.Add(a, uint32(bl)))
	rU = int64(*(*uint8)(unsafe.Add(a, uint32(bl+8))))
	if rT^8227353519048653168|(rU^101) == 0 {
		goto cH
	}
	goto ak
cx:
	rR = *(*int64)(unsafe.Add(a, uint32(bl)))
	rS = int64(*(*uint16)(unsafe.Add(a, uint32(bl+8))))
	if rR^7450486698107172210|(rS^30821) != 0 {
		goto ak
	}
	kB = m.G0
	aH = kB - 16
	m.G0 = aH
	kC = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if kC == 3 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 20504288
	Fn10202(m, aH+8)
	a = m.M
cL:
	kD = 0
	kE = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	eg = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eg)
	if kE != eg {
		goto as
	}
	kF = 0
	kG = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = kF
	kH = Fn4272(m)
	a = m.M
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	ei = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(aH)+15)) = uint8(eh)
	if eh == ei {
		goto cM
	}
	Fn4273(m, kH)
	a = m.M
	kI = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = kG
	kJ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if kJ == kI {
		goto as
	}
	Fn8563(m)
	a = m.M
as:
	m.G0 = aH + 16
	bm = Fn10092(m, Z, B)
	a = m.M
	if bm == 0 {
		goto cD
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bm)))
	Fn10093(m, b+16, kK)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek + 1
	if 0 <= ek {
		eH = bm
		eI = kL
		eJ = kM
		goto al
	}
	goto g
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ai
	kA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kA
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	if eb != 0 {
		goto at
	}
	Fn2144(m, v)
	a = m.M
at:
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ed
	if ed != 0 {
		goto au
	}
	Fn2144(m, e)
	a = m.M
au:
	co = 0
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ee {
		C = co
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	if ef != 0 {
		C = co
		goto b
	}
	Fn2144(m, d)
	a = m.M
	C = co
	goto b
cM:
	Fn10203(m, aH+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8591(m, aW+4, el, cp)
	a = m.M
	bo = Fn12722(m, 12)
	a = m.M
	if bo == 0 {
		goto cN
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = kO
	rV = *(*int64)(unsafe.Add(a, uint32(aW)+4))
	*(*int64)(unsafe.Add(a, uint32(bo))) = rV
	em = 19578024
	en = bo
	goto cA
cI:
	bq = Fn4125(m)
	a = m.M
	if bq == 0 {
		goto cO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	kR = *(*int32)(unsafe.Add(a, _consts[22]))
	if kR == 2 {
		goto cP
	}
	Fn8564(m, aK+47)
	a = m.M
cP:
	kS = *(*int32)(unsafe.Add(a, _consts[25]))
	if kQ == kS {
		goto cQ
	}
	Fn8565(m, aK+8, bq)
	a = m.M
cR:
	br = aK + 8
	rW = *(*int64)(unsafe.Add(a, uint32(br)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+32)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(br)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = rZ
	eq = 1
	goto cJ
cQ:
	Fn8570(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn8566(m, aK+8)
	a = m.M
	goto cR
cK:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+756))
	eA = 0
	eO = eA
	hY = 0
	eP = kU
	eQ = eA
	goto X
cF:
	Fn10203(m, aL+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	bs = Fn12722(m, B)
	a = m.M
	if bs == 0 {
		goto cS
	}
	if B == 0 {
		cr = bs
		goto an
	}
	base.MemoryCopy(m, bs, Z, B)
	cr = bs
	goto an
cT:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8591(m, aX+4, eK, ct)
	a = m.M
	bu = Fn12722(m, 12)
	a = m.M
	if bu == 0 {
		goto cT
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = lb
	r6 = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	*(*int64)(unsafe.Add(a, uint32(bu))) = r6
	eL = 19578024
	eM = bu
	goto bG
aY:
	Fn8670(m, lk, am+8)
	a = m.M
	goto M
a0:
	Fn8670(m, lt, an+8)
	a = m.M
	goto N
cU:
	Fn8570(m, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	lJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	fq = lJ
	fr = 0
	goto a4
a2:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto h
a1:
	bw = Fn4125(m)
	a = m.M
	if bw == 0 {
		goto cV
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	lH = *(*int32)(unsafe.Add(a, _consts[22]))
	if lH == 2 {
		goto cW
	}
	Fn8564(m, f+95)
	a = m.M
cW:
	lI = *(*int32)(unsafe.Add(a, _consts[25]))
	if lG == lI {
		goto cU
	}
	Fn8565(m, f+56, bw)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	bx = f + 56
	si = *(*int64)(unsafe.Add(a, uint32(bx)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = sl
	goto h
cV:
	Fn8566(m, f+56)
	a = m.M
	goto cX
av:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+716))
	l5 = 0
	sy = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sy
	l6 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if l6 == 2 {
		fH = 20505492
		goto cY
	}
	l7 = 20505488
	fE = b + 752
	l8 = 0
	l9 = m.G0
	ao = l9 - 32
	m.G0 = ao
	fF = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = l8
	fG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = fG
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = fF
	ma = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = ma
	sz = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = sz
	mb = *(*int32)(unsafe.Add(a, _consts[46]))
	if mb != 2 {
		goto cZ
	}
	Fn4273(m, fG)
	a = m.M
	mc = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fF
	md = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if md == mc {
		goto aw
	}
	Fn8563(m)
	a = m.M
aw:
	m.G0 = ao + 32
	fH = 20505492
cY:
	me = 0
	sA = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sA
	mf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if mf == 2 {
		fL = 20505508
		goto c0
	}
	mg = 20505504
	fI = b + 752
	mh = 0
	mi = m.G0
	ap = mi - 32
	m.G0 = ap
	fJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = mh
	fK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = fK
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = fJ
	mj = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = mj
	sB = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = sB
	mk = *(*int32)(unsafe.Add(a, _consts[48]))
	if mk != 2 {
		goto c1
	}
	Fn4273(m, fK)
	a = m.M
	ml = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fJ
	mm = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if mm == ml {
		goto ax
	}
	Fn8563(m)
	a = m.M
ax:
	m.G0 = ap + 32
	fL = 20505508
c0:
	mn = *(*int32)(unsafe.Add(a, uint32(fL)))
	y = b + 752
	mo = *(*int32)(unsafe.Add(a, uint32(fH)))
	fM = 0
	mp = m.G0
	h = mp - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fM
	fN = Fn1799(m, A, mo, h+8)
	a = m.M
	if fN < fM {
		goto c2
	}
	if fN == 0 {
		goto c3
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn8860(m, h+8, bB)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mq == 0 {
		goto c4
	}
	sC = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = sE
	mr = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fO = ms
	fP = 1
c5:
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fO
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto j
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fR
	if fR != 0 {
		goto j
	}
	Fn2144(m, bB)
	a = m.M
j:
	m.G0 = h + 96
	mx = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if mx != 1 {
		goto c6
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+772))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+780))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = sL
	my = *(*int32)(unsafe.Add(a, uint32(b)+788))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(b)+760))
	fY = mz
c7:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+732))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+740))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sU
	mN = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	hz = fY
	goto a7
ay:
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	goto av
a5:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if lN == 1 {
		lO = *(*int32)(unsafe.Add(a, uint32(b)+760))
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 1
		fB = b + 720
		fC = lO
		goto ay
	}
	if l2 == 0 {
		fB = b + 712 | 4
		fC = 0
		goto ay
	}
	x = b + 712
	lP = *(*int32)(unsafe.Add(a, uint32(l2)))
	fu = 0
	lQ = m.G0
	g = lQ - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fu
	fv = Fn1799(m, lP, lA, g+8)
	a = m.M
	if fv < fu {
		goto c8
	}
	if fv == 0 {
		goto c9
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn8860(m, g+8, by)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lR == 0 {
		goto da
	}
	sp = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = sr
	lS = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fw = lT
	fx = 1
db:
	*(*int32)(unsafe.Add(a, uint32(x))) = fx
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fw
	fy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fy {
		goto k
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fz
	if fz != 0 {
		goto k
	}
	Fn2144(m, by)
	a = m.M
k:
	m.G0 = g + 96
	lY = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if lY != 1 {
		goto av
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+720))
	fA = lZ
	goto a6
dc:
	Fn8570(m, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	lX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	fw = lX
	fx = 0
	goto db
c9:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto k
c8:
	bz = Fn4125(m)
	a = m.M
	if bz == 0 {
		goto dd
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	lV = *(*int32)(unsafe.Add(a, _consts[22]))
	if lV == 2 {
		goto de
	}
	Fn8564(m, g+95)
	a = m.M
de:
	lW = *(*int32)(unsafe.Add(a, _consts[25]))
	if lU == lW {
		goto dc
	}
	Fn8565(m, g+56, bz)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	bA = g + 56
	ss = *(*int64)(unsafe.Add(a, uint32(bA)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = st
	su = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = sv
	goto k
dd:
	Fn8566(m, g+56)
	a = m.M
	goto df
cZ:
	Fn8670(m, l7, ao+8)
	a = m.M
	goto aw
c1:
	Fn8670(m, mg, ap+8)
	a = m.M
	goto ax
dg:
	Fn8570(m, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	mw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	fO = mw
	fP = 0
	goto c5
c3:
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto j
c2:
	bC = Fn4125(m)
	a = m.M
	if bC == 0 {
		goto dh
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	mu = *(*int32)(unsafe.Add(a, _consts[22]))
	if mu == 2 {
		goto di
	}
	Fn8564(m, h+95)
	a = m.M
di:
	mv = *(*int32)(unsafe.Add(a, _consts[25]))
	if mt == mv {
		goto dg
	}
	Fn8565(m, h+56, bC)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	bD = h + 56
	sF = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = sI
	goto j
dh:
	Fn8566(m, h+56)
	a = m.M
	goto dj
az:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+720))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+716))
	mP = 0
	sV = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sV
	mQ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if mQ == 2 {
		f5 = 20505524
		goto dk
	}
	mR = 20505520
	f2 = b + 752
	mS = 0
	mT = m.G0
	aq = mT - 32
	m.G0 = aq
	f3 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = mS
	f4 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = f3
	mU = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = mU
	sW = *(*int64)(unsafe.Add(a, uint32(f2)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = sW
	mV = *(*int32)(unsafe.Add(a, _consts[50]))
	if mV != 2 {
		goto dl
	}
	Fn4273(m, f4)
	a = m.M
	mW = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = f3
	mX = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if mX == mW {
		goto aA
	}
	Fn8563(m)
	a = m.M
aA:
	m.G0 = aq + 32
	f5 = 20505524
dk:
	mY = 0
	sX = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = sX
	mZ = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if mZ == 2 {
		f9 = 20505540
		goto dm
	}
	m0 = 20505536
	f6 = b + 752
	m1 = 0
	m2 = m.G0
	ar = m2 - 32
	m.G0 = ar
	f7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = m1
	f8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = f8
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = f7
	m3 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = m3
	sY = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = sY
	m4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if m4 != 2 {
		goto dn
	}
	Fn4273(m, f8)
	a = m.M
	m5 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = f7
	m6 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if m6 == m5 {
		goto aB
	}
	Fn8563(m)
	a = m.M
aB:
	m.G0 = ar + 32
	f9 = 20505540
dm:
	m7 = *(*int32)(unsafe.Add(a, uint32(f9)))
	D = b + 752
	m8 = *(*int32)(unsafe.Add(a, uint32(f5)))
	ga = 0
	m9 = m.G0
	j = m9 - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = ga
	gb = Fn1799(m, A, m8, j+44)
	a = m.M
	if gb < ga {
		goto do
	}
	if gb == 0 {
		goto dp
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, bH)
	a = m.M
	na = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if na == 0 {
		goto dq
	}
	sZ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = s2
	gc = 1
dr:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(gc)
	gd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gd {
		goto l
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ge
	if ge != 0 {
		goto l
	}
	Fn2144(m, bH)
	a = m.M
l:
	m.G0 = j + 96
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if nh != 1 {
		goto ds
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ta
dt:
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u1
	qo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	L = qr
	N = qq
	O = qp
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	goto az
c6:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if mA == 1 {
		mB = *(*int32)(unsafe.Add(a, uint32(b)+760))
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 1
		fZ = b + 720
		f0 = mB
		goto aC
	}
	if l2 == 0 {
		fZ = b + 712 | 4
		f0 = 0
		goto aC
	}
	z = b + 712
	mC = *(*int32)(unsafe.Add(a, uint32(l2)))
	fS = 0
	mD = m.G0
	i = mD - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = fS
	fT = Fn1799(m, mC, mn, i+8)
	a = m.M
	if fT < fS {
		goto du
	}
	if fT == 0 {
		goto dv
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn8860(m, i+8, bE)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mE == 0 {
		goto dw
	}
	sM = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = sO
	mF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fU = mG
	fV = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(z))) = fV
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fU
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto m
	}
	Fn2144(m, bE)
	a = m.M
m:
	m.G0 = i + 96
	mL = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if mL != 1 {
		goto az
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+720))
	fY = mM
	goto c7
dy:
	Fn8570(m, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	mK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	fU = mK
	fV = 0
	goto dx
dv:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto m
du:
	bF = Fn4125(m)
	a = m.M
	if bF == 0 {
		goto dz
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mI = *(*int32)(unsafe.Add(a, _consts[22]))
	if mI == 2 {
		goto dA
	}
	Fn8564(m, i+95)
	a = m.M
dA:
	mJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if mH == mJ {
		goto dy
	}
	Fn8565(m, i+56, bF)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	bG = i + 56
	sP = *(*int64)(unsafe.Add(a, uint32(bG)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = sS
	goto m
dz:
	Fn8566(m, i+56)
	a = m.M
	goto dB
dl:
	Fn8670(m, mR, aq+8)
	a = m.M
	goto aA
dn:
	Fn8670(m, m0, ar+8)
	a = m.M
	goto aB
dC:
	Fn8570(m, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(ng)
	gc = 0
	goto dr
dp:
	nf = 512
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(nf)
	goto l
do:
	bI = Fn4125(m)
	a = m.M
	if bI == 0 {
		goto dD
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	nc = *(*int32)(unsafe.Add(a, _consts[22]))
	if nc == 2 {
		goto dE
	}
	Fn8564(m, j+95)
	a = m.M
dE:
	nd = *(*int32)(unsafe.Add(a, _consts[25]))
	if nb == nd {
		goto dC
	}
	Fn8565(m, j+56, bI)
	a = m.M
dF:
	ne = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ne)
	bJ = j + 56
	s3 = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = s6
	goto l
dD:
	Fn8566(m, j+56)
	a = m.M
	goto dF
ds:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		goto dG
	}
	if cx&255 == 2 {
		goto dH
	}
dG:
	ni = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(ni)
	*(*uint8)(unsafe.Add(a, uint32(b)+281)) = uint8(cx)
	cy = cx
dI:
	nu = 0
	tj = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = tj
	nv = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if nv == 2 {
		gn = 20505556
		goto dJ
	}
	nw = 20505552
	gk = b + 752
	nx = 0
	ny = m.G0
	as = ny - 32
	m.G0 = as
	gl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = nx
	gm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = gm
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = gl
	nz = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = nz
	tk = *(*int64)(unsafe.Add(a, uint32(gk)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = tk
	nA = *(*int32)(unsafe.Add(a, _consts[54]))
	if nA != 2 {
		goto dK
	}
	Fn4273(m, gm)
	a = m.M
	nB = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gl
	nC = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if nC == nB {
		goto aD
	}
	Fn8563(m)
	a = m.M
aD:
	m.G0 = as + 32
	gn = 20505556
dJ:
	nD = 0
	tl = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = tl
	nE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if nE == 2 {
		gs = 20505572
		goto dL
	}
	nF = 20505568
	gp = b + 752
	nG = 0
	nH = m.G0
	at = nH - 32
	m.G0 = at
	gq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = nG
	gr = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = gq
	nI = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = nI
	tm = *(*int64)(unsafe.Add(a, uint32(gp)))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = tm
	nJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if nJ != 2 {
		goto dM
	}
	Fn4273(m, gr)
	a = m.M
	nK = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gq
	nL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if nL == nK {
		goto aE
	}
	Fn8563(m)
	a = m.M
aE:
	m.G0 = at + 32
	gs = 20505572
dL:
	nM = *(*int32)(unsafe.Add(a, uint32(gs)))
	F = b + 752
	nN = *(*int32)(unsafe.Add(a, uint32(gn)))
	gt = 0
	nO = m.G0
	l = nO - 96
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = gt
	gu = Fn1799(m, A, nN, l+44)
	a = m.M
	if gu < gt {
		goto dN
	}
	if gu == 0 {
		goto dO
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Fn8690(m, l, bN)
	a = m.M
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if nP == 0 {
		goto dP
	}
	tn = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = tq
	gv = 1
dQ:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gw {
		goto n
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gx
	if gx != 0 {
		goto n
	}
	Fn2144(m, bN)
	a = m.M
n:
	m.G0 = l + 96
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if nW != 1 {
		goto dR
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ty
dS:
	uY = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uZ
	qk = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(b)+336))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qn = *(*int32)(unsafe.Add(a, uint32(b)+328))
	L = qn
	N = qm
	O = ql
	goto e
dH:
	E = b + 280
	nj = *(*int32)(unsafe.Add(a, uint32(l2)))
	gf = 0
	nk = m.G0
	k = nk - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = gf
	gg = Fn1799(m, nj, m7, k+44)
	a = m.M
	if gg < gf {
		goto dT
	}
	if gg == 0 {
		goto dU
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, bK)
	a = m.M
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if nl == 0 {
		goto dV
	}
	tb = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = td
	te = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = te
	gh = 1
dW:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(gh)
	gi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gi {
		goto o
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gj
	if gj != 0 {
		goto o
	}
	Fn2144(m, bK)
	a = m.M
o:
	m.G0 = k + 96
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if ns != 0 {
		goto dt
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	cy = nt
	goto dI
dX:
	Fn8570(m, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(nr)
	gh = 0
	goto dW
dU:
	nq = 512
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(nq)
	goto o
dT:
	bL = Fn4125(m)
	a = m.M
	if bL == 0 {
		goto dY
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	nn = *(*int32)(unsafe.Add(a, _consts[22]))
	if nn == 2 {
		goto dZ
	}
	Fn8564(m, k+95)
	a = m.M
dZ:
	no = *(*int32)(unsafe.Add(a, _consts[25]))
	if nm == no {
		goto dX
	}
	Fn8565(m, k+56, bL)
	a = m.M
d0:
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(np)
	bM = k + 56
	tf = *(*int64)(unsafe.Add(a, uint32(bM)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ti
	goto o
dY:
	Fn8566(m, k+56)
	a = m.M
	goto d0
dK:
	Fn8670(m, nw, as+8)
	a = m.M
	goto aD
dM:
	Fn8670(m, nF, at+8)
	a = m.M
	goto aE
d1:
	Fn8570(m, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(nV)
	gv = 0
	goto dQ
dO:
	nU = 512
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(nU)
	goto n
dN:
	bO = Fn4125(m)
	a = m.M
	if bO == 0 {
		goto d2
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	nR = *(*int32)(unsafe.Add(a, _consts[22]))
	if nR == 2 {
		goto d3
	}
	Fn8564(m, l+95)
	a = m.M
d3:
	nS = *(*int32)(unsafe.Add(a, _consts[25]))
	if nQ == nS {
		goto d1
	}
	Fn8565(m, l+56, bO)
	a = m.M
d4:
	nT = 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(nT)
	bP = l + 56
	tr = *(*int64)(unsafe.Add(a, uint32(bP)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = tu
	goto n
d2:
	Fn8566(m, l+56)
	a = m.M
	goto d4
dR:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		goto d5
	}
	if cz&255 == 2 {
		goto d6
	}
d5:
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(cz)
	cA = cz
d7:
	n8 = 0
	tH = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = tH
	n9 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if n9 == 2 {
		gG = 20505588
		goto d8
	}
	oa = 20505584
	gD = b + 752
	ob = 0
	oc = m.G0
	au = oc - 32
	m.G0 = au
	gE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ob
	gF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = gF
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = gE
	od = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = od
	tI = *(*int64)(unsafe.Add(a, uint32(gD)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = tI
	oe = *(*int32)(unsafe.Add(a, _consts[58]))
	if oe != 2 {
		goto d9
	}
	Fn4273(m, gF)
	a = m.M
	of = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gE
	og = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if og == of {
		goto aF
	}
	Fn8563(m)
	a = m.M
aF:
	m.G0 = au + 32
	gG = 20505588
d8:
	oh = 0
	tJ = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = tJ
	oi = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if oi == 2 {
		gK = 20505604
		goto ea
	}
	oj = 20505600
	gH = b + 752
	ok = 0
	ol = m.G0
	av = ol - 32
	m.G0 = av
	gI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ok
	gJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = gJ
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = gI
	om = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = om
	tK = *(*int64)(unsafe.Add(a, uint32(gH)))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = tK
	on = *(*int32)(unsafe.Add(a, _consts[60]))
	if on != 2 {
		goto eb
	}
	Fn4273(m, gJ)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gI
	op = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if op == oo {
		goto aG
	}
	Fn8563(m)
	a = m.M
aG:
	m.G0 = av + 32
	gK = 20505604
ea:
	oq = *(*int32)(unsafe.Add(a, uint32(gK)))
	H = b + 752
	or = *(*int32)(unsafe.Add(a, uint32(gG)))
	gL = 0
	os = m.G0
	o = os - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gL
	gM = Fn1799(m, A, or, o+44)
	a = m.M
	if gM < gL {
		goto ec
	}
	if gM == 0 {
		goto ed
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+44))
	Fn8690(m, o, bT)
	a = m.M
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ot == 0 {
		goto ee
	}
	tL = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = tO
	gN = 1
ef:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(gN)
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gO {
		goto p
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gP
	if gP != 0 {
		goto p
	}
	Fn2144(m, bT)
	a = m.M
p:
	m.G0 = o + 96
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if oA != 1 {
		goto eg
	}
	tT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tW
eh:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = uX
	qg = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(b)+376))
	qi = *(*int32)(unsafe.Add(a, uint32(b)+372))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+368))
	L = qj
	N = qi
	O = qh
	goto e
d6:
	G = b + 320
	nX = *(*int32)(unsafe.Add(a, uint32(l2)))
	gy = 0
	nY = m.G0
	n = nY - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = gy
	gz = Fn1799(m, nX, nM, n+44)
	a = m.M
	if gz < gy {
		goto ei
	}
	if gz == 0 {
		goto ej
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	Fn8690(m, n, bQ)
	a = m.M
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if nZ == 0 {
		goto ek
	}
	tz = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = tC
	gA = 1
el:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gC
	if gC != 0 {
		goto q
	}
	Fn2144(m, bQ)
	a = m.M
q:
	m.G0 = n + 96
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if n6 != 0 {
		goto dS
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	cA = n7
	goto d7
em:
	Fn8570(m, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(n5)
	gA = 0
	goto el
ej:
	n4 = 512
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(n4)
	goto q
ei:
	bR = Fn4125(m)
	a = m.M
	if bR == 0 {
		goto en
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	n1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if n1 == 2 {
		goto eo
	}
	Fn8564(m, n+95)
	a = m.M
eo:
	n2 = *(*int32)(unsafe.Add(a, _consts[25]))
	if n0 == n2 {
		goto em
	}
	Fn8565(m, n+56, bR)
	a = m.M
ep:
	n3 = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(n3)
	bS = n + 56
	tD = *(*int64)(unsafe.Add(a, uint32(bS)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = tG
	goto q
en:
	Fn8566(m, n+56)
	a = m.M
	goto ep
d9:
	Fn8670(m, oa, au+8)
	a = m.M
	goto aF
eb:
	Fn8670(m, oj, av+8)
	a = m.M
	goto aG
eq:
	Fn8570(m, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(oz)
	gN = 0
	goto ef
ed:
	oy = 512
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(oy)
	goto p
ec:
	bU = Fn4125(m)
	a = m.M
	if bU == 0 {
		goto er
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ov = *(*int32)(unsafe.Add(a, _consts[22]))
	if ov == 2 {
		goto es
	}
	Fn8564(m, o+95)
	a = m.M
es:
	ow = *(*int32)(unsafe.Add(a, _consts[25]))
	if ou == ow {
		goto eq
	}
	Fn8565(m, o+56, bU)
	a = m.M
et:
	ox = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ox)
	bV = o + 56
	tP = *(*int64)(unsafe.Add(a, uint32(bV)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = tS
	goto p
er:
	Fn8566(m, o+56)
	a = m.M
	goto et
eg:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		bZ = cB
		goto aH
	}
	if cB&255 != 2 {
		bZ = cB
		goto aH
	}
	I = b + 360
	oB = *(*int32)(unsafe.Add(a, uint32(l2)))
	gQ = 0
	oC = m.G0
	p = oC - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = gQ
	gR = Fn1799(m, oB, oq, p+44)
	a = m.M
	if gR < gQ {
		goto eu
	}
	if gR == 0 {
		goto ev
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)+44))
	Fn8690(m, p, bW)
	a = m.M
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if oD == 0 {
		goto ew
	}
	tX = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = t0
	gS = 1
ex:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gT {
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gU
	if gU != 0 {
		goto r
	}
	Fn2144(m, bW)
	a = m.M
r:
	m.G0 = p + 96
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if oK != 0 {
		goto eh
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	bZ = oL
aH:
	U = b + 400
	oM = 20505608
	oN = m.G0
	aN = oN - 16
	m.G0 = aN
	t5 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(aN)+4)) = t5
	oO = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aN + 15
	if oO != 2 {
		goto ey
	}
	gV = 20505620
ez:
	m.G0 = aN + 16
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	oQ = m.G0
	V = oQ - 48
	m.G0 = V
	Fn9349(m, V+8, A, gW)
	a = m.M
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if oR != 1 {
		goto eA
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(V)+40))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = t9
	oS = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(oS)
D:
	m.G0 = V + 48
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if oW != 1 {
		goto eB
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ub
	oX = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(b)+416))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	L = o0
	N = oZ
	O = oY
	goto e
eC:
	Fn8570(m, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(oJ)
	gS = 0
	goto ex
ev:
	oI = 512
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(oI)
	goto r
eu:
	bX = Fn4125(m)
	a = m.M
	if bX == 0 {
		goto eD
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	oF = *(*int32)(unsafe.Add(a, _consts[22]))
	if oF == 2 {
		goto eE
	}
	Fn8564(m, p+95)
	a = m.M
eE:
	oG = *(*int32)(unsafe.Add(a, _consts[25]))
	if oE == oG {
		goto eC
	}
	Fn8565(m, p+56, bX)
	a = m.M
eF:
	oH = 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(oH)
	bY = p + 56
	t1 = *(*int64)(unsafe.Add(a, uint32(bY)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = t4
	goto r
eD:
	Fn8566(m, p+56)
	a = m.M
	goto eF
ey:
	oP = Fn8648(m, 20505616, aN)
	a = m.M
	gV = oP
	goto ez
eA:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if gX != 2 {
		oT = 0
		*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(oT)
		*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(gX)
		goto D
	}
	if l2 != 0 {
		oU = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn9349(m, U, oU, gW)
		a = m.M
		goto D
	}
	oV = 512
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(oV)
	goto D
eB:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	W = b + 440
	o1 = 20505640
	o2 = m.G0
	aO = o2 - 16
	m.G0 = aO
	uc = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = uc
	o3 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aO + 15
	if o3 != 2 {
		goto eG
	}
	gZ = 20505652
eH:
	m.G0 = aO + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	o5 = m.G0
	X = o5 - 48
	m.G0 = X
	Fn9349(m, X+8, A, g0)
	a = m.M
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if o6 != 1 {
		goto eI
	}
	ud = *(*int64)(unsafe.Add(a, uint32(X)+40))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(X)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ug
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(o7)
E:
	m.G0 = X + 48
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if pb != 1 {
		goto eJ
	}
	uh = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ui
	pc = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(b)+456))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+452))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+448))
	L = pf
	N = pe
	O = pd
	goto e
eG:
	o4 = Fn8648(m, 20505648, aO)
	a = m.M
	gZ = o4
	goto eH
eI:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+9)))
	if g1 != 2 {
		o8 = 0
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(o8)
		*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(g1)
		goto E
	}
	if l2 != 0 {
		o9 = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn9349(m, W, o9, g0)
		a = m.M
		goto E
	}
	pa = 512
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(pa)
	goto E
eJ:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	aP = b + 480
	pg = 0
	ph = m.G0
	c = ph - 96
	m.G0 = c
	uj = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = uj
	pi = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if pi == 2 {
		g3 = 20506260
		goto eK
	}
	pj = Fn8648(m, 20506256, c+48)
	a = m.M
	g3 = pj
eK:
	pk = *(*int32)(unsafe.Add(a, uint32(l1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	Fn9349(m, c+48, pk, g4)
	a = m.M
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if pl != 1 {
		goto eL
	}
	uk = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = um
	un = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = un
eM:
	uo = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(aP)+32)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ur
	g8 = 1
eN:
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(g8)
	m.G0 = c + 96
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
	if pp != 1 {
		goto eO
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ut
	pq = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+492))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+488))
	L = pt
	N = ps
	O = pr
	goto e
eL:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if g5 != 2 {
		b0 = g5
		goto aI
	}
	if l2 == 0 {
		b0 = 2
		goto aI
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, pm, g4)
	a = m.M
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if pn != 0 {
		goto eM
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	b0 = po
aI:
	g6 = 0
	if b0&255 == 2 {
		goto eP
	}
	g7 = b0
eQ:
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(g7)
	g8 = g6
	goto eN
eP:
	g7 = g6
	goto eQ
eO:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hZ
	if g2&255 == 2 {
		goto eR
	}
	cC = g2
eS:
	*(*uint8)(unsafe.Add(a, uint32(b)+137)) = uint8(cC)
	if gY == 2 {
		goto eT
	}
	cD = gY
eU:
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(cD)
	if bZ&255 == 2 {
		goto eV
	}
	cE = bZ
eW:
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(cE)
	if cA&255 == 2 {
		goto eX
	}
	cF = cA
eY:
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(cF)
	if cy&255 == 2 {
		goto eZ
	}
	cG = cy
e0:
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f1
	if f1 != 0 {
		goto d
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if pu != -1 {
		goto d
	}
	if fD != 0 {
		goto d
	}
	if cG&1 != 0 {
		goto d
	}
	if cF&1 != 0 {
		goto d
	}
	if cE&1 != 0 {
		goto d
	}
	if cC&1 != 0 {
		goto d
	}
	if cD&1 != 0 {
		goto e1
	}
	pv = 0
	uu = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = uu
	pw = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if pw == 2 {
		he = 20506260
		goto e2
	}
	px = 20506256
	hb = b + 752
	py = 0
	pz = m.G0
	aw = pz - 32
	m.G0 = aw
	hc = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = py
	hd = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = hd
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = hc
	pA = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = pA
	uv = *(*int64)(unsafe.Add(a, uint32(hb)))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = uv
	pB = *(*int32)(unsafe.Add(a, _consts[66]))
	if pB != 2 {
		goto e3
	}
	Fn4273(m, hd)
	a = m.M
	pC = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = hc
	pD = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if pD == pC {
		goto aJ
	}
	Fn8563(m)
	a = m.M
aJ:
	m.G0 = aw + 32
	he = 20506260
e2:
	J = b + 752
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = 0
	pE = m.G0
	q = pE - 96
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = hg
	hh = Fn1799(m, A, hf, q+44)
	a = m.M
	if hh < hg {
		goto e4
	}
	if hh == 0 {
		goto e5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	Fn8690(m, q, b1)
	a = m.M
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if pF == 0 {
		goto e6
	}
	uw = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = uz
	hi = 1
e7:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hj {
		goto s
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hk
	if hk != 0 {
		goto s
	}
	Fn2144(m, b1)
	a = m.M
s:
	m.G0 = q + 96
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if pM != 1 {
		goto e8
	}
	uE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = uH
e9:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+590)) = cL
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+486)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+494)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h4
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h2
	hw = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hw
	qb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch qb + hw {
	case 0:
		goto a
	case 1:
		goto fa
	default:
	}
	qc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12726(m, qc)
	a = m.M
fa:
	qd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if qd == 0 {
		goto fb
	}
	Fn9786(m, b+116)
	a = m.M
	goto a
eR:
	cC = 0
	goto eS
eT:
	cD = 0
	goto eU
eV:
	cE = 0
	goto eW
eX:
	cF = 0
	goto eY
eZ:
	cG = 0
	goto e0
aK:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p8 == 0 {
		goto fc
	}
	Fn9786(m, b+116)
	a = m.M
	goto a
fd:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12726(m, p7)
	a = m.M
	goto aK
fe:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch p6 + 1 {
	case 0:
		goto a
	case 1:
		goto aK
	default:
		goto fd
	}
fg:
	p3 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if p3 == 3 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 20504352
	Fn9434(m, 20504356, b+752)
	a = m.M
fh:
	p4 = 0
	hs = *(*int32)(unsafe.Add(a, _consts[68]))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht + 1
	if ht < p4 {
		goto g
	}
	p5 = *(*int32)(unsafe.Add(a, _consts[68]))
	cJ = p5
	goto F
e1:
	aQ = Fn12723(m, 112)
	a = m.M
	if aQ == 0 {
		goto fe
	}
	p2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+13)) = uint8(p2)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+12)) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 4294967297
	cJ = aQ
	goto F
e8:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		cI = cH
		goto aL
	}
	if cH&255 != 2 {
		cI = cH
		goto aL
	}
	K = b + 712
	pO = *(*int32)(unsafe.Add(a, uint32(l2)))
	hl = 0
	pP = m.G0
	r = pP - 96
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = hl
	hm = Fn1799(m, pO, hf, r+44)
	a = m.M
	if hm < hl {
		goto fi
	}
	if hm == 0 {
		goto fj
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	Fn8690(m, r, b4)
	a = m.M
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if pQ == 0 {
		goto fk
	}
	uO = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = uR
	hn = 1
fl:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(hn)
	ho = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ho {
		goto t
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hp
	if hp != 0 {
		goto t
	}
	Fn2144(m, b4)
	a = m.M
t:
	m.G0 = r + 96
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+712)))
	if pX != 0 {
		goto e9
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+713)))
	cI = pY
aL:
	if cI&1 != 0 {
		goto fg
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if pZ == 3 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 20504344
	Fn9434(m, 20504348, b+752)
	a = m.M
fm:
	p0 = 0
	hq = *(*int32)(unsafe.Add(a, _consts[70]))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr + 1
	if hr < p0 {
		goto g
	}
	p1 = *(*int32)(unsafe.Add(a, _consts[70]))
	cJ = p1
	goto F
d:
	R = Fn12723(m, 112)
	a = m.M
	if R == 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 13
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	uI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(R)+20)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(R)+28)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(R)+36)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(R)+52)) = uN
	pN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = pN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e3:
	Fn8670(m, px, aw+8)
	a = m.M
	goto aJ
fn:
	Fn8570(m, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(pL)
	hi = 0
	goto e7
e5:
	pK = 512
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(pK)
	goto s
e4:
	b2 = Fn4125(m)
	a = m.M
	if b2 == 0 {
		goto fo
	}
	pG = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pH = *(*int32)(unsafe.Add(a, _consts[22]))
	if pH == 2 {
		goto fp
	}
	Fn8564(m, q+95)
	a = m.M
fp:
	pI = *(*int32)(unsafe.Add(a, _consts[25]))
	if pG == pI {
		goto fn
	}
	Fn8565(m, q+56, b2)
	a = m.M
fq:
	pJ = 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(pJ)
	b3 = q + 56
	uA = *(*int64)(unsafe.Add(a, uint32(b3)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = uD
	goto s
fo:
	Fn8566(m, q+56)
	a = m.M
	goto fq
fr:
	Fn8570(m, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(pW)
	hn = 0
	goto fl
fj:
	pV = 512
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(pV)
	goto t
fi:
	b5 = Fn4125(m)
	a = m.M
	if b5 == 0 {
		goto fs
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	pS = *(*int32)(unsafe.Add(a, _consts[22]))
	if pS == 2 {
		goto ft
	}
	Fn8564(m, r+95)
	a = m.M
ft:
	pT = *(*int32)(unsafe.Add(a, _consts[25]))
	if pR == pT {
		goto fr
	}
	Fn8565(m, r+56, b5)
	a = m.M
fu:
	pU = 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(pU)
	b6 = r + 56
	uS = *(*int64)(unsafe.Add(a, uint32(b6)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = uV
	goto t
fs:
	Fn8566(m, r+56)
	a = m.M
	goto fu
fc:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	p9 = 0
	qa = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(p9 < qa) {
		Fn8601(m, b7)
		a = m.M
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hu {
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hv
	if hv != 0 {
		goto a
	}
	Fn2144(m, b7)
	a = m.M
	goto a
fb:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qe = 0
	qf = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(qe < qf) {
		Fn8601(m, b8)
		a = m.M
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hx {
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hy
	if hy != 0 {
		goto a
	}
	Fn2144(m, b8)
	a = m.M
	goto a
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qw = 0
	qx = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(qw < qx) {
		Fn8601(m, b9)
		a = m.M
		aa = L
		ab = N
		ac = O
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hB {
		aa = L
		ab = N
		ac = O
		goto c
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hC
	if hC != 0 {
		aa = L
		ab = N
		ac = O
		goto c
	}
	Fn2144(m, b9)
	a = m.M
	aa = L
	ab = N
	ac = O
	goto c
}
func Fn11351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, pn, dV, bl, bm, aE, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, po, d int32
	var fl, f, c, n, h, e, b, o, D, k, fm, V, H, W, X, Y int32
	var Z, aa, I, ab, p, q, r, ac, L, ad, J, ae, af, ag, ah, ai int32
	var K, aj, s, t, u, ak, al, N, E, F, G, fn, hA, b1, am, an int32
	var ao, av, cw, S, aw, fo, pp, pq, pr, hB, fp, hC, hD, j9, hE, fq int32
	var fr, c2, fs, eD, c3, ps, eE, ft, c4, eF, eG, cx, pt, fu, fv, c5 int32
	var fw, eH, c6, pu, pv, pw, px, hF, hG, hH, py, pz, pA, hI, hJ, pB int32
	var eI, dW, ka, kb, hK, kc, kd, pC, hL, hM, pD, c7, ke, hN, aF, pE int32
	var O, kf, fx, fy, pF, dX, pG, kg, hO, kh, ki, dY, dZ, d0, kj, kk int32
	var kl, pH, pI, pJ, km, pK, pL, cy, kn, hP, hQ, hR, fz, hS, hT, pM int32
	var hU, eJ, ko, hV, kp, pN, d1, hW, kq, cz, kr, pO, fA, hX, pP, fB int32
	var fC, ks, pQ, hY, pR, kt, ku, pS, pT, hZ, kv, kw, kx, pU, pV, pW int32
	var pX, h0, eK, ky, kz, fD, h1, kA, fE, fF, fG, fH, eL, eM, eN, pY int32
	var pZ, p0, p1, eO, p2, p3, fI, kB, kC, p4, p5, p6, p7, eP, p8, p9 int32
	var fJ, kD, qa, fK, fL, kE, qb, h2, qc, kF, kG, qd, qe, h3, kH, kI int32
	var kJ, qf, kK, qg, qh, qi, kL, kM, kN, kO, kP, kQ, kR, cA, b2, cB int32
	var cC, cD, cE, b3, cF, P, qj, b4, h4, d2, kS, d3, kT, h5, cG, kU int32
	var h6, qk, ql, kV, h7, h8, kW, h9, kX, ia, ib, c8, kY, qm, ic, id int32
	var kZ, ie, k0, ig, fM, ih, qn, ii, qo, qp, c9, ij, k1, qq, k2, ik int32
	var qr, qs, qt, qu, qv, fN, k3, qw, il, qx, qy, da, im, k4, qz, k5 int32
	var in, qA, qB, qC, qD, qE, fO, io, qF, cH, qG, qH, k6, d4, ip, k7 int32
	var k8, k9, qI, qJ, qK, la, lb, iq, lc, qL, ir, qM, is, qN, ld, le int32
	var eQ, eR, it, iu, qO, iv, qP, iw, qQ, ix, qR, lf, lg, d5, d6, iy int32
	var lh, qS, iz, qT, iA, qU, li, lj, eS, eT, eU, fP, fQ, eV, eW, b5 int32
	var db, cI, d7, d8, d9, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, qV, qW, qX, qY, cJ, qZ, dc, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, fR, iB, fS, lN, iC, q0, lO int32
	var lP, lQ, lR, iD, b6, dd, de, df, dg, b7, dh, di, dj, dk, fT, az int32
	var lS, lT, lU, iE, lV, lW, lX, q1, cK, fU, b8, ap, ax, aq, ar, cL int32
	var T, b9, ay, fV, q2, q3, q4, iF, fW, iG, iH, lY, iI, fX, fY, dl int32
	var fZ, eX, dm, q5, eY, f0, dn, eZ, e0, cM, q6, f1, f2, do, f3, e1 int32
	var dp, q7, q8, q9, ra, iJ, iK, iL, rb, rc, rd, iM, iN, re, e2, ea int32
	var lZ, l7, iO, l8, l9, rf, iP, iQ, rg, dq, ma, iR, aG, rh, Q, mb int32
	var f4, f5, ri, eb, rj, mc, iS, md, me, ec, ed, ee, mf, mg, mh, rk int32
	var rl, rm, mi, rn, ro, cN, mj, iT, iU, iV, f6, iW, f7, f8, mk, f9 int32
	var ga, gb, iX, iY, rp, iZ, e3, ml, i0, mm, rq, ef, i1, mn, cO, mo int32
	var rr, gc, i2, rs, gd, ge, mp, rt, i3, ru, mq, mr, rv, rw, i4, ms int32
	var mt, mu, rx, ry, rz, rA, e4, e5, e6, rB, rC, rD, rE, e7, rF, rG int32
	var gf, mv, i5, e8, mw, mx, my, rH, rI, rJ, rK, e9, rL, rM, gg, mz int32
	var rN, gh, gi, mA, rO, i6, rP, mB, mC, rQ, rR, i7, mD, mE, mF, rS int32
	var mG, rT, rU, rV, mH, mI, mJ, mK, mL, mM, mN, cP, ca, cQ, cR, cS int32
	var cT, cb, cU, mO, i8, eg, mP, eh, mQ, i9, gj, mR, gk, gl, mS, ja int32
	var fa, fb, jb, mT, jc, rW, rX, dr, jd, mU, rY, mV, je, rZ, r0, r1 int32
	var r2, r3, mW, jf, jg, r4, r5, ds, jh, mX, r6, mY, ji, r7, r8, r9 int32
	var sa, sb, mZ, m0, m1, m2, m3, m4, ei, jj, m5, m6, m7, sc, sd, se int32
	var m8, m9, jk, na, sf, jl, sg, jm, sh, nb, nc, fc, fd, jn, jo, si int32
	var jp, sj, jq, sk, jr, sl, nd, ne, ej, ek, js, nf, sm, jt, sn, ju int32
	var so, ng, nh, fe, ff, fg, fh, gm, gn, fi, dt, cc, cV, el, em, en int32
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, sp, sq, sr, nz, du, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, gp, jv, gq, nN, jw, ss, nO, jx, nP, nQ, nR, cd, dv int32
	var dw, dx, dy, ce, dz, dA, dB, dC, dD, gr, aA, jy, nS, jz, nT, nU int32
	var nV, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, v int32
	var cf, w, j, aB, as, l, g, aH, aC, U, cg, ch, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, ci, bc, hc, hd, he, jA int32
	var fj, st, fk, su, jB, nW, nX, nY, nZ, sv, n0, sw, n1, sx, dE, jC int32
	var sy, sz, dF, jD, n2, sA, n3, jE, sB, sC, sD, sE, jF, hf, sF, eo int32
	var R, sG, cj, jG, ep, n4, eq, n5, jH, cW, n6, jI, sH, sI, n7, jJ int32
	var jK, n8, jL, sJ, jM, n9, hg, sK, sL, oa, dG, jN, sM, sN, dH, jO int32
	var ob, sO, oc, jP, sP, sQ, sR, sS, jQ, od, er, oe, jR, es, of, et int32
	var og, jS, hh, oh, hi, hj, oi, jT, oj, jU, jV, dI, ok, sT, jW, jX int32
	var ol, jY, om, jZ, hk, j0, on, oo, hl, sU, sV, op, sW, j1, hm, oq int32
	var j2, or, os, ot, ou, sX, cX, eu, cY, ov, sY, j3, hn, ow, j4, ox int32
	var oy, oz, oA, oB, ev, oC, oD, oE, oF, sZ, cZ, s0, c0, oG, oH, j5 int32
	var oI, ho, s1, s2, oJ, oK, oL, hp, s3, s4, oM, oN, dJ, aD, ew, j6 int32
	var oO, hq, s5, s6, oP, oQ, oR, oS, hr, s7, s8, oT, s9, oU, ta, dK int32
	var c1, ck, cl, cm, cn, co, cp, cq, cr, at, x, y, z, au, A, B int64
	var C, cs, j7, oV, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm int64
	var tn, to, tp, tq, tr, ts, tt, tu, tv, ct, tw, tx, ty, tz, tA, tB int64
	var tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, oW, oX int64
	var oY, dL, ex, ey, ez, oZ, o0, o1, o2, o3, o4, o5, o6, dM, dN, dO int64
	var dP, o7, cu, j8, o8, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0 int64
	var t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, cv, ub, uc, ud, ue, o9 int64
	var pa, pb, dQ, eA, eB, eC, pc, pd, pe, pf, pg, ph, pi, pj, dR, dS int64
	var dT, dU, hs, ht, hu, hv, hw, hx, hy, hz, bd, be, bf, bg, bh, bi int64
	var bj, bk, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, pk, pl, pm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ps, pt, pu, qN, qR, qU, q5, q6, q7, sh, sl, so, su
	i = 0
	c1 = 0
	pn = m.G0
	dV = pn - 224
	m.G0 = dV
	*(*int32)(unsafe.Add(a, uint32(dV))) = i
	*(*int32)(unsafe.Add(a, uint32(dV)+132)) = i
	bl = l0
	bm = l1
	aE = l2
	bn = l3
	bo = l4
	bp = l5
	bq = l6
	br = dV
	bs = dV + 208
	bt = dV + 4
	bu = l6 + 12
	ck = c1
	bv = i
	bw = i
	bx = i
	by = i
	bz = i
	bA = i
	bB = i
	bC = i
	bD = i
	bE = i
	bF = i
	bG = i
	bH = i
	cl = c1
	cm = c1
	cn = c1
	bI = i
	co = c1
	bJ = i
	bK = i
	bL = i
	bM = i
	bN = i
	bO = i
	bP = i
	bQ = i
	bR = i
	bS = i
	bT = i
	bU = i
	bV = i
	bW = i
	cp = c1
	cq = c1
	cr = c1
	bX = i
	bY = i
	bZ = i
	b0 = i
a:
	po = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bl
	fl = bm
	f = aE
	c = bn
	n = bo
	h = bp
	e = bq
	b = br
	o = bs
	D = bt
	k = bu
	fm = po
	at = ck
	V = bv
	H = bw
	W = bx
	X = by
	Y = bz
	Z = bA
	aa = bB
	I = bC
	ab = bD
	p = bE
	q = bF
	r = bG
	ac = bH
	x = cl
	y = cm
	z = cn
	L = bI
	au = co
	ad = bJ
	J = bK
	ae = bL
	af = bM
	ag = bN
	ah = bO
	ai = bP
	K = bQ
	aj = bR
	s = bS
	t = bT
	u = bU
	ak = bV
	al = bW
	A = cp
	B = cq
	C = cr
	N = bX
	E = bY
	F = bZ
	G = b0
R:
	if fm == -2 {
		goto a3
	}
	fn = fl
	hA = fm
	cs = at
	b1 = V
	am = W
	an = X
	ao = Y
	av = Z
	cw = aa
	S = ab
	aw = ac
a4:
	fo = fn & 255
	switch fo + -91 {
	case 0:
		goto a5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto a6
	case 11:
		goto a7
	case 19:
		goto a8
	case 25:
		goto a9
	case 32:
		goto ba
	default:
	}
	if fo == 34 {
		goto bb
	}
a6:
	pp = *(*int32)(unsafe.Add(a, uint32(c)))
	pq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11262(m, b+192, pp, pq, pr, fn, 1)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if hC != -3 {
		goto bc
	}
	hD = base.I32_wrap_i64(int64(uint64(j7) >> 32))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hE = base.I32_wrap_i64(j7)
	if 10 <= uint32((fn+-48)&255) {
		goto bd
	}
be:
	eU = hB
	fP = fp
	fQ = j9
	eV = hE
	eW = hD
E:
	dL = base.I64_extend_i32_u(fQ)<<32 | base.I64_extend_i32_u(eU)
	b5 = fP
	db = eV
	cI = eW
	d7 = eV
	d8 = eW
	d9 = eU
	ex = x
	ey = y
	ez = z
r:
	if h&255 == 0 {
		goto S
	}
	if uint32(b5+-3) < 4 {
		goto bf
	}
	if 1 < uint32(b5+-8) {
		goto S
	}
bf:
	if hA == -2 {
		goto bg
	}
	lk = int32(uint32(cI) >> 8)
	ll = 1
	lm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if lm != 0 {
		dc = lm
		lA = ll
		o3 = dL
		lB = db
		lC = cI
		lD = am
		lE = an
		lF = ao
		lG = av
		lH = lk
		lI = S
		lJ = d7
		lK = d8
		lL = d9
		o4 = ex
		o5 = ey
		o6 = ez
		lM = b5
		goto T
	}
	ln = ll
	oZ = dL
	lo = db
	lp = cI
	lq = am
	lr = an
	ls = ao
	lt = av
	lu = lk
	lv = S
	lw = d7
	lx = d8
	ly = d9
	o0 = ex
	o1 = ey
	o2 = ez
	lz = b5
bh:
	qV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 34359738368
	lO = qV
	lP = ln
	dM = oZ
	lQ = qX
	lR = qW
	iD = lo
	b6 = lp
	dd = lq
	de = lr
	df = ls
	dg = lt
	b7 = lu
	dh = lv
	di = lw
	dj = lx
	dk = ly
	dN = o0
	dO = o1
	dP = o2
	fT = lz
bi:
	az = Fn12723(m, 20)
	a = m.M
	if az == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = lO
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = lR
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = lQ
	*(*int64)(unsafe.Add(a, uint32(az))) = 4294967297
	lS = 0
	lT = -2147483641
	if lP == lS {
		v = d
		cf = lT
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = az
		bd = dM
		ch = lS
		aI = b6
		aJ = H
		aK = dd
		aL = de
		aM = df
		aN = dg
		aO = b7
		aP = I
		aQ = dh
		aR = di
		aS = dj
		aT = dk
		aU = aw
		be = dN
		bf = dO
		bg = dP
		aV = fT
		bh = au
		aW = ad
		aX = J
		aY = ae
		aZ = af
		a0 = ag
		a1 = ah
		a2 = ai
		a3 = K
		a4 = aj
		a5 = s
		a6 = t
		a7 = u
		a8 = ak
		a9 = al
		bi = A
		bj = B
		bk = C
		ba = N
		bb = E
		ci = F
		bc = G
		goto b
	}
	lU = 1
	switch fT + -1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		v = d
		cf = lT
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = az
		bd = dM
		ch = lU
		aI = b6
		aJ = H
		aK = dd
		aL = de
		aM = df
		aN = dg
		aO = b7
		aP = I
		aQ = dh
		aR = di
		aS = dj
		aT = dk
		aU = aw
		be = dN
		bf = dO
		bg = dP
		aV = fT
		bh = au
		aW = ad
		aX = J
		aY = ae
		aZ = af
		a0 = ag
		a1 = ah
		a2 = ai
		a3 = K
		a4 = aj
		a5 = s
		a6 = t
		a7 = u
		a8 = ak
		a9 = al
		bi = A
		bj = B
		bk = C
		ba = N
		bb = E
		ci = F
		bc = G
	}
b:
	hc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hd = cf
	he = cg
	jA = ch
	fj = ci
bm:
	st = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+132))
	su = base.B2i32(8 < uint32(fk))
	if 8 < uint32(fk) {
		goto bn
	}
	jB = fk
bo:
	if jB != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = hd
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	dJ = w
	aD = g
	ew = jA
l:
	j6 = *(*int32)(unsafe.Add(a, uint32(aD)+132))
	if 8 < uint32(j6) {
		goto bq
	}
	if j6 == 0 {
		goto F
	}
	oO = j6
	hq = aD + 8
br:
	s5 = *(*int32)(unsafe.Add(a, uint32(hq+-4)))
	if !(s5 < 1) {
		s6 = *(*int32)(unsafe.Add(a, uint32(hq)))
		Fn12726(m, s6)
		a = m.M
	}
	oP = oO + -1
	if oP != 0 {
		oO = oP
		hq = hq + 16
		goto br
	}
F:
	s9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	oU = 0
	if ew&base.B2i32(oU < s9) == oU {
		dK = aD
		goto h
	}
	ta = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	Fn12726(m, ta)
	a = m.M
	dK = aD
h:
	m.G0 = dK + 224
	return
bs:
	d = v
	fl = hj
	f = w
	c = j
	n = aB
	h = as
	e = l
	b = g
	o = aH
	D = aC
	k = U
	fm = -2
	at = bd
	V = aI
	H = aJ
	W = aK
	X = aL
	Y = aM
	Z = aN
	aa = aO
	I = aP
	ab = aQ
	p = aR
	q = aS
	r = aT
	ac = aU
	x = be
	y = bf
	z = bg
	L = aV
	au = bh
	ad = aW
	J = aX
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	K = a3
	aj = a4
	s = a5
	t = a6
	u = a7
	ak = a8
	al = a9
	A = bi
	B = bj
	C = bk
	N = ba
	E = bb
	F = 1
	G = hj
	goto R
s:
	oN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = oN
	dJ = f
	aD = b
	ew = oN
	goto l
U:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cc
	goto s
t:
	Fn12726(m, hc)
	a = m.M
	dK = g
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	oG = 255
	oH = 8
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bc&oG<<(uint(oH)%32) | fj&oG
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if uint32(oH) < uint32(j5) {
		goto bt
	}
	if j5 == 0 {
		dK = g
		goto h
	}
	oI = j5
	ho = g + 8
bu:
	s1 = *(*int32)(unsafe.Add(a, uint32(ho+-4)))
	if !(s1 < 1) {
		s2 = *(*int32)(unsafe.Add(a, uint32(ho)))
		Fn12726(m, s2)
		a = m.M
	}
	oJ = oI + -1
	if oJ != 0 {
		oI = oJ
		ho = ho + 16
		goto bu
	}
	dK = g
	goto h
bv:
	s0 = m.G0
	c0 = s0 - 32
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = du
	pm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c0)+24)) = pm | base.I64_extend_i32_u(c0+12)
	*(*int64)(unsafe.Add(a, uint32(c0)+16)) = pm | base.I64_extend_i32_u(c0+8)
	Fn8594(m, 17041635, c0+16, 19759296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8571(m, 8, gq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn12726(m, gE<<8|gF&255)
	a = m.M
	v = gs
	cf = gt
	w = gu
	j = gv
	aB = gw
	as = gx
	l = gy
	g = gz
	aH = gA
	aC = gB
	U = gC
	cg = gD
	bd = hs
	ch = 1
	aI = gG
	aJ = gH
	aK = gI
	aL = gJ
	aM = gK
	aN = gL
	aO = gM
	aP = gN
	aQ = gO
	aR = gP
	aS = gQ
	aT = gR
	aU = gS
	be = ht
	bf = hu
	bg = hv
	aV = gT
	bh = hw
	aW = gU
	aX = gV
	aY = gW
	aZ = gX
	a0 = gY
	a1 = gZ
	a2 = g0
	a3 = g1
	a4 = g2
	a5 = g3
	a6 = g4
	a7 = g5
	a8 = g6
	a9 = g7
	bi = hx
	bj = hy
	bk = hz
	ba = g8
	bb = g9
	ci = ha
	bc = hb
	goto b
V:
	aA = Fn12723(m, 20)
	a = m.M
	if aA == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = nR
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = nQ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = nO
	*(*int64)(unsafe.Add(a, uint32(aA))) = 4294967297
	jy = 1
	nS = -2147483642
	if nP == 0 {
		v = d
		cf = nS
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jy
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dR
		aW = cd
		aX = J
		aY = dv
		aZ = dw
		a0 = dx
		a1 = dy
		a2 = ce
		a3 = K
		a4 = dz
		a5 = dA
		a6 = dB
		a7 = dC
		a8 = dD
		a9 = ay
		bi = dS
		bj = dT
		bk = dU
		ba = gr
		bb = E
		ci = F
		bc = G
		goto b
	}
	switch gr + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
		v = d
		cf = nS
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jy
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dR
		aW = cd
		aX = J
		aY = dv
		aZ = dw
		a0 = dx
		a1 = dy
		a2 = ce
		a3 = K
		a4 = dz
		a5 = dA
		a6 = dB
		a7 = dC
		a8 = dD
		a9 = ay
		bi = dS
		bj = dT
		bk = dU
		ba = gr
		bb = E
		ci = F
		bc = G
		goto b
	}
W:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(gp) < uint32(du) {
		goto bv
	}
	jv = gp - du
	gq = jv << 4
	if gp == du {
		jw = 8
		goto bA
	}
	nN = Fn12723(m, gq)
	a = m.M
	if nN == 0 {
		goto bw
	}
	jw = nN
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	if gq == 0 {
		goto bB
	}
	ss = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, jw, ss+du<<4, gq)
bB:
	nO = jv
	jx = nz
	nP = nA
	nQ = jw
	nR = jv
	dR = pg
	cd = nB
	dv = nC
	dw = nD
	dx = nE
	dy = nF
	ce = nG
	dz = nH
	dA = nI
	dB = nJ
	dC = nK
	dD = nL
	dS = ph
	dT = pi
	dU = pj
	gr = nM
	goto V
X:
	sp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	sq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = 34359738368
	nO = sr
	jx = nl
	nP = nm
	nQ = sq
	nR = sp
	dR = pc
	cd = nn
	dv = no
	dw = np
	dx = nq
	dy = nr
	ce = ns
	dz = nt
	dA = nu
	dB = nv
	dC = nw
	dD = nx
	dS = pd
	dT = pe
	dU = pf
	gr = ny
	goto V
m:
	if h&255 == 0 {
		goto U
	}
	if uint32(cc+-3) < 4 {
		goto bC
	}
	if 1 < uint32(cc+-8) {
		goto U
	}
bC:
	ni = int32(uint32(cV) >> 8)
	nj = 1
	nk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if nk != 0 {
		nz = dt
		du = nk
		nA = nj
		pg = dQ
		nB = cV
		nC = ap
		nD = ax
		nE = aq
		nF = ar
		nG = ni
		nH = T
		nI = el
		nJ = em
		nK = en
		nL = b9
		ph = eA
		pi = eB
		pj = eC
		nM = cc
		goto W
	}
	nl = dt
	nm = nj
	pc = dQ
	nn = cV
	no = ap
	np = ax
	nq = aq
	nr = ar
	ns = ni
	nt = T
	nu = el
	nv = em
	nw = en
	nx = b9
	pd = eA
	pe = eB
	pf = eC
	ny = cc
	goto X
v:
	dt = fg
	cc = gm
	dQ = base.I64_extend_i32_u(gn)<<32 | base.I64_extend_i32_u(fh)
	cV = fi
	el = fg
	em = fi
	en = fh
	eA = A
	eB = B
	eC = C
	goto m
Y:
	fg = iI
	fh = iF
	gm = fW
	gn = lY
	fi = iH
	goto v
H:
	if uint32(dl) < uint32(dm) {
		goto bD
	}
	js = dl
bE:
	if uint32(dm) <= uint32(dl) {
		goto Z
	}
	nf = 10
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+dl))))
	if sm != 114 {
		fe = dl
		ff = nf
		goto w
	}
	jt = fX + 2
	if uint32(dm) <= uint32(jt) {
		goto Z
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+jt))))
	if sn != 117 {
		fe = jt
		ff = nf
		goto w
	}
	if uint32(dm) <= uint32(eX) {
		fe = js
		ff = 6
		goto w
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+eX))))
	so = base.B2i32(ju == 101)
	if ju == 101 {
		goto bF
	}
	ng = 10
bG:
	if ju == 101 {
		goto bH
	}
	nh = eX
bI:
	fe = nh
	ff = ng
w:
	pb = C&4294967295 | base.I64_extend_i32_u(fe)<<32
	dt = fY
	cc = ff
	dQ = pb
	cV = b8
	el = s
	em = t
	en = u
	eA = A
	eB = B
	eC = pb
	goto m
I:
	if uint32(dn) < uint32(cM) {
		goto bJ
	}
	jn = dn
bK:
	if uint32(cM) <= uint32(dn) {
		goto J
	}
	jo = 10
	si = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+dn))))
	if si != 97 {
		ej = dn
		ek = jo
		goto n
	}
	jp = eY + 2
	if uint32(cM) <= uint32(jp) {
		goto J
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+jp))))
	if sj != 108 {
		ej = jp
		ek = jo
		goto n
	}
	jq = eY + 3
	if uint32(cM) <= uint32(jq) {
		goto J
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+jq))))
	if sk != 115 {
		ej = jq
		ek = jo
		goto n
	}
	if uint32(cM) <= uint32(e0) {
		ej = jn
		ek = 6
		goto n
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+e0))))
	sl = base.B2i32(jr == 101)
	if jr == 101 {
		goto bL
	}
	nd = 10
bM:
	if jr == 101 {
		goto bN
	}
	ne = e0
bO:
	ej = ne
	ek = nd
n:
	pa = B&4294967295 | base.I64_extend_i32_u(ej)<<32
	dt = f0
	cc = ek
	dQ = pa
	cV = b8
	el = s
	em = t
	en = u
	eA = A
	eB = pa
	eC = C
	goto m
K:
	if uint32(do) < uint32(dp) {
		goto bP
	}
	jk = do
bQ:
	if uint32(dp) <= uint32(do) {
		goto aa
	}
	na = 10
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(f3+do))))
	if sf != 117 {
		fc = do
		fd = na
		goto x
	}
	jl = f1 + 2
	if uint32(dp) <= uint32(jl) {
		goto aa
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(f3+jl))))
	if sg != 108 {
		fc = jl
		fd = na
		goto x
	}
	if uint32(dp) <= uint32(e1) {
		fc = jk
		fd = 6
		goto x
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(f3+e1))))
	sh = base.B2i32(jm == 108)
	if jm == 108 {
		goto bR
	}
	nb = 10
bS:
	if jm == 108 {
		goto bT
	}
	nc = e1
bU:
	fc = nc
	fd = nb
x:
	o9 = A&4294967295 | base.I64_extend_i32_u(fc)<<32
	dt = f2
	cc = fd
	dQ = o9
	cV = b8
	el = s
	em = t
	en = u
	eA = o9
	eB = B
	eC = C
	goto m
y:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dJ = f
	aD = b
	ew = 1
	goto l
a3:
	fU = fl
	cu = au
	b8 = ad
	ap = ae
	ax = af
	aq = ag
	ar = ah
	cL = ai
	T = aj
	b9 = ak
	ay = al
bV:
	fV = fU & 255
	switch fV + -91 {
	case 0:
		goto bW
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto bX
	case 11:
		goto bY
	case 19:
		goto bZ
	case 25:
		goto b0
	case 32:
		goto b1
	default:
	}
	if fV == 34 {
		goto b2
	}
bX:
	q2 = *(*int32)(unsafe.Add(a, uint32(c)))
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11262(m, b+192, q2, q3, q4, fU, 1)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if iG != -3 {
		goto b3
	}
	iH = base.I32_wrap_i64(int64(uint64(j8) >> 32))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iI = base.I32_wrap_i64(j8)
	if 10 <= uint32((fU+-48)&255) {
		goto b4
	}
	goto Y
S:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b5
	goto s
bj:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn8571(m, 8, fS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	q1 = m.G0
	cK = q1 - 32
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = dc
	o7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(cK)+24)) = o7 | base.I64_extend_i32_u(cK+12)
	*(*int64)(unsafe.Add(a, uint32(cK)+16)) = o7 | base.I64_extend_i32_u(cK+8)
	Fn8594(m, 17041635, cK+16, 19759296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(fR) < uint32(dc) {
		goto b6
	}
	iB = fR - dc
	fS = iB << 5
	if fR == dc {
		iC = 8
		goto b7
	}
	lN = Fn12723(m, fS)
	a = m.M
	if lN == 0 {
		goto b5
	}
	iC = lN
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dc
	if fS == 0 {
		goto b8
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, iC, q0+dc<<5, fS)
b8:
	lO = iB
	lP = lA
	dM = o3
	lQ = iB
	lR = iC
	iD = lB
	b6 = lC
	dd = lD
	de = lE
	df = lF
	dg = lG
	b7 = lH
	dh = lI
	di = lJ
	dj = lK
	dk = lL
	dN = o4
	dO = o5
	dP = o6
	fT = lM
	goto bi
bg:
	qY = m.G0
	cJ = qY - 32
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = 19759312
	qZ = 1
	*(*uint16)(unsafe.Add(a, uint32(cJ)+28)) = uint16(qZ)
	*(*int32)(unsafe.Add(a, uint32(cJ)+24)) = 19759404
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = cJ + 12
	Fn11145(m, cJ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if uint32(c2) < uint32(c3) {
		goto b9
	}
	iy = c2
ca:
	if uint32(c3) <= uint32(c2) {
		goto ab
	}
	lh = 10
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(fs+c2))))
	if qS != 114 {
		eS = c2
		eT = lh
		goto z
	}
	iz = fq + 2
	if uint32(c3) <= uint32(iz) {
		goto ab
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(fs+iz))))
	if qT != 117 {
		eS = iz
		eT = lh
		goto z
	}
	if uint32(c3) <= uint32(eD) {
		eS = iy
		eT = 6
		goto z
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(fs+eD))))
	qU = base.B2i32(iA == 101)
	if iA == 101 {
		goto cb
	}
	li = 10
cc:
	if iA == 101 {
		goto cd
	}
	lj = eD
ce:
	eS = lj
	eT = li
z:
	oY = z&4294967295 | base.I64_extend_i32_u(eS)<<32
	dL = oY
	b5 = eT
	db = fr
	cI = b1
	d7 = p
	d8 = q
	d9 = r
	ex = x
	ey = y
	ez = oY
	goto r
M:
	if uint32(c4) < uint32(cx) {
		goto cf
	}
	it = c4
cg:
	if uint32(cx) <= uint32(c4) {
		goto N
	}
	iu = 10
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eF+c4))))
	if qO != 97 {
		d5 = c4
		d6 = iu
		goto o
	}
	iv = eE + 2
	if uint32(cx) <= uint32(iv) {
		goto N
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(eF+iv))))
	if qP != 108 {
		d5 = iv
		d6 = iu
		goto o
	}
	iw = eE + 3
	if uint32(cx) <= uint32(iw) {
		goto N
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(eF+iw))))
	if qQ != 115 {
		d5 = iw
		d6 = iu
		goto o
	}
	if uint32(cx) <= uint32(eG) {
		d5 = it
		d6 = 6
		goto o
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(eF+eG))))
	qR = base.B2i32(ix == 101)
	if ix == 101 {
		goto ch
	}
	lf = 10
ci:
	if ix == 101 {
		goto cj
	}
	lg = eG
ck:
	d5 = lg
	d6 = lf
o:
	oX = y&4294967295 | base.I64_extend_i32_u(d5)<<32
	dL = oX
	b5 = d6
	db = ft
	cI = b1
	d7 = p
	d8 = q
	d9 = r
	ex = x
	ey = oX
	ez = z
	goto r
O:
	if uint32(c5) < uint32(c6) {
		goto cl
	}
	iq = c5
cm:
	if uint32(c6) <= uint32(c5) {
		goto ac
	}
	lc = 10
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(fw+c5))))
	if qL != 117 {
		eQ = c5
		eR = lc
		goto A
	}
	ir = fu + 2
	if uint32(c6) <= uint32(ir) {
		goto ac
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(fw+ir))))
	if qM != 108 {
		eQ = ir
		eR = lc
		goto A
	}
	if uint32(c6) <= uint32(eH) {
		eQ = iq
		eR = 6
		goto A
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(fw+eH))))
	qN = base.B2i32(is == 108)
	if is == 108 {
		goto cn
	}
	ld = 10
co:
	if is == 108 {
		goto cp
	}
	le = eH
cq:
	eQ = le
	eR = ld
A:
	oW = x&4294967295 | base.I64_extend_i32_u(eQ)<<32
	dL = oW
	b5 = eR
	db = fv
	cI = b1
	d7 = p
	d8 = q
	d9 = r
	ex = oW
	ey = y
	ez = z
	goto r
ad:
	k6 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k6
	d4 = b + 152
	ip = *(*int32)(unsafe.Add(a, uint32(d4)))
	if ip < 0 {
		goto cr
	}
	k7 = 3
cs:
	switch k7 {
	case 0, 1, 2, 4:
		goto d
	case 3:
		goto ct
	case 5:
		goto cu
	case 6:
		goto cv
	default:
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9 + -1
	if k9 != 1 {
		goto d
	}
	Fn9646(m, b+156)
	a = m.M
d:
	dJ = f
	aD = b
	ew = k6
	goto l
ae:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = qH
	tO = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = tP
	goto ad
cw:
	qF = m.G0
	cH = qF - 32
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = 19759312
	qG = 1
	*(*uint16)(unsafe.Add(a, uint32(cH)+28)) = uint16(qG)
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = 19759388
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = cH + 12
	Fn11145(m, cH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn8571(m, 1, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if hA == -2 {
		goto cw
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	tH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(o))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = tI
	qw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qw
	tJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tJ
	il = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if il != qx {
		goto af
	}
	qy = m.G0
	da = qy - 16
	m.G0 = da
	im = 4
	k4 = *(*int32)(unsafe.Add(a, uint32(k)))
	qz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = k4 << 1
	if uint32(im) < uint32(k5) {
		goto cy
	}
	in = im
cz:
	Fn11339(m, da+im, k4, qz, in, 8, 32)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if qA != 1 {
		goto cA
	}
	qB = *(*int32)(unsafe.Add(a, uint32(da)+8))
	qC = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Fn8633(m, qB, qC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	if uint32(h9+-3) < 4 {
		goto B
	}
	if 1 < uint32(h9+-8) {
		goto ae
	}
	goto B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3<<8 | b2&255
	P = b + 172
	qj = m.G0
	b4 = qj - 32
	m.G0 = b4
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d2) <= uint32(h4) {
		kW = h4
		goto ag
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = h4
cC:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS+d3))))
	switch kT + -9 {
	case 0, 1, 4, 23:
		goto cD
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto cE
	case 35:
		goto cF
	default:
	}
	if kT == 125 {
		goto cG
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = d3
	*(*int32)(unsafe.Add(a, uint32(P))) = 9
f:
	m.G0 = b4 + 32
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h9 == -1 {
		goto cH
	}
	if h&255 != 0 {
		goto cB
	}
	goto ae
ah:
	ct = cs
	cA = kL
	b2 = kM
	cB = kN
	cC = kO
	cD = kP
	cE = kQ
	b3 = kR
	cF = S
	goto i
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eI
	tq = *(*int64)(unsafe.Add(a, uint32(f)))
	qa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = qa
	*(*int32)(unsafe.Add(a, uint32(f))) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tr
	fK = b + 192
	fL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(fL) < 9 {
		goto cJ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if kE != fL {
		h2 = kE
		goto cK
	}
	Fn11357(m, b)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = qb
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2 + 1
	qc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kF = qc + h2<<4
	ts = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(kF))) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(kF)+8)) = tt
cL:
	kK = 1
	qg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(qg) < 9 {
		bl = d
		bm = dW
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = dW
		bx = kK
		by = an
		bz = ao
		bA = av
		bB = cw
		bC = I
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(qh) < 200 {
		bl = d
		bm = dW
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = dW
		bx = kK
		by = an
		bz = ao
		bA = av
		bB = cw
		bC = I
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	qi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = qi
	goto c
ai:
	p4 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if p4 == 3 {
		goto aj
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	switch p5 {
	default:
	case 2:
		goto cM
	case 3:
		goto aj
	}
	p6 = 0
	p7 = 2
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(p7)
	eP = Fn12722(m, 20)
	a = m.M
	if eP == p6 {
		goto cN
	}
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(eP)+16)) = p8
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(eP))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[72])) = eP
	p9 = 3
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(p9)
aj:
	fJ = *(*int32)(unsafe.Add(a, _consts[72]))
	kD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = kD + 1
	if kD <= -1 {
		goto y
	}
	kL = -2147483642
	kM = fJ
	kN = kC
	kO = an
	kP = ao
	kQ = av
	kR = int32(uint32(fJ) >> 8)
	goto ah
ak:
	if dW != 93 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eI + 1
	kC = 0
	goto ai
al:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fE
	goto s
p:
	pY = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if pY == 3 {
		goto am
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	switch pZ {
	default:
	case 2:
		goto cO
	case 3:
		goto am
	}
	p0 = 0
	p1 = 2
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(p1)
	eO = Fn12722(m, 20)
	a = m.M
	if eO == p0 {
		goto cP
	}
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = p2
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(eO))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[74])) = eO
	p3 = 3
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(p3)
am:
	fI = *(*int32)(unsafe.Add(a, _consts[74]))
	kB = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = kB + 1
	if kB <= -1 {
		goto y
	}
	kL = -2147483641
	kM = fI
	kN = am
	kO = eL
	kP = eM
	kQ = eN
	kR = int32(uint32(fI) >> 8)
	goto ah
an:
	if h&255 == 0 {
		goto al
	}
	if uint32(fE+-3) < 4 {
		eL = fF
		eM = fG
		eN = fH
		goto p
	}
	if 1 < uint32(fE+-8) {
		goto al
	}
	eL = fF
	eM = fG
	eN = fH
	goto p
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fD
	kA = fD
	fE = h1
	fF = an
	fG = ao
	fH = av
	goto an
ao:
	if ke != 125 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7 + 1
	eL = an
	eM = ao
	eN = 2
	goto p
cR:
	Fn8571(m, 1, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	switch fo + -73 {
	case 0, 5:
		eU = hB
		fP = fp
		fQ = j9
		eV = hE
		eW = hD
		goto E
	case 1, 2, 3, 4:
		goto cS
	default:
	}
	if fo == 45 {
		goto be
	}
cS:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kz = 11
	switch fp + -1 {
	case 0, 1:
		goto cT
	default:
		eU = r
		fP = kz
		fQ = ky
		eV = p
		eW = q
		goto E
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hB
	switch hC + 2 {
	case 0:
		h0 = -2147483644
		eK = S
		goto ap
	case 1:
		goto cU
	default:
	}
	h0 = hC
	eK = fp
ap:
	ct = j7
	cA = h0
	b2 = eK
	cB = am
	cC = an
	cD = ao
	cE = av
	b3 = int32(uint32(eK) >> 8)
	cF = eK
	goto i
cV:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hT) <= uint32(hS) {
		kp = hS
		goto cW
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)))
	hU = hS
cX:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(pM+hU))))
	ko = eJ + -9
	if 23 < uint32(ko) {
		goto aq
	}
	if int32(1)<<(uint(ko)%32)&8388627 == 0 {
		goto aq
	}
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hV
	if hT != hV {
		hU = hV
		goto cX
	}
	kp = hT
cW:
	if h&255 != 0 {
		eL = dY
		eM = dZ
		eN = d0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kp
	*(*int64)(unsafe.Add(a, uint32(d))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 255
	goto c
ar:
	if kn&1 == 0 {
		goto cY
	}
	hR = hP
	fz = -1
as:
	ct = base.I64_extend_i32_u(cy)<<32 | base.I64_extend_i32_u(hR)
	cA = -2147483643
	b2 = fz
	cB = am
	cC = an
	cD = ao
	cE = av
	b3 = int32(uint32(fz) >> 8)
	cF = S
	goto i
cZ:
	cy = base.I32_wrap_i64(oV)
	kn = hG
	hP = hF
	goto ar
c0:
	km = fw + c5
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(km))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(km+2))))
	if pK|pL<<16 != 7105653 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fv
	ct = cs
	cA = -2147483648
	b2 = b1
	cB = am
	cC = an
	cD = ao
	cE = av
	b3 = cw
	cF = S
	goto i
c1:
	pJ = *(*int32)(unsafe.Add(a, uint32(eF+c4)))
	if pJ != 1702063201 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ft
	ct = cs
	cA = -2147483647
	b2 = 0
	cB = am
	cC = an
	cD = ao
	cE = av
	b3 = cw
	cF = S
	goto i
c2:
	kl = fs + c2
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(kl+2))))
	if pH|pI<<16 != 6649202 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fr
	ct = cs
	cA = -2147483647
	b2 = 1
	cB = am
	cC = an
	cD = ao
	cE = av
	b3 = cw
	cF = S
	goto i
ba:
	kd = 4
	pC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hL = pC + 1
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hM) <= uint32(hL) {
		fD = hL
		h1 = kd
		goto P
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = hL
c3:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(pD+c7))))
	hN = ke + -9
	if 25 < uint32(hN) {
		goto ao
	}
	if int32(1)<<(uint(hN)%32)&8388627 != 0 {
		goto c4
	}
	if hN != 25 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	aF = b + 192
	pE = m.G0
	O = pE - 48
	m.G0 = O
	kf = *(*int32)(unsafe.Add(a, uint32(c)))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11299(m, O+24, kf, fx, c7, n, 0)
	a = m.M
	tb = *(*int64)(unsafe.Add(a, uint32(O)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(O)+36))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = tc
	fy = *(*int32)(unsafe.Add(a, uint32(O)+44))
	pF = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if pF != 1 {
		goto c5
	}
	td = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = td
	te = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(aF))) = te
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = fy
at:
	m.G0 = O + 48
	ki = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kj != -1 {
		kA = ki
		fE = kj
		fF = dY
		fG = dZ
		fH = d0
		goto an
	}
	if d0 != 2 {
		goto cV
	}
	eL = dY
	eM = dZ
	eN = 2
	goto p
a5:
	pA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hI = pA + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(hJ) <= uint32(hI) {
		hK = hI
		goto c6
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)))
	eI = hI
c7:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(pB+eI))))
	ka = dW + -9
	if 23 < uint32(ka) {
		goto ak
	}
	if int32(1)<<(uint(ka)%32)&8388627 == 0 {
		goto ak
	}
	kb = eI + 1
	if hJ != kb {
		eI = kb
		goto c7
	}
	hK = hJ
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hK
	if h&255 != 0 {
		kC = am
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hK
	*(*int64)(unsafe.Add(a, uint32(d))) = 12884901889
	kc = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H&kc<<8 | am&kc
	goto c
bb:
	pv = *(*int32)(unsafe.Add(a, uint32(c)))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	px = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, b+192, pv, pw, px, n, base.B2i32(h&255 == 2))
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	py = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if py != 0 {
		goto c8
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = pz
	cy = hF
	kn = hH
	hP = hG
	goto ar
a8:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fv = fu + 4
	c5 = fu + 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = fu + 3
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pu = base.B2i32(uint32(c6) <= uint32(eH))
	if uint32(c6) <= uint32(eH) {
		goto O
	}
	if uint32(c5) <= uint32(fv) {
		goto c0
	}
	goto O
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = eE + 5
	c4 = eE + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = eE + 4
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pt = base.B2i32(uint32(cx) <= uint32(eG))
	if uint32(cx) <= uint32(eG) {
		goto M
	}
	if uint32(c4) <= uint32(ft) {
		goto c1
	}
	goto M
a9:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = fq + 4
	c2 = fq + 1
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	eD = fq + 3
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ps = base.B2i32(uint32(c3) <= uint32(eD))
	if uint32(c3) <= uint32(eD) {
		goto L
	}
	if uint32(c2) <= uint32(fr) {
		goto c2
	}
	goto L
c8:
	oV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if hH == -1 {
		goto cZ
	}
	dL = oV
	b5 = hH
	db = hG
	cI = hF
	d7 = p
	d8 = q
	d9 = r
	ex = x
	ey = y
	ez = z
	goto r
c9:
	fD = hM
	h1 = kd
	goto P
c4:
	kk = c7 + 1
	if hM != kk {
		c7 = kk
		goto c3
	}
	goto c9
c5:
	tf = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = tg
	if uint32(fx) <= uint32(fy) {
		hO = fy
		goto au
	}
	dX = fy
da:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(kf+dX))))
	switch pG + -9 {
	case 0, 1, 4, 23:
		goto db
	default:
	case 49:
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aF))) = 7
	kh = dX
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kh
	goto at
dc:
	th = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = ti
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dX + 1
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = hO
	*(*int32)(unsafe.Add(a, uint32(aF))) = 4
	kh = hO
	goto dd
de:
	hO = fx
	goto au
db:
	kg = dX + 1
	if fx != kg {
		dX = kg
		goto da
	}
	goto de
cY:
	if cy == 0 {
		hR = 1
		fz = 0
		goto as
	}
	hQ = Fn12723(m, cy)
	a = m.M
	if hQ == 0 {
		goto cR
	}
	if cy == 0 {
		goto df
	}
	base.MemoryCopy(m, hQ, hP, cy)
df:
	hR = hQ
	fz = cy
	goto as
aq:
	pN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d0
	d1 = b + 172
	hW = b + 192
	kq = 1
	cz = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(hW)))
	if pO != kq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(d1))) = -1
dh:
	tj = *(*int64)(unsafe.Add(a, uint32(f)))
	tk = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(f))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(f)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = pP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tl
	fB = b + 192
	fC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(fC) < 9 {
		goto di
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ks != fC {
		hY = ks
		goto dj
	}
	Fn11357(m, b)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hY = pQ
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY + 1
	pR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kt = pR + hY<<4
	tm = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(kt))) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(fB)+8))
	*(*int64)(unsafe.Add(a, uint32(kt)+8)) = tn
dk:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(pV) < 9 {
		bl = d
		bm = eJ
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = H
		bx = am
		by = dY
		bz = dZ
		bA = d0
		bB = cw
		bC = eJ
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(pW) < 200 {
		bl = d
		bm = eJ
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = cs
		bv = b1
		bw = H
		bx = am
		by = dY
		bz = dZ
		bA = d0
		bB = cw
		bC = eJ
		bD = S
		bE = p
		bF = q
		bG = r
		bH = aw
		cl = x
		cm = y
		cn = z
		bI = L
		co = au
		bJ = ad
		bK = J
		bL = ae
		bM = af
		bN = ag
		bO = ah
		bP = ai
		bQ = K
		bR = aj
		bS = s
		bT = t
		bU = u
		bV = ak
		bW = al
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	pX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = pX
	goto c
dg:
	if cz == 0 {
		hX = kq
		goto av
	}
	fA = Fn12722(m, cz)
	a = m.M
	if fA == 0 {
		goto dl
	}
	if cz == 0 {
		hX = fA
		goto av
	}
	base.MemoryCopy(m, fA, kr, cz)
	hX = fA
av:
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = hX
	*(*int32)(unsafe.Add(a, uint32(d1))) = cz
	goto dh
dl:
	Fn8633(m, 1, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	ku = b + 4
	if fC == 8 {
		goto dm
	}
	hZ = b + 132
	kv = fC
	kw = ku
dn:
	kx = kw + kv<<4
	to = *(*int64)(unsafe.Add(a, uint32(fB)+8))
	*(*int64)(unsafe.Add(a, uint32(kx)+8)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(kx))) = tp
	pU = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = pU + 1
	goto dk
dm:
	Fn11357(m, b)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hZ = ku
	kv = pS
	kw = pT
	goto dn
cU:
	h0 = -2147483646
	eK = S
	goto ap
cT:
	if hE != 0 {
		Fn12726(m, hD)
		a = m.M
	}
	eU = r
	fP = kz
	fQ = ky
	eV = p
	eW = q
	goto E
cQ:
	fD = c7
	h1 = 17
	goto P
cO:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	kG = b + 4
	if fL == 8 {
		goto do
	}
	h3 = b + 132
	kH = fL
	kI = kG
dp:
	kJ = kI + kH<<4
	tu = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	*(*int64)(unsafe.Add(a, uint32(kJ)+8)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(kJ))) = tv
	qf = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = qf + 1
	goto cL
do:
	Fn11357(m, b)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h3 = kG
	kH = qd
	kI = qe
	goto dp
aw:
	if kU == 125 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(P))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cG
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = kW
	*(*int32)(unsafe.Add(a, uint32(P))) = 4
	goto f
dr:
	kW = d2
	goto ag
cD:
	h8 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h8
	if d2 != h8 {
		d3 = h8
		goto cC
	}
	goto dr
cG:
	*(*int64)(unsafe.Add(a, uint32(P))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3 + 1
	goto f
cF:
	h5 = d3 + 1
	if uint32(d2) <= uint32(h5) {
		h7 = h5
		goto ax
	}
	cG = h5
ds:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kS+cG))))
	h6 = kU + -9
	if 25 < uint32(h6) {
		goto aw
	}
	if int32(1)<<(uint(h6)%32)&8388627 != 0 {
		goto dt
	}
	if h6 != 25 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cG
	Fn11300(m, b4+12, c, n)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if qk != -1 {
		ql = *(*int32)(unsafe.Add(a, uint32(b4)+28))
		*(*int32)(unsafe.Add(a, uint32(P)+16)) = ql
		tw = *(*int64)(unsafe.Add(a, uint32(b4)+20))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = tw
		tx = *(*int64)(unsafe.Add(a, uint32(b4)+12))
		*(*int64)(unsafe.Add(a, uint32(P))) = tx
		goto f
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b4)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b4)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = tz
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h7
	*(*int32)(unsafe.Add(a, uint32(P))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h7
	goto f
du:
	h7 = d2
	goto ax
dt:
	kV = cG + 1
	if uint32(kV) < uint32(d2) {
		cG = kV
		goto ds
	}
	goto du
dq:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(P))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cG
	goto f
cH:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kX == 2 {
		goto B
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ib) <= uint32(ia) {
		k0 = ia
		goto dv
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	qm = *(*int32)(unsafe.Add(a, uint32(c)))
	ic = ia
dw:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(qm+ic))))
	kZ = id + -9
	if 23 < uint32(kZ) {
		goto ay
	}
	if int32(1)<<(uint(kZ)%32)&8388627 == 0 {
		goto ay
	}
	ie = ic + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ie
	if ib != ie {
		ic = ie
		goto dw
	}
	k0 = ib
dv:
	if h&255 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw & 255
	goto ad
ay:
	if kX&1 == 0 {
		goto dx
	}
	fM = -1
	ih = kY
az:
	tA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(o))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = tB
	qn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c8
	tC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tC
	ii = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ii != qo {
		goto aA
	}
	qp = m.G0
	c9 = qp - 16
	m.G0 = c9
	ij = 4
	k1 = *(*int32)(unsafe.Add(a, uint32(k)))
	qq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k2 = k1 << 1
	if uint32(ij) < uint32(k2) {
		goto dy
	}
	ik = ij
dz:
	Fn11339(m, c9+ij, k1, qq, ik, 8, 32)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if qr != 1 {
		goto dA
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	qt = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	Fn8633(m, qs, qt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	if c8 == 0 {
		fM = 0
		ih = 1
		goto az
	}
	ig = Fn12723(m, c8)
	a = m.M
	if ig == 0 {
		goto cx
	}
	if c8 == 0 {
		goto dB
	}
	base.MemoryCopy(m, ig, kY, c8)
dB:
	fM = c8
	ih = ig
	goto az
aA:
	qv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = qv + ii<<5
	tD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(fN)+24)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(fN)+16)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(fN))) = tG
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ii + 1
	fn = id
	hA = fM
	cs = ct
	b1 = b2
	am = cB
	an = cC
	ao = cD
	av = cE
	cw = b3
	S = cF
	aw = id
	goto a4
dy:
	ik = k2
	goto dz
dA:
	qu = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = ik
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = qu
	m.G0 = c9 + 16
	goto aA
af:
	qE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = qE + il<<5
	tK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(fO)+24)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(fO)+16)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(fO))) = tN
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = il + 1
	io = 0
	if k3 == io {
		ln = io
		oZ = ct
		lo = cA
		lp = b2
		lq = cB
		lr = cC
		ls = cD
		lt = cE
		lu = b3
		lv = cF
		lw = p
		lx = q
		ly = r
		o0 = x
		o1 = y
		o2 = z
		lz = L
		goto bh
	}
	dc = k3
	lA = io
	o3 = ct
	lB = cA
	lC = b2
	lD = cB
	lE = cC
	lF = cD
	lG = cE
	lH = b3
	lI = cF
	lJ = p
	lK = q
	lL = r
	o4 = x
	o5 = y
	o6 = z
	lM = L
	goto T
cy:
	in = k5
	goto cz
cA:
	qD = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = in
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = qD
	m.G0 = da + 16
	goto af
cv:
	la = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lb + -1
	if lb != 1 {
		goto d
	}
	Fn9647(m, b+156)
	a = m.M
	goto d
cu:
	qJ = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if qJ < 1 {
		goto d
	}
	qK = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	Fn12725(m, qK)
	a = m.M
	goto d
ct:
	if ip == 0 {
		goto d
	}
	qI = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	Fn12725(m, qI)
	a = m.M
	goto d
cr:
	k7 = ip ^ -2147483648
	goto cs
cl:
	iq = c6
	goto cm
ac:
	eQ = iq
	eR = 6
	goto A
cn:
	ld = 6
	goto co
cp:
	le = fv
	goto cq
cf:
	it = cx
	goto cg
N:
	d5 = it
	d6 = 6
	goto o
ch:
	lf = 6
	goto ci
cj:
	lg = ft
	goto ck
b9:
	iy = c3
	goto ca
ab:
	eS = iy
	eT = 6
	goto z
cb:
	li = 6
	goto cc
cd:
	lj = fr
	goto ce
bl:
	lW = -2147483641
	lX = 2
	if iD != 0 {
		gs = d
		gt = lW
		gu = f
		gv = c
		gw = n
		gx = h
		gy = e
		gz = b
		gA = o
		gB = D
		gC = k
		gD = az
		hs = dM
		gE = b7
		gF = b6
		gG = b6
		gH = H
		gI = dd
		gJ = de
		gK = df
		gL = dg
		gM = b7
		gN = I
		gO = dh
		gP = di
		gQ = dj
		gR = dk
		gS = aw
		ht = dN
		hu = dO
		hv = dP
		gT = lX
		hw = au
		gU = ad
		gV = J
		gW = ae
		gX = af
		gY = ag
		gZ = ah
		g0 = ai
		g1 = K
		g2 = aj
		g3 = s
		g4 = t
		g5 = u
		g6 = ak
		g7 = al
		hx = A
		hy = B
		hz = C
		g8 = N
		g9 = E
		ha = F
		hb = G
		goto u
	}
	v = d
	cf = lW
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = az
	bd = dM
	ch = lU
	aI = b6
	aJ = H
	aK = dd
	aL = de
	aM = df
	aN = dg
	aO = b7
	aP = I
	aQ = dh
	aR = di
	aS = dj
	aT = dk
	aU = aw
	be = dN
	bf = dO
	bg = dP
	aV = lX
	bh = au
	aW = ad
	aX = J
	aY = ae
	aZ = af
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = K
	a4 = aj
	a5 = s
	a6 = t
	a7 = u
	a8 = ak
	a9 = al
	bi = A
	bj = B
	bk = C
	ba = N
	bb = E
	ci = F
	bc = G
	goto b
bk:
	iE = 1
	lV = -2147483641
	if iD != 0 {
		gs = d
		gt = lV
		gu = f
		gv = c
		gw = n
		gx = h
		gy = e
		gz = b
		gA = o
		gB = D
		gC = k
		gD = az
		hs = dM
		gE = b7
		gF = b6
		gG = b6
		gH = H
		gI = dd
		gJ = de
		gK = df
		gL = dg
		gM = b7
		gN = I
		gO = dh
		gP = di
		gQ = dj
		gR = dk
		gS = aw
		ht = dN
		hu = dO
		hv = dP
		gT = iE
		hw = au
		gU = ad
		gV = J
		gW = ae
		gX = af
		gY = ag
		gZ = ah
		g0 = ai
		g1 = K
		g2 = aj
		g3 = s
		g4 = t
		g5 = u
		g6 = ak
		g7 = al
		hx = A
		hy = B
		hz = C
		g8 = N
		g9 = E
		ha = F
		hb = G
		goto u
	}
	v = d
	cf = lV
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = az
	bd = dM
	ch = iE
	aI = b6
	aJ = H
	aK = dd
	aL = de
	aM = df
	aN = dg
	aO = b7
	aP = I
	aQ = dh
	aR = di
	aS = dj
	aT = dk
	aU = aw
	be = dN
	bf = dO
	bg = dP
	aV = iE
	bh = au
	aW = ad
	aX = J
	aY = ae
	aZ = af
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = K
	a4 = aj
	a5 = s
	a6 = t
	a7 = u
	a8 = ak
	a9 = al
	bi = A
	bj = B
	bk = C
	ba = N
	bb = E
	ci = F
	bc = G
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = m1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = m2
	m3 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = m3
	m4 = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay&m4<<8 | b9&m4
	ei = b + 136
	jj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if jj < 0 {
		goto dC
	}
	m5 = 3
dD:
	switch m5 {
	case 0, 1, 2, 4:
		goto e
	case 3:
		goto dE
	case 5:
		goto dF
	case 6:
		goto dG
	default:
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m7 + -1
	if m7 != 1 {
		goto e
	}
	Fn9646(m, b+140)
	a = m.M
e:
	dJ = f
	aD = b
	ew = m3
	goto l
dH:
	m1 = gk
	m2 = 19
	goto aB
j:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb<<8 | ca&255
	mO = 3
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eg) <= uint32(i8) {
		fa = i8
		fb = mO
		goto C
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = i8
dI:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP+eh))))
	switch mQ + -9 {
	case 0, 1, 4, 23:
		goto dJ
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto dK
	case 35:
		goto dL
	default:
	}
	if mQ == 93 {
		goto dM
	}
dK:
	fa = eh
	fb = 8
C:
	if h&255 == 0 {
		m1 = fa
		m2 = fb
		goto aB
	}
	jb = b9
dN:
	mT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(e)))
	if jc != rW {
		goto aC
	}
	rX = m.G0
	dr = rX - 16
	m.G0 = dr
	jd = 4
	mU = *(*int32)(unsafe.Add(a, uint32(e)))
	rY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mV = mU << 1
	if uint32(jd) < uint32(mV) {
		goto dO
	}
	je = jd
dP:
	Fn11339(m, dr+jd, mU, rY, je, 8, 16)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if rZ != 1 {
		goto dQ
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	Fn8633(m, r0, r1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cP = mH
	cv = cu
	ca = mI
	cQ = mJ
	cR = mK
	cS = mL
	cT = mM
	cb = mN
	cU = T
	goto j
dR:
	mH = -2147483642
	mI = gg
	mJ = my
	mK = ax
	mL = aq
	mM = ar
	mN = int32(uint32(gg) >> 8)
	goto aD
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e2
	t5 = *(*int64)(unsafe.Add(a, uint32(f)))
	rN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = rN
	*(*int32)(unsafe.Add(a, uint32(f))) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t6
	gh = b + 192
	gi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(gi) < 9 {
		goto dT
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if mA != gi {
		i6 = mA
		goto dU
	}
	Fn11357(m, b)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = rO
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i6 + 1
	rP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mB = rP + i6<<4
	t7 = *(*int64)(unsafe.Add(a, uint32(gh)))
	*(*int64)(unsafe.Add(a, uint32(mB))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(gh)+8))
	*(*int64)(unsafe.Add(a, uint32(mB)+8)) = t8
dV:
	mG = 1
	rT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(rT) < 9 {
		bl = d
		bm = ea
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = ea
		bL = mG
		bM = ax
		bN = aq
		bO = ar
		bP = cL
		bQ = K
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(rU) < 200 {
		bl = d
		bm = ea
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = ea
		bL = mG
		bM = ax
		bN = aq
		bO = ar
		bP = cL
		bQ = K
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	rV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = rV
	goto c
aE:
	rH = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if rH == 3 {
		goto aF
	}
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	switch rI {
	default:
	case 2:
		goto dW
	case 3:
		goto aF
	}
	rJ = 0
	rK = 2
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(rK)
	e9 = Fn12722(m, 20)
	a = m.M
	if e9 == rJ {
		goto dX
	}
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(e9)+16)) = rL
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e9))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[72])) = e9
	rM = 3
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(rM)
aF:
	gg = *(*int32)(unsafe.Add(a, _consts[72]))
	mz = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = mz + 1
	if -1 < mz {
		goto dR
	}
	goto y
aG:
	if ea != 93 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e2 + 1
	my = 0
	goto aE
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mk
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f8
	goto s
dY:
	Fn8571(m, 1, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	switch fV + -73 {
	case 0, 5:
		fg = iI
		fh = iF
		gm = fW
		gn = lY
		fi = iH
		goto v
	case 1, 2, 3, 4:
		goto dZ
	default:
	}
	if fV == 45 {
		goto Y
	}
dZ:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mx = 11
	switch fW + -1 {
	case 0, 1:
		goto d0
	default:
		fg = s
		fh = u
		gm = mx
		gn = mw
		fi = t
		goto v
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iF
	switch iG + 2 {
	case 0:
		i5 = -2147483644
		e8 = T
		goto aI
	case 1:
		goto d1
	default:
	}
	i5 = iG
	e8 = fW
aI:
	cP = i5
	cv = j8
	ca = e8
	cQ = ap
	cR = ax
	cS = aq
	cT = ar
	cb = int32(uint32(e8) >> 8)
	cU = e8
	goto j
q:
	rB = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if rB == 3 {
		goto aJ
	}
	rC = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	switch rC {
	default:
	case 2:
		goto d2
	case 3:
		goto aJ
	}
	rD = 0
	rE = 2
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(rE)
	e7 = Fn12722(m, 20)
	a = m.M
	if e7 == rD {
		goto d3
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = rF
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e7))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[74])) = e7
	rG = 3
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(rG)
aJ:
	gf = *(*int32)(unsafe.Add(a, _consts[74]))
	mv = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = mv + 1
	if mv <= -1 {
		goto y
	}
	mH = -2147483641
	mI = gf
	mJ = ap
	mK = e4
	mL = e5
	mM = e6
	mN = int32(uint32(gf) >> 8)
	goto aD
d4:
	if uint32(f8+-3) < 4 {
		e4 = f9
		e5 = ga
		e6 = gb
		goto q
	}
	if 1 < uint32(f8+-8) {
		goto aH
	}
	e4 = f9
	e5 = ga
	e6 = gb
	goto q
d5:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iY) <= uint32(iX) {
		mm = iX
		goto d6
	}
	rp = *(*int32)(unsafe.Add(a, uint32(c)))
	iZ = iX
d7:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(rp+iZ))))
	ml = e3 + -9
	if 23 < uint32(ml) {
		goto aK
	}
	if int32(1)<<(uint(ml)%32)&8388627 == 0 {
		goto aK
	}
	i0 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i0
	if iY != i0 {
		iZ = i0
		goto d7
	}
	mm = iY
d6:
	if h&255 != 0 {
		e4 = ee
		e5 = ec
		e6 = ed
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = mm
	*(*int64)(unsafe.Add(a, uint32(d))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K & 255
	goto c
aL:
	if h&255 != 0 {
		goto d4
	}
	goto aH
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f7
	f8 = iW
	mk = f7
	f9 = ax
	ga = aq
	gb = ar
	goto aL
d8:
	iW = 17
	f7 = dq
	goto Q
aM:
	if mj&1 == 0 {
		goto d9
	}
	iV = iT
	f6 = -1
aN:
	cP = -2147483643
	cv = base.I64_extend_i32_u(cN)<<32 | base.I64_extend_i32_u(iV)
	ca = f6
	cQ = ap
	cR = ax
	cS = aq
	cT = ar
	cb = int32(uint32(f6) >> 8)
	cU = T
	goto j
ea:
	cN = base.I32_wrap_i64(o8)
	mj = iK
	iT = iJ
	goto aM
eb:
	mi = f3 + do
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(mi))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(mi+2))))
	if rn|ro<<16 != 7105653 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f2
	cP = -2147483648
	cv = cu
	ca = b8
	cQ = ap
	cR = ax
	cS = aq
	cT = ar
	cb = cL
	cU = T
	goto j
ec:
	rm = *(*int32)(unsafe.Add(a, uint32(eZ+dn)))
	if rm != 1702063201 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f0
	cP = -2147483647
	cv = cu
	ca = 0
	cQ = ap
	cR = ax
	cS = aq
	cT = ar
	cb = cL
	cU = T
	goto j
ed:
	mh = fZ + dl
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(mh))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(mh+2))))
	if rk|rl<<16 != 6649202 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fY
	cP = -2147483647
	cv = cu
	ca = 1
	cQ = ap
	cR = ax
	cS = aq
	cT = ar
	cb = cL
	cU = T
	goto j
b1:
	l9 = 4
	rf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iP = rf + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iQ) <= uint32(iP) {
		iW = l9
		f7 = iP
		goto Q
	}
	rg = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = iP
ee:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(rg+dq))))
	iR = ma + -9
	if 25 < uint32(iR) {
		goto ef
	}
	if int32(1)<<(uint(iR)%32)&8388627 != 0 {
		goto eg
	}
	if iR == 25 {
		goto eh
	}
ef:
	if ma != 125 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq + 1
	e4 = 2
	e5 = aq
	e6 = ar
	goto q
bW:
	rd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iM = rd + 1
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(iN) <= uint32(iM) {
		iO = iM
		goto ei
	}
	re = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = iM
ej:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(re+e2))))
	lZ = ea + -9
	if 23 < uint32(lZ) {
		goto aG
	}
	if int32(1)<<(uint(lZ)%32)&8388627 == 0 {
		goto aG
	}
	l7 = e2 + 1
	if iN != l7 {
		e2 = l7
		goto ej
	}
	iO = iN
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iO
	if h&255 != 0 {
		my = ap
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iO
	*(*int64)(unsafe.Add(a, uint32(d))) = 12884901889
	l8 = 255
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J&l8<<8 | ap&l8
	goto c
b2:
	q8 = *(*int32)(unsafe.Add(a, uint32(c)))
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, b+192, q8, q9, ra, n, base.B2i32(h&255 == 2))
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if rb != 0 {
		goto ek
	}
	rc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = rc
	cN = iJ
	mj = iL
	iT = iK
	goto aM
bZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f2 = f1 + 4
	do = f1 + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = f1 + 3
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = base.B2i32(uint32(dp) <= uint32(e1))
	if uint32(dp) <= uint32(e1) {
		goto K
	}
	if uint32(do) <= uint32(f2) {
		goto eb
	}
	goto K
bY:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f0 = eY + 5
	dn = eY + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	e0 = eY + 4
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q6 = base.B2i32(uint32(cM) <= uint32(e0))
	if uint32(cM) <= uint32(e0) {
		goto I
	}
	if uint32(dn) <= uint32(f0) {
		goto ec
	}
	goto I
b0:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fY = fX + 4
	dl = fX + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	eX = fX + 3
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q5 = base.B2i32(uint32(dm) <= uint32(eX))
	if uint32(dm) <= uint32(eX) {
		goto H
	}
	if uint32(dl) <= uint32(fY) {
		goto ed
	}
	goto H
ek:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if iL == -1 {
		goto ea
	}
	dt = iK
	cc = iL
	dQ = o8
	cV = iJ
	el = s
	em = t
	en = u
	eA = A
	eB = B
	eC = C
	goto m
el:
	iW = l9
	f7 = iQ
	goto Q
eg:
	mg = dq + 1
	if iQ != mg {
		dq = mg
		goto ee
	}
	goto el
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	aG = b + 192
	rh = m.G0
	Q = rh - 48
	m.G0 = Q
	mb = *(*int32)(unsafe.Add(a, uint32(c)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11299(m, Q+24, mb, f4, dq, n, 0)
	a = m.M
	tQ = *(*int64)(unsafe.Add(a, uint32(Q)+28))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(Q)+36))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = tR
	f5 = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	ri = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if ri != 1 {
		goto em
	}
	tS = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(aG))) = tT
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = f5
aO:
	m.G0 = Q + 48
	me = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if mf != -1 {
		f8 = mf
		mk = me
		f9 = ee
		ga = ec
		gb = ed
		goto aL
	}
	if ee != 2 {
		goto d5
	}
	e4 = 2
	e5 = ec
	e6 = ed
	goto q
em:
	tU = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = tV
	if uint32(f4) <= uint32(f5) {
		iS = f5
		goto aP
	}
	eb = f5
en:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(mb+eb))))
	switch rj + -9 {
	case 0, 1, 4, 23:
		goto eo
	default:
	case 49:
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(aG))) = 7
	md = eb
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = md
	goto aO
ep:
	tW = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = tX
	*(*int32)(unsafe.Add(a, uint32(aG))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eb + 1
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = iS
	*(*int32)(unsafe.Add(a, uint32(aG))) = 4
	md = iS
	goto eq
er:
	iS = f4
	goto aP
eo:
	mc = eb + 1
	if f4 != mc {
		eb = mc
		goto en
	}
	goto er
d9:
	if cN == 0 {
		iV = 1
		f6 = 0
		goto aN
	}
	iU = Fn12723(m, cN)
	a = m.M
	if iU == 0 {
		goto dY
	}
	if cN == 0 {
		goto es
	}
	base.MemoryCopy(m, iU, iT, cN)
es:
	iV = iU
	f6 = cN
	goto aN
aK:
	rq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = b + 172
	i1 = b + 192
	mn = 1
	cO = *(*int32)(unsafe.Add(a, uint32(i1)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(i1)))
	if rr != mn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = mo
	*(*int32)(unsafe.Add(a, uint32(ef))) = -1
eu:
	tY = *(*int64)(unsafe.Add(a, uint32(f)))
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(f))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = rs
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t0
	gd = b + 192
	ge = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(ge) < 9 {
		goto ev
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if mp != ge {
		i3 = mp
		goto ew
	}
	Fn11357(m, b)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i3 = rt
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i3 + 1
	ru = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mq = ru + i3<<4
	t1 = *(*int64)(unsafe.Add(a, uint32(gd)))
	*(*int64)(unsafe.Add(a, uint32(mq))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(gd)+8))
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = t2
ex:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if uint32(ry) < 9 {
		bl = d
		bm = e3
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = J
		bL = ap
		bM = ee
		bN = ec
		bO = ed
		bP = cL
		bQ = e3
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(rz) < 200 {
		bl = d
		bm = e3
		aE = f
		bn = c
		bo = n
		bp = h
		bq = e
		br = b
		bs = o
		bt = D
		bu = k
		ck = at
		bv = V
		bw = H
		bx = W
		by = X
		bz = Y
		bA = Z
		bB = aa
		bC = I
		bD = ab
		bE = p
		bF = q
		bG = r
		bH = ac
		cl = x
		cm = y
		cn = z
		bI = L
		co = cu
		bJ = b8
		bK = J
		bL = ap
		bM = ee
		bN = ec
		bO = ed
		bP = cL
		bQ = e3
		bR = T
		bS = s
		bT = t
		bU = u
		bV = b9
		bW = ay
		cp = A
		cq = B
		cr = C
		bX = N
		bY = E
		bZ = F
		b0 = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	rA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = rA
	goto c
et:
	if cO == 0 {
		i2 = mn
		goto aQ
	}
	gc = Fn12722(m, cO)
	a = m.M
	if gc == 0 {
		goto ey
	}
	if cO == 0 {
		i2 = gc
		goto aQ
	}
	base.MemoryCopy(m, gc, mo, cO)
	i2 = gc
aQ:
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(ef))) = cO
	goto eu
ey:
	Fn8633(m, 1, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	mr = b + 4
	if ge == 8 {
		goto ez
	}
	i4 = b + 132
	ms = ge
	mt = mr
eA:
	mu = mt + ms<<4
	t3 = *(*int64)(unsafe.Add(a, uint32(gd)+8))
	*(*int64)(unsafe.Add(a, uint32(mu)+8)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(gd)))
	*(*int64)(unsafe.Add(a, uint32(mu))) = t4
	rx = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = rx + 1
	goto ex
ez:
	Fn11357(m, b)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i4 = mr
	ms = rv
	mt = rw
	goto eA
d2:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	i5 = -2147483646
	e8 = T
	goto aI
d0:
	if iI != 0 {
		Fn12726(m, iH)
		a = m.M
	}
	fg = s
	fh = u
	gm = mx
	gn = mw
	fi = t
	goto v
dW:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	mC = b + 4
	if gi == 8 {
		goto eB
	}
	i7 = b + 132
	mD = gi
	mE = mC
eC:
	mF = mE + mD<<4
	t9 = *(*int64)(unsafe.Add(a, uint32(gh)+8))
	*(*int64)(unsafe.Add(a, uint32(mF)+8)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(gh)))
	*(*int64)(unsafe.Add(a, uint32(mF))) = ua
	rS = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = rS + 1
	goto dV
eB:
	Fn11357(m, b)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i7 = mC
	mD = rQ
	mE = rR
	goto eC
aR:
	if gl == 93 {
		goto dH
	}
	jg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if jg != r4 {
		goto aS
	}
	r5 = m.G0
	ds = r5 - 16
	m.G0 = ds
	jh = 4
	mX = *(*int32)(unsafe.Add(a, uint32(e)))
	r6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mY = mX << 1
	if uint32(jh) < uint32(mY) {
		goto eD
	}
	ji = jh
eE:
	Fn11339(m, ds+jh, mX, r6, ji, 8, 16)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if r7 != 1 {
		goto eF
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	Fn8633(m, r8, r9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh + 1
	jb = 0
	goto dN
dL:
	gj = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gj
	mR = 6
	if uint32(eg) <= uint32(gj) {
		fa = gj
		fb = mR
		goto C
	}
	gk = gj
eG:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(mP+gk))))
	mS = gl + -9
	if 23 < uint32(mS) {
		goto aR
	}
	if int32(1)<<(uint(mS)%32)&8388627 == 0 {
		goto aR
	}
	ja = gk + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ja
	if eg != ja {
		gk = ja
		goto eG
	}
	fa = eg
	fb = mR
	goto C
eH:
	fa = eg
	fb = mO
	goto C
dJ:
	i9 = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i9
	if eg != i9 {
		eh = i9
		goto dI
	}
	goto eH
aC:
	r3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mW = r3 + jc<<4
	ub = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(mW)+8)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(mW))) = uc
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = jc + 1
	jf = 0
	if mT == jf {
		nl = cP
		nm = jf
		pc = cv
		nn = ca
		no = cQ
		np = cR
		nq = cS
		nr = cT
		ns = cb
		nt = cU
		nu = s
		nv = t
		nw = u
		nx = jb
		pd = A
		pe = B
		pf = C
		ny = N
		goto X
	}
	nz = cP
	du = mT
	nA = jf
	pg = cv
	nB = ca
	nC = cQ
	nD = cR
	nE = cS
	nF = cT
	nG = cb
	nH = cU
	nI = s
	nJ = t
	nK = u
	nL = jb
	ph = A
	pi = B
	pj = C
	nM = N
	goto W
dO:
	je = mV
	goto dP
dQ:
	r2 = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = je
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r2
	m.G0 = dr + 16
	goto aC
aS:
	sb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mZ = sb + jg<<4
	ud = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(mZ)+8)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = ue
	m0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = jg + m0
	fU = gl
	cu = cv
	b8 = ca
	ap = cQ
	ax = cR
	aq = cS
	ar = cT
	cL = cb
	T = cU
	b9 = m0
	ay = gl
	goto bV
eD:
	ji = mY
	goto eE
eF:
	sa = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = ji
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = sa
	m.G0 = ds + 16
	goto aS
dG:
	m8 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9 + -1
	if m9 != 1 {
		goto e
	}
	Fn9647(m, b+140)
	a = m.M
	goto e
dF:
	sd = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if sd < 1 {
		goto e
	}
	se = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	Fn12725(m, se)
	a = m.M
	goto e
dE:
	if jj == 0 {
		goto e
	}
	sc = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	Fn12725(m, sc)
	a = m.M
	goto e
dC:
	m5 = jj ^ -2147483648
	goto dD
bP:
	jk = dp
	goto bQ
aa:
	fc = jk
	fd = 6
	goto x
bR:
	nb = 6
	goto bS
bT:
	nc = f2
	goto bU
bJ:
	jn = cM
	goto bK
J:
	ej = jn
	ek = 6
	goto n
bL:
	nd = 6
	goto bM
bN:
	ne = f0
	goto bO
bD:
	js = dm
	goto bE
Z:
	fe = js
	ff = 6
	goto w
bF:
	ng = 6
	goto bG
bH:
	nh = fY
	goto bI
bz:
	nU = -2147483642
	nV = 2
	if jx == 0 {
		v = d
		cf = nU
		w = f
		j = c
		aB = n
		as = h
		l = e
		g = b
		aH = o
		aC = D
		U = k
		cg = aA
		bd = at
		ch = jy
		aI = V
		aJ = H
		aK = W
		aL = X
		aM = Y
		aN = Z
		aO = aa
		aP = I
		aQ = ab
		aR = p
		aS = q
		aT = r
		aU = ac
		be = x
		bf = y
		bg = z
		aV = L
		bh = dR
		aW = cd
		aX = J
		aY = dv
		aZ = dw
		a0 = dx
		a1 = dy
		a2 = ce
		a3 = K
		a4 = dz
		a5 = dA
		a6 = dB
		a7 = dC
		a8 = dD
		a9 = ay
		bi = dS
		bj = dT
		bk = dU
		ba = nV
		bb = E
		ci = F
		bc = G
		goto b
	}
	gs = d
	gt = nU
	gu = f
	gv = c
	gw = n
	gx = h
	gy = e
	gz = b
	gA = o
	gB = D
	gC = k
	gD = aA
	hs = at
	gE = ce
	gF = cd
	gG = V
	gH = H
	gI = W
	gJ = X
	gK = Y
	gL = Z
	gM = aa
	gN = I
	gO = ab
	gP = p
	gQ = q
	gR = r
	gS = ac
	ht = x
	hu = y
	hv = z
	gT = L
	hw = dR
	gU = cd
	gV = J
	gW = dv
	gX = dw
	gY = dx
	gZ = dy
	g0 = ce
	g1 = K
	g2 = dz
	g3 = dA
	g4 = dB
	g5 = dC
	g6 = dD
	g7 = ay
	hx = dS
	hy = dT
	hz = dU
	g8 = nV
	g9 = E
	ha = F
	hb = G
	goto u
by:
	jz = 1
	nT = -2147483642
	if jx != 0 {
		gs = d
		gt = nT
		gu = f
		gv = c
		gw = n
		gx = h
		gy = e
		gz = b
		gA = o
		gB = D
		gC = k
		gD = aA
		hs = at
		gE = ce
		gF = cd
		gG = V
		gH = H
		gI = W
		gJ = X
		gK = Y
		gL = Z
		gM = aa
		gN = I
		gO = ab
		gP = p
		gQ = q
		gR = r
		gS = ac
		ht = x
		hu = y
		hv = z
		gT = L
		hw = dR
		gU = cd
		gV = J
		gW = dv
		gX = dw
		gY = dx
		gZ = dy
		g0 = ce
		g1 = K
		g2 = dz
		g3 = dA
		g4 = dB
		g5 = dC
		g6 = dD
		g7 = ay
		hx = dS
		hy = dT
		hz = dU
		g8 = jz
		g9 = E
		ha = F
		hb = G
		goto u
	}
	v = d
	cf = nT
	w = f
	j = c
	aB = n
	as = h
	l = e
	g = b
	aH = o
	aC = D
	U = k
	cg = aA
	bd = at
	ch = jz
	aI = V
	aJ = H
	aK = W
	aL = X
	aM = Y
	aN = Z
	aO = aa
	aP = I
	aQ = ab
	aR = p
	aS = q
	aT = r
	aU = ac
	be = x
	bf = y
	bg = z
	aV = L
	bh = dR
	aW = cd
	aX = J
	aY = dv
	aZ = dw
	a0 = dx
	a1 = dy
	a2 = ce
	a3 = K
	a4 = dz
	a5 = dA
	a6 = dB
	a7 = dC
	a8 = dD
	a9 = ay
	bi = dS
	bj = dT
	bk = dU
	ba = jz
	bb = E
	ci = F
	bc = G
	goto b
eI:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	Fn8571(m, 8, hn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	sZ = m.G0
	cZ = sZ - 32
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = dG
	pl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(cZ)+24)) = pl | base.I64_extend_i32_u(cZ+12)
	*(*int64)(unsafe.Add(a, uint32(cZ)+16)) = pl | base.I64_extend_i32_u(cZ+8)
	Fn8594(m, 17041635, cZ+16, 19759296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if 8 < uint32(fk) {
		goto eL
	}
	nW = 132
eM:
	nX = jB + -1
	*(*int32)(unsafe.Add(a, uint32(g+nW))) = nX
	if 8 < uint32(fk) {
		goto eN
	}
	nY = aC
eO:
	nZ = nY + nX<<4
	uf = *(*int64)(unsafe.Add(a, uint32(nZ)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(nZ)))
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = ug
	sv = *(*int32)(unsafe.Add(a, uint32(w)))
	n0 = 0
	if jA&base.B2i32(n0 < sv) != n0 {
		sw = *(*int32)(unsafe.Add(a, uint32(w)+4))
		Fn12726(m, sw)
		a = m.M
	}
	uh = *(*int64)(unsafe.Add(a, uint32(g)+200))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(g)+192))
	*(*int64)(unsafe.Add(a, uint32(w))) = ui
	n1 = *(*int32)(unsafe.Add(a, uint32(w)))
	sx = base.B2i32(n1 == -2)
	if n1 == -2 {
		goto eP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if jC != sy {
		goto aT
	}
	sz = m.G0
	dF = sz - 16
	m.G0 = dF
	jD = 4
	n2 = *(*int32)(unsafe.Add(a, uint32(U)))
	sA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n3 = n2 << 1
	if uint32(jD) < uint32(n3) {
		goto eQ
	}
	jE = jD
eR:
	Fn11339(m, dF+jD, n2, sA, jE, 8, 32)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if sB != 1 {
		goto eS
	}
	sC = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	Fn8633(m, sC, sD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	jB = st
	goto bo
eL:
	nW = 4
	goto eM
eN:
	nY = hc
	goto eO
aU:
	*(*int32)(unsafe.Add(a, uint32(ev)+16)) = oC
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = oE
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = oD
	*(*int64)(unsafe.Add(a, uint32(ev))) = 4294967297
	hd = oB
	he = ev
	jA = sx
	fj = oF
	goto bm
aV:
	if dG != 0 {
		goto eT
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 8
	sY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ox = er
	oy = sY
	oz = jQ
eU:
	oA = Fn12723(m, 20)
	a = m.M
	if oA == 0 {
		goto eI
	}
	oB = -2147483642
	ev = oA
	oC = ox
	oD = oy
	oE = oz
	oF = ov
	goto aU
k:
	if as&255 == 0 {
		goto G
	}
	if 8 < uint32(cY) {
		goto G
	}
	if int32(1)<<(uint(cY)%32)&328 == 0 {
		goto G
	}
	ov = fj
	goto aV
aW:
	if hj != 93 {
		goto bs
	}
	eu = hi
	cY = 19
	goto k
eV:
	Fn8571(m, 8, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	sX = m.G0
	cX = sX - 32
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = dE
	pk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = pk | base.I64_extend_i32_u(cX+12)
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = pk | base.I64_extend_i32_u(cX+8)
	Fn8594(m, 17041635, cX+16, 19759296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	Fn8571(m, 1, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = et + 1
	ov = 0
	goto aV
D:
	if dE != 0 {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 8
	sW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	or = eo
	os = sW
	ot = jF
e0:
	ou = Fn12723(m, 20)
	a = m.M
	if ou == 0 {
		goto e1
	}
	oB = -2147483641
	ev = ou
	oC = or
	oD = os
	oE = ot
	oF = fj
	goto aU
e2:
	on = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if on == 0 {
		goto t
	}
	oo = on
	hl = hc
e3:
	sU = *(*int32)(unsafe.Add(a, uint32(hl)))
	if !(sU < 1) {
		sV = *(*int32)(unsafe.Add(a, uint32(hl+4)))
		Fn12726(m, sV)
		a = m.M
	}
	op = oo + -1
	if op != 0 {
		oo = op
		hl = hl + 16
		goto e3
	}
	goto t
e4:
	oj = *(*int32)(unsafe.Add(a, uint32(g)+196))
	if oj == 2 {
		goto D
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(jV) <= uint32(jU) {
		om = jU
		goto e5
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+204))
	ok = *(*int32)(unsafe.Add(a, uint32(g)+200))
	sT = *(*int32)(unsafe.Add(a, uint32(j)))
	jW = jU
e6:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(sT+jW))))
	ol = jX + -9
	if 23 < uint32(ol) {
		goto aX
	}
	if int32(1)<<(uint(ol)%32)&8388627 == 0 {
		goto aX
	}
	jY = jW + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jY
	if jV != jY {
		jW = jY
		goto e6
	}
	om = jV
e5:
	if as&255 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = om
	*(*int64)(unsafe.Add(a, uint32(v))) = 25769803777
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bb & 255
	dJ = w
	aD = g
	ew = 0
	goto l
eP:
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(l)))
	if jN != sM {
		goto aY
	}
	sN = m.G0
	dH = sN - 16
	m.G0 = dH
	jO = 4
	ob = *(*int32)(unsafe.Add(a, uint32(l)))
	sO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oc = ob << 1
	if uint32(jO) < uint32(oc) {
		goto e7
	}
	jP = jO
e8:
	Fn11339(m, dH+jO, ob, sO, jP, 8, 16)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if sP != 1 {
		goto e9
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	Fn8633(m, sQ, sR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	jF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hf = jF + jC<<5
	sF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(hf)+8)) = sF
	uj = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(hf))) = uj
	*(*int32)(unsafe.Add(a, uint32(hf)+20)) = he
	*(*int32)(unsafe.Add(a, uint32(hf)+16)) = hd
	eo = jC + 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = eo
	R = g + 192
	sG = m.G0
	cj = sG - 32
	m.G0 = cj
	jG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ep) <= uint32(jG) {
		n8 = jG
		goto aZ
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(j)))
	eq = jG
fa:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(n4+eq))))
	switch n5 + -9 {
	case 0, 1, 4, 23:
		goto fb
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto fc
	case 35:
		goto fd
	default:
	}
	if n5 == 125 {
		goto fe
	}
fc:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(R))) = 9
g:
	m.G0 = cj + 32
	jL = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if jL == -1 {
		goto e4
	}
	if as&255 == 0 {
		goto ff
	}
	if uint32(jL+-3) < 4 {
		goto D
	}
	if uint32(jL+-8) <= 1 {
		goto D
	}
ff:
	sJ = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = sJ
	uo = *(*int64)(unsafe.Add(a, uint32(g)+200))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(g)+192))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = up
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	jM = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if 8 < uint32(jM) {
		goto e2
	}
	if jM == 0 {
		dK = g
		goto h
	}
	n9 = jM
	hg = g + 8
fg:
	sK = *(*int32)(unsafe.Add(a, uint32(hg+-4)))
	if !(sK < 1) {
		sL = *(*int32)(unsafe.Add(a, uint32(hg)))
		Fn12726(m, sL)
		a = m.M
	}
	oa = n9 + -1
	if oa != 0 {
		n9 = oa
		hg = hg + 16
		goto fg
	}
	dK = g
	goto h
eQ:
	jE = n3
	goto eR
eS:
	sE = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = jE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = sE
	m.G0 = dF + 16
	goto aT
a0:
	if n6 == 125 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(R))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cW
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n8
	*(*int32)(unsafe.Add(a, uint32(R))) = 4
	goto g
fi:
	n8 = ep
	goto aZ
fb:
	jK = eq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jK
	if ep != jK {
		eq = jK
		goto fa
	}
	goto fi
fe:
	*(*int64)(unsafe.Add(a, uint32(R))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eq + 1
	goto g
fd:
	jH = eq + 1
	if uint32(ep) <= uint32(jH) {
		jJ = jH
		goto a1
	}
	cW = jH
fj:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n4+cW))))
	jI = n6 + -9
	if 25 < uint32(jI) {
		goto a0
	}
	if int32(1)<<(uint(jI)%32)&8388627 != 0 {
		goto fk
	}
	if jI != 25 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cW
	Fn11300(m, cj+12, j, aB)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if sH != -1 {
		sI = *(*int32)(unsafe.Add(a, uint32(cj)+28))
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = sI
		uk = *(*int64)(unsafe.Add(a, uint32(cj)+20))
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = uk
		ul = *(*int64)(unsafe.Add(a, uint32(cj)+12))
		*(*int64)(unsafe.Add(a, uint32(R))) = ul
		goto g
	}
	um = *(*int64)(unsafe.Add(a, uint32(cj)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = um
	un = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = un
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	goto g
a1:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = jJ
	*(*int32)(unsafe.Add(a, uint32(R))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jJ
	goto g
fl:
	jJ = ep
	goto a1
fk:
	n7 = cW + 1
	if uint32(n7) < uint32(ep) {
		cW = n7
		goto fj
	}
	goto fl
fh:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(R))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cW
	goto g
aY:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	od = jQ + jN<<4
	*(*int32)(unsafe.Add(a, uint32(od)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(od))) = hd
	er = jN + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = er
	oe = 3
	jR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	es = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(es) <= uint32(jR) {
		eu = jR
		cY = oe
		goto k
	}
	of = *(*int32)(unsafe.Add(a, uint32(j)))
	et = jR
fm:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(of+et))))
	switch og + -9 {
	case 0, 1, 4, 23:
		goto fn
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto fo
	case 35:
		goto fp
	default:
	}
	if og == 93 {
		goto eY
	}
fo:
	eu = et
	cY = 8
	goto k
e7:
	jP = oc
	goto e8
e9:
	sS = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = jP
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = sS
	m.G0 = dH + 16
	goto aY
fp:
	hh = et + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hh
	oh = 6
	if uint32(es) <= uint32(hh) {
		eu = hh
		cY = oh
		goto k
	}
	hi = hh
fq:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(of+hi))))
	oi = hj + -9
	if 23 < uint32(oi) {
		goto aW
	}
	if int32(1)<<(uint(oi)%32)&8388627 == 0 {
		goto aW
	}
	jT = hi + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jT
	if es != jT {
		hi = jT
		goto fq
	}
	eu = es
	cY = oh
	goto k
fr:
	eu = es
	cY = oe
	goto k
fn:
	jS = et + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jS
	if es != jS {
		et = jS
		goto fm
	}
	goto fr
aX:
	if oj&1 == 0 {
		goto fs
	}
	hk = -1
	j0 = ok
a2:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(w))) = hk
	d = v
	fl = jX
	f = w
	c = j
	n = aB
	h = as
	e = l
	b = g
	o = aH
	D = aC
	k = U
	fm = hk
	at = bd
	V = aI
	H = aJ
	W = aK
	X = aL
	Y = aM
	Z = aN
	aa = aO
	I = aP
	ab = aQ
	p = aR
	q = aS
	r = aT
	ac = aU
	x = be
	y = bf
	z = bg
	L = aV
	au = bh
	ad = aW
	J = aX
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	K = a3
	aj = a4
	s = a5
	t = a6
	u = a7
	ak = a8
	al = a9
	A = bi
	B = bj
	C = bk
	N = ba
	E = jX
	F = fj
	G = bc
	goto R
fs:
	if dI == 0 {
		hk = 0
		j0 = 1
		goto a2
	}
	jZ = Fn12723(m, dI)
	a = m.M
	if jZ == 0 {
		goto eX
	}
	if dI == 0 {
		goto ft
	}
	base.MemoryCopy(m, jZ, ok, dI)
ft:
	hk = dI
	j0 = jZ
	goto a2
eZ:
	if uint32(eo) < uint32(dE) {
		goto eW
	}
	j1 = eo - dE
	hm = j1 << 5
	if eo == dE {
		j2 = 8
		goto fu
	}
	oq = Fn12723(m, hm)
	a = m.M
	if oq == 0 {
		goto eV
	}
	j2 = oq
fu:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dE
	if hm == 0 {
		goto fv
	}
	base.MemoryCopy(m, j2, jF+dE<<5, hm)
fv:
	or = j1
	os = j1
	ot = j2
	goto e0
e1:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	if uint32(er) < uint32(dG) {
		goto eK
	}
	j3 = er - dG
	hn = j3 << 4
	if er == dG {
		j4 = 8
		goto fw
	}
	ow = Fn12723(m, hn)
	a = m.M
	if ow == 0 {
		goto eJ
	}
	j4 = ow
fw:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dG
	if hn == 0 {
		goto fx
	}
	base.MemoryCopy(m, j4, jQ+dG<<4, hn)
fx:
	ox = j3
	oy = j3
	oz = j4
	goto eU
bt:
	oK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if oK == 0 {
		goto t
	}
	oL = oK
	hp = hc
fy:
	s3 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if !(s3 < 1) {
		s4 = *(*int32)(unsafe.Add(a, uint32(hp+4)))
		Fn12726(m, s4)
		a = m.M
	}
	oM = oL + -1
	if oM != 0 {
		oL = oM
		hp = hp + 16
		goto fy
	}
	goto t
bq:
	oQ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if oR == 0 {
		goto fz
	}
	oS = oR
	hr = oQ
fA:
	s7 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if !(s7 < 1) {
		s8 = *(*int32)(unsafe.Add(a, uint32(hr+4)))
		Fn12726(m, s8)
		a = m.M
	}
	oT = oS + -1
	if oT != 0 {
		oS = oT
		hr = hr + 16
		goto fA
	}
fz:
	Fn12726(m, oQ)
	a = m.M
	goto F
	goto F
}
func Fn12380(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, j0, b, V, bp, fh, p, fi, fj, fk, fl, f, i, j, k, cv int32
	var e, fm, ag, fn, fo, bq, cw, j1, fp, cx, j2, G, cy, br, fq, j3 int32
	var j4, fr, fs, cz, ft, j5, j6, aU, aV, ah, aW, fu, fv, fw, fx, aX int32
	var fy, cA, cB, fz, fA, fB, A, aY, H, j7, cC, j8, j9, fC, fD, fE int32
	var fF, ka, cD, cE, bs, fG, fH, ai, aj, bt, bu, kb, cF, kc, fI, fJ int32
	var kd, fK, fL, ke, fM, fN, fO, fP, fQ, fR, fS, fT, fU, B, cG, kf int32
	var fV, n, g, W, c, kg, fW, kh, cH, ki, fX, fY, fZ, f0, f1, f2 int32
	var f3, cI, cJ, f4, f5, cK, f6, cL, kj, f7, X, d, C, bv, bw, f8 int32
	var l, ak, f9, bx, by, h, ga, cM, gb, q, I, kk, kl, km, kn, ko int32
	var kp, kq, gc, gd, bz, aZ, cN, cO, ge, gf, bA, kr, ks, gg, cP, kt int32
	var bB, cQ, gh, gi, gj, gk, gl, a0, a1, gm, cR, ku, cS, gn, gp, bC int32
	var cT, gq, cU, kv, cV, cW, gr, kw, J, K, v, L, N, cX, gs, gt int32
	var kx, ky, gu, gv, gw, gx, gy, kz, kA, kB, gz, gA, al, gB, cY, gC int32
	var bD, cZ, gD, gE, kC, kD, c0, kE, a2, am, bE, kF, c1, gF, kG, kH int32
	var c2, gG, kI, kJ, gH, c3, c4, a3, c5, gI, gJ, kK, bF, c6, r, kL int32
	var a4, an, bG, kM, c7, gK, kN, kO, c8, gL, kP, kQ, gM, c9, gN, gO int32
	var kR, da, db, kS, kT, O, kU, a5, ao, bH, kV, dc, gP, kW, kX, dd int32
	var gQ, kY, kZ, gR, k0, de, gS, D, df, ap, aq, ar, bI, k1, dg, gT int32
	var k2, k3, dh, k4, gU, di, k5, k6, a6, k7, k8, gV, gW, gX, gY, gZ int32
	var k9, as, bJ, la, dj, g0, lb, lc, dk, g1, ld, le, g2, a7, g3, dl int32
	var lf, g4, g5, g6, g7, lg, g8, g9, Y, Z, at, bK, lh, ha, s, dm int32
	var hb, dn, do, au, dp, hc, dq, hd, bL, he, hf, a8, a9, hg, li, lj int32
	var bM, dr, ds, dt, lk, hh, ll, aa, av, hi, hj, hk, ba, lm, hl, hm int32
	var bN, hn, ho, du, hp, ln, dv, bO, dw, lo, dx, dy, dz, hq, dA, P int32
	var w, hr, hs, ht, hu, hv, hw, hx, aw, hy, lp, hz, dB, hA, hB, hC int32
	var hD, E, dC, hE, hF, hG, hH, hI, dD, hJ, hK, hL, hM, hN, hO, ab int32
	var hP, dE, dF, bP, lq, hQ, lr, hR, hS, ac, bQ, hT, dG, ls, hU, bb int32
	var dH, hV, hW, hX, hY, hZ, h0, bR, bS, bT, h1, h2, dI, x, t, h3 int32
	var y, dJ, lt, h4, h5, lu, h6, dK, h7, h8, bc, h9, bU, ia, ib, dL int32
	var lv, ic, id, ie, ig, lw, bd, ih, dM, ii, dN, ij, dO, ik, dP, il int32
	var o, be, ad, dQ, im, dR, lx, in, io, ip, dS, iq, bV, dT, ir, dU int32
	var ly, dV, dW, is, lz, bW, it, dX, dY, iu, iv, iw, bX, ix, Q, dZ int32
	var ax, bY, lA, d0, iy, lB, lC, d1, iz, lD, lE, lF, lG, ay, bZ, lH int32
	var d2, iA, lI, lJ, d3, iB, lK, lL, d4, b0, d5, iC, b1, d6, iD, d7 int32
	var lM, d8, d9, iE, lN, az, ea, eb, iF, bf, iG, iH, lO, aA, lP, lQ int32
	var b2, lR, lS, ec, bg, ed, iI, b3, ee, iJ, ef, lT, eg, eh, iK, lU int32
	var b4, iL, iM, lV, iN, iO, lW, ei, iP, b5, ej, iQ, lX, bh, aB, b6 int32
	var lY, ek, iR, lZ, l5, el, iS, l6, l7, iT, bi, b7, em, iU, b8, en int32
	var iV, eo, l8, ep, eq, iW, l9, er, iX, iY, ma, aC, iZ, mb, mc, es int32
	var md, me, aD, et, mf, i0, mg, b9, i1, eu, ev, i2, mh, bj, aE, ca int32
	var mi, ew, i3, mj, mk, ex, i4, ml, mm, mn, mo, aF, cb, mp, ey, i5 int32
	var mq, mr, ez, i6, ms, mt, i7, i8, u, i9, ja, jb, jc, bk, mu, eA int32
	var jd, eB, je, cc, eC, jf, eD, mv, eE, eF, jg, mw, eG, jh, ji, mx int32
	var eH, jj, eI, my, jk, bl, jl, mz, mA, jm, eJ, mB, cd, eK, bm, jn int32
	var eL, R, eM, aG, ce, mC, eN, jo, mD, mE, eO, jp, mF, mG, mH, mI int32
	var aH, cf, mJ, eP, jq, mK, mL, eQ, jr, mM, mN, mO, mP, ae, cg, mQ int32
	var eR, js, mR, mS, eS, jt, mT, mU, mV, mW, aI, ch, mX, eT, ju, mY int32
	var mZ, eU, jv, m0, m1, jw, jx, aJ, af, S, T, aK, aL, bn, ci, U int32
	var F, eV, aM, cj, m2, eW, jy, m3, m4, eX, jz, m5, m6, m7, m8, aN int32
	var ck, m9, eY, jA, jB, na, nb, eZ, jC, nc, nd, aO, cl, ne, e0, jD int32
	var jE, nf, ng, e1, jF, nh, ni, nj, nk, aP, cm, nl, e2, jG, nm, nn int32
	var e3, jH, no, np, aQ int32
	var nq, nr, jI, e4, jJ, jK, e5, jL, cn, jM, aR, co, jN, e6, e7, jO int64
	var jP, jQ, jR, ns, e8, jS, e9, nt int64
	var cp, z, nu, jT, cq, aS, jU, fa, jV, fb, aT, jW, jX, cr, cs, fc float64
	var fd, jY, jZ, bo, ct, fe, ff, fg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j4, kb, ky, kF, kH, kJ, kM, kO, kQ, kT, kV, kX, kZ, k1, k3, k5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k7, k9, la, lc, le, lh, lt, lx, lA, lC, lE, lG, lH, lJ, lL, lQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lS, lW, lY, l5, l7, mc, me, mg, mi, mk, mm, mo, mp, mr, mt, mC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mE, mG, mI, mJ, mL, mN, mP, mQ, mS, mU, mW, mX, mZ, m1, m2, m4
	_, _, _, _, _, _, _, _, _, _, _, _ = m6, m8, m9, nb, nd, ne, ng, ni, nk, nl, nn, np
	cu = 0
	j0 = m.G0
	b = j0 - 864
	m.G0 = b
	V = b + 576
	bp = V | 9
	fh = b + 574
	p = b + 40
	fi = l1
	fj = cu
	fk = cu
	fl = cu
ao:
	f = fi
	i = fj
	j = fk
	k = 0
	cv = fl
a:
	if j^2147483647 < k {
		goto b
	}
	e = k + j
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fm == 0 {
		goto ap
	}
	ag = f
	fn = fm
aq:
	fo = fn & 255
	if fo == 0 {
		goto ar
	}
	if fo != 37 {
		goto as
	}
	bq = ag
	cw = ag
at:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if j1 != 37 {
		G = bq
		cy = cw
		goto J
	}
	fp = cw + 1
	cx = bq + 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if j2 == 37 {
		bq = cx
		cw = fp
		goto at
	}
	G = cx
	cy = fp
J:
	br = cy - f
	fq = e ^ 2147483647
	if fq < br {
		goto b
	}
	if l0 == 0 {
		goto K
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j3&32 != 0 {
		goto K
	}
	j4 = Fn12645(m, f, br, l0)
	a = m.M
K:
	if br != 0 {
		f = G
		j = e
		k = br
		goto a
	}
	fr = G + 1
	fs = -1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	ft = cz + -48
	if 9 < uint32(ft) {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if j5 != 36 {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	aU = 1
	aV = G + 3
	ah = ft
	aW = j6
L:
	fu = 0
	fv = aW + -32
	if uint32(fv) <= 31 {
		goto au
	}
	A = aV
	aY = aW
	H = fu
p:
	if aY != 42 {
		goto av
	}
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	cC = j7 + -48
	if 9 < uint32(cC) {
		goto M
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if j8 != 36 {
		goto M
	}
	if l0 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cC<<2))) = 10
	fC = 0
ax:
	cD = A + 3
	cE = 1
	bs = fC
ay:
	if -1 < bs {
		n = cD
		g = cE
		W = H
		c = bs
		goto j
	}
	n = cD
	g = cE
	W = H | 8192
	c = 0 - bs
j:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kg == 46 {
		goto az
	}
	X = n
	d = -1
	C = 0
e:
	bv = X
	bw = 0
aA:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if uint32(f8+-123) < 4294967238 {
		goto f
	}
	l = bv + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bw*58+f8)+uint32(_consts[75]))))
	if uint32((ak+-1)&255) < 8 {
		bv = l
		bw = ak
		goto aA
	}
	if ak == 27 {
		goto aB
	}
	if ak == 0 {
		goto f
	}
	if ah < 0 {
		goto aC
	}
	if l0 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ah<<2))) = ak
	fi = l
	fj = g
	fk = e
	fl = cv
	goto ao
g:
	m.G0 = b + 864
	return aQ
k:
	aQ = -1
	goto g
aE:
	*(*int32)(unsafe.Add(a, _consts[76])) = 61
	goto k
b:
	goto aE
h:
	bn = aJ - af
	if bn < T {
		goto aF
	}
	ci = bn
aG:
	if S^2147483647 < ci {
		goto b
	}
	U = S + ci
	if U < c {
		goto aH
	}
	F = U
aI:
	if uint32(fq) < uint32(F) {
		goto b
	}
	eV = aK & 73728
	if eV != 0 {
		goto q
	}
	if c <= U {
		goto q
	}
	aM = F - U
	cj = 256
	m2 = base.B2i32(uint32(aM) < uint32(cj))
	if uint32(aM) < uint32(cj) {
		goto aJ
	}
	eW = cj
aK:
	if eW == 0 {
		goto aL
	}
	base.MemoryFill(m, b+48, int32(32), eW)
aL:
	if uint32(aM) < uint32(cj) {
		jz = aM
		goto aM
	}
	jy = aM
aN:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m3&32 != 0 {
		goto aO
	}
	m4 = Fn12645(m, b+48, 256, l0)
	a = m.M
aO:
	eX = jy + -256
	if 255 < uint32(eX) {
		jy = eX
		goto aN
	}
	jz = eX
aM:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m5&32 != 0 {
		goto q
	}
	m6 = Fn12645(m, b+48, jz, l0)
	a = m.M
q:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m7&32 != 0 {
		goto aP
	}
	m8 = Fn12645(m, aL, S, l0)
	a = m.M
aP:
	if eV != 65536 {
		goto r
	}
	if c <= U {
		goto r
	}
	aN = F - U
	ck = 256
	m9 = base.B2i32(uint32(aN) < uint32(ck))
	if uint32(aN) < uint32(ck) {
		goto aQ
	}
	eY = ck
aR:
	if eY == 0 {
		goto aS
	}
	jA = 48
	base.MemoryFill(m, b+jA, jA, eY)
aS:
	if uint32(aN) < uint32(ck) {
		jC = aN
		goto aT
	}
	jB = aN
aU:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if na&32 != 0 {
		goto aV
	}
	nb = Fn12645(m, b+48, 256, l0)
	a = m.M
aV:
	eZ = jB + -256
	if 255 < uint32(eZ) {
		jB = eZ
		goto aU
	}
	jC = eZ
aT:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nc&32 != 0 {
		goto r
	}
	nd = Fn12645(m, b+48, jC, l0)
	a = m.M
r:
	if T <= bn {
		goto N
	}
	aO = ci - bn
	cl = 256
	ne = base.B2i32(uint32(aO) < uint32(cl))
	if uint32(aO) < uint32(cl) {
		goto aW
	}
	e0 = cl
aX:
	if e0 == 0 {
		goto aY
	}
	jD = 48
	base.MemoryFill(m, b+jD, jD, e0)
aY:
	if uint32(aO) < uint32(cl) {
		jF = aO
		goto aZ
	}
	jE = aO
a0:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto a1
	}
	ng = Fn12645(m, b+48, 256, l0)
	a = m.M
a1:
	e1 = jE + -256
	if 255 < uint32(e1) {
		jE = e1
		goto a0
	}
	jF = e1
aZ:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nh&32 != 0 {
		goto N
	}
	ni = Fn12645(m, b+48, jF, l0)
	a = m.M
N:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nj&32 != 0 {
		goto a2
	}
	nk = Fn12645(m, af, bn, l0)
	a = m.M
a2:
	if eV != 8192 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	if c <= U {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	aP = F - U
	cm = 256
	nl = base.B2i32(uint32(aP) < uint32(cm))
	if uint32(aP) < uint32(cm) {
		goto a3
	}
	e2 = cm
a4:
	if e2 == 0 {
		goto a5
	}
	base.MemoryFill(m, b+48, int32(32), e2)
a5:
	if uint32(aP) < uint32(cm) {
		jH = aP
		goto a6
	}
	jG = aP
a7:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto a8
	}
	nn = Fn12645(m, b+48, 256, l0)
	a = m.M
a8:
	e3 = jG + -256
	if 255 < uint32(e3) {
		jG = e3
		goto a7
	}
	jH = e3
a6:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if no&32 != 0 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	np = Fn12645(m, b+48, jH, l0)
	a = m.M
	f = l
	i = g
	j = e
	k = F
	goto a
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(jx)
	aJ = p
	af = b + 39
	S = 0
	T = 1
	aK = by
	aL = 16785674
	goto h
P:
	i8 = ap + q<<26>>31&9
	if 12 < uint32(d) {
		fe = aS
		goto Q
	}
	fd = float64(1)
	u = 52 - d<<2
	if u < 1024 {
		goto a9
	}
	jY = base.F64_mul(fd, float64(8.98846567431158e+307))
	if 2047 <= uint32(u) {
		goto ba
	}
	bo = jY
	bk = u + -1023
l:
	ct = base.F64_mul(bo, base.F64_reinterpret_i64(base.I64_extend_i32_u(bk+1023)<<52))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	if mu != 45 {
		goto bb
	}
	fe = base.F64_neg(base.F64_add(ct, base.F64_sub(base.F64_neg(aS), ct)))
Q:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jd = eA >> 31
	eB = eA ^ jd - jd
	if uint32(eB) < 10 {
		eE = 12
		eF = eB
		goto bc
	}
	je = 12
	cc = eB
bd:
	eC = je + -1
	jf = 10
	eD = base.I32_div_u_s(cc, jf)
	mv = cc - eD*jf | 48
	*(*uint8)(unsafe.Add(a, uint32(eC+(b+564)))) = uint8(mv)
	if 99 < uint32(cc) {
		je = eC
		cc = eD
		goto bd
	}
	eE = eC
	eF = eD
bc:
	if eF == 0 {
		eG = eE
		goto be
	}
	jg = eE + -1
	mw = eF | 48
	*(*uint8)(unsafe.Add(a, uint32(b+564+jg))) = uint8(mw)
	eG = jg
be:
	jh = b + 564 + eG
	if eG != 12 {
		eH = jh
		goto bf
	}
	ji = jh + -1
	mx = 48
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(mx)
	eH = ji
bf:
	jj = D | 2
	eI = eH + -2
	my = q + 15
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(my)
	if eA < 0 {
		goto bg
	}
	jk = 43
bh:
	*(*uint8)(unsafe.Add(a, uint32(eH+-1))) = uint8(jk)
	bl = b + 576
	ff = fe
bi:
	jl = base.I32_trunc_sat_f64_s(ff)
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[77]))))
	mA = mz | q&32
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mA)
	fg = base.F64_mul(base.F64_sub(ff, base.F64_convert_i32_s(jl)), float64(16))
	jm = 1
	eJ = bl + jm
	if eJ-(b+576) != jm {
		cd = eJ
		goto R
	}
	if base.B2i32(h&8 == 0)&base.B2i32(d < 1)&base.F64_eq(fg, float64(0)) != 0 {
		cd = eJ
		goto R
	}
	mB = 46
	*(*uint8)(unsafe.Add(a, uint32(bl)+1)) = uint8(mB)
	cd = bl + 2
R:
	if base.F64_ne(fg, float64(0)) != 0 {
		bl = cd
		ff = fg
		goto bi
	}
	eK = V - eI
	if 2147483643-(D+eK) < d {
		goto b
	}
	bm = cd - (b + 576)
	if bm+-2 < d {
		goto bj
	}
	jn = bm
bk:
	if d != 0 {
		goto bl
	}
	eL = bm
bm:
	R = eK + jj + eL
	eM = h & 73728
	if eM != 0 {
		goto s
	}
	if c <= R {
		goto s
	}
	aG = c - R
	ce = 256
	mC = base.B2i32(uint32(aG) < uint32(ce))
	if uint32(aG) < uint32(ce) {
		goto bn
	}
	eN = ce
bo:
	if eN == 0 {
		goto bp
	}
	base.MemoryFill(m, b+608, int32(32), eN)
bp:
	if uint32(aG) < uint32(ce) {
		jp = aG
		goto bq
	}
	jo = aG
br:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mD&32 != 0 {
		goto bs
	}
	mE = Fn12645(m, b+608, 256, l0)
	a = m.M
bs:
	eO = jo + -256
	if 255 < uint32(eO) {
		jo = eO
		goto br
	}
	jp = eO
bq:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mF&32 != 0 {
		goto s
	}
	mG = Fn12645(m, b+608, jp, l0)
	a = m.M
s:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mH&32 != 0 {
		goto bt
	}
	mI = Fn12645(m, i8, jj, l0)
	a = m.M
bt:
	if eM != 65536 {
		goto t
	}
	if c <= R {
		goto t
	}
	aH = c - R
	cf = 256
	mJ = base.B2i32(uint32(aH) < uint32(cf))
	if uint32(aH) < uint32(cf) {
		goto bu
	}
	eP = cf
bv:
	if eP == 0 {
		goto bw
	}
	base.MemoryFill(m, b+608, int32(48), eP)
bw:
	if uint32(aH) < uint32(cf) {
		jr = aH
		goto bx
	}
	jq = aH
by:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mK&32 != 0 {
		goto bz
	}
	mL = Fn12645(m, b+608, 256, l0)
	a = m.M
bz:
	eQ = jq + -256
	if 255 < uint32(eQ) {
		jq = eQ
		goto by
	}
	jr = eQ
bx:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mM&32 != 0 {
		goto t
	}
	mN = Fn12645(m, b+608, jr, l0)
	a = m.M
t:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mO&32 != 0 {
		goto bA
	}
	mP = Fn12645(m, b+576, bm, l0)
	a = m.M
bA:
	ae = eL - bm
	if ae < 1 {
		goto S
	}
	cg = 256
	mQ = base.B2i32(uint32(ae) < uint32(cg))
	if uint32(ae) < uint32(cg) {
		goto bB
	}
	eR = cg
bC:
	if eR == 0 {
		goto bD
	}
	base.MemoryFill(m, b+608, int32(48), eR)
bD:
	if uint32(ae) < uint32(cg) {
		jt = ae
		goto bE
	}
	js = ae
bF:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mR&32 != 0 {
		goto bG
	}
	mS = Fn12645(m, b+608, 256, l0)
	a = m.M
bG:
	eS = js + -256
	if 255 < uint32(eS) {
		js = eS
		goto bF
	}
	jt = eS
bE:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mT&32 != 0 {
		goto S
	}
	mU = Fn12645(m, b+608, jt, l0)
	a = m.M
S:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mV&32 != 0 {
		goto bH
	}
	mW = Fn12645(m, eI, eK, l0)
	a = m.M
bH:
	if eM != 8192 {
		goto u
	}
	if c <= R {
		goto u
	}
	aI = c - R
	ch = 256
	mX = base.B2i32(uint32(aI) < uint32(ch))
	if uint32(aI) < uint32(ch) {
		goto bI
	}
	eT = ch
bJ:
	if eT == 0 {
		goto bK
	}
	base.MemoryFill(m, b+608, int32(32), eT)
bK:
	if uint32(aI) < uint32(ch) {
		jv = aI
		goto bL
	}
	ju = aI
bM:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mY&32 != 0 {
		goto bN
	}
	mZ = Fn12645(m, b+608, 256, l0)
	a = m.M
bN:
	eU = ju + -256
	if 255 < uint32(eU) {
		ju = eU
		goto bM
	}
	jv = eU
bL:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m0&32 != 0 {
		goto u
	}
	m1 = Fn12645(m, b+608, jv, l0)
	a = m.M
u:
	if R < c {
		goto bO
	}
	jw = R
bP:
	f = l
	i = g
	j = e
	k = jw
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[76])) = 28
	goto k
ap:
	if l0 != 0 {
		aQ = e
		goto g
	}
	if i != 0 {
		goto bQ
	}
	aQ = 0
	goto g
as:
	fL = ag + 1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	ag = fL
	fn = ke
	goto aq
ar:
	G = ag
	cy = ag
	goto J
au:
	fw = int32(1) << (uint(fv) % 32)
	if fw&75913 == 0 {
		A = aV
		aY = aW
		H = fu
		goto p
	}
	fx = fw
	aX = aV + 1
	fy = 0
bR:
	cA = fx | fy
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	fz = cB + -32
	if 32 <= uint32(fz) {
		A = aX
		aY = cB
		H = cA
		goto p
	}
	fA = 1
	fB = fA << (uint(fz) % 32)
	if fB&75913 != 0 {
		fx = fB
		aX = aX + fA
		fy = cA
		goto bR
	}
	A = aX
	aY = cB
	H = cA
	goto p
av:
	fG = 0
	fH = aY + -48
	if 9 < uint32(fH) {
		n = A
		g = aU
		W = H
		c = fG
		goto j
	}
	ai = A
	aj = fH
	bt = fG
T:
	if 214748364 < uint32(bt) {
		goto bS
	}
	bu = bt * 10
	kb = base.B2i32(uint32(bu^2147483647) < uint32(aj))
	if uint32(bu^2147483647) < uint32(aj) {
		goto bT
	}
	cF = bu + aj
bU:
	kc = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fI = ai + 1
	fJ = kc + -48
	if uint32(fJ) < 10 {
		ai = fI
		aj = fJ
		bt = cF
		goto T
	}
	if uint32(bu^2147483647) < uint32(aj) {
		goto b
	}
	n = fI
	g = aU
	W = H
	c = cF
	goto j
M:
	if aU != 0 {
		goto f
	}
	fD = A + 1
	if l0 != 0 {
		goto bV
	}
	fE = 0
	n = fD
	g = fE
	W = H
	c = fE
	goto j
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(l3+cC<<3)))
	fC = j9
	goto ax
bV:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF + 4
	ka = *(*int32)(unsafe.Add(a, uint32(fF)))
	cD = fD
	cE = 0
	bs = ka
	goto ay
bS:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fK = kd + -48
	if uint32(fK) < 10 {
		ai = ai + 1
		aj = fK
		bt = -1
		goto T
	}
	goto b
bT:
	cF = -1
	goto bU
bQ:
	fM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if fM != 0 {
		goto bW
	}
	B = 1
c:
	cG = B << 2
bX:
	kf = *(*int32)(unsafe.Add(a, uint32(l4+cG)))
	if kf != 0 {
		goto f
	}
	fV = cG + 4
	if fV != 40 {
		cG = fV
		goto bX
	}
	aQ = 1
	goto g
bW:
	Fn12719(m, l3+8, fM, l2)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fN == 0 {
		B = 2
		goto c
	}
	Fn12719(m, l3+16, fN, l2)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if fO == 0 {
		B = 3
		goto c
	}
	Fn12719(m, l3+24, fO, l2)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if fP == 0 {
		B = 4
		goto c
	}
	Fn12719(m, l3+32, fP, l2)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if fQ == 0 {
		B = 5
		goto c
	}
	Fn12719(m, l3+40, fQ, l2)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if fR == 0 {
		B = 6
		goto c
	}
	Fn12719(m, l3+48, fR, l2)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if fS == 0 {
		B = 7
		goto c
	}
	Fn12719(m, l3+56, fS, l2)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if fT == 0 {
		B = 8
		goto c
	}
	Fn12719(m, l3+64, fT, l2)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fU == 0 {
		B = 9
		goto c
	}
	Fn12719(m, l3+72, fU, l2)
	a = m.M
	aQ = 1
	goto g
az:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if fW != 42 {
		goto bY
	}
	kh = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	cH = kh + -48
	if 9 < uint32(cH) {
		goto U
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if ki != 36 {
		goto U
	}
	if l0 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cH<<2))) = 10
	X = n + 4
	d = 0
	C = 1
	goto e
bY:
	f1 = n + 1
	f2 = fW + -48
	if uint32(f2) <= 9 {
		goto b0
	}
	X = f1
	d = 0
	C = 1
	goto e
U:
	if g != 0 {
		goto f
	}
	fY = n + 2
	if l0 != 0 {
		goto b1
	}
	X = fY
	d = 0
	C = 1
	goto e
bZ:
	fX = *(*int32)(unsafe.Add(a, uint32(l3+cH<<3)))
	X = n + 4
	d = fX
	C = base.B2i32(-1 < fX)
	goto e
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 4
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	X = fY
	d = f0
	C = base.B2i32(-1 < f0)
	goto e
b0:
	f3 = f1
	cI = 0
	cJ = f2
b2:
	if 214748364 < uint32(cI) {
		cK = -1
		goto b3
	}
	f4 = cI * 10
	if uint32(f4^2147483647) < uint32(cJ) {
		goto b4
	}
	f5 = f4 + cJ
b5:
	cK = f5
b3:
	f6 = 1
	cL = f3 + f6
	kj = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	f7 = kj + -48
	if uint32(f7) < 10 {
		f3 = cL
		cI = cK
		cJ = f7
		goto b2
	}
	X = cL
	d = cK
	C = f6
	goto e
b4:
	f5 = -1
	goto b5
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx&32 != 0 {
		goto k
	}
	by = W & -65537
	if W&8192 != 0 {
		goto b6
	}
	h = W
b7:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bv+0))))
	cM = base.I32_extend8_s(ga)
	if ga&15 == 3 {
		goto b8
	}
	gb = cM
b9:
	if bw != 0 {
		goto ca
	}
	q = cM
cb:
	switch q + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cc
	default:
	case 2:
		goto cd
	case 18:
		goto ce
	case 23, 55:
		bz = d
		aZ = h
		cN = q
		goto V
	case 34:
		goto cf
	case 35, 40:
		goto cg
	case 44:
		goto ch
	case 45:
		goto ci
	case 46:
		goto cj
	case 47:
		goto ck
	case 50:
		goto cl
	case 52:
		goto cm
	}
	aJ = p
	af = f
	S = 0
	T = d
	aK = h
	aL = 16785674
	goto h
aB:
	if -1 < ah {
		goto f
	}
	f9 = 0
	if l0 == f9 {
		f = l
		i = g
		j = e
		k = f9
		goto a
	}
	goto v
aC:
	if l0 != 0 {
		goto cn
	}
	aQ = 0
	goto g
aD:
	nq = *(*int64)(unsafe.Add(a, uint32(l3+ah<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nq
	goto v
cn:
	Fn12719(m, b+40, ak, l2)
	a = m.M
	goto v
b6:
	h = by
	goto b7
cc:
	k0 = base.B2i32(d < 0)
	if C&k0 != 0 {
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	if -1 < base.I64_reinterpret_f64(cp) {
		goto co
	}
	z = base.F64_neg(cp)
	D = 1
	df = 0
	ap = 16785706
W:
	if base.F64_lt(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cp
	}
	aq = D + 3
	if h&8192 != 0 {
		a6 = bx
		goto w
	}
	if uint32(c) <= uint32(aq) {
		a6 = bx
		goto w
	}
	ar = c - aq
	bI = 256
	k1 = base.B2i32(uint32(ar) < uint32(bI))
	if uint32(ar) < uint32(bI) {
		goto cq
	}
	dg = bI
cr:
	if dg == 0 {
		goto cs
	}
	base.MemoryFill(m, b+608, int32(32), dg)
cs:
	if uint32(ar) < uint32(bI) {
		gU = ar
		di = bx
		goto ct
	}
	gT = ar
cu:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k2&32 != 0 {
		goto cv
	}
	k3 = Fn12645(m, b+608, 256, l0)
	a = m.M
cv:
	dh = gT + -256
	if 255 < uint32(dh) {
		gT = dh
		goto cu
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = dh
	di = k4
ct:
	if di&32 != 0 {
		a6 = di
		goto w
	}
	k5 = Fn12645(m, b+608, gU, l0)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = k6
w:
	if a6&32 != 0 {
		gV = a6
		goto cw
	}
	k7 = Fn12645(m, ap, D, l0)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = k8
cw:
	if gV&32 != 0 {
		goto cx
	}
	gW = q & 32
	if gW != 0 {
		goto cy
	}
	gX = 16985794
cz:
	if gW != 0 {
		goto cA
	}
	gY = 16989052
cB:
	if base.F64_ne(z, z) != 0 {
		goto cC
	}
	gZ = gY
cD:
	k9 = Fn12645(m, gZ, 3, l0)
	a = m.M
cx:
	if h&73728 != 8192 {
		goto x
	}
	if uint32(c) <= uint32(aq) {
		goto x
	}
	as = c - aq
	bJ = 256
	la = base.B2i32(uint32(as) < uint32(bJ))
	if uint32(as) < uint32(bJ) {
		goto cE
	}
	dj = bJ
cF:
	if dj == 0 {
		goto cG
	}
	base.MemoryFill(m, b+608, int32(32), dj)
cG:
	if uint32(as) < uint32(bJ) {
		g1 = as
		goto cH
	}
	g0 = as
cI:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lb&32 != 0 {
		goto cJ
	}
	lc = Fn12645(m, b+608, 256, l0)
	a = m.M
cJ:
	dk = g0 + -256
	if 255 < uint32(dk) {
		g0 = dk
		goto cI
	}
	g1 = dk
cH:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ld&32 != 0 {
		goto x
	}
	le = Fn12645(m, b+608, g1, l0)
	a = m.M
x:
	if uint32(aq) < uint32(c) {
		goto cK
	}
	g2 = aq
cL:
	f = l
	i = g
	j = e
	k = g2
	goto a
i:
	kU = m.G0
	a5 = kU - 256
	m.G0 = a5
	if c <= O {
		goto y
	}
	if (h^8192)&73728 != 0 {
		goto y
	}
	ao = c - O
	bH = 256
	kV = base.B2i32(uint32(ao) < uint32(bH))
	if uint32(ao) < uint32(bH) {
		goto cM
	}
	dc = bH
cN:
	if dc == 0 {
		goto cO
	}
	base.MemoryFill(m, a5, int32(32), dc)
cO:
	if uint32(ao) < uint32(bH) {
		gQ = ao
		goto cP
	}
	gP = ao
cQ:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kW&32 != 0 {
		goto cR
	}
	kX = Fn12645(m, a5, 256, l0)
	a = m.M
cR:
	dd = gP + -256
	if 255 < uint32(dd) {
		gP = dd
		goto cQ
	}
	gQ = dd
cP:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kY&32 != 0 {
		goto y
	}
	kZ = Fn12645(m, a5, gQ, l0)
	a = m.M
y:
	m.G0 = a5 + 256
	if O < c {
		goto cS
	}
	gR = O
cT:
	f = l
	i = g
	j = e
	k = gR
	goto a
X:
	a3 = 0
	c5 = c3
cU:
	gI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gI == 0 {
		r = a3
		goto Y
	}
	gJ = b + 4
	if gJ != 0 {
		goto cV
	}
	bF = 0
cW:
	if bF < 0 {
		goto k
	}
	if uint32(c4-a3) < uint32(bF) {
		r = a3
		goto Y
	}
	c6 = bF + a3
	if uint32(c6) < uint32(c4) {
		a3 = c6
		c5 = c5 + 4
		goto cU
	}
	r = c6
Y:
	if r < 0 {
		goto b
	}
	kL = m.G0
	a4 = kL - 256
	m.G0 = a4
	if c <= r {
		goto z
	}
	if h&73728 != 0 {
		goto z
	}
	an = c - r
	bG = 256
	kM = base.B2i32(uint32(an) < uint32(bG))
	if uint32(an) < uint32(bG) {
		goto cX
	}
	c7 = bG
cY:
	if c7 == 0 {
		goto cZ
	}
	base.MemoryFill(m, a4, int32(32), c7)
cZ:
	if uint32(an) < uint32(bG) {
		gL = an
		goto c0
	}
	gK = an
c1:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kN&32 != 0 {
		goto c2
	}
	kO = Fn12645(m, a4, 256, l0)
	a = m.M
c2:
	c8 = gK + -256
	if 255 < uint32(c8) {
		gK = c8
		goto c1
	}
	gL = c8
c0:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kP&32 != 0 {
		goto z
	}
	kQ = Fn12645(m, a4, gL, l0)
	a = m.M
z:
	m.G0 = a4 + 256
	if r != 0 {
		goto c3
	}
	O = 0
	goto i
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(jP)
	gH = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	c3 = gH
	c4 = -1
	goto X
ce:
	if d == 0 {
		goto c5
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kD
	c4 = d
	goto X
cd:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(jP == 0) == 0 {
		goto c4
	}
	jx = 0
	goto O
Z:
	gB = 2147483647
	if uint32(d) < uint32(gB) {
		goto c6
	}
	cY = gB
c7:
	gC = Fn12674(m, al, 0, cY)
	a = m.M
	if gC != 0 {
		goto c8
	}
	bD = cY
c9:
	cZ = al + bD
	gD = 0
	gE = 16785674
	if -1 < d {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if kC == 0 {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	goto b
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gz != 0 {
		goto da
	}
	gA = 17030154
db:
	al = gA
	goto Z
ch:
	ky = 0
	gu = *(*int32)(unsafe.Add(a, _consts[76]))
	gv = *(*int32)(unsafe.Add(a, _consts[78]))
	if gv != 0 {
		gx = gv
		goto dc
	}
	gw = 20540192
	*(*int32)(unsafe.Add(a, _consts[78])) = gw
	gx = gw
dc:
	if 76 < uint32(gu) {
		goto dd
	}
	gy = gu
de:
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[79]))))
	kA = *(*int32)(unsafe.Add(a, uint32(gx)+20))
	kB = Fn12542(m, kz+20130304, kA)
	a = m.M
	al = kB
	goto Z
cf:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	jx = kx
	goto O
d:
	if C&base.B2i32(v < 0) != 0 {
		goto b
	}
	if C != 0 {
		goto df
	}
	cX = L
dg:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jO != 0 {
		goto aa
	}
	if v != 0 {
		goto aa
	}
	aJ = p
	af = p
	S = K
	T = 0
	aK = cX
	aL = N
	goto h
m:
	if 4294967296 <= uint64(aR) {
		goto dh
	}
	cS = p
	e7 = aR
di:
	gn = base.I32_wrap_i64(e7)
	if uint64(e7) < 10 {
		cV = cS
		cW = gn
		goto dj
	}
	gp = cS
	bC = gn
dk:
	cT = gp + -1
	gq = 10
	cU = base.I32_div_u_s(bC, gq)
	kv = bC - cU*gq | 48
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(kv)
	if 99 < uint32(bC) {
		gp = cT
		bC = cU
		goto dk
	}
	cV = cT
	cW = cU
dj:
	if cW == 0 {
		J = cV
		K = a0
		v = d
		L = h
		N = a1
		goto d
	}
	gr = cV + -1
	kw = cW | 48
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(kw)
	J = gr
	K = a0
	v = d
	L = h
	N = a1
	goto d
cg:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if -1 < cn {
		goto dl
	}
	jM = 0 - cn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jM
	a0 = 1
	a1 = 16785674
	aR = jM
	goto m
cj:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jK == 0 {
		bB = p
		goto dm
	}
	gg = p
	e5 = jK
dn:
	cP = gg + -1
	kt = base.I32_wrap_i64(e5)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(kt)
	jL = int64(uint64(e5) >> 3)
	if jL != 0 {
		gg = cP
		e5 = jL
		goto dn
	}
	bB = cP
dm:
	cQ = 0
	gh = 16785674
	if h&8 == cQ {
		J = bB
		K = cQ
		v = d
		L = h
		N = gh
		goto d
	}
	gi = b + 41 - bB
	if gi < d {
		goto do
	}
	gj = gi
dp:
	J = bB
	K = cQ
	v = gj
	L = h
	N = gh
	goto d
V:
	cO = 0
	ge = 16785674
	jI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(jI == 0) == cO {
		goto dq
	}
	J = p
	K = cO
	v = bz
	L = aZ
	N = ge
	goto d
ck:
	gc = 8
	if uint32(gc) < uint32(d) {
		goto dr
	}
	gd = gc
ds:
	bz = gd
	aZ = h | 8
	cN = 120
	goto V
ci:
	I = 0
	switch bw {
	case 0:
		goto dt
	case 1:
		goto du
	case 2:
		goto dv
	case 3:
		goto dw
	case 4:
		goto dx
	default:
		f = l
		i = g
		j = e
		k = I
		goto a
	case 6:
		goto dy
	case 7:
		goto dz
	}
cm:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a0 = 0
	a1 = 16785674
	aR = nr
	goto m
b8:
	gb = cM & -45
	goto b9
ca:
	q = gb
	goto cb
dz:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(kq))) = base.I64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dy:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kp))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dx:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dw:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint16)(unsafe.Add(a, uint32(kn))) = uint16(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dv:
	km = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(km))) = base.I64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
du:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kl))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dt:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kk))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dr:
	gd = d
	goto ds
dq:
	gf = p
	e4 = jI
dA:
	bA = gf + -1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(e4)&15)+uint32(_consts[77]))))
	ks = kr | cN&32
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ks)
	jJ = int64(uint64(e4) >> 4)
	if jJ != 0 {
		gf = bA
		e4 = jJ
		goto dA
	}
	if aZ&8 == 0 {
		J = bA
		K = cO
		v = bz
		L = aZ
		N = ge
		goto d
	}
	J = bA
	K = 2
	v = bz
	L = aZ
	N = int32(uint32(cN)>>4) + 16785674
	goto d
do:
	gj = d
	goto dp
dl:
	if h&2048 != 0 {
		a0 = 1
		a1 = 16785675
		aR = cn
		goto m
	}
	gk = h & 1
	if gk != 0 {
		goto dB
	}
	gl = 16785674
dC:
	a0 = gk
	a1 = gl
	aR = cn
	goto m
dB:
	gl = 16785676
	goto dC
dh:
	gm = p
	co = aR
dD:
	cR = gm + -1
	jN = 10
	e6 = base.I64_div_u_s(co, jN)
	ku = base.I32_wrap_i64(co-e6*jN) | 48
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(ku)
	if 42949672959 < uint64(co) {
		gm = cR
		co = e6
		goto dD
	}
	cS = cR
	e7 = e6
	goto di
df:
	cX = L & -65537
	goto dg
aa:
	gs = p - J + base.B2i32(jO == 0)
	if gs < v {
		goto dE
	}
	gt = gs
dF:
	aJ = p
	af = J
	S = K
	T = gt
	aK = cX
	aL = N
	goto h
dE:
	gt = v
	goto dF
dd:
	gy = 0
	goto de
da:
	gA = gz
	goto db
c6:
	cY = d
	goto c7
c8:
	bD = gC - al
	goto c9
c5:
	c0 = 0
	kE = m.G0
	a2 = kE - 256
	m.G0 = a2
	if c <= c0 {
		goto A
	}
	if h&73728 != 0 {
		goto A
	}
	am = c - c0
	bE = 256
	kF = base.B2i32(uint32(am) < uint32(bE))
	if uint32(am) < uint32(bE) {
		goto dG
	}
	c1 = bE
dH:
	if c1 == 0 {
		goto dI
	}
	base.MemoryFill(m, a2, int32(32), c1)
dI:
	if uint32(am) < uint32(bE) {
		gG = am
		goto dJ
	}
	gF = am
dK:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kG&32 != 0 {
		goto dL
	}
	kH = Fn12645(m, a2, 256, l0)
	a = m.M
dL:
	c2 = gF + -256
	if 255 < uint32(c2) {
		gF = c2
		goto dK
	}
	gG = c2
dJ:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kI&32 != 0 {
		goto A
	}
	kJ = Fn12645(m, a2, gG, l0)
	a = m.M
A:
	m.G0 = a2 + 256
	O = c0
	goto i
dG:
	c1 = am
	goto dH
cV:
	kK = Fn12605(m, gJ, gI, 0)
	a = m.M
	bF = kK
	goto cW
cX:
	c7 = an
	goto cY
c3:
	gM = 0
	c9 = c3
dM:
	gN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gN == 0 {
		O = r
		goto i
	}
	gO = b + 4
	if gO != 0 {
		goto dN
	}
	da = 0
dO:
	db = da + gM
	if uint32(r) < uint32(db) {
		O = r
		goto i
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kS&32 != 0 {
		goto dP
	}
	kT = Fn12645(m, b+4, da, l0)
	a = m.M
dP:
	if uint32(db) < uint32(r) {
		gM = db
		c9 = c9 + 4
		goto dM
	}
	O = r
	goto i
dN:
	kR = Fn12605(m, gO, gN, 0)
	a = m.M
	da = kR
	goto dO
cM:
	dc = ao
	goto cN
cS:
	gR = c
	goto cT
co:
	if h&2048 != 0 {
		z = cp
		D = 1
		df = 0
		ap = 16785709
		goto W
	}
	de = h & 1
	if de != 0 {
		goto dQ
	}
	gS = 16785707
dR:
	z = cp
	D = de
	df = base.B2i32(de == 0)
	ap = gS
	goto W
dQ:
	gS = 16785712
	goto dR
cp:
	a7 = b + 604
	jQ = base.I64_reinterpret_f64(z)
	g3 = 2047
	dl = base.I32_wrap_i64(int64(uint64(jQ)>>52)) & g3
	if dl == g3 {
		jT = z
		goto ab
	}
	if dl != 0 {
		goto dS
	}
	if base.F64_ne(z, float64(0)) != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	cq = z
ac:
	aS = base.F64_add(cq, cq)
	if base.F64_eq(aS, float64(0)) != 0 {
		goto dU
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g4 + -1
	g5 = q | 32
	if g5 != 97 {
		goto dV
	}
	goto P
cq:
	dg = ar
	goto cr
cy:
	gX = 16890331
	goto cz
cA:
	gY = 16905829
	goto cB
cC:
	gZ = gX
	goto cD
cE:
	dj = as
	goto cF
cK:
	g2 = c
	goto cL
ad:
	bK = 0
	lh = base.B2i32(Y < bK)
	if Y < bK {
		goto dW
	}
	ha = 488
dX:
	s = b + 48 + ha
	dm = s
	fa = jU
dY:
	hb = base.I32_trunc_sat_f64_u(fa)
	*(*int32)(unsafe.Add(a, uint32(dm))) = hb
	dn = dm + 4
	jV = base.F64_mul(base.F64_sub(fa, base.F64_convert_i32_u(hb)), float64(1e+09))
	if base.F64_ne(jV, float64(0)) != 0 {
		dm = dn
		fa = jV
		goto dY
	}
	if 1 <= Y {
		goto dZ
	}
	dr = dn
	ds = s
	dt = Y
d0:
	if -1 < dt {
		P = dr
		w = ds
		hr = cv
		goto d1
	}
	lk = base.I32_div_u_s(Z+25, int32(9))
	hh = lk + 1
	ll = base.B2i32(at == 102)
	aa = dr
	av = ds
	hi = dt
d2:
	hj = 0 - hi
	hk = 9
	if uint32(hj) < uint32(hk) {
		goto d3
	}
	ba = hk
d4:
	if uint32(av) < uint32(aa) {
		goto d5
	}
	lm = *(*int32)(unsafe.Add(a, uint32(av)))
	if lm != 0 {
		goto d6
	}
	hl = 4
d7:
	bO = aa
	dw = hl
ae:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dx = lo + ba
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = dx
	dy = av + dw
	if at == 102 {
		goto d8
	}
	dz = dy
d9:
	hq = 2
	if hh < (bO-dz)>>(uint(hq)%32) {
		goto ea
	}
	dA = bO
eb:
	if dx < 0 {
		aa = dA
		av = dy
		hi = dx
		goto d2
	}
	P = dA
	w = dy
	hr = ll
d1:
	if uint32(P) <= uint32(w) {
		aw = 0
		goto af
	}
	hs = (s - w) >> 2 * 9
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ht) < 10 {
		aw = hs
		goto af
	}
	hu = 10
	hv = hs
ec:
	hw = hv + 1
	hx = hu * 10
	if uint32(hx) <= uint32(ht) {
		hu = hx
		hv = hw
		goto ec
	}
	aw = hw
af:
	if at == 102 {
		goto ed
	}
	hy = aw
ee:
	lp = base.B2i32(at == 103)
	hz = Z - hy - base.B2i32(Z != 0)&lp
	if (P-s)>>2*9+-9 <= hz {
		dI = P
		x = w
		t = aw
		h3 = hr
		goto ef
	}
	if Y < bK {
		goto eg
	}
	dB = -3604
eh:
	hA = hz + 9216
	hB = 9
	hC = base.I32_div_s(hA, hB)
	hD = hC << 2
	E = b + 48 + dB + hD
	dC = hA - hC*hB
	if 7 < dC {
		ab = 10
		goto ag
	}
	hE = 8 - dC
	hF = 7
	hG = hE & hF
	if uint32(dC+-1) < uint32(hF) {
		hK = 10
		goto ei
	}
	hH = 10
	hI = hE & -8
ej:
	dD = hH * 100000000
	hJ = hI + -8
	if hJ != 0 {
		hH = dD
		hI = hJ
		goto ej
	}
	if hG == 0 {
		ab = dD
		goto ag
	}
	hK = dD
ei:
	hL = hK
	hM = hG
ek:
	hN = hL * 10
	hO = hM + -1
	if hO != 0 {
		hL = hN
		hM = hO
		goto ek
	}
	ab = hN
ag:
	hP = E + 4
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	dF = base.I32_div_u_s(dE, ab)
	bP = dE - dF*ab
	if bP != 0 {
		goto el
	}
	if hP == P {
		bR = w
		bS = aw
		bT = E
		goto B
	}
el:
	if dF&1 != 0 {
		goto em
	}
	fb = float64(9.007199254740992e+15)
	if ab != 1000000000 {
		aT = fb
		goto C
	}
	if uint32(E) <= uint32(w) {
		aT = fb
		goto C
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if lq&1 == 0 {
		aT = fb
		goto C
	}
em:
	aT = float64(9.007199254740994e+15)
C:
	if hP == P {
		goto en
	}
	jW = float64(1.5)
eo:
	hQ = int32(uint32(ab) >> 1)
	if bP == hQ {
		goto ep
	}
	jX = float64(1.5)
eq:
	if uint32(bP) < uint32(hQ) {
		goto er
	}
	cr = jX
es:
	if df != 0 {
		cs = aT
		fc = cr
		goto ah
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if lr != 45 {
		cs = aT
		fc = cr
		goto ah
	}
	cs = base.F64_neg(aT)
	fc = base.F64_neg(cr)
ah:
	hR = dE - bP
	*(*int32)(unsafe.Add(a, uint32(E))) = hR
	if base.F64_eq(base.F64_add(cs, fc), cs) != 0 {
		bR = w
		bS = aw
		bT = E
		goto B
	}
	hS = hR + ab
	*(*int32)(unsafe.Add(a, uint32(E))) = hS
	if uint32(hS) < 1000000000 {
		bb = w
		dH = E
		goto et
	}
	ac = b + 44 + (dB + hD)
	bQ = w
eu:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
	if uint32(bQ) <= uint32(ac) {
		dG = bQ
		goto ev
	}
	hT = bQ + -4
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	dG = hT
ev:
	ls = *(*int32)(unsafe.Add(a, uint32(ac)))
	hU = ls + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hU
	if 999999999 < uint32(hU) {
		ac = ac + -4
		bQ = dG
		goto eu
	}
	bb = dG
	dH = ac + 0
et:
	hV = (s - bb) >> 2 * 9
	hW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(hW) < 10 {
		bR = bb
		bS = hV
		bT = dH
		goto B
	}
	hX = 10
	hY = hV
ew:
	hZ = hY + 1
	h0 = hX * 10
	if uint32(h0) <= uint32(hW) {
		hX = h0
		hY = hZ
		goto ew
	}
	bR = bb
	bS = hZ
	bT = dH
B:
	h1 = bT + 4
	if uint32(h1) < uint32(P) {
		goto ex
	}
	h2 = P
ey:
	dI = h2
	x = bR
	t = bS
	h3 = dF
ef:
	y = dI
	dJ = dI - s
ez:
	lt = base.B2i32(uint32(y) <= uint32(x))
	if uint32(y) <= uint32(x) {
		goto eA
	}
	h4 = -4
	h5 = y + h4
	lu = *(*int32)(unsafe.Add(a, uint32(h5)))
	if lu == 0 {
		y = h5
		dJ = dJ + h4
		goto ez
	}
eA:
	if at == 103 {
		goto eB
	}
	o = Z
	be = h & 8
	ad = q
D:
	dQ = o | be
	if dQ != 0 {
		goto eC
	}
	im = 2147483646
eD:
	if im < o {
		goto b
	}
	dR = o + base.B2i32(dQ != 0) + 1
	lx = base.B2i32(ad&-33 != 70)
	if ad&-33 != 70 {
		goto eE
	}
	if dR^2147483647 < t {
		goto b
	}
	in = 0
	if in < t {
		goto eF
	}
	io = in
eG:
	iw = io
	bX = h3
eH:
	ix = iw + dR
	if D^2147483647 < ix {
		goto b
	}
	Q = ix + D
	dZ = h & 73728
	if dZ != 0 {
		goto E
	}
	if c <= Q {
		goto E
	}
	ax = c - Q
	bY = 256
	lA = base.B2i32(uint32(ax) < uint32(bY))
	if uint32(ax) < uint32(bY) {
		goto eI
	}
	d0 = bY
eJ:
	if d0 == 0 {
		goto eK
	}
	base.MemoryFill(m, b+608, int32(32), d0)
eK:
	if uint32(ax) < uint32(bY) {
		iz = ax
		goto eL
	}
	iy = ax
eM:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lB&32 != 0 {
		goto eN
	}
	lC = Fn12645(m, b+608, 256, l0)
	a = m.M
eN:
	d1 = iy + -256
	if 255 < uint32(d1) {
		iy = d1
		goto eM
	}
	iz = d1
eL:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lD&32 != 0 {
		goto E
	}
	lE = Fn12645(m, b+608, iz, l0)
	a = m.M
E:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lF&32 != 0 {
		goto eO
	}
	lG = Fn12645(m, ap, D, l0)
	a = m.M
eO:
	if dZ != 65536 {
		goto F
	}
	if c <= Q {
		goto F
	}
	ay = c - Q
	bZ = 256
	lH = base.B2i32(uint32(ay) < uint32(bZ))
	if uint32(ay) < uint32(bZ) {
		goto eP
	}
	d2 = bZ
eQ:
	if d2 == 0 {
		goto eR
	}
	base.MemoryFill(m, b+608, int32(48), d2)
eR:
	if uint32(ay) < uint32(bZ) {
		iB = ay
		goto eS
	}
	iA = ay
eT:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lI&32 != 0 {
		goto eU
	}
	lJ = Fn12645(m, b+608, 256, l0)
	a = m.M
eU:
	d3 = iA + -256
	if 255 < uint32(d3) {
		iA = d3
		goto eT
	}
	iB = d3
eS:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lK&32 != 0 {
		goto F
	}
	lL = Fn12645(m, b+608, iB, l0)
	a = m.M
F:
	if ad&-33 != 70 {
		goto eV
	}
	if uint32(s) < uint32(x) {
		goto eW
	}
	d4 = x
eX:
	b0 = d4
eY:
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(d5) < 10 {
		d8 = 9
		d9 = d5
		goto eZ
	}
	iC = 9
	b1 = d5
e0:
	d6 = iC + -1
	iD = 10
	d7 = base.I32_div_u_s(b1, iD)
	lM = b1 - d7*iD | 48
	*(*uint8)(unsafe.Add(a, uint32(d6+(b+576)))) = uint8(lM)
	if 99 < uint32(b1) {
		iC = d6
		b1 = d7
		goto e0
	}
	d8 = d6
	d9 = d7
eZ:
	if d9 == 0 {
		az = d8
		goto e1
	}
	iE = d8 + -1
	lN = d9 | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iE))) = uint8(lN)
	az = iE
e1:
	ea = b + 576 + az
	if b0 == d4 {
		goto e2
	}
	if az < 1 {
		aA = ea
		goto n
	}
	eb = b + 576
	iF = b + 575 + az
	if uint32(eb) < uint32(iF) {
		goto e3
	}
	bf = iF
e4:
	iG = az + eb - bf
	if iG == 0 {
		aA = bf
		goto n
	}
	base.MemoryFill(m, bf, int32(48), iG)
	aA = bf
n:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lP&32 != 0 {
		goto e5
	}
	lQ = Fn12645(m, aA, bp-aA, l0)
	a = m.M
e5:
	b2 = b0 + 4
	if uint32(b2) <= uint32(s) {
		b0 = b2
		goto eY
	}
	if dQ == 0 {
		goto ai
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lR&32 != 0 {
		goto ai
	}
	lS = Fn12645(m, 17022416, 1, l0)
	a = m.M
ai:
	if 1 <= o {
		goto e6
	}
	b5 = o
G:
	ej = 9
	iQ = b5 + ej
	lX = m.G0
	bh = lX - 256
	m.G0 = bh
	if iQ <= ej {
		goto aj
	}
	aB = iQ - ej
	b6 = 256
	lY = base.B2i32(uint32(aB) < uint32(b6))
	if uint32(aB) < uint32(b6) {
		goto e7
	}
	ek = b6
e8:
	if ek == 0 {
		goto e9
	}
	base.MemoryFill(m, bh, int32(48), ek)
e9:
	if uint32(aB) < uint32(b6) {
		iS = aB
		goto fa
	}
	iR = aB
fb:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lZ&32 != 0 {
		goto fc
	}
	l5 = Fn12645(m, bh, 256, l0)
	a = m.M
fc:
	el = iR + -256
	if 255 < uint32(el) {
		iR = el
		goto fb
	}
	iS = el
fa:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l6&32 != 0 {
		goto aj
	}
	l7 = Fn12645(m, bh, iS, l0)
	a = m.M
aj:
	m.G0 = bh + 256
ak:
	if dZ != 8192 {
		goto H
	}
	if c <= Q {
		goto H
	}
	aF = c - Q
	cb = 256
	mp = base.B2i32(uint32(aF) < uint32(cb))
	if uint32(aF) < uint32(cb) {
		goto fd
	}
	ey = cb
fe:
	if ey == 0 {
		goto ff
	}
	base.MemoryFill(m, b+608, int32(32), ey)
ff:
	if uint32(aF) < uint32(cb) {
		i6 = aF
		goto fg
	}
	i5 = aF
fh:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mq&32 != 0 {
		goto fi
	}
	mr = Fn12645(m, b+608, 256, l0)
	a = m.M
fi:
	ez = i5 + -256
	if 255 < uint32(ez) {
		i5 = ez
		goto fh
	}
	i6 = ez
fg:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ms&32 != 0 {
		goto H
	}
	mt = Fn12645(m, b+608, i6, l0)
	a = m.M
H:
	if Q < c {
		goto fj
	}
	i7 = Q
fk:
	f = l
	i = g
	j = e
	k = i7
	cv = bX
	goto a
dV:
	g8 = g4 + -29
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g8
	if d < 0 {
		goto fl
	}
	g9 = d
fm:
	Y = g8
	Z = g9
	jU = base.F64_mul(aS, float64(2.68435456e+08))
	at = g5
	goto ad
dU:
	g6 = q | 32
	if g6 == 97 {
		goto P
	}
	if d < 0 {
		goto fn
	}
	g7 = d
fo:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Y = lg
	Z = g7
	jU = aS
	at = g6
	goto ad
ab:
	cq = jT
	goto ac
dS:
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl + -1022
	jT = base.F64_reinterpret_i64(jQ&-9218868437227405313 | 4602678819172646912)
	goto ab
dT:
	nu = Fn12581(m, base.F64_mul(z, float64(1.8446744073709552e+19)), a7)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = lf + -64
	cq = nu
	goto ac
fn:
	g7 = 6
	goto fo
fl:
	g9 = 6
	goto fm
dW:
	ha = bK
	goto dX
dZ:
	do = dn
	au = s
	dp = Y
fp:
	hc = 29
	if uint32(dp) < uint32(hc) {
		goto fq
	}
	dq = hc
fr:
	hd = do + -4
	if uint32(hd) < uint32(au) {
		a8 = au
		goto al
	}
	bL = hd
	jR = 0
fs:
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	e8 = ns<<(uint(base.I64_extend_i32_u(dq))%64) + jR
	jS = 1000000000
	e9 = base.I64_div_u_s(e8, jS)
	nt = e8 - e9*jS
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(nt)
	he = bL + -4
	if uint32(au) <= uint32(he) {
		bL = he
		jR = e9
		goto fs
	}
	if uint64(e8) < 1000000000 {
		a8 = au
		goto al
	}
	hf = au + -4
	*(*uint32)(unsafe.Add(a, uint32(hf))) = uint32(e9)
	a8 = hf
al:
	a9 = do
ft:
	if uint32(a9) <= uint32(a8) {
		goto fu
	}
	hg = a9 + -4
	li = *(*int32)(unsafe.Add(a, uint32(hg)))
	if li == 0 {
		a9 = hg
		goto ft
	}
fu:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bM = lj - dq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bM
	if 0 < bM {
		do = a9
		au = a8
		dp = bM
		goto fp
	}
	dr = a9
	ds = a8
	dt = bM
	goto d0
fq:
	dq = dp
	goto fr
d3:
	ba = hj
	goto d4
d5:
	hm = -1
	bN = av
	hn = 0
fv:
	ho = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = int32(uint32(ho)>>(uint(ba)%32)) + hn
	du = ho & int32(int64(hm<<(uint(ba)%32))^int64(hm)) * int32(base.Ui32(int32(1000000000))>>(uint(ba)%32))
	hp = bN + 4
	if uint32(hp) < uint32(aa) {
		bN = hp
		hn = du
		goto fv
	}
	ln = *(*int32)(unsafe.Add(a, uint32(av)))
	if ln != 0 {
		goto fw
	}
	dv = 4
fx:
	if du == 0 {
		bO = aa
		dw = dv
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	bO = aa + 4
	dw = dv
	goto ae
d6:
	hl = 0
	goto d7
fw:
	dv = 0
	goto fx
d8:
	dz = s
	goto d9
ea:
	dA = dz + hh<<(uint(hq)%32)
	goto eb
ed:
	hy = 0
	goto ee
eg:
	dB = -4092
	goto eh
en:
	jW = float64(1)
	goto eo
ep:
	jX = jW
	goto eq
er:
	cr = float64(0.5)
	goto es
ex:
	h2 = h1
	goto ey
eB:
	h6 = -1
	if Z != 0 {
		goto fy
	}
	dK = 1
fz:
	h7 = base.B2i32(t < dK) & base.B2i32(-5 < t)
	if h7 != 0 {
		goto fA
	}
	h8 = h6
fB:
	bc = h8 + dK
	if h7 != 0 {
		goto fC
	}
	h9 = -2
fD:
	bU = h9 + q
	ia = h & 8
	if ia != 0 {
		o = bc
		be = ia
		ad = bU
		goto D
	}
	ib = -9
	if uint32(y) <= uint32(x) {
		bd = ib
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	if dL == 0 {
		bd = ib
		goto I
	}
	lv = base.I32_rem_u_s(dL, int32(10))
	if lv != 0 {
		bd = 0
		goto I
	}
	ic = 0
	id = 10
fE:
	ie = ic + -1
	ig = id * 10
	lw = base.I32_rem_u_s(dL, ig)
	if lw == 0 {
		ic = ie
		id = ig
		goto fE
	}
	bd = ie
I:
	ih = dJ >> 2 * 9
	if bU&-33 != 70 {
		goto fF
	}
	dM = 0
	ii = ih + bd + -9
	if dM < ii {
		goto fG
	}
	dN = dM
fH:
	if bc < dN {
		goto fI
	}
	ij = dN
fJ:
	o = ij
	be = dM
	ad = bU
	goto D
fy:
	dK = Z
	goto fz
fA:
	h8 = t ^ h6
	goto fB
fC:
	h9 = -1
	goto fD
fF:
	dO = 0
	ik = t + ih + bd + -9
	if dO < ik {
		goto fK
	}
	dP = dO
fL:
	if bc < dP {
		goto fM
	}
	il = dP
fN:
	o = il
	be = dO
	ad = bU
	goto D
fG:
	dN = ii
	goto fH
fI:
	ij = bc
	goto fJ
fK:
	dP = ik
	goto fL
fM:
	il = bc
	goto fN
eC:
	im = 2147483645
	goto eD
eE:
	ip = t >> 31
	dS = t ^ ip - ip
	if 10 <= uint32(dS) {
		goto fO
	}
	dV = V
	dW = dS
fP:
	if dW == 0 {
		bW = dV
		goto fQ
	}
	is = dV + -1
	lz = dW | 48
	*(*uint8)(unsafe.Add(a, uint32(is))) = uint8(lz)
	bW = is
fQ:
	if 1 < V-bW {
		dX = bW
		goto fR
	}
	it = bW + (-10 - (b + 564))
	if it == 0 {
		goto fS
	}
	base.MemoryFill(m, fh, int32(48), it)
fS:
	dX = fh
fR:
	dY = dX + -2
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(ad)
	if t < 0 {
		goto fT
	}
	iu = 43
fU:
	*(*uint8)(unsafe.Add(a, uint32(dX+-1))) = uint8(iu)
	iv = V - dY
	if dR^2147483647 < iv {
		goto b
	}
	iw = iv
	bX = dY
	goto eH
eF:
	io = t
	goto eG
fO:
	iq = V
	bV = dS
fV:
	dT = iq + -1
	ir = 10
	dU = base.I32_div_u_s(bV, ir)
	ly = bV - dU*ir | 48
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(ly)
	if 99 < uint32(bV) {
		iq = dT
		bV = dU
		goto fV
	}
	dV = dT
	dW = dU
	goto fP
fT:
	iu = 45
	goto fU
eI:
	d0 = ax
	goto eJ
eP:
	d2 = ay
	goto eQ
eV:
	if o < 0 {
		eu = o
		goto am
	}
	if uint32(x) < uint32(y) {
		goto fW
	}
	iT = x + 4
fX:
	bi = o
	b7 = x
fY:
	em = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(em) < 10 {
		ep = 9
		eq = em
		goto fZ
	}
	iU = 9
	b8 = em
f0:
	en = iU + -1
	iV = 10
	eo = base.I32_div_u_s(b8, iV)
	l8 = b8 - eo*iV | 48
	*(*uint8)(unsafe.Add(a, uint32(en+(b+576)))) = uint8(l8)
	if 99 < uint32(b8) {
		iU = en
		b8 = eo
		goto f0
	}
	ep = en
	eq = eo
fZ:
	if eq == 0 {
		er = ep
		goto f1
	}
	iW = ep + -1
	l9 = eq | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iW))) = uint8(l9)
	er = iW
f1:
	iX = b + 576 + er
	if er != 9 {
		aC = iX
		goto f2
	}
	iY = iX + -1
	ma = 48
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(ma)
	aC = iY
f2:
	if b7 == x {
		goto f3
	}
	if uint32(aC) <= uint32(b+576) {
		aD = aC
		goto o
	}
	iZ = aC - (b + 576)
	if iZ == 0 {
		goto f4
	}
	base.MemoryFill(m, b+576, int32(48), iZ)
f4:
	aD = b + 576
o:
	et = bp - aD
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mf&32 != 0 {
		goto f5
	}
	if et < bi {
		goto f6
	}
	i0 = bi
f7:
	mg = Fn12645(m, aD, i0, l0)
	a = m.M
f5:
	b9 = bi - et
	i1 = b7 + 4
	if uint32(iT) <= uint32(i1) {
		eu = b9
		goto am
	}
	if -1 < b9 {
		bi = b9
		b7 = i1
		goto fY
	}
	eu = b9
am:
	ev = 18
	i2 = eu + ev
	mh = m.G0
	bj = mh - 256
	m.G0 = bj
	if i2 <= ev {
		goto an
	}
	aE = i2 - ev
	ca = 256
	mi = base.B2i32(uint32(aE) < uint32(ca))
	if uint32(aE) < uint32(ca) {
		goto f8
	}
	ew = ca
f9:
	if ew == 0 {
		goto ga
	}
	base.MemoryFill(m, bj, int32(48), ew)
ga:
	if uint32(aE) < uint32(ca) {
		i4 = aE
		goto gb
	}
	i3 = aE
gc:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mj&32 != 0 {
		goto gd
	}
	mk = Fn12645(m, bj, 256, l0)
	a = m.M
gd:
	ex = i3 + -256
	if 255 < uint32(ex) {
		i3 = ex
		goto gc
	}
	i4 = ex
gb:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ml&32 != 0 {
		goto an
	}
	mm = Fn12645(m, bj, i4, l0)
	a = m.M
an:
	m.G0 = bj + 256
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mn&32 != 0 {
		goto ak
	}
	mo = Fn12645(m, bX, V-bX, l0)
	a = m.M
	goto ak
eW:
	d4 = s
	goto eX
e2:
	if az != 9 {
		aA = ea
		goto n
	}
	iH = ea + -1
	lO = 48
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(lO)
	aA = iH
	goto n
e3:
	bf = eb
	goto e4
e6:
	if !(uint32(b2) < uint32(y)) {
		b5 = o
		goto G
	}
	ec = b2
	bg = o
ge:
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 10 <= uint32(ed) {
		goto gf
	}
	eg = bp
	eh = ed
gg:
	if eh == 0 {
		b4 = eg
		goto gh
	}
	iK = eg + -1
	lU = eh | 48
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(lU)
	b4 = iK
gh:
	if uint32(b4) <= uint32(b+576) {
		iM = b4
		goto gi
	}
	iL = b4 - (b + 576)
	if iL == 0 {
		goto gj
	}
	base.MemoryFill(m, b+576, int32(48), iL)
gj:
	iM = b + 576
gi:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lV&32 != 0 {
		goto gk
	}
	iN = 9
	if uint32(bg) < uint32(iN) {
		goto gl
	}
	iO = iN
gm:
	lW = Fn12645(m, iM, iO, l0)
	a = m.M
gk:
	ei = bg + -9
	iP = ec + 4
	if uint32(y) <= uint32(iP) {
		b5 = ei
		goto G
	}
	if 9 < bg {
		ec = iP
		bg = ei
		goto ge
	}
	b5 = ei
	goto G
gf:
	iI = bp
	b3 = ed
gn:
	ee = iI + -1
	iJ = 10
	ef = base.I32_div_u_s(b3, iJ)
	lT = b3 - ef*iJ | 48
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(lT)
	if 99 < uint32(b3) {
		iI = ee
		b3 = ef
		goto gn
	}
	eg = ee
	eh = ef
	goto gg
gl:
	iO = bg
	goto gm
e7:
	ek = aB
	goto e8
fW:
	iT = y
	goto fX
f3:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mb&32 != 0 {
		goto gp
	}
	mc = Fn12645(m, aC, 1, l0)
	a = m.M
gp:
	es = aC + 1
	if bi|be == 0 {
		aD = es
		goto o
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if md&32 != 0 {
		aD = es
		goto o
	}
	me = Fn12645(m, 17022416, 1, l0)
	a = m.M
	aD = es
	goto o
f6:
	i0 = et
	goto f7
f8:
	ew = aE
	goto f9
fd:
	ey = aF
	goto fe
fj:
	i7 = c
	goto fk
a9:
	if -1023 < u {
		bo = fd
		bk = u
		goto l
	}
	jZ = base.F64_mul(fd, float64(2.004168360008973e-292))
	if uint32(u) <= 4294965304 {
		goto gq
	}
	bo = jZ
	bk = u + 969
	goto l
ba:
	i9 = 3069
	if uint32(u) < uint32(i9) {
		goto gr
	}
	ja = i9
gs:
	bo = base.F64_mul(jY, float64(8.98846567431158e+307))
	bk = ja + -2046
	goto l
gr:
	ja = u
	goto gs
gq:
	jb = -2960
	if uint32(jb) < uint32(u) {
		goto gt
	}
	jc = jb
gu:
	bo = base.F64_mul(jZ, float64(2.004168360008973e-292))
	bk = jc + 1938
	goto l
gt:
	jc = u
	goto gu
bb:
	fe = base.F64_sub(base.F64_add(aS, ct), ct)
	goto Q
bg:
	jk = 45
	goto bh
bj:
	jn = d + 2
	goto bk
bl:
	eL = jn
	goto bm
bn:
	eN = aG
	goto bo
bu:
	eP = aH
	goto bv
bB:
	eR = ae
	goto bC
bI:
	eT = aI
	goto bJ
bO:
	jw = c
	goto bP
aF:
	ci = T
	goto aG
aH:
	F = c
	goto aI
aJ:
	eW = aM
	goto aK
aQ:
	eY = aN
	goto aR
aW:
	e0 = aO
	goto aX
a3:
	e2 = aP
	goto a4
}
