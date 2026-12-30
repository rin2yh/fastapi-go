//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p16"
	"unsafe"
)

func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dO, b, c, d, e, aB, dP, dQ, y, z, aF, aG, f, aH, dR, aI int32
	var dS, aJ, aK, dT, A, dU, aL, aM, aN, aO, dV, dW, dX, B, C, aP int32
	var aQ, g, aR, dY, aS, dZ, aT, aU, d0, D, d1, aV, aW, aX, aY, d2 int32
	var d3, d4, E, F, aZ, a0, h, a1, d5, a2, d6, a3, a4, d7, G, d8 int32
	var a5, a6, a7, a8, d9, ea, eb, H, I, a9, ba, i, bb, ec, bc, ed int32
	var bd, be, ee, J, ef, bf, bg, bh, aC, eg, eh, ei, K, L, bi, bj int32
	var j, bk, ej, bl, ek, bm, bn, el, N, em, bo, bp, bq, aD, en, eo int32
	var ep, O, P, br, bs, k, bt, eq, bu, er, bv, bw, es, Q, et, bx int32
	var by, bz, aE, eu, ev, ew, R, S, bA, bB, l, bC, ex, bD, ey, bE int32
	var bF, ez, T, eA, bG, bH, bI, bJ, eB, eC, eD, U, V, bK, bL, n int32
	var bM, eE, bN, eF, bO, bP, eG, W, eH, bQ, bR, bS, bT, eI, eJ, eK int32
	var X, Y, bU, bV, o, bW, eL, bX, eM, bY, bZ, eN, Z, eO, b0, b1 int32
	var b2, b3, eP, eQ, eR, aa, ab, b4, b5, p, b6, eS, b7, eT, b8, b9 int32
	var eU, ac, eV, ca, cb, cc, cd, eW, eX, eY, ad, ae, ce, cf, q, cg int32
	var eZ, ch, e0, ci, cj, e1, af, e2, ck, cl, cm, cn, e3, e4, e5, ag int32
	var ah, co, cp, r, cq, e6, cr, e7, cs, ct, e8, ai, e9, cu, cv, cw int32
	var cx, fa, fb, fc, aj, ak, cy, cz, s, cA, fd, cB, fe, cC, cD, ff int32
	var al, fg, cE, cF, cG, cH, fh, fi, fj, am, an, cI, cJ, t, cK, fk int32
	var cL, fl, cM, cN, fm, ao, fn, cO, cP, cQ, cR, fo, fp, fq, ap, aq int32
	var cS, cT, u, cU, fr, cV, fs, cW, cX, ft, ar, fu, cY, cZ, c0, c1 int32
	var fv, fw, fx, as, at, c2, c3, v, c4, fy, c5, fz, c6, c7, fA, au int32
	var fB, c8, c9, da, db, fC, fD, fE, av, aw, dc, dd, w, de, fF, df int32
	var fG, dg, dh, fH, ax, fI, di, dj, dk, dl, fJ, fK, fL, ay, az, dm int32
	var dn, x, do, fM, dp, fN, dq, dr, fO, aA, fP, ds, dt, du, dv, fQ int32
	var fR, fS, fT, dw, fU, fV, dx, fW, fX, dy, fY, fZ, dz, f0, f1, dA int32
	var f2, f3, dB, f4, f5, dC, f6, f7, dD, f8, f9, dE, ga, gb, dF, gc int32
	var gd, dG, ge, gf, dH, gg, gh, dI, gi, gj, dJ, gk, gl, dK, gm, gn int32
	var dL, gp, gq, dM, gr, gs, dN int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK int64
	dO = m.G0
	b = dO - 64
	m.G0 = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	switch dP {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	}
	if aB&1 != 0 {
		goto ax
	}
	switch e {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	dQ = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(dQ)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == y {
		goto ad
	}
	z = y
aA:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+z))))
	aG = aF + -9
	if 23 < uint32(aG) {
		goto aB
	}
	if int32(1)<<(uint(aG)%32)&8388627 != 0 {
		goto aC
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	Fn2907(m, b+44, b+12, aF)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aH == -1 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dR
	gt = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
q:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gr == 0 {
		goto J
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gs)
	a = m.M
J:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dN == 0 {
		goto a
	}
	Fn2925(m, dN)
	a = m.M
a:
	m.G0 = b + 64
	return
r:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dM == 0 {
		goto a
	}
	Fn2925(m, dM)
	a = m.M
	goto a
b:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gp == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gq)
	a = m.M
	goto r
s:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dL == 0 {
		goto a
	}
	Fn2925(m, dL)
	a = m.M
	goto a
c:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gm == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gn)
	a = m.M
	goto s
t:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dK == 0 {
		goto a
	}
	Fn2925(m, dK)
	a = m.M
	goto a
d:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gk == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gl)
	a = m.M
	goto t
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dJ == 0 {
		goto a
	}
	Fn2925(m, dJ)
	a = m.M
	goto a
e:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gi == 0 {
		goto u
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gj)
	a = m.M
	goto u
v:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dI == 0 {
		goto a
	}
	Fn2925(m, dI)
	a = m.M
	goto a
f:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gg == 0 {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gh)
	a = m.M
	goto v
w:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dH == 0 {
		goto a
	}
	Fn2925(m, dH)
	a = m.M
	goto a
g:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ge == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gf)
	a = m.M
	goto w
x:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dG == 0 {
		goto a
	}
	Fn2925(m, dG)
	a = m.M
	goto a
h:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gc == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gd)
	a = m.M
	goto x
y:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dF == 0 {
		goto a
	}
	Fn2925(m, dF)
	a = m.M
	goto a
i:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ga == 0 {
		goto y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gb)
	a = m.M
	goto y
z:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dE == 0 {
		goto a
	}
	Fn2925(m, dE)
	a = m.M
	goto a
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f8 == 0 {
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, f9)
	a = m.M
	goto z
A:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dD == 0 {
		goto a
	}
	Fn2925(m, dD)
	a = m.M
	goto a
k:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f6 == 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, f7)
	a = m.M
	goto A
B:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dC == 0 {
		goto a
	}
	Fn2925(m, dC)
	a = m.M
	goto a
l:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f4 == 0 {
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, f5)
	a = m.M
	goto B
aw:
	if aB&1 != 0 {
		goto aE
	}
	switch e {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fc = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fc)
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == aj {
		goto ae
	}
	ak = aj
aH:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ak))))
	cz = cy + -9
	if 23 < uint32(cz) {
		goto aI
	}
	if int32(1)<<(uint(cz)%32)&8388627 != 0 {
		goto aJ
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn2919(m, b+44, b+12, cy)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cA == -1 {
		goto aK
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fd
	gF = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA
C:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f2 == 0 {
		goto K
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, f3)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dB == 0 {
		goto a
	}
	Fn2925(m, dB)
	a = m.M
	goto a
av:
	if aB&1 != 0 {
		goto aL
	}
	switch e {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	ew = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ew)
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == R {
		goto af
	}
	S = R
aO:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2+S))))
	bB = bA + -9
	if 23 < uint32(bB) {
		goto aP
	}
	if int32(1)<<(uint(bB)%32)&8388627 != 0 {
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2913(m, b+44, b+12, bA)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bC == -1 {
		goto aR
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ex
	gz = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	ep = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ep)
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == O {
		goto ag
	}
	P = O
aT:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2+P))))
	bs = br + -9
	if 23 < uint32(bs) {
		goto aU
	}
	if int32(1)<<(uint(bs)%32)&8388627 != 0 {
		goto aV
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn2912(m, b+44, b+12, br)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bt == -1 {
		goto aW
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eq
	gy = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	ei = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ei)
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == K {
		goto ah
	}
	L = K
aY:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	bj = bi + -9
	if 23 < uint32(bj) {
		goto aZ
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	Fn2911(m, b+44, b+12, bi)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == -1 {
		goto a1
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ej
	gx = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk
	goto e
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eb = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(eb)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == H {
		goto ai
	}
	I = H
a3:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+I))))
	ba = a9 + -9
	if 23 < uint32(ba) {
		goto a4
	}
	if int32(1)<<(uint(ba)%32)&8388627 != 0 {
		goto a5
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn2910(m, b+44, b+12, a9)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == -1 {
		goto a6
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ec
	gw = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d4 = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(d4)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == E {
		goto aj
	}
	F = E
a7:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+F))))
	a0 = aZ + -9
	if 23 < uint32(a0) {
		goto a8
	}
	if int32(1)<<(uint(a0)%32)&8388627 != 0 {
		goto a9
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn2909(m, b+44, b+12, aZ)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a1 == -1 {
		goto ba
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d5
	gv = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	dX = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(dX)
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == B {
		goto ak
	}
	C = B
bb:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	aQ = aP + -9
	if 23 < uint32(aQ) {
		goto bc
	}
	if int32(1)<<(uint(aQ)%32)&8388627 != 0 {
		goto bd
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2908(m, b+44, b+12, aP)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aR == -1 {
		goto be
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dY
	gu = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	goto b
ax:
	switch e {
	default:
		goto a2
	case 1:
		goto aX
	case 2:
		goto aS
	}
aD:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if dS != 0 {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aK) <= uint32(aJ) {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = aJ
bf:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+A))))
	aL = dU + -9
	if 23 < uint32(aL) {
		goto bg
	}
	if int32(1)<<(uint(aL)%32)&8388627 != 0 {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto q
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto q
aC:
	aI = z + 1
	if l3 != aI {
		z = aI
		goto aA
	}
	goto ad
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	dV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dV == 0 {
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, dW)
	a = m.M
	goto J
bh:
	aO = A + 1
	if aK != aO {
		A = aO
		goto bf
	}
	goto L
be:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if dZ != 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aU) <= uint32(aT) {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aT
bi:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+D))))
	aV = d1 + -9
	if 23 < uint32(aV) {
		goto bj
	}
	if int32(1)<<(uint(aV)%32)&8388627 != 0 {
		goto bk
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto b
bd:
	aS = C + 1
	if l3 != aS {
		C = aS
		goto bb
	}
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d2 == 0 {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, d3)
	a = m.M
	goto r
bk:
	aY = D + 1
	if aU != aY {
		D = aY
		goto bi
	}
	goto M
ba:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if d6 != 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a4) <= uint32(a3) {
		goto N
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = a3
bl:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+G))))
	a5 = d8 + -9
	if 23 < uint32(a5) {
		goto bm
	}
	if int32(1)<<(uint(a5)%32)&8388627 != 0 {
		goto bn
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto c
a9:
	a2 = F + 1
	if l3 != a2 {
		F = a2
		goto a7
	}
	goto aj
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d9 == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, ea)
	a = m.M
	goto s
bn:
	a8 = G + 1
	if a4 != a8 {
		G = a8
		goto bl
	}
	goto N
a6:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ed != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(be) <= uint32(bd) {
		goto O
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = bd
bo:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+J))))
	bf = ef + -9
	if 23 < uint32(bf) {
		goto bp
	}
	if int32(1)<<(uint(bf)%32)&8388627 != 0 {
		goto bq
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	goto d
a5:
	bc = I + 1
	if l3 != bc {
		I = bc
		goto a3
	}
	goto ai
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eg == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eh)
	a = m.M
	goto t
bq:
	aC = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	if be != aC {
		J = aC
		goto bo
	}
	goto O
a1:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ek != 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bn) <= uint32(bm) {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = bm
br:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+N))))
	bo = em + -9
	if 23 < uint32(bo) {
		goto bs
	}
	if int32(1)<<(uint(bo)%32)&8388627 != 0 {
		goto bt
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	goto e
a0:
	bl = L + 1
	if l3 != bl {
		L = bl
		goto aY
	}
	goto ah
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	en = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if en == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eo)
	a = m.M
	goto u
bt:
	aD = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	if bn != aD {
		N = aD
		goto br
	}
	goto P
aW:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if er != 0 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bw) <= uint32(bv) {
		goto Q
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = bv
bu:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+Q))))
	bx = et + -9
	if 23 < uint32(bx) {
		goto bv
	}
	if int32(1)<<(uint(bx)%32)&8388627 != 0 {
		goto bw
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	goto f
aV:
	bu = P + 1
	if l3 != bu {
		P = bu
		goto aT
	}
	goto ag
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eu == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, ev)
	a = m.M
	goto v
bw:
	aE = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	if bw != aE {
		Q = aE
		goto bu
	}
	goto Q
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e5 = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(e5)
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == ag {
		goto al
	}
	ah = ag
by:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ah))))
	cp = co + -9
	if 23 < uint32(cp) {
		goto bz
	}
	if int32(1)<<(uint(cp)%32)&8388627 != 0 {
		goto bA
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn2918(m, b+44, b+12, co)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cq == -1 {
		goto bB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e6
	gE = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = cq
	goto l
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eY = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(eY)
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == ad {
		goto am
	}
	ae = ad
bD:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ae))))
	cf = ce + -9
	if 23 < uint32(cf) {
		goto bE
	}
	if int32(1)<<(uint(cf)%32)&8388627 != 0 {
		goto bF
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn2917(m, b+44, b+12, ce)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cg == -1 {
		goto bG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eZ
	gD = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	goto k
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eR = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(eR)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == aa {
		goto an
	}
	ab = aa
bI:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ab))))
	b5 = b4 + -9
	if 23 < uint32(b5) {
		goto bJ
	}
	if int32(1)<<(uint(b5)%32)&8388627 != 0 {
		goto bK
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn2916(m, b+44, b+12, b4)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b6 == -1 {
		goto bL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eS
	gC = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	goto j
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eK = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(eK)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == X {
		goto ao
	}
	Y = X
bM:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	bV = bU + -9
	if 23 < uint32(bV) {
		goto bN
	}
	if int32(1)<<(uint(bV)%32)&8388627 != 0 {
		goto bO
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn2915(m, b+44, b+12, bU)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bW == -1 {
		goto bP
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eL
	gB = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eD = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(eD)
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == U {
		goto ap
	}
	V = U
bQ:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2+V))))
	bL = bK + -9
	if 23 < uint32(bL) {
		goto bR
	}
	if int32(1)<<(uint(bL)%32)&8388627 != 0 {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	Fn2914(m, b+44, b+12, bK)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bM == -1 {
		goto bT
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eE
	gA = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	goto h
aL:
	switch e {
	default:
		goto bH
	case 1:
		goto bC
	case 2:
		goto bx
	}
aR:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ey != 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bF) <= uint32(bE) {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = bE
bU:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+T))))
	bG = eA + -9
	if 23 < uint32(bG) {
		goto bV
	}
	if int32(1)<<(uint(bG)%32)&8388627 != 0 {
		goto bW
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto g
aQ:
	bD = S + 1
	if l3 != bD {
		S = bD
		goto aO
	}
	goto af
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eB == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eC)
	a = m.M
	goto w
bW:
	bJ = T + 1
	if bF != bJ {
		T = bJ
		goto bU
	}
	goto R
bT:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if eF != 0 {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bP) <= uint32(bO) {
		goto S
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = bO
bX:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+W))))
	bQ = eH + -9
	if 23 < uint32(bQ) {
		goto bY
	}
	if int32(1)<<(uint(bQ)%32)&8388627 != 0 {
		goto bZ
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto h
bS:
	bN = V + 1
	if l3 != bN {
		V = bN
		goto bQ
	}
	goto ap
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eI == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eJ)
	a = m.M
	goto x
bZ:
	bT = W + 1
	if bP != bT {
		W = bT
		goto bX
	}
	goto S
bP:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if eM != 0 {
		goto T
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bZ) <= uint32(bY) {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = bY
b0:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+Z))))
	b0 = eO + -9
	if 23 < uint32(b0) {
		goto b1
	}
	if int32(1)<<(uint(b0)%32)&8388627 != 0 {
		goto b2
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto i
bO:
	bX = Y + 1
	if l3 != bX {
		Y = bX
		goto bM
	}
	goto ao
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	eP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eP == 0 {
		goto y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eQ)
	a = m.M
	goto y
b2:
	b3 = Z + 1
	if bZ != b3 {
		Z = b3
		goto b0
	}
	goto T
bL:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if eT != 0 {
		goto U
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(b9) <= uint32(b8) {
		goto U
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = b8
b3:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+ac))))
	ca = eV + -9
	if 23 < uint32(ca) {
		goto b4
	}
	if int32(1)<<(uint(ca)%32)&8388627 != 0 {
		goto b5
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto j
bK:
	b7 = ab + 1
	if l3 != b7 {
		ab = b7
		goto bI
	}
	goto an
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eW == 0 {
		goto z
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, eX)
	a = m.M
	goto z
b5:
	cd = ac + 1
	if b9 != cd {
		ac = cd
		goto b3
	}
	goto U
bG:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if e0 != 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cj) <= uint32(ci) {
		goto V
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = ci
b6:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+af))))
	ck = e2 + -9
	if 23 < uint32(ck) {
		goto b7
	}
	if int32(1)<<(uint(ck)%32)&8388627 != 0 {
		goto b8
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto k
bF:
	ch = ae + 1
	if l3 != ch {
		ae = ch
		goto bD
	}
	goto am
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e3 == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, e4)
	a = m.M
	goto A
b8:
	cn = af + 1
	if cj != cn {
		af = cn
		goto b6
	}
	goto V
bB:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if e7 != 0 {
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ct) <= uint32(cs) {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = cs
b9:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+ai))))
	cu = e9 + -9
	if 23 < uint32(cu) {
		goto ca
	}
	if int32(1)<<(uint(cu)%32)&8388627 != 0 {
		goto cb
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto l
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto l
bA:
	cr = ah + 1
	if l3 != cr {
		ah = cr
		goto by
	}
	goto al
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fa == 0 {
		goto B
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fb)
	a = m.M
	goto B
cb:
	cx = ai + 1
	if ct != cx {
		ai = cx
		goto b9
	}
	goto W
D:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dA == 0 {
		goto a
	}
	Fn2925(m, dA)
	a = m.M
	goto a
m:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f0 == 0 {
		goto D
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, f1)
	a = m.M
	goto D
E:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dz == 0 {
		goto a
	}
	Fn2925(m, dz)
	a = m.M
	goto a
n:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fY == 0 {
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fZ)
	a = m.M
	goto E
F:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dy == 0 {
		goto a
	}
	Fn2925(m, dy)
	a = m.M
	goto a
o:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fW == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fX)
	a = m.M
	goto F
G:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dx == 0 {
		goto a
	}
	Fn2925(m, dx)
	a = m.M
	goto a
p:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fU == 0 {
		goto G
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fV)
	a = m.M
	goto G
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fL = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fL)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == ay {
		goto aq
	}
	az = ay
cd:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+az))))
	dn = dm + -9
	if 23 < uint32(dn) {
		goto ce
	}
	if int32(1)<<(uint(dn)%32)&8388627 != 0 {
		goto cf
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	Fn2924(m, b+44, b+12, dm)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if do == -1 {
		goto cg
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fM
	gK = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = do
H:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fS == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fT)
	a = m.M
X:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dw == 0 {
		goto a
	}
	Fn2925(m, dw)
	a = m.M
	goto a
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fE = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fE)
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == av {
		goto ar
	}
	aw = av
ci:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aw))))
	dd = dc + -9
	if 23 < uint32(dd) {
		goto cj
	}
	if int32(1)<<(uint(dd)%32)&8388627 != 0 {
		goto ck
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn2923(m, b+44, b+12, dc)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	de = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if de == -1 {
		goto cl
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fF
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = de
	goto p
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fx = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fx)
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == as {
		goto as
	}
	at = as
cn:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+at))))
	c3 = c2 + -9
	if 23 < uint32(c3) {
		goto co
	}
	if int32(1)<<(uint(c3)%32)&8388627 != 0 {
		goto cp
	}
co:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	Fn2922(m, b+44, b+12, c2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c4 == -1 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fy
	gI = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fq = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fq)
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == ap {
		goto at
	}
	aq = ap
cr:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aq))))
	cT = cS + -9
	if 23 < uint32(cT) {
		goto cs
	}
	if int32(1)<<(uint(cT)%32)&8388627 != 0 {
		goto ct
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn2921(m, b+44, b+12, cS)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cU == -1 {
		goto cu
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fr
	gH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = cU
	goto n
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	fj = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(fj)
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	if l3 == am {
		goto au
	}
	an = am
cv:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+an))))
	cJ = cI + -9
	if 23 < uint32(cJ) {
		goto cw
	}
	if int32(1)<<(uint(cJ)%32)&8388627 != 0 {
		goto cx
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	Fn2920(m, b+44, b+12, cI)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cK == -1 {
		goto cy
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fk
	gG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	goto m
aE:
	switch e {
	default:
		goto cm
	case 1:
		goto ch
	case 2:
		goto cc
	}
aK:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fe != 0 {
		goto Y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cD) <= uint32(cC) {
		goto Y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = cC
cz:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+al))))
	cE = fg + -9
	if 23 < uint32(cE) {
		goto cA
	}
	if int32(1)<<(uint(cE)%32)&8388627 != 0 {
		goto cB
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto C
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto C
aJ:
	cB = ak + 1
	if l3 != cB {
		ak = cB
		goto aH
	}
	goto ae
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fh == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fi)
	a = m.M
	goto K
cB:
	cH = al + 1
	if cD != cH {
		al = cH
		goto cz
	}
	goto Y
cy:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fl != 0 {
		goto Z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cN) <= uint32(cM) {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = cM
cC:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+ao))))
	cO = fn + -9
	if 23 < uint32(cO) {
		goto cD
	}
	if int32(1)<<(uint(cO)%32)&8388627 != 0 {
		goto cE
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto m
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto m
cx:
	cL = an + 1
	if l3 != cL {
		an = cL
		goto cv
	}
	goto au
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	fo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fo == 0 {
		goto D
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fp)
	a = m.M
	goto D
cE:
	cR = ao + 1
	if cN != cR {
		ao = cR
		goto cC
	}
	goto Z
cu:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fs != 0 {
		goto aa
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cX) <= uint32(cW) {
		goto aa
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = cW
cF:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+ar))))
	cY = fu + -9
	if 23 < uint32(cY) {
		goto cG
	}
	if int32(1)<<(uint(cY)%32)&8388627 != 0 {
		goto cH
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto n
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto n
ct:
	cV = aq + 1
	if l3 != cV {
		aq = cV
		goto cr
	}
	goto at
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	fv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fv == 0 {
		goto E
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fw)
	a = m.M
	goto E
cH:
	c1 = ar + 1
	if cX != c1 {
		ar = c1
		goto cF
	}
	goto aa
cq:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fz != 0 {
		goto ab
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c7) <= uint32(c6) {
		goto ab
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = c6
cI:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA+au))))
	c8 = fB + -9
	if 23 < uint32(c8) {
		goto cJ
	}
	if int32(1)<<(uint(c8)%32)&8388627 != 0 {
		goto cK
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto o
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto o
cp:
	c5 = at + 1
	if l3 != c5 {
		at = c5
		goto cn
	}
	goto as
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	fC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fC == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fD)
	a = m.M
	goto F
cK:
	db = au + 1
	if c7 != db {
		au = db
		goto cI
	}
	goto ab
cl:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fG != 0 {
		goto ac
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dh) <= uint32(dg) {
		goto ac
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = dg
cL:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+ax))))
	di = fI + -9
	if 23 < uint32(di) {
		goto cM
	}
	if int32(1)<<(uint(di)%32)&8388627 != 0 {
		goto cN
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto p
ck:
	df = aw + 1
	if l3 != df {
		aw = df
		goto ci
	}
	goto ar
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fJ == 0 {
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fK)
	a = m.M
	goto G
cN:
	dl = ax + 1
	if dh != dl {
		ax = dl
		goto cL
	}
	goto ac
cg:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fN != 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dr) <= uint32(dq) {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = dq
cO:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+aA))))
	ds = fP + -9
	if 23 < uint32(ds) {
		goto cP
	}
	if int32(1)<<(uint(ds)%32)&8388627 != 0 {
		goto cQ
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto H
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto H
cf:
	dp = az + 1
	if l3 != dp {
		az = dp
		goto cd
	}
	goto aq
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fQ == 0 {
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, fR)
	a = m.M
	goto X
cQ:
	dv = aA + 1
	if dr != dv {
		aA = dv
		goto cO
	}
	goto I
	goto I
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var fN, b, ea, c1, dB, dC, dD, eb, fO, ec, ed, b5, ee, fP, fQ, ef int32
	var eg, eh, dE, dF, fR, fS, ei, fT, dG, fU, fV, fW, ej, fX, bZ, fY int32
	var fZ, dH, a0, cH, c2, dI, f0, ek, f1, f2, el, em, dJ, en, c3, dK int32
	var f3, eo, dL, dM, b6, c4, ep, eq, er, es, b7, f4, et, f5, dN, f6 int32
	var f7, f8, eu, f9, b0, ev, ew, dO, ex, ga, gb, gc, dP, gd, ey, dQ int32
	var dR, dS, ez, eA, dT, eB, eC, c5, dU, dV, eD, dW, ge, dX, eE, gf int32
	var gg, gh, eF, gi, G, gj, gk, eG, gl, dY, gm, gn, gp, eH, gq, c6 int32
	var gr, gs, c7, c8, dZ, a1, cI, c9, d0, gt, eI, gu, gv, eJ, eK, d1 int32
	var eL, da, d2, gw, eM, eN, gx, eO, gy, d3, gz, gA, gB, eP, gC, b1 int32
	var eQ, gD, gE, gF, eR, eS, gG, cJ, eT, gH, gI, d4, b2, eU, F, I int32
	var H, eV, eW, db, eX, eY, eZ, gJ, gK, cK, e0, a2, cL, b3, e1, e2 int32
	var d5, gL, gM, gN, dc, e3, e4, gO, e5, cM, e6, e7, dd, gP, e8, gQ int32
	var gR, gS, e9, fa, cN, fb, fc, fd, fe, gT, gU int32
	var cO, cP, c, d, e, f, g, h, i, ab, a3, ac, de, ff, ad, a4 int64
	var fg, ae, a5, J, af, df, a6, dg, fh, ag, a7, fi, ah, a8, K, a9 int64
	var ai, ba, aj, bb, L, bc, ak, bd, al, be, N, bf, gV, gW, gX, gY int64
	var gZ, g0, g1, fj, fk, g2, cQ, cR, j, k, l, n, o, p, q, am int64
	var bg, an, dh, fl, ao, bh, fm, ap, bi, O, aq, di, bj, dj, fn, ar int64
	var bk, fo, as, bl, P, bm, at, bn, au, bo, Q, bp, av, bq, aw, br int64
	var R, bs, d6, g3, fp, fq, dk, g4, g5, fr, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, ax, cS, cT, r, s, t, u, v, w, x, ay, bt int64
	var az, dl, fs, aA, bu, ft, aB, bv, S, dm, bw, dn, fu, aC, bx, fv int64
	var aD, by, T, bz, aE, bA, aF, bB, U, bC, aG, bD, aH, bE, V, bF int64
	var hg, hh, hi, hj, hk, hl, fw, hm, cU, cV, y, z, A, B, C, D int64
	var E, aI, bG, aJ, do, fx, aK, bH, fy, aL, bI, W, aM, dp, bJ, dq int64
	var fz, aN, bK, fA, aO, bL, X, bM, aP, bN, aQ, bO, Y, bP, aR, bQ int64
	var aS, bR, Z, bS, hn, ho, hp, hq, hr, d7, fB, fC, hs, ht, hu, hv int64
	var dr, ds, cW, cX, b8, b9, ca, cb, cc, cd, ce, cY, cZ, bT, hw, hx int64
	var hy, aT, cf, cg, ch, ci, cj, ck, cl, hz, hA, aU, bU, hB, fD, hC int64
	var aV, cm, cn, co, cp, cq, cr, cs, fE, hD, aW, bV, fF, fG, hE, aX int64
	var ct, cu, cv, cw, cx, cy, cz, hF, aY, bW, fH, b4, c0, dt, du, dv int64
	var dw, dx, dy, dz, bX, aZ, cA, cB, cC, cD, cE, cF, cG, aa, bY, fI int64
	var fJ, d8, fK, fL, dA, fM, d9, hG, hH, hI, hJ, hK, hL, hM int64
	_, _, _ = gd, gG, gK
	fN = m.G0
	b = fN - 736
	m.G0 = b
	ea = l2 * 76
	c1 = l1 + ea
	dB = l1 + 4
	dC = ea
	dD = l1
f:
	if dC == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(dD)+28))
	if uint32(eb) < 2 {
		ec = eb
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(dB)))
	ec = fO
h:
	ed = 76
	if ec == 0 {
		dB = dB + ed
		dC = dC + -76
		dD = dD + ed
		goto f
	}
	b5 = l1
i:
	ee = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	if uint32(ee) < 2 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ef = fP
	eg = fQ
k:
	eh = b5 + 76
	dE = ef * 24
	dF = eg
l:
	if dE == 0 {
		goto m
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	if fR == 0 {
		dE = dE + -24
		dF = dF + 24
		goto l
	}
	fS = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[0])))
	if ei != 0 {
		dG = ei
		goto n
	}
	fT = Fn267(m)
	a = m.M
	dG = fT
n:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(dG)))
	ej = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	if ej != 0 {
		bZ = ej
		goto o
	}
	fX = Fn268(m)
	a = m.M
	bZ = fX
o:
	fY = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, fW)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(bZ+8)))
	cP = cO ^ base.I64_extend_i32_u(fZ)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	ab = -6364136223846793006
	a3 = (cP<<(uint(c)%64) | cP&d<<(uint(e)%64) | (cP&f<<(uint(g)%64) | cP&h<<(uint(i)%64)) | (int64(uint64(cO)>>(uint(i)%64))&h | int64(uint64(cO)>>(uint(g)%64))&f | (int64(uint64(cO)>>(uint(e)%64))&d | int64(uint64(cO)>>(uint(c)%64))))) * ab
	ac = 3278503208170049880
	de = a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a3)>>(uint(i)%64))&h | int64(uint64(a3)>>(uint(g)%64))&f | (int64(uint64(a3)>>(uint(e)%64))&d | int64(uint64(a3)>>(uint(c)%64)))) ^ cP*ac
	ff = *(*int64)(unsafe.Add(a, uint32(bZ)+56))
	ad = de ^ ff
	a4 = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * ab
	fg = *(*int64)(unsafe.Add(a, uint32(bZ)+32))
	ae = ad*ac ^ (a4<<(uint(c)%64) | a4&d<<(uint(e)%64) | (a4&f<<(uint(g)%64) | a4&h<<(uint(i)%64)) | (int64(uint64(a4)>>(uint(i)%64))&h | int64(uint64(a4)>>(uint(g)%64))&f | (int64(uint64(a4)>>(uint(e)%64))&d | int64(uint64(a4)>>(uint(c)%64))))) ^ fg
	a5 = (ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64))))) * ab
	J = a5<<(uint(c)%64) | a5&d<<(uint(e)%64) | (a5&f<<(uint(g)%64) | a5&h<<(uint(i)%64)) | (int64(uint64(a5)>>(uint(i)%64))&h | int64(uint64(a5)>>(uint(g)%64))&f | (int64(uint64(a5)>>(uint(e)%64))&d | int64(uint64(a5)>>(uint(c)%64)))) ^ ae*ac
	af = *(*int64)(unsafe.Add(a, uint32(bZ)))
	df = af ^ -1
	a6 = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * df
	dg = af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_rotl(a6<<(uint(c)%64)|a6&d<<(uint(e)%64)|(a6&f<<(uint(g)%64)|a6&h<<(uint(i)%64))|(int64(uint64(a6)>>(uint(i)%64))&h|int64(uint64(a6)>>(uint(g)%64))&f|(int64(uint64(a6)>>(uint(e)%64))&d|int64(uint64(a6)>>(uint(c)%64))))^J*dg, J)
	fh = *(*int64)(unsafe.Add(a, uint32(bZ)+48))
	ag = de ^ fh
	a7 = (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))) * ab
	fi = *(*int64)(unsafe.Add(a, uint32(bZ)+40))
	ah = ag*ac ^ (a7<<(uint(c)%64) | a7&d<<(uint(e)%64) | (a7&f<<(uint(g)%64) | a7&h<<(uint(i)%64)) | (int64(uint64(a7)>>(uint(i)%64))&h | int64(uint64(a7)>>(uint(g)%64))&f | (int64(uint64(a7)>>(uint(e)%64))&d | int64(uint64(a7)>>(uint(c)%64))))) ^ fi
	a8 = (ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) * ab
	K = a8<<(uint(c)%64) | a8&d<<(uint(e)%64) | (a8&f<<(uint(g)%64) | a8&h<<(uint(i)%64)) | (int64(uint64(a8)>>(uint(i)%64))&h | int64(uint64(a8)>>(uint(g)%64))&f | (int64(uint64(a8)>>(uint(e)%64))&d | int64(uint64(a8)>>(uint(c)%64)))) ^ ah*ac
	a9 = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = base.I64_rotl(a9<<(uint(c)%64)|a9&d<<(uint(e)%64)|(a9&f<<(uint(g)%64)|a9&h<<(uint(i)%64))|(int64(uint64(a9)>>(uint(i)%64))&h|int64(uint64(a9)>>(uint(g)%64))&f|(int64(uint64(a9)>>(uint(e)%64))&d|int64(uint64(a9)>>(uint(c)%64))))^K*dg, K)
	ai = de ^ fi
	ba = (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) * ab
	aj = ff ^ (ai*ac ^ (ba<<(uint(c)%64) | ba&d<<(uint(e)%64) | (ba&f<<(uint(g)%64) | ba&h<<(uint(i)%64)) | (int64(uint64(ba)>>(uint(i)%64))&h | int64(uint64(ba)>>(uint(g)%64))&f | (int64(uint64(ba)>>(uint(e)%64))&d | int64(uint64(ba)>>(uint(c)%64))))))
	bb = (aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64))))) * ab
	L = bb<<(uint(c)%64) | bb&d<<(uint(e)%64) | (bb&f<<(uint(g)%64) | bb&h<<(uint(i)%64)) | (int64(uint64(bb)>>(uint(i)%64))&h | int64(uint64(bb)>>(uint(g)%64))&f | (int64(uint64(bb)>>(uint(e)%64))&d | int64(uint64(bb)>>(uint(c)%64)))) ^ aj*ac
	bc = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_rotl(bc<<(uint(c)%64)|bc&d<<(uint(e)%64)|(bc&f<<(uint(g)%64)|bc&h<<(uint(i)%64))|(int64(uint64(bc)>>(uint(i)%64))&h|int64(uint64(bc)>>(uint(g)%64))&f|(int64(uint64(bc)>>(uint(e)%64))&d|int64(uint64(bc)>>(uint(c)%64))))^L*dg, L)
	ak = de ^ fg
	bd = (ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64))))) * ab
	al = fh ^ (ak*ac ^ (bd<<(uint(c)%64) | bd&d<<(uint(e)%64) | (bd&f<<(uint(g)%64) | bd&h<<(uint(i)%64)) | (int64(uint64(bd)>>(uint(i)%64))&h | int64(uint64(bd)>>(uint(g)%64))&f | (int64(uint64(bd)>>(uint(e)%64))&d | int64(uint64(bd)>>(uint(c)%64))))))
	be = (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64))))) * ab
	N = be<<(uint(c)%64) | be&d<<(uint(e)%64) | (be&f<<(uint(g)%64) | be&h<<(uint(i)%64)) | (int64(uint64(be)>>(uint(i)%64))&h | int64(uint64(be)>>(uint(g)%64))&f | (int64(uint64(be)>>(uint(e)%64))&d | int64(uint64(be)>>(uint(c)%64)))) ^ al*ac
	bf = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * df
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = base.I64_rotl(bf<<(uint(c)%64)|bf&d<<(uint(e)%64)|(bf&f<<(uint(g)%64)|bf&h<<(uint(i)%64))|(int64(uint64(bf)>>(uint(i)%64))&h|int64(uint64(bf)>>(uint(g)%64))&f|(int64(uint64(bf)>>(uint(e)%64))&d|int64(uint64(bf)>>(uint(c)%64))))^N*dg, N)
	Fn293(m, b+480, 136, l2)
	a = m.M
	gV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = g0
	dH = b + 484
	a0 = l1
	cH = 0
p:
	c2 = a0 + 32
	dI = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	if uint32(dI) < 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c2
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if f0 != 0 {
		goto r
	}
	ek = 3
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(ek)
	Fn1834(m, b, c2, dH)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	em = f2
	dJ = f1
t:
	if dJ == 0 {
		goto u
	}
	en = dJ * 24
	c3 = em
	dK = 0
v:
	f3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dK
	Fn1834(m, b, c3, dH)
	a = m.M
	eo = en + -24
	if eo != 0 {
		en = eo
		c3 = c3 + 24
		dK = dK + 1
		goto v
	}
u:
	dL = a0 + 76
	if dL != c1 {
		a0 = dL
		cH = cH + 1
		goto p
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dM
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c4 != 0 {
		goto w
	}
	eq = dL
	er = c1
	es = dM
x:
	g1 = *(*int64)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[0])))
	if et != 0 {
		dN = et
		goto y
	}
	f5 = Fn267(m)
	a = m.M
	dN = f5
y:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(dN)))
	eu = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	if eu != 0 {
		b0 = eu
		goto z
	}
	f9 = Fn268(m)
	a = m.M
	b0 = f9
z:
	ev = 8
	ew = b6 + ev
	dO = 1
	fj = (g1 ^ -1) & -9187201950435737472
	ex = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	gb = m.T0[ga].(func(*base.Module, int32) int32)(m, f8)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(ex)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fk
	g2 = *(*int64)(unsafe.Add(a, uint32(ex)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g2
	cQ = *(*int64)(unsafe.Add(a, uint32(b0+ev)))
	cR = cQ ^ base.I64_extend_i32_u(gb)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	am = -6364136223846793006
	bg = (cR<<(uint(j)%64) | cR&k<<(uint(l)%64) | (cR&n<<(uint(o)%64) | cR&p<<(uint(q)%64)) | (int64(uint64(cQ)>>(uint(q)%64))&p | int64(uint64(cQ)>>(uint(o)%64))&n | (int64(uint64(cQ)>>(uint(l)%64))&k | int64(uint64(cQ)>>(uint(j)%64))))) * am
	an = 3278503208170049880
	dh = bg<<(uint(j)%64) | bg&k<<(uint(l)%64) | (bg&n<<(uint(o)%64) | bg&p<<(uint(q)%64)) | (int64(uint64(bg)>>(uint(q)%64))&p | int64(uint64(bg)>>(uint(o)%64))&n | (int64(uint64(bg)>>(uint(l)%64))&k | int64(uint64(bg)>>(uint(j)%64)))) ^ cR*an
	fl = *(*int64)(unsafe.Add(a, uint32(b0)+56))
	ao = dh ^ fl
	bh = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * am
	fm = *(*int64)(unsafe.Add(a, uint32(b0)+32))
	ap = ao*an ^ (bh<<(uint(j)%64) | bh&k<<(uint(l)%64) | (bh&n<<(uint(o)%64) | bh&p<<(uint(q)%64)) | (int64(uint64(bh)>>(uint(q)%64))&p | int64(uint64(bh)>>(uint(o)%64))&n | (int64(uint64(bh)>>(uint(l)%64))&k | int64(uint64(bh)>>(uint(j)%64))))) ^ fm
	bi = (ap<<(uint(j)%64) | ap&k<<(uint(l)%64) | (ap&n<<(uint(o)%64) | ap&p<<(uint(q)%64)) | (int64(uint64(ap)>>(uint(q)%64))&p | int64(uint64(ap)>>(uint(o)%64))&n | (int64(uint64(ap)>>(uint(l)%64))&k | int64(uint64(ap)>>(uint(j)%64))))) * am
	O = bi<<(uint(j)%64) | bi&k<<(uint(l)%64) | (bi&n<<(uint(o)%64) | bi&p<<(uint(q)%64)) | (int64(uint64(bi)>>(uint(q)%64))&p | int64(uint64(bi)>>(uint(o)%64))&n | (int64(uint64(bi)>>(uint(l)%64))&k | int64(uint64(bi)>>(uint(j)%64)))) ^ ap*an
	aq = *(*int64)(unsafe.Add(a, uint32(b0)))
	di = aq ^ -1
	bj = (O<<(uint(j)%64) | O&k<<(uint(l)%64) | (O&n<<(uint(o)%64) | O&p<<(uint(q)%64)) | (int64(uint64(O)>>(uint(q)%64))&p | int64(uint64(O)>>(uint(o)%64))&n | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))))) * di
	dj = aq<<(uint(j)%64) | aq&k<<(uint(l)%64) | (aq&n<<(uint(o)%64) | aq&p<<(uint(q)%64)) | (int64(uint64(aq)>>(uint(q)%64))&p | int64(uint64(aq)>>(uint(o)%64))&n | (int64(uint64(aq)>>(uint(l)%64))&k | int64(uint64(aq)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(bj<<(uint(j)%64)|bj&k<<(uint(l)%64)|(bj&n<<(uint(o)%64)|bj&p<<(uint(q)%64))|(int64(uint64(bj)>>(uint(q)%64))&p|int64(uint64(bj)>>(uint(o)%64))&n|(int64(uint64(bj)>>(uint(l)%64))&k|int64(uint64(bj)>>(uint(j)%64))))^O*dj, O)
	fn = *(*int64)(unsafe.Add(a, uint32(b0)+48))
	ar = dh ^ fn
	bk = (ar<<(uint(j)%64) | ar&k<<(uint(l)%64) | (ar&n<<(uint(o)%64) | ar&p<<(uint(q)%64)) | (int64(uint64(ar)>>(uint(q)%64))&p | int64(uint64(ar)>>(uint(o)%64))&n | (int64(uint64(ar)>>(uint(l)%64))&k | int64(uint64(ar)>>(uint(j)%64))))) * am
	fo = *(*int64)(unsafe.Add(a, uint32(b0)+40))
	as = ar*an ^ (bk<<(uint(j)%64) | bk&k<<(uint(l)%64) | (bk&n<<(uint(o)%64) | bk&p<<(uint(q)%64)) | (int64(uint64(bk)>>(uint(q)%64))&p | int64(uint64(bk)>>(uint(o)%64))&n | (int64(uint64(bk)>>(uint(l)%64))&k | int64(uint64(bk)>>(uint(j)%64))))) ^ fo
	bl = (as<<(uint(j)%64) | as&k<<(uint(l)%64) | (as&n<<(uint(o)%64) | as&p<<(uint(q)%64)) | (int64(uint64(as)>>(uint(q)%64))&p | int64(uint64(as)>>(uint(o)%64))&n | (int64(uint64(as)>>(uint(l)%64))&k | int64(uint64(as)>>(uint(j)%64))))) * am
	P = bl<<(uint(j)%64) | bl&k<<(uint(l)%64) | (bl&n<<(uint(o)%64) | bl&p<<(uint(q)%64)) | (int64(uint64(bl)>>(uint(q)%64))&p | int64(uint64(bl)>>(uint(o)%64))&n | (int64(uint64(bl)>>(uint(l)%64))&k | int64(uint64(bl)>>(uint(j)%64)))) ^ as*an
	bm = (P<<(uint(j)%64) | P&k<<(uint(l)%64) | (P&n<<(uint(o)%64) | P&p<<(uint(q)%64)) | (int64(uint64(P)>>(uint(q)%64))&p | int64(uint64(P)>>(uint(o)%64))&n | (int64(uint64(P)>>(uint(l)%64))&k | int64(uint64(P)>>(uint(j)%64))))) * di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(bm<<(uint(j)%64)|bm&k<<(uint(l)%64)|(bm&n<<(uint(o)%64)|bm&p<<(uint(q)%64))|(int64(uint64(bm)>>(uint(q)%64))&p|int64(uint64(bm)>>(uint(o)%64))&n|(int64(uint64(bm)>>(uint(l)%64))&k|int64(uint64(bm)>>(uint(j)%64))))^P*dj, P)
	at = dh ^ fo
	bn = (at<<(uint(j)%64) | at&k<<(uint(l)%64) | (at&n<<(uint(o)%64) | at&p<<(uint(q)%64)) | (int64(uint64(at)>>(uint(q)%64))&p | int64(uint64(at)>>(uint(o)%64))&n | (int64(uint64(at)>>(uint(l)%64))&k | int64(uint64(at)>>(uint(j)%64))))) * am
	au = fl ^ (at*an ^ (bn<<(uint(j)%64) | bn&k<<(uint(l)%64) | (bn&n<<(uint(o)%64) | bn&p<<(uint(q)%64)) | (int64(uint64(bn)>>(uint(q)%64))&p | int64(uint64(bn)>>(uint(o)%64))&n | (int64(uint64(bn)>>(uint(l)%64))&k | int64(uint64(bn)>>(uint(j)%64))))))
	bo = (au<<(uint(j)%64) | au&k<<(uint(l)%64) | (au&n<<(uint(o)%64) | au&p<<(uint(q)%64)) | (int64(uint64(au)>>(uint(q)%64))&p | int64(uint64(au)>>(uint(o)%64))&n | (int64(uint64(au)>>(uint(l)%64))&k | int64(uint64(au)>>(uint(j)%64))))) * am
	Q = bo<<(uint(j)%64) | bo&k<<(uint(l)%64) | (bo&n<<(uint(o)%64) | bo&p<<(uint(q)%64)) | (int64(uint64(bo)>>(uint(q)%64))&p | int64(uint64(bo)>>(uint(o)%64))&n | (int64(uint64(bo)>>(uint(l)%64))&k | int64(uint64(bo)>>(uint(j)%64)))) ^ au*an
	bp = (Q<<(uint(j)%64) | Q&k<<(uint(l)%64) | (Q&n<<(uint(o)%64) | Q&p<<(uint(q)%64)) | (int64(uint64(Q)>>(uint(q)%64))&p | int64(uint64(Q)>>(uint(o)%64))&n | (int64(uint64(Q)>>(uint(l)%64))&k | int64(uint64(Q)>>(uint(j)%64))))) * di
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(bp<<(uint(j)%64)|bp&k<<(uint(l)%64)|(bp&n<<(uint(o)%64)|bp&p<<(uint(q)%64))|(int64(uint64(bp)>>(uint(q)%64))&p|int64(uint64(bp)>>(uint(o)%64))&n|(int64(uint64(bp)>>(uint(l)%64))&k|int64(uint64(bp)>>(uint(j)%64))))^Q*dj, Q)
	av = dh ^ fm
	bq = (av<<(uint(j)%64) | av&k<<(uint(l)%64) | (av&n<<(uint(o)%64) | av&p<<(uint(q)%64)) | (int64(uint64(av)>>(uint(q)%64))&p | int64(uint64(av)>>(uint(o)%64))&n | (int64(uint64(av)>>(uint(l)%64))&k | int64(uint64(av)>>(uint(j)%64))))) * am
	aw = fn ^ (av*an ^ (bq<<(uint(j)%64) | bq&k<<(uint(l)%64) | (bq&n<<(uint(o)%64) | bq&p<<(uint(q)%64)) | (int64(uint64(bq)>>(uint(q)%64))&p | int64(uint64(bq)>>(uint(o)%64))&n | (int64(uint64(bq)>>(uint(l)%64))&k | int64(uint64(bq)>>(uint(j)%64))))))
	br = (aw<<(uint(j)%64) | aw&k<<(uint(l)%64) | (aw&n<<(uint(o)%64) | aw&p<<(uint(q)%64)) | (int64(uint64(aw)>>(uint(q)%64))&p | int64(uint64(aw)>>(uint(o)%64))&n | (int64(uint64(aw)>>(uint(l)%64))&k | int64(uint64(aw)>>(uint(j)%64))))) * am
	R = br<<(uint(j)%64) | br&k<<(uint(l)%64) | (br&n<<(uint(o)%64) | br&p<<(uint(q)%64)) | (int64(uint64(br)>>(uint(q)%64))&p | int64(uint64(br)>>(uint(o)%64))&n | (int64(uint64(br)>>(uint(l)%64))&k | int64(uint64(br)>>(uint(j)%64)))) ^ aw*an
	bs = (R<<(uint(j)%64) | R&k<<(uint(l)%64) | (R&n<<(uint(o)%64) | R&p<<(uint(q)%64)) | (int64(uint64(R)>>(uint(q)%64))&p | int64(uint64(R)>>(uint(o)%64))&n | (int64(uint64(R)>>(uint(l)%64))&k | int64(uint64(R)>>(uint(j)%64))))) * di
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(bs<<(uint(j)%64)|bs&k<<(uint(l)%64)|(bs&n<<(uint(o)%64)|bs&p<<(uint(q)%64))|(int64(uint64(bs)>>(uint(q)%64))&p|int64(uint64(bs)>>(uint(o)%64))&n|(int64(uint64(bs)>>(uint(l)%64))&k|int64(uint64(bs)>>(uint(j)%64))))^R*dj, R)
	gc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gc != 0 {
		goto A
	}
	dP = b7
B:
	if uint32(dP) <= uint32(base.I32_wrap_i64(fk)) {
		goto C
	}
	gd = Fn1835(m, b+112, dP, b+128)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6 + c4 + dO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b7
	if b7 == 0 {
		goto D
	}
	ey = b + 496
	dQ = b + 460
	dR = b6
	dS = ew
	ez = b7
	d6 = fj
E:
	if d6 != 0 {
		c5 = dR
		dU = dS
		dk = d6
		goto F
	}
	eA = dR
	dT = dS
G:
	eB = dT + 8
	eC = eA + -1088
	g3 = *(*int64)(unsafe.Add(a, uint32(dT)))
	fp = -9187201950435737472
	fq = g3 & fp
	if fq == fp {
		eA = eC
		dT = eB
		goto G
	}
	c5 = eC
	dU = eB
	dk = fq ^ -9187201950435737472
F:
	dV = c5 + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(dk)))>>3))*136
	base.MemoryCopy(m, b+232, dV+-136, int32(112))
	eD = *(*int32)(unsafe.Add(a, uint32(dV+-24)))
	dW = dV + -20
	ge = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ge
	g4 = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g5
	dX = ez + -1
	fr = (dk + -1) & dk
	if eD == 2 {
		eF = dX
		goto H
	}
	eE = 112
	base.MemoryCopy(m, b+344, b+232, eE)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(dQ)+16)) = gf
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eD
	Fn1836(m, ey, b+360, b+48, b+60)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gg
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g8
	Fn1837(m, b+616, b+eE, b+480, ey)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gh == 0 {
		goto I
	}
	Fn1422(m, b+616)
	a = m.M
	Fn1423(m, b+664)
	a = m.M
I:
	if dX != 0 {
		dR = c5
		dS = dU
		ez = dX
		d6 = fr
		goto E
	}
	eF = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fr
D:
	Fn1838(m, b+160)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = m.Env.Malloc(m, int32(64))
	a = m.M
	if G == 0 {
		goto J
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(G))) = he
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = gi
	hf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+52)) = hf
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = gj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
c:
	m.G0 = b + 736
	return
g:
	gx = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[0])))
	if eO != 0 {
		d3 = eO
		goto K
	}
	gy = Fn267(m)
	a = m.M
	d3 = gy
K:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(d3)))
	eP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[1])))
	if eP != 0 {
		b1 = eP
		goto L
	}
	gC = Fn268(m)
	a = m.M
	b1 = gC
L:
	eQ = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	gE = m.T0[gD].(func(*base.Module, int32) int32)(m, gB)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(eQ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fw
	hm = *(*int64)(unsafe.Add(a, uint32(eQ)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hm
	cU = *(*int64)(unsafe.Add(a, uint32(b1+8)))
	cV = cU ^ base.I64_extend_i32_u(gE)
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	aI = -6364136223846793006
	bG = (cV<<(uint(y)%64) | cV&z<<(uint(A)%64) | (cV&B<<(uint(C)%64) | cV&D<<(uint(E)%64)) | (int64(uint64(cU)>>(uint(E)%64))&D | int64(uint64(cU)>>(uint(C)%64))&B | (int64(uint64(cU)>>(uint(A)%64))&z | int64(uint64(cU)>>(uint(y)%64))))) * aI
	aJ = 3278503208170049880
	do = bG<<(uint(y)%64) | bG&z<<(uint(A)%64) | (bG&B<<(uint(C)%64) | bG&D<<(uint(E)%64)) | (int64(uint64(bG)>>(uint(E)%64))&D | int64(uint64(bG)>>(uint(C)%64))&B | (int64(uint64(bG)>>(uint(A)%64))&z | int64(uint64(bG)>>(uint(y)%64)))) ^ cV*aJ
	fx = *(*int64)(unsafe.Add(a, uint32(b1)+56))
	aK = do ^ fx
	bH = (aK<<(uint(y)%64) | aK&z<<(uint(A)%64) | (aK&B<<(uint(C)%64) | aK&D<<(uint(E)%64)) | (int64(uint64(aK)>>(uint(E)%64))&D | int64(uint64(aK)>>(uint(C)%64))&B | (int64(uint64(aK)>>(uint(A)%64))&z | int64(uint64(aK)>>(uint(y)%64))))) * aI
	fy = *(*int64)(unsafe.Add(a, uint32(b1)+32))
	aL = aK*aJ ^ (bH<<(uint(y)%64) | bH&z<<(uint(A)%64) | (bH&B<<(uint(C)%64) | bH&D<<(uint(E)%64)) | (int64(uint64(bH)>>(uint(E)%64))&D | int64(uint64(bH)>>(uint(C)%64))&B | (int64(uint64(bH)>>(uint(A)%64))&z | int64(uint64(bH)>>(uint(y)%64))))) ^ fy
	bI = (aL<<(uint(y)%64) | aL&z<<(uint(A)%64) | (aL&B<<(uint(C)%64) | aL&D<<(uint(E)%64)) | (int64(uint64(aL)>>(uint(E)%64))&D | int64(uint64(aL)>>(uint(C)%64))&B | (int64(uint64(aL)>>(uint(A)%64))&z | int64(uint64(aL)>>(uint(y)%64))))) * aI
	W = bI<<(uint(y)%64) | bI&z<<(uint(A)%64) | (bI&B<<(uint(C)%64) | bI&D<<(uint(E)%64)) | (int64(uint64(bI)>>(uint(E)%64))&D | int64(uint64(bI)>>(uint(C)%64))&B | (int64(uint64(bI)>>(uint(A)%64))&z | int64(uint64(bI)>>(uint(y)%64)))) ^ aL*aJ
	aM = *(*int64)(unsafe.Add(a, uint32(b1)))
	dp = aM ^ -1
	bJ = (W<<(uint(y)%64) | W&z<<(uint(A)%64) | (W&B<<(uint(C)%64) | W&D<<(uint(E)%64)) | (int64(uint64(W)>>(uint(E)%64))&D | int64(uint64(W)>>(uint(C)%64))&B | (int64(uint64(W)>>(uint(A)%64))&z | int64(uint64(W)>>(uint(y)%64))))) * dp
	dq = aM<<(uint(y)%64) | aM&z<<(uint(A)%64) | (aM&B<<(uint(C)%64) | aM&D<<(uint(E)%64)) | (int64(uint64(aM)>>(uint(E)%64))&D | int64(uint64(aM)>>(uint(C)%64))&B | (int64(uint64(aM)>>(uint(A)%64))&z | int64(uint64(aM)>>(uint(y)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_rotl(bJ<<(uint(y)%64)|bJ&z<<(uint(A)%64)|(bJ&B<<(uint(C)%64)|bJ&D<<(uint(E)%64))|(int64(uint64(bJ)>>(uint(E)%64))&D|int64(uint64(bJ)>>(uint(C)%64))&B|(int64(uint64(bJ)>>(uint(A)%64))&z|int64(uint64(bJ)>>(uint(y)%64))))^W*dq, W)
	fz = *(*int64)(unsafe.Add(a, uint32(b1)+48))
	aN = do ^ fz
	bK = (aN<<(uint(y)%64) | aN&z<<(uint(A)%64) | (aN&B<<(uint(C)%64) | aN&D<<(uint(E)%64)) | (int64(uint64(aN)>>(uint(E)%64))&D | int64(uint64(aN)>>(uint(C)%64))&B | (int64(uint64(aN)>>(uint(A)%64))&z | int64(uint64(aN)>>(uint(y)%64))))) * aI
	fA = *(*int64)(unsafe.Add(a, uint32(b1)+40))
	aO = aN*aJ ^ (bK<<(uint(y)%64) | bK&z<<(uint(A)%64) | (bK&B<<(uint(C)%64) | bK&D<<(uint(E)%64)) | (int64(uint64(bK)>>(uint(E)%64))&D | int64(uint64(bK)>>(uint(C)%64))&B | (int64(uint64(bK)>>(uint(A)%64))&z | int64(uint64(bK)>>(uint(y)%64))))) ^ fA
	bL = (aO<<(uint(y)%64) | aO&z<<(uint(A)%64) | (aO&B<<(uint(C)%64) | aO&D<<(uint(E)%64)) | (int64(uint64(aO)>>(uint(E)%64))&D | int64(uint64(aO)>>(uint(C)%64))&B | (int64(uint64(aO)>>(uint(A)%64))&z | int64(uint64(aO)>>(uint(y)%64))))) * aI
	X = bL<<(uint(y)%64) | bL&z<<(uint(A)%64) | (bL&B<<(uint(C)%64) | bL&D<<(uint(E)%64)) | (int64(uint64(bL)>>(uint(E)%64))&D | int64(uint64(bL)>>(uint(C)%64))&B | (int64(uint64(bL)>>(uint(A)%64))&z | int64(uint64(bL)>>(uint(y)%64)))) ^ aO*aJ
	bM = (X<<(uint(y)%64) | X&z<<(uint(A)%64) | (X&B<<(uint(C)%64) | X&D<<(uint(E)%64)) | (int64(uint64(X)>>(uint(E)%64))&D | int64(uint64(X)>>(uint(C)%64))&B | (int64(uint64(X)>>(uint(A)%64))&z | int64(uint64(X)>>(uint(y)%64))))) * dp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = base.I64_rotl(bM<<(uint(y)%64)|bM&z<<(uint(A)%64)|(bM&B<<(uint(C)%64)|bM&D<<(uint(E)%64))|(int64(uint64(bM)>>(uint(E)%64))&D|int64(uint64(bM)>>(uint(C)%64))&B|(int64(uint64(bM)>>(uint(A)%64))&z|int64(uint64(bM)>>(uint(y)%64))))^X*dq, X)
	aP = do ^ fA
	bN = (aP<<(uint(y)%64) | aP&z<<(uint(A)%64) | (aP&B<<(uint(C)%64) | aP&D<<(uint(E)%64)) | (int64(uint64(aP)>>(uint(E)%64))&D | int64(uint64(aP)>>(uint(C)%64))&B | (int64(uint64(aP)>>(uint(A)%64))&z | int64(uint64(aP)>>(uint(y)%64))))) * aI
	aQ = fx ^ (aP*aJ ^ (bN<<(uint(y)%64) | bN&z<<(uint(A)%64) | (bN&B<<(uint(C)%64) | bN&D<<(uint(E)%64)) | (int64(uint64(bN)>>(uint(E)%64))&D | int64(uint64(bN)>>(uint(C)%64))&B | (int64(uint64(bN)>>(uint(A)%64))&z | int64(uint64(bN)>>(uint(y)%64))))))
	bO = (aQ<<(uint(y)%64) | aQ&z<<(uint(A)%64) | (aQ&B<<(uint(C)%64) | aQ&D<<(uint(E)%64)) | (int64(uint64(aQ)>>(uint(E)%64))&D | int64(uint64(aQ)>>(uint(C)%64))&B | (int64(uint64(aQ)>>(uint(A)%64))&z | int64(uint64(aQ)>>(uint(y)%64))))) * aI
	Y = bO<<(uint(y)%64) | bO&z<<(uint(A)%64) | (bO&B<<(uint(C)%64) | bO&D<<(uint(E)%64)) | (int64(uint64(bO)>>(uint(E)%64))&D | int64(uint64(bO)>>(uint(C)%64))&B | (int64(uint64(bO)>>(uint(A)%64))&z | int64(uint64(bO)>>(uint(y)%64)))) ^ aQ*aJ
	bP = (Y<<(uint(y)%64) | Y&z<<(uint(A)%64) | (Y&B<<(uint(C)%64) | Y&D<<(uint(E)%64)) | (int64(uint64(Y)>>(uint(E)%64))&D | int64(uint64(Y)>>(uint(C)%64))&B | (int64(uint64(Y)>>(uint(A)%64))&z | int64(uint64(Y)>>(uint(y)%64))))) * dp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_rotl(bP<<(uint(y)%64)|bP&z<<(uint(A)%64)|(bP&B<<(uint(C)%64)|bP&D<<(uint(E)%64))|(int64(uint64(bP)>>(uint(E)%64))&D|int64(uint64(bP)>>(uint(C)%64))&B|(int64(uint64(bP)>>(uint(A)%64))&z|int64(uint64(bP)>>(uint(y)%64))))^Y*dq, Y)
	aR = do ^ fy
	bQ = (aR<<(uint(y)%64) | aR&z<<(uint(A)%64) | (aR&B<<(uint(C)%64) | aR&D<<(uint(E)%64)) | (int64(uint64(aR)>>(uint(E)%64))&D | int64(uint64(aR)>>(uint(C)%64))&B | (int64(uint64(aR)>>(uint(A)%64))&z | int64(uint64(aR)>>(uint(y)%64))))) * aI
	aS = fz ^ (aR*aJ ^ (bQ<<(uint(y)%64) | bQ&z<<(uint(A)%64) | (bQ&B<<(uint(C)%64) | bQ&D<<(uint(E)%64)) | (int64(uint64(bQ)>>(uint(E)%64))&D | int64(uint64(bQ)>>(uint(C)%64))&B | (int64(uint64(bQ)>>(uint(A)%64))&z | int64(uint64(bQ)>>(uint(y)%64))))))
	bR = (aS<<(uint(y)%64) | aS&z<<(uint(A)%64) | (aS&B<<(uint(C)%64) | aS&D<<(uint(E)%64)) | (int64(uint64(aS)>>(uint(E)%64))&D | int64(uint64(aS)>>(uint(C)%64))&B | (int64(uint64(aS)>>(uint(A)%64))&z | int64(uint64(aS)>>(uint(y)%64))))) * aI
	Z = bR<<(uint(y)%64) | bR&z<<(uint(A)%64) | (bR&B<<(uint(C)%64) | bR&D<<(uint(E)%64)) | (int64(uint64(bR)>>(uint(E)%64))&D | int64(uint64(bR)>>(uint(C)%64))&B | (int64(uint64(bR)>>(uint(A)%64))&z | int64(uint64(bR)>>(uint(y)%64)))) ^ aS*aJ
	bS = (Z<<(uint(y)%64) | Z&z<<(uint(A)%64) | (Z&B<<(uint(C)%64) | Z&D<<(uint(E)%64)) | (int64(uint64(Z)>>(uint(E)%64))&D | int64(uint64(Z)>>(uint(C)%64))&B | (int64(uint64(Z)>>(uint(A)%64))&z | int64(uint64(Z)>>(uint(y)%64))))) * dp
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = base.I64_rotl(bS<<(uint(y)%64)|bS&z<<(uint(A)%64)|(bS&B<<(uint(C)%64)|bS&D<<(uint(E)%64))|(int64(uint64(bS)>>(uint(E)%64))&D|int64(uint64(bS)>>(uint(C)%64))&B|(int64(uint64(bS)>>(uint(A)%64))&z|int64(uint64(bS)>>(uint(y)%64))))^Z*dq, Z)
	gF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if gF != 0 {
		goto M
	}
	eR = 0
N:
	eS = l2 - eR
	if uint32(eS) <= uint32(base.I32_wrap_i64(fw)) {
		goto O
	}
	gG = Fn1841(m, b+480, eS, b+496)
	a = m.M
O:
	if l2 == 0 {
		goto d
	}
	cJ = 0
	eT = 0
P:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[4])))
	if gI <= 0 {
		goto Q
	}
	d4 = l1 + cJ*76
	b2 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	eU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eU {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eU + 1
R:
	F = *(*int32)(unsafe.Add(a, uint32(d4)+52))
	I = *(*int32)(unsafe.Add(a, uint32(d4)+48))
	hn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hq
	H = b + 344
	hr = *(*int64)(unsafe.Add(a, uint32(H)+16))
	d7 = (hr + base.I64_extend_i32_u(F)) * 6364136223846793005
	if 8 < uint32(F) {
		goto S
	}
	if 1 < uint32(F) {
		goto T
	}
	fB = 0
	if F != 1 {
		dr = fB
		ds = fB
		goto b
	}
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(I))))
	dr = fC
	ds = fC
b:
	cW = *(*int64)(unsafe.Add(a, uint32(H)))
	cX = cW ^ dr
	b8 = 56
	b9 = 65280
	ca = 40
	cb = 16711680
	cc = 24
	cd = 4278190080
	ce = 8
	cY = *(*int64)(unsafe.Add(a, uint32(H)+8))
	cZ = cY ^ ds
	bT = (cX<<(uint(b8)%64) | cX&b9<<(uint(ca)%64) | (cX&cb<<(uint(cc)%64) | cX&cd<<(uint(ce)%64)) | (int64(uint64(cW)>>(uint(ce)%64))&cd | int64(uint64(cW)>>(uint(cc)%64))&cb | (int64(uint64(cW)>>(uint(ca)%64))&b9 | int64(uint64(cW)>>(uint(b8)%64))))) * (cZ ^ -1)
	hw = *(*int64)(unsafe.Add(a, uint32(H)+24))
	b4 = base.I64_rotl(bT<<(uint(b8)%64)|bT&b9<<(uint(ca)%64)|(bT&cb<<(uint(cc)%64)|bT&cd<<(uint(ce)%64))|(int64(uint64(bT)>>(uint(ce)%64))&cd|int64(uint64(bT)>>(uint(cc)%64))&cb|(int64(uint64(bT)>>(uint(ca)%64))&b9|int64(uint64(bT)>>(uint(b8)%64))))^(hw+d7)^(cZ<<(uint(b8)%64)|cZ&b9<<(uint(ca)%64)|(cZ&cb<<(uint(cc)%64)|cZ&cd<<(uint(ce)%64))|(int64(uint64(cY)>>(uint(ce)%64))&cd|int64(uint64(cY)>>(uint(cc)%64))&cb|(int64(uint64(cY)>>(uint(ca)%64))&b9|int64(uint64(cY)>>(uint(b8)%64)))))*cX, int64(23))
e:
	c0 = b4 ^ 255
	dt = 56
	du = 65280
	dv = 40
	dw = 16711680
	dx = 24
	dy = 4278190080
	dz = 8
	bX = (c0<<(uint(dt)%64) | c0&du<<(uint(dv)%64) | (c0&dw<<(uint(dx)%64) | c0&dy<<(uint(dz)%64)) | (int64(uint64(b4)>>(uint(dz)%64))&dy | int64(uint64(b4)>>(uint(dx)%64))&dw | (int64(uint64(b4)>>(uint(dv)%64))&du | int64(uint64(b4)>>(uint(dt)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = bX<<(uint(dt)%64) | bX&du<<(uint(dv)%64) | (bX&dw<<(uint(dx)%64) | bX&dy<<(uint(dz)%64)) | (int64(uint64(bX)>>(uint(dz)%64))&dy | int64(uint64(bX)>>(uint(dx)%64))&dw | (int64(uint64(bX)>>(uint(dv)%64))&du | int64(uint64(bX)>>(uint(dt)%64)))) ^ c0*3278503208170049880
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	cA = 56
	cB = 65280
	cC = 40
	cD = 16711680
	cE = 24
	cF = 4278190080
	cG = 8
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bY = (aa<<(uint(cA)%64) | aa&cB<<(uint(cC)%64) | (aa&cD<<(uint(cE)%64) | aa&cF<<(uint(cG)%64)) | (int64(uint64(aa)>>(uint(cG)%64))&cF | int64(uint64(aa)>>(uint(cE)%64))&cD | (int64(uint64(aa)>>(uint(cC)%64))&cB | int64(uint64(aa)>>(uint(cA)%64))))) * (aZ ^ -1)
	fI = base.I64_rotl((aZ<<(uint(cA)%64)|aZ&cB<<(uint(cC)%64)|(aZ&cD<<(uint(cE)%64)|aZ&cF<<(uint(cG)%64))|(int64(uint64(aZ)>>(uint(cG)%64))&cF|int64(uint64(aZ)>>(uint(cE)%64))&cD|(int64(uint64(aZ)>>(uint(cC)%64))&cB|int64(uint64(aZ)>>(uint(cA)%64)))))*aa^(bY<<(uint(cA)%64)|bY&cB<<(uint(cC)%64)|(bY&cD<<(uint(cE)%64)|bY&cF<<(uint(cG)%64))|(int64(uint64(bY)>>(uint(cG)%64))&cF|int64(uint64(bY)>>(uint(cE)%64))&cD|(int64(uint64(bY)>>(uint(cC)%64))&cB|int64(uint64(bY)>>(uint(cA)%64))))), aa)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if gJ != 0 {
		goto U
	}
	gK = Fn1841(m, b+480, 1, b+496)
	a = m.M
U:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fJ = int64(uint64(fI) >> 25)
	e0 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	cL = cK & base.I32_wrap_i64(fI)
	b3 = eT
	e1 = e0
	e2 = e0
V:
	d8 = *(*int64)(unsafe.Add(a, uint32(a2+cL)))
	fK = d8 ^ fJ&127*72340172838076673
	fL = (fK ^ -1) & (fK + -72340172838076673) & -9187201950435737472
	if fL == 0 {
		goto W
	}
	dA = fL
X:
	d5 = a2 - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dA)))>>3)+cL)&cK<<4
	gL = *(*int32)(unsafe.Add(a, uint32(d5+-8)))
	if F != gL {
		goto Y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d5+-12)))
	gN = m.Env.Memcmp(m, I, gM, F)
	a = m.M
	if gN == 0 {
		goto Z
	}
Y:
	fM = (dA + -1) & dA
	if fM != 0 {
		dA = fM
		goto X
	}
W:
	d9 = d8 & -9187201950435737472
	if e1 == 1 {
		dc = b3
		goto aa
	}
	if d9 == 0 {
		goto ab
	}
	dc = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(d9)))>>3) + cL) & cK
aa:
	if d9&(d8<<1) != 0 {
		goto ac
	}
	fc = dc
	fd = 1
ad:
	fe = e2 + 8
	cL = (fe + cL) & cK
	b3 = fc
	e1 = fd
	e2 = fe
	goto V
ae:
	gk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[0])))
	if eG != 0 {
		dY = eG
		goto af
	}
	gl = Fn267(m)
	a = m.M
	dY = gl
af:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(dY)))
	eH = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	if eH != 0 {
		c6 = eH
		goto ag
	}
	gq = Fn268(m)
	a = m.M
	c6 = gq
ag:
	gr = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gs = m.T0[gr].(func(*base.Module, int32) int32)(m, gp)
	a = m.M
	c7 = b + 80
	ax = *(*int64)(unsafe.Add(a, uint32(c6)))
	cS = *(*int64)(unsafe.Add(a, uint32(c6+8)))
	c8 = c6 + 32
	cT = cS ^ base.I64_extend_i32_u(gs)
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	ay = -6364136223846793006
	bt = (cT<<(uint(r)%64) | cT&s<<(uint(t)%64) | (cT&u<<(uint(v)%64) | cT&w<<(uint(x)%64)) | (int64(uint64(cS)>>(uint(x)%64))&w | int64(uint64(cS)>>(uint(v)%64))&u | (int64(uint64(cS)>>(uint(t)%64))&s | int64(uint64(cS)>>(uint(r)%64))))) * ay
	az = 3278503208170049880
	dl = bt<<(uint(r)%64) | bt&s<<(uint(t)%64) | (bt&u<<(uint(v)%64) | bt&w<<(uint(x)%64)) | (int64(uint64(bt)>>(uint(x)%64))&w | int64(uint64(bt)>>(uint(v)%64))&u | (int64(uint64(bt)>>(uint(t)%64))&s | int64(uint64(bt)>>(uint(r)%64)))) ^ cT*az
	fs = *(*int64)(unsafe.Add(a, uint32(c8)+24))
	aA = dl ^ fs
	bu = (aA<<(uint(r)%64) | aA&s<<(uint(t)%64) | (aA&u<<(uint(v)%64) | aA&w<<(uint(x)%64)) | (int64(uint64(aA)>>(uint(x)%64))&w | int64(uint64(aA)>>(uint(v)%64))&u | (int64(uint64(aA)>>(uint(t)%64))&s | int64(uint64(aA)>>(uint(r)%64))))) * ay
	ft = *(*int64)(unsafe.Add(a, uint32(c8)))
	aB = aA*az ^ (bu<<(uint(r)%64) | bu&s<<(uint(t)%64) | (bu&u<<(uint(v)%64) | bu&w<<(uint(x)%64)) | (int64(uint64(bu)>>(uint(x)%64))&w | int64(uint64(bu)>>(uint(v)%64))&u | (int64(uint64(bu)>>(uint(t)%64))&s | int64(uint64(bu)>>(uint(r)%64))))) ^ ft
	bv = (aB<<(uint(r)%64) | aB&s<<(uint(t)%64) | (aB&u<<(uint(v)%64) | aB&w<<(uint(x)%64)) | (int64(uint64(aB)>>(uint(x)%64))&w | int64(uint64(aB)>>(uint(v)%64))&u | (int64(uint64(aB)>>(uint(t)%64))&s | int64(uint64(aB)>>(uint(r)%64))))) * ay
	S = bv<<(uint(r)%64) | bv&s<<(uint(t)%64) | (bv&u<<(uint(v)%64) | bv&w<<(uint(x)%64)) | (int64(uint64(bv)>>(uint(x)%64))&w | int64(uint64(bv)>>(uint(v)%64))&u | (int64(uint64(bv)>>(uint(t)%64))&s | int64(uint64(bv)>>(uint(r)%64)))) ^ aB*az
	dm = ax ^ -1
	bw = (S<<(uint(r)%64) | S&s<<(uint(t)%64) | (S&u<<(uint(v)%64) | S&w<<(uint(x)%64)) | (int64(uint64(S)>>(uint(x)%64))&w | int64(uint64(S)>>(uint(v)%64))&u | (int64(uint64(S)>>(uint(t)%64))&s | int64(uint64(S)>>(uint(r)%64))))) * dm
	dn = ax<<(uint(r)%64) | ax&s<<(uint(t)%64) | (ax&u<<(uint(v)%64) | ax&w<<(uint(x)%64)) | (int64(uint64(ax)>>(uint(x)%64))&w | int64(uint64(ax)>>(uint(v)%64))&u | (int64(uint64(ax)>>(uint(t)%64))&s | int64(uint64(ax)>>(uint(r)%64))))
	*(*int64)(unsafe.Add(a, uint32(c7)+24)) = base.I64_rotl(bw<<(uint(r)%64)|bw&s<<(uint(t)%64)|(bw&u<<(uint(v)%64)|bw&w<<(uint(x)%64))|(int64(uint64(bw)>>(uint(x)%64))&w|int64(uint64(bw)>>(uint(v)%64))&u|(int64(uint64(bw)>>(uint(t)%64))&s|int64(uint64(bw)>>(uint(r)%64))))^S*dn, S)
	fu = *(*int64)(unsafe.Add(a, uint32(c8)+16))
	aC = dl ^ fu
	bx = (aC<<(uint(r)%64) | aC&s<<(uint(t)%64) | (aC&u<<(uint(v)%64) | aC&w<<(uint(x)%64)) | (int64(uint64(aC)>>(uint(x)%64))&w | int64(uint64(aC)>>(uint(v)%64))&u | (int64(uint64(aC)>>(uint(t)%64))&s | int64(uint64(aC)>>(uint(r)%64))))) * ay
	fv = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	aD = aC*az ^ (bx<<(uint(r)%64) | bx&s<<(uint(t)%64) | (bx&u<<(uint(v)%64) | bx&w<<(uint(x)%64)) | (int64(uint64(bx)>>(uint(x)%64))&w | int64(uint64(bx)>>(uint(v)%64))&u | (int64(uint64(bx)>>(uint(t)%64))&s | int64(uint64(bx)>>(uint(r)%64))))) ^ fv
	by = (aD<<(uint(r)%64) | aD&s<<(uint(t)%64) | (aD&u<<(uint(v)%64) | aD&w<<(uint(x)%64)) | (int64(uint64(aD)>>(uint(x)%64))&w | int64(uint64(aD)>>(uint(v)%64))&u | (int64(uint64(aD)>>(uint(t)%64))&s | int64(uint64(aD)>>(uint(r)%64))))) * ay
	T = by<<(uint(r)%64) | by&s<<(uint(t)%64) | (by&u<<(uint(v)%64) | by&w<<(uint(x)%64)) | (int64(uint64(by)>>(uint(x)%64))&w | int64(uint64(by)>>(uint(v)%64))&u | (int64(uint64(by)>>(uint(t)%64))&s | int64(uint64(by)>>(uint(r)%64)))) ^ aD*az
	bz = (T<<(uint(r)%64) | T&s<<(uint(t)%64) | (T&u<<(uint(v)%64) | T&w<<(uint(x)%64)) | (int64(uint64(T)>>(uint(x)%64))&w | int64(uint64(T)>>(uint(v)%64))&u | (int64(uint64(T)>>(uint(t)%64))&s | int64(uint64(T)>>(uint(r)%64))))) * dm
	*(*int64)(unsafe.Add(a, uint32(c7)+16)) = base.I64_rotl(bz<<(uint(r)%64)|bz&s<<(uint(t)%64)|(bz&u<<(uint(v)%64)|bz&w<<(uint(x)%64))|(int64(uint64(bz)>>(uint(x)%64))&w|int64(uint64(bz)>>(uint(v)%64))&u|(int64(uint64(bz)>>(uint(t)%64))&s|int64(uint64(bz)>>(uint(r)%64))))^T*dn, T)
	aE = dl ^ fv
	bA = (aE<<(uint(r)%64) | aE&s<<(uint(t)%64) | (aE&u<<(uint(v)%64) | aE&w<<(uint(x)%64)) | (int64(uint64(aE)>>(uint(x)%64))&w | int64(uint64(aE)>>(uint(v)%64))&u | (int64(uint64(aE)>>(uint(t)%64))&s | int64(uint64(aE)>>(uint(r)%64))))) * ay
	aF = fs ^ (aE*az ^ (bA<<(uint(r)%64) | bA&s<<(uint(t)%64) | (bA&u<<(uint(v)%64) | bA&w<<(uint(x)%64)) | (int64(uint64(bA)>>(uint(x)%64))&w | int64(uint64(bA)>>(uint(v)%64))&u | (int64(uint64(bA)>>(uint(t)%64))&s | int64(uint64(bA)>>(uint(r)%64))))))
	bB = (aF<<(uint(r)%64) | aF&s<<(uint(t)%64) | (aF&u<<(uint(v)%64) | aF&w<<(uint(x)%64)) | (int64(uint64(aF)>>(uint(x)%64))&w | int64(uint64(aF)>>(uint(v)%64))&u | (int64(uint64(aF)>>(uint(t)%64))&s | int64(uint64(aF)>>(uint(r)%64))))) * ay
	U = bB<<(uint(r)%64) | bB&s<<(uint(t)%64) | (bB&u<<(uint(v)%64) | bB&w<<(uint(x)%64)) | (int64(uint64(bB)>>(uint(x)%64))&w | int64(uint64(bB)>>(uint(v)%64))&u | (int64(uint64(bB)>>(uint(t)%64))&s | int64(uint64(bB)>>(uint(r)%64)))) ^ aF*az
	bC = (U<<(uint(r)%64) | U&s<<(uint(t)%64) | (U&u<<(uint(v)%64) | U&w<<(uint(x)%64)) | (int64(uint64(U)>>(uint(x)%64))&w | int64(uint64(U)>>(uint(v)%64))&u | (int64(uint64(U)>>(uint(t)%64))&s | int64(uint64(U)>>(uint(r)%64))))) * dm
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = base.I64_rotl(bC<<(uint(r)%64)|bC&s<<(uint(t)%64)|(bC&u<<(uint(v)%64)|bC&w<<(uint(x)%64))|(int64(uint64(bC)>>(uint(x)%64))&w|int64(uint64(bC)>>(uint(v)%64))&u|(int64(uint64(bC)>>(uint(t)%64))&s|int64(uint64(bC)>>(uint(r)%64))))^U*dn, U)
	aG = dl ^ ft
	bD = (aG<<(uint(r)%64) | aG&s<<(uint(t)%64) | (aG&u<<(uint(v)%64) | aG&w<<(uint(x)%64)) | (int64(uint64(aG)>>(uint(x)%64))&w | int64(uint64(aG)>>(uint(v)%64))&u | (int64(uint64(aG)>>(uint(t)%64))&s | int64(uint64(aG)>>(uint(r)%64))))) * ay
	aH = fu ^ (aG*az ^ (bD<<(uint(r)%64) | bD&s<<(uint(t)%64) | (bD&u<<(uint(v)%64) | bD&w<<(uint(x)%64)) | (int64(uint64(bD)>>(uint(x)%64))&w | int64(uint64(bD)>>(uint(v)%64))&u | (int64(uint64(bD)>>(uint(t)%64))&s | int64(uint64(bD)>>(uint(r)%64))))))
	bE = (aH<<(uint(r)%64) | aH&s<<(uint(t)%64) | (aH&u<<(uint(v)%64) | aH&w<<(uint(x)%64)) | (int64(uint64(aH)>>(uint(x)%64))&w | int64(uint64(aH)>>(uint(v)%64))&u | (int64(uint64(aH)>>(uint(t)%64))&s | int64(uint64(aH)>>(uint(r)%64))))) * ay
	V = bE<<(uint(r)%64) | bE&s<<(uint(t)%64) | (bE&u<<(uint(v)%64) | bE&w<<(uint(x)%64)) | (int64(uint64(bE)>>(uint(x)%64))&w | int64(uint64(bE)>>(uint(v)%64))&u | (int64(uint64(bE)>>(uint(t)%64))&s | int64(uint64(bE)>>(uint(r)%64)))) ^ aH*az
	bF = (V<<(uint(r)%64) | V&s<<(uint(t)%64) | (V&u<<(uint(v)%64) | V&w<<(uint(x)%64)) | (int64(uint64(V)>>(uint(x)%64))&w | int64(uint64(V)>>(uint(v)%64))&u | (int64(uint64(V)>>(uint(t)%64))&s | int64(uint64(V)>>(uint(r)%64))))) * dm
	*(*int64)(unsafe.Add(a, uint32(c7))) = base.I64_rotl(bF<<(uint(r)%64)|bF&s<<(uint(t)%64)|(bF&u<<(uint(v)%64)|bF&w<<(uint(x)%64))|(int64(uint64(bF)>>(uint(x)%64))&w|int64(uint64(bF)>>(uint(v)%64))&u|(int64(uint64(bF)>>(uint(t)%64))&s|int64(uint64(bF)>>(uint(r)%64))))^V*dn, V)
	Fn293(m, b+64, 32, l2)
	a = m.M
	dZ = b + 484
	a1 = l1
	cI = 0
ah:
	c9 = a1 + 32
	d0 = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	if uint32(d0) < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c9
	gt = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gt != 0 {
		goto aj
	}
	eI = 3
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(eI)
	Fn1840(m, b+64, c9, dZ)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	eK = gv
	d1 = gu
al:
	if d1 == 0 {
		goto am
	}
	eL = d1 * 24
	da = eK
	d2 = 0
an:
	gw = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d2
	Fn1840(m, b+64, da, dZ)
	a = m.M
	eM = eL + -24
	if eM != 0 {
		eL = eM
		da = da + 24
		d2 = d2 + 1
		goto an
	}
am:
	eN = a1 + 76
	if eN != c1 {
		a1 = eN
		cI = cI + 1
		goto ah
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
j:
	ef = ee
	eg = b5 + 4
	goto k
m:
	if eh != c1 {
		b5 = eh
		goto i
	}
	goto ae
q:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c2
	if dI != 0 {
		goto ao
	}
	el = 3
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(el)
	Fn1834(m, b, c2, dH)
	a = m.M
	em = a0 + 4
	dJ = dI
	goto t
r:
	ek = 1
	goto s
ao:
	el = 1
	goto ap
w:
	ep = c4 * 136
	eq = ep + c4 + 145
	er = b6 - ep + -136
	es = 8
	goto x
A:
	dP = int32(uint32(b7)>>(uint(dO)%32)) + b7&dO
	goto B
J:
	Fn2748(m, 64, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c9
	if d0 != 0 {
		goto aq
	}
	eJ = 3
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(eJ)
	Fn1840(m, b+64, c9, dZ)
	a = m.M
	eK = a1 + 4
	d1 = d0
	goto al
aj:
	eI = 1
	goto ak
aq:
	eJ = 1
	goto ar
M:
	eR = int32(uint32(l2) >> 1)
	goto N
d:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
Q:
	gT = m.G1
	gU = m.G1
	Fn217(m, gU+206209, 145, gT+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if 16 < uint32(F) {
		goto as
	}
	hx = *(*int64)(unsafe.Add(a, uint32(H)))
	hy = *(*int64)(unsafe.Add(a, uint32(I)))
	aT = hx ^ hy
	cf = 56
	cg = 65280
	ch = 40
	ci = 16711680
	cj = 24
	ck = 4278190080
	cl = 8
	hz = *(*int64)(unsafe.Add(a, uint32(H)+8))
	hA = *(*int64)(unsafe.Add(a, uint32(I+F+-8)))
	aU = hz ^ hA
	bU = (aT<<(uint(cf)%64) | aT&cg<<(uint(ch)%64) | (aT&ci<<(uint(cj)%64) | aT&ck<<(uint(cl)%64)) | (int64(uint64(aT)>>(uint(cl)%64))&ck | int64(uint64(aT)>>(uint(cj)%64))&ci | (int64(uint64(aT)>>(uint(ch)%64))&cg | int64(uint64(aT)>>(uint(cf)%64))))) * (aU ^ -1)
	hB = *(*int64)(unsafe.Add(a, uint32(H)+24))
	b4 = base.I64_rotl(bU<<(uint(cf)%64)|bU&cg<<(uint(ch)%64)|(bU&ci<<(uint(cj)%64)|bU&ck<<(uint(cl)%64))|(int64(uint64(bU)>>(uint(cl)%64))&ck|int64(uint64(bU)>>(uint(cj)%64))&ci|(int64(uint64(bU)>>(uint(ch)%64))&cg|int64(uint64(bU)>>(uint(cf)%64))))^(hB+d7)^(aU<<(uint(cf)%64)|aU&cg<<(uint(ch)%64)|(aU&ci<<(uint(cj)%64)|aU&ck<<(uint(cl)%64))|(int64(uint64(aU)>>(uint(cl)%64))&ck|int64(uint64(aU)>>(uint(cj)%64))&ci|(int64(uint64(aU)>>(uint(ch)%64))&cg|int64(uint64(aU)>>(uint(cf)%64)))))*aT, int64(23))
	goto e
T:
	eV = I + F
	if !(3 < uint32(F)) {
		hs = int64(*(*uint8)(unsafe.Add(a, uint32(eV+-1))))
		ht = int64(*(*uint16)(unsafe.Add(a, uint32(I))))
		dr = ht
		ds = hs
		goto b
	}
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(eV+-4))))
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	dr = hv
	ds = hu
	goto b
as:
	fD = *(*int64)(unsafe.Add(a, uint32(H)))
	eW = I + F + -16
	hC = *(*int64)(unsafe.Add(a, uint32(eW)))
	aV = fD ^ hC
	cm = 56
	cn = 65280
	co = 40
	cp = 16711680
	cq = 24
	cr = 4278190080
	cs = 8
	fE = *(*int64)(unsafe.Add(a, uint32(H)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	aW = fE ^ hD
	bV = (aV<<(uint(cm)%64) | aV&cn<<(uint(co)%64) | (aV&cp<<(uint(cq)%64) | aV&cr<<(uint(cs)%64)) | (int64(uint64(aV)>>(uint(cs)%64))&cr | int64(uint64(aV)>>(uint(cq)%64))&cp | (int64(uint64(aV)>>(uint(co)%64))&cn | int64(uint64(aV)>>(uint(cm)%64))))) * (aW ^ -1)
	fF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	db = I
	eX = F
	fG = base.I64_rotl(bV<<(uint(cm)%64)|bV&cn<<(uint(co)%64)|(bV&cp<<(uint(cq)%64)|bV&cr<<(uint(cs)%64))|(int64(uint64(bV)>>(uint(cs)%64))&cr|int64(uint64(bV)>>(uint(cq)%64))&cp|(int64(uint64(bV)>>(uint(co)%64))&cn|int64(uint64(bV)>>(uint(cm)%64))))^(fF+d7)^(aW<<(uint(cm)%64)|aW&cn<<(uint(co)%64)|(aW&cp<<(uint(cq)%64)|aW&cr<<(uint(cs)%64))|(int64(uint64(aW)>>(uint(cs)%64))&cr|int64(uint64(aW)>>(uint(cq)%64))&cp|(int64(uint64(aW)>>(uint(co)%64))&cn|int64(uint64(aW)>>(uint(cm)%64)))))*aV, int64(23))
at:
	hE = *(*int64)(unsafe.Add(a, uint32(db)))
	aX = fD ^ hE
	ct = 56
	cu = 65280
	cv = 40
	cw = 16711680
	cx = 24
	cy = 4278190080
	cz = 8
	hF = *(*int64)(unsafe.Add(a, uint32(db)+8))
	aY = fE ^ hF
	bW = (aX<<(uint(ct)%64) | aX&cu<<(uint(cv)%64) | (aX&cw<<(uint(cx)%64) | aX&cy<<(uint(cz)%64)) | (int64(uint64(aX)>>(uint(cz)%64))&cy | int64(uint64(aX)>>(uint(cx)%64))&cw | (int64(uint64(aX)>>(uint(cv)%64))&cu | int64(uint64(aX)>>(uint(ct)%64))))) * (aY ^ -1)
	fH = base.I64_rotl(bW<<(uint(ct)%64)|bW&cu<<(uint(cv)%64)|(bW&cw<<(uint(cx)%64)|bW&cy<<(uint(cz)%64))|(int64(uint64(bW)>>(uint(cz)%64))&cy|int64(uint64(bW)>>(uint(cx)%64))&cw|(int64(uint64(bW)>>(uint(cv)%64))&cu|int64(uint64(bW)>>(uint(ct)%64))))^(fG+fF)^(aY<<(uint(ct)%64)|aY&cu<<(uint(cv)%64)|(aY&cw<<(uint(cx)%64)|aY&cy<<(uint(cz)%64))|(int64(uint64(aY)>>(uint(cz)%64))&cy|int64(uint64(aY)>>(uint(cx)%64))&cw|(int64(uint64(aY)>>(uint(cv)%64))&cu|int64(uint64(aY)>>(uint(ct)%64)))))*aX, int64(23))
	eY = 16
	eZ = eX + -16
	if uint32(eY) < uint32(eZ) {
		db = db + eY
		eX = eZ
		fG = fH
		goto at
	}
	b4 = fH
	goto e
ab:
	fc = b3
	fd = 0
	goto ad
a:
	fb = cJ + 1
	if fb != l2 {
		cJ = fb
		eT = cN
		goto P
	}
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(d5+-4))) = cJ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	if 0 < gS {
		goto au
	}
	Fn224(m, b2)
	a = m.M
	cN = b3
	goto a
ac:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(a2+dc))))
	if e3 < 0 {
		e5 = e3
		cM = dc
		goto av
	}
	hG = *(*int64)(unsafe.Add(a, uint32(a2)))
	e4 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(hG&-9187201950435737472))) >> 3)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a2+e4))))
	e5 = gO
	cM = e4
av:
	e6 = base.I32_wrap_i64(fJ) & 127
	*(*uint8)(unsafe.Add(a, uint32(a2+cM))) = uint8(e6)
	e7 = -8
	*(*uint8)(unsafe.Add(a, uint32(a2+(cM+e7)&cK+8))) = uint8(e6)
	dd = a2 - cM<<4
	*(*int32)(unsafe.Add(a, uint32(dd+-16))) = b2
	*(*int32)(unsafe.Add(a, uint32(dd+-12))) = I
	*(*int32)(unsafe.Add(a, uint32(dd+e7))) = F
	*(*int32)(unsafe.Add(a, uint32(dd+-4))) = cJ
	gP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gP + e8
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gQ - e5&e8
	cN = cM
	goto a
au:
	e9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e9 {
		cN = b3
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fa
	if fa != 0 {
		cN = b3
		goto a
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	cN = b3
	goto a
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jo, b, jp, eB, eC, jq, cJ, jr, js, jt, eD, aV, ju, cK, cL, aW int32
	var cM, aX, cN, eE, cO, eF, jv, cP, eG, eH, q, cQ, eI, eJ, cR, ag int32
	var eK, r, s, Y, C, cS, jw, i, c, jx, jy, eL, eM, bw, jz, eN int32
	var eO, bx, cT, eP, cU, by, t, bz, jA, aZ, eQ, jB, jC, cV, bA, jD int32
	var at, cW, eR, jE, eS, cX, jF, jG, jH, jI, jJ, cY, a0, eT, eU, eV int32
	var eW, eX, cZ, jK, au, c0, eY, jL, eZ, c1, jM, jN, jO, jP, jQ, e0 int32
	var bB, e1, jR, bC, jS, av, c2, e2, jT, e3, c3, jU, jV, jW, jX, e4 int32
	var c4, bD, e5, a1, e6, jY, e7, bE, e8, jZ, c5, D, e9, fa, j0, j1 int32
	var j2, c6, c7, c8, c9, da, Z, n, aY, db, f, dc, fb, fc, j3, j4 int32
	var fd, fe, ff, fg, fh, fi, bF, fj, dd, de, fk, fl, fm, fn, bG, a2 int32
	var j5, j6, j7, j8, j9, fo, fp, ka, bH, fq, kb, df, E, fr, fs, ft int32
	var fu, fv, fw, aw, dg, fx, kc, a3, kd, bI, ke, ax, dh, fy, di, fz int32
	var kf, fA, dj, dk, kg, kh, ki, kj, kk, kl, dl, dm, fB, dn, do, fC int32
	var fD, fE, fF, fG, fH, dp, km, ay, dq, fI, kn, fJ, dr, ko, kp, kq int32
	var kr, ks, fK, bJ, fL, bK, fM, fN, fO, ds, bL, kt, a4, a5, ku, kv int32
	var fP, fQ, az, aA, aB, aC, kw, kx, fR, fS, ah, ai, aj, ak, fT, fU int32
	var fV, fW, F, G, H, fX, fY, fZ, f0, f1, f2, f3, f4, ky, kz, f5 int32
	var f6, f7, kA, u, bM, f8, f9, dt, al, v, w, I, kB, d, du, j int32
	var kC, kD, kE, kF, kG, kH, ga, gb, bN, kI, gc, gd, bO, dv, ge, bP int32
	var x, bQ, kJ, a6, gf, kK, kL, dw, bR, kM, aD, dx, gg, kN, gh, dy int32
	var kO, kP, kQ, kR, kS, dz, a7, gi, gj, gk, gl, gm, dA, kT, aE, dB int32
	var gn, kU, gp, dC, kV, kW, kX, kY, kZ, gq, bS, gr, k0, bT, k1, aF int32
	var dD, gs, k2, gt, dE, k3, k4, k5, k6, k7, bU, gu, a8, gv, k8, gw int32
	var bV, gx, k9, dF, J, gy, gz, la, lb, lc, dG, dH, dI, dJ, aa, o int32
	var g, dK, gA, dL, gB, gC, ld, le, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var lf, gL, gM, gN, gO, bW, a9, lg, lh, li, lj, lk, gP, gQ, ll, bX int32
	var gR, lm, dM, K, gS, gT, gU, gV, gW, gX, aG, dN, gY, ln, ba, lo int32
	var bY, lp, aH, dO, gZ, dP, g0, lq, g1, dQ, dR, lr, ls, lt, lu, lv int32
	var lw, dS, dT, g2, dU, dV, g3, g4, g5, g6, g7, g8, dW, lx, aI, dX int32
	var g9, ly, ha, dY, lz, lA, lB, lC, lD, hb, bZ, hc, b0, hd, he, hf int32
	var hg, b1, lE, bb, bc, lF, lG, hh, hi, aJ, aK, aL, lH, lI, hj, hk int32
	var am, an, ao, hl, hm, hn, ho, L, N, O, hp, hq, hr, hs, ht, hu int32
	var hv, lJ, b2, b3, b4, b5, b6, b7, hw, hx, bd, be, bf, lK, lL, dZ int32
	var b8, hy, lM, lN, lO, lP, b9, hz, lQ, hA, k, lR, hB, d0, lS, lT int32
	var lU, hC, hD, hE, hF, lV, lW, d1, hG, hH, ca, hI, hJ, lX, y, bg int32
	var hK, hL, d2, ap, z, A, P, lY, e, d3, l, lZ, l4, l5, l6, l7 int32
	var l8, hM, hN, cb, l9, hO, hP, cc, d4, hQ, cd, B, ce, ma, bh, hR int32
	var mb, mc, d5, cf, md, aM, d6, hS, me, hT, d7, mf, mg, mh, mi, mj int32
	var d8, bi, hU, hV, hW, hX, hY, d9, mk, aN, ea, hZ, ml, h0, eb, mm int32
	var mn, mo, mp, mq, h1, cg, h2, mr, ch, ms, aO, ec, h3, mt, h4, ed int32
	var mu, mv, mw, mx, my, ci, h5, bj, h6, mz, h7, cj, h8, mA, ee, Q int32
	var h9, ia, mB, mC, mD, ef, eg, eh, ei, ab, p, h, ej, ib, ek, ic int32
	var id, mE, mF, ie, ig, ih, ii, ij, ik, il, im, mG, in, io, ip, iq int32
	var ck, bk, mH, mI, mJ, mK, mL, ir, is, mM, cl, it, mN, el, R, iu int32
	var iv, iw, ix, iy, iz, aP, em, iA, mO, bl, mP, cm, mQ, aQ, en, iB int32
	var eo, iC, mR, iD, ep, eq, mS, mT, mU, mV, mW, mX, er, es, iE, et int32
	var eu, iF, iG, iH, iI, iJ, iK, ev, mY, aR, ew, iL, mZ, iM, ex, m0 int32
	var m1, m2, m3, m4, iN, cn, iO, co, iP, iQ, iR, iS, cp, m5, bm, bn int32
	var m6, m7, iT, iU, aS, aT, aU, m8, m9, iV, iW, aq, ar, as, iX, iY int32
	var iZ, i0, S, T, U, i1, i2, i3, i4, i5, i6, i7, na, cq, cr, cs int32
	var ct, cu, cv, i8, i9, bo, bp, bq, nb, cw, cx, cy, cz, cA, cB, ja int32
	var jb, ac, ad, ae, nc, nd, ey, jc, jd, cC, je, jf int32
	var ne, nf, ng, nh, ni, jg, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, ez, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, br, V, eA, nU int64
	var nV, jh, ji, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, jj, n6, n7 int64
	var n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on int64
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, bs int64
	var W, cD, cE, bt, oD, oE, oF, oG, oH, oI, oJ, oK, oL, jk, oM, oN int64
	var jl, jm, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, jn, oY, oZ, o0 int64
	var o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg int64
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, bu, X int64
	var cF, cG, bv, pv, pw, cH, cI, af, px, py int64
	jo = m.G0
	b = jo - 608
	m.G0 = b
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if eB == 2 {
		goto aT
	}
	eC = eB
aU:
	if eC&1 != 0 {
		goto aV
	}
	Fn1955(m, b+488, l2)
	a = m.M
aW:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ne
	jq = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jq
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if cJ == -1 {
		goto aX
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nh
	jr = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jr
	ni = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ni
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ
a:
	m.G0 = b + 608
	return
aV:
	Fn1956(m, b+488, l2)
	a = m.M
	goto aW
aT:
	eC = jp
	goto aU
aX:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jg
	js = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eD = 8
	aV = jt + eD
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cK = ju + eD
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(jg) {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741824 <= eF {
		cP = cO
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eF + 1
	jv = *(*int32)(unsafe.Add(a, uint32(eE)))
	cP = jv
a0:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	eH = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == eG {
		goto a1
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 34359738368
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn2037(m, b+120, eI, b+48)
	a = m.M
	nj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nq
	eJ = b + 404
	cR = b + 276
	ag = b + 544
	eK = 8
	r = eK
	s = cQ
	Y = eK
	C = cQ
l:
	Fn2038(m, b+248, b+184)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cS == -2 {
		goto a2
	}
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(jw)
	i = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cS == -1 {
		goto a3
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+268))
	jx = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	ns = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nt
	cw = cS
	cx = c
	cy = i
	cH = nr
u:
	Fn2039(m, b+184)
	a = m.M
	cz = cw
	cA = cx
	cB = cy
	cI = cH
a4:
	Fn1268(m, b+104)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(q)))
	if ja <= 1073741823 {
		goto a5
	}
	ac = cz
	ad = cA
	ae = cB
	af = cI
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	px = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = py
	nc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(nd) < 2 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jc {
		goto C
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jd
	if jd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cC == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < je {
		goto a
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jf
	if jf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	goto a
m:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pw
	nb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nb
	ac = bo
	ad = bp
	ae = bq
	af = bv
	goto b
D:
	Fn1268(m, b+68)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if i8 <= 1073741823 {
		goto a6
	}
	bo = ct
	bp = cu
	bq = cv
	bv = cG
	goto m
p:
	Fn2039(m, b+184)
	a = m.M
	ct = cq
	cu = cr
	cv = cs
	cG = cF
	goto D
a7:
	Fn193(m, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	lX = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto a9
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 34359738368
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dZ
	Fn1975(m, b+120, b+488)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	jl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	oO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jm
	oP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oT
	hL = b + 404
	d2 = b + 204
	ap = b + 544
	z = 8
	A = bg
	P = bg
n:
	Fn1975(m, b+488, b+224)
	a = m.M
	oU = *(*int64)(unsafe.Add(a, uint32(d2)+8))
	oV = *(*int64)(unsafe.Add(a, uint32(d2)))
	oW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oW
	lY = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	oX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oX
	jn = *(*int64)(unsafe.Add(a, uint32(b)+196))
	oY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oU
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = lY
	e = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oZ
	l = *(*int32)(unsafe.Add(a, uint32(b)+192))
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o0
	if d3 == -2 {
		goto ba
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lZ
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o2
	l4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(l4)
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l5 + 1
	if d3 == -1 {
		goto bb
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o4
	cq = d3
	cr = e
	cs = l
	cF = jn
	goto p
E:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = lV
	oM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oN
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(l0))) = hE
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jk<<32 | base.I64_extend_i32_u(hF)
	lW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(lW) < 2 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hG {
		goto F
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = hH
	if hH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
F:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ca == 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hI {
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hJ
	if hJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto a
aZ:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dZ = m.Env.PyObject_Dir(m, lL)
	a = m.M
	if dZ != 0 {
		goto a8
	}
	b8 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if b8 == 0 {
		goto bc
	}
	hy = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[5])))
	if lN == 2 {
		goto bd
	}
	Fn187(m, b+607)
	a = m.M
bd:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[6])))
	if lM == lP {
		goto a7
	}
	b9 = b + 568
	hz = 0
	lQ = m.G0
	hA = 48
	k = lQ - hA
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(hz)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(hz)
	lR = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(lR)
	Fn3039(m, k+36, k+47)
	a = m.M
	oF = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b9)+24)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b9)+16)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b9))) = oI
	m.G0 = k + hA
	hB = hy
be:
	d0 = b + 580
	oJ = *(*int64)(unsafe.Add(a, uint32(d0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oK
	lS = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lS
	oL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+576)))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+572))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+568))
	hC = lU
	hD = hB
	hE = 1
	hF = lT
	jk = oL
	goto E
aY:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1972(m, b+488, kz)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+500))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if f7 == -1 {
		goto bf
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kA
	nU = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nV
	hC = f5
	hD = f6
	hE = f7
	hF = base.I32_wrap_i64(eA)
	jk = int64(uint64(eA) >> 32)
	goto E
a1:
	ky = m.G1
	Fn167(m, ky+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = f1
	s = f2
	Y = f3
	C = f4
	goto l
c:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		cw = F
		cx = G
		cy = H
		cH = V
		goto u
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		cw = F
		cx = G
		cy = H
		cH = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cw = F
	cx = G
	cy = H
	cH = V
	goto u
f:
	fT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fT {
		goto I
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fU
	if fU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		r = ah
		s = ai
		Y = aj
		C = ak
		goto l
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fW
	if fW != 0 {
		r = ah
		s = ai
		Y = aj
		C = ak
		goto l
	}
	f1 = ah
	f2 = ai
	f3 = aj
	f4 = ak
	goto G
J:
	switch aw {
	case 0:
		goto bg
	default:
	case 2:
		goto bh
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nT
	kt = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kt
	br = *(*int64)(unsafe.Add(a, uint32(b)+356))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if f == 0 {
		F = aw
		G = a5
		H = a4
		V = br
		goto c
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[4])))
	if 0 < kv {
		goto bi
	}
	Fn224(m, f)
	a = m.M
	F = aw
	G = a5
	H = a4
	V = br
	goto c
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if f == 0 {
		goto bj
	}
	Fn547(m, b+488, q, f, a2)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if j5 == 0 {
		goto bk
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nL
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	nM = *(*int64)(unsafe.Add(a, uint32(b)+500))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	F = 1
	G = dc
	H = j7
	V = nM
	goto c
bl:
	Fn1891(m, b+344, aV, b+68, l3)
	a = m.M
	fm = 0
	fn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if fn != -1 {
		aw = fn
		dg = fm
		goto J
	}
	bG = fm
	goto K
L:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = base.I64_extend_i32_u(fj)
	de = 0
	fk = *(*int32)(unsafe.Add(a, uint32(q)))
	if fk <= 1073741823 {
		goto bm
	}
	ac = de
	ad = dd
	ae = bF
	af = ez
	goto b
M:
	dc = jy & 1
	if dc != 0 {
		goto bn
	}
	fb = 0
bo:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(fb)
	if cL&1 != 0 {
		goto bp
	}
	Fn1891(m, b+344, aV, b+68, l3)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if fc == -1 {
		bG = db
		goto K
	}
	aw = fc
	dg = db
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	Fn1887(m, b+80)
	a = m.M
	Z = c6
	n = c7
	aY = c8
	db = c9
	f = 0
	goto M
bq:
	c6 = cT
	c7 = eP
	c8 = cU
	c9 = by
	da = t + 72
	goto v
br:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn1261(m, b+304)
	a = m.M
	ah = r
	ai = s
	aj = Y
	ak = C
	goto f
bx:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nI
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j0
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+316))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	F = eL
	G = j2
	H = j1
	V = nJ
	goto c
a2:
	Fn2039(m, b+184)
	a = m.M
	if s != 0 {
		bF = r
		fj = s
		goto L
	}
	if cN == 0 {
		goto by
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(e7) < uint32(aX) {
		goto bz
	}
by:
	Fn1268(m, b+104)
	a = m.M
	ac = -1
	ad = q
	ae = r
	af = 0
	goto b
a3:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	Fn1891(m, b+304, cK, b+300, l3)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch eL + 1 {
	case 0:
	case 1:
		goto bA
	default:
		goto bx
	case 3:
		goto bw
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Z = r
	n = s
	aY = Y
	db = C
	f = jY
	goto M
bA:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	eN = eM * 72
	eO = bw + eN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eO
	if eM == 0 {
		c6 = r
		c7 = s
		c8 = Y
		c9 = C
		da = bw
		goto v
	}
	bx = 0
	cT = r
	eP = s
	cU = Y
	by = C
bB:
	t = bw + bx
	bz = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if bz == -2 {
		goto bq
	}
	nu = *(*int64)(unsafe.Add(a, uint32(t+60)))
	*(*int64)(unsafe.Add(a, uint32(eJ))) = nu
	jA = *(*int32)(unsafe.Add(a, uint32(t+68)))
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bz
	nv = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nB
	aZ = m.Env.Malloc(m, int32(5))
	a = m.M
	if aZ == 0 {
		goto bv
	}
	eQ = m.G1
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+4)) = uint8(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jC
	if bz == -1 {
		goto bC
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if cV != bz {
		goto N
	}
	bA = b + 400
	jD = m.G0
	at = jD - 16
	m.G0 = at
	cW = 4
	eR = *(*int32)(unsafe.Add(a, uint32(bA)))
	jE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eS = eR << 1
	if uint32(cW) < uint32(eS) {
		goto bD
	}
	cX = cW
bE:
	Fn259(m, at+cW, eR, jE, cX, 8, 16)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if jF != 1 {
		goto bF
	}
	jG = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, jG, jH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	c6 = c4
	c7 = a1
	c8 = bD
	c9 = a1
	da = eO
	goto v
O:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eT
	base.MemoryCopy(m, b+488, b+344, int32(72))
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
bH:
	Fn1314(m, b+416, c)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto P
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if eX == -1 {
		goto bI
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if cZ != eX {
		goto Q
	}
	jK = m.G0
	au = jK - 16
	m.G0 = au
	c0 = 4
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	jL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eZ = eY << 1
	if uint32(c0) < uint32(eZ) {
		goto bJ
	}
	c1 = c0
bK:
	Fn259(m, au+c0, eY, jL, c1, 8, 16)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if jM != 1 {
		goto bL
	}
	jN = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, jN, jO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	a0 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a0 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(a0))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	eT = 1
	goto O
N:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cY = jJ + cV<<4
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(cY))) = 21474836480
	eT = cV + 1
	goto O
bD:
	cX = eS
	goto bE
bF:
	jI = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cX
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = jI
	m.G0 = at + 16
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e1
	base.MemoryCopy(m, b+416, b+488, int32(72))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if by != jR {
		c4 = cT
		bD = cU
		goto S
	}
	bC = b + 104
	jS = m.G0
	av = jS - 16
	m.G0 = av
	c2 = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	jT = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	e3 = e2 << 1
	if uint32(c2) < uint32(e3) {
		goto bM
	}
	c3 = c2
bN:
	Fn259(m, av+c2, e2, jT, c3, 8, 72)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if jU != 1 {
		goto bO
	}
	jV = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, jV, jW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bB = m.Env.Malloc(m, int32(48))
	a = m.M
	if bB == 0 {
		goto bt
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bB))) = nF
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	e1 = 1
	goto R
Q:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+548))
	e0 = jQ + cZ<<4
	nC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(e0))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = nD
	e1 = cZ + 1
	goto R
bJ:
	c1 = eZ
	goto bK
bL:
	jP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = jP
	m.G0 = au + 16
	goto Q
S:
	e5 = 72
	base.MemoryCopy(m, bD+C*72+bx, b+416, e5)
	a1 = by + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	e6 = bx + e5
	if eN != e6 {
		bx = e6
		cT = c4
		eP = a1
		cU = bD
		by = a1
		goto bB
	}
	goto bG
bP:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = e4
	bD = e4
	goto S
bM:
	c3 = e3
	goto bN
bO:
	jX = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bC))) = c3
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = jX
	m.G0 = av + 16
	goto bP
bz:
	bE = m.Env.Malloc(m, int32(10))
	a = m.M
	if bE == 0 {
		goto bs
	}
	e8 = m.G1
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(e8)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(bE)+8)) = uint16(jZ)
	nG = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(bE))) = nG
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = m.Env.Malloc(m, int32(72))
	a = m.M
	if D == 0 {
		goto br
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = e9 + 1
bQ:
	fa = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = fa
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = e7
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = aX
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	cz = 0
	cA = 1
	cB = D
	cI = 1
	goto a4
bn:
	fb = eI
	goto bo
bp:
	if n == 0 {
		goto bl
	}
	if f == 0 {
		goto q
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[4])))
	if 0 < j4 {
		goto bR
	}
	Fn224(m, f)
	a = m.M
q:
	ff = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ff {
		goto T
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fg
	if fg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto U
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	Fn2039(m, b+184)
	a = m.M
	bF = Z
	fj = n
	goto L
bR:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto q
bm:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fl
	if fl != 0 {
		ac = de
		ad = dd
		ae = bF
		af = ez
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ac = de
	ad = dd
	ae = bF
	af = ez
	goto b
g:
	ft = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		r = Z
		s = n
		Y = aY
		C = bG
		goto l
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		r = Z
		s = n
		Y = aY
		C = bG
		goto l
	}
	f1 = Z
	f2 = n
	f3 = aY
	f4 = bG
	goto G
bk:
	if cM == 0 {
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ka) <= uint32(aW) {
		goto g
	}
	bH = m.Env.Malloc(m, int32(10))
	a = m.M
	if bH == 0 {
		goto bS
	}
	fq = m.G1
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(bH)+8)) = uint16(kb)
	nN = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(bH))) = nN
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = m.Env.Malloc(m, int32(72))
	a = m.M
	if E == 0 {
		goto bT
	}
	fr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fr + 1
bU:
	fs = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = fs
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = aW
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(E))) = fs
	F = 0
	G = 1
	H = E
	V = 1
	goto c
bj:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[4])))
	if !(0 < j9) {
		Fn224(m, a2)
		a = m.M
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
bT:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if f == 0 {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		goto f
	}
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[4])))
	if 0 < kx {
		goto bV
	}
	Fn224(m, f)
	a = m.M
	ah = az
	ai = aA
	aj = aB
	ak = aC
	goto f
bh:
	Fn1261(m, b+344)
	a = m.M
	az = Z
	aA = n
	aB = aY
	aC = dg
	goto w
bW:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if dc != 0 {
		goto bX
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(a3) <= uint32(kd-n) {
		goto bY
	}
	bI = b + 104
	ke = m.G0
	ax = ke - 16
	m.G0 = ax
	dh = a3 + n
	if uint32(a3) <= uint32(dh) {
		goto bZ
	}
	fy = 0
	Fn257(m, fy, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn1268(m, b+344|4)
	a = m.M
	az = Z
	aA = n
	aB = aY
	aC = dg
	goto w
W:
	if kc == 0 {
		goto b0
	}
	m.Env.Free(m, fx)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	az = ds
	aA = bL
	aB = ds
	aC = bL
	goto w
X:
	fB = 72
	dn = fx
	do = dl + dm*fB
	fC = dm
	fD = a3 * fB
b1:
	base.MemoryCopy(m, b+488, dn, int32(72))
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fE + 1
b2:
	Fn1314(m, b+416, c)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto Y
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fG
	if fG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if fH == -1 {
		goto b3
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if dp != fH {
		goto Z
	}
	km = m.G0
	ay = km - 16
	m.G0 = ay
	dq = 4
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	kn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fJ = fI << 1
	if uint32(dq) < uint32(fJ) {
		goto b4
	}
	dr = dq
b5:
	Fn259(m, ay+dq, fI, kn, dr, 8, 16)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ko != 1 {
		goto b6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn257(m, kp, kq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if a3 == 0 {
		ds = Z
		bL = n
		goto W
	}
	dl = Z
	dm = n
	goto X
b7:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dl = kk
	dm = kl
	goto X
bZ:
	di = 4
	fz = *(*int32)(unsafe.Add(a, uint32(bI)))
	kf = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fA = fz << 1
	if uint32(dh) < uint32(fA) {
		goto b8
	}
	dj = dh
b9:
	if uint32(dj) < uint32(di) {
		goto ca
	}
	dk = dj
cb:
	Fn259(m, ax+di, fz, kf, dk, 8, 72)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if kg != 1 {
		goto cc
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn257(m, kh, ki)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	dj = fA
	goto b9
ca:
	dk = di
	goto cb
cc:
	kj = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dk
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = kj
	m.G0 = ax + 16
	goto b7
cd:
	ds = dl
	bL = fN
	goto W
aa:
	bK = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fL
	fM = b + 416
	base.MemoryCopy(m, fM, b+488, bK)
	base.MemoryCopy(m, do, fM, bK)
	fN = fC + 1
	fO = fD + -72
	if fO != 0 {
		dn = dn + bK
		do = do + bK
		fC = fN
		fD = fO
		goto b1
	}
	goto cd
b3:
	bJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if bJ == 0 {
		goto bW
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	fL = 1
	goto aa
Z:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+548))
	fK = ks + dp<<4
	nO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(fK))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = nP
	fL = dp + 1
	goto aa
b4:
	dr = fJ
	goto b5
b6:
	kr = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = kr
	m.G0 = ay + 16
	goto Z
bi:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		F = aw
		G = a5
		H = a4
		V = br
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		F = aw
		G = a5
		H = a4
		V = br
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = aw
	G = a5
	H = a4
	V = br
	goto c
bV:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		goto f
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	if fS != 0 {
		ah = az
		ai = aA
		aj = aB
		ak = aC
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = az
	ai = aA
	aj = aB
	ak = aC
	goto f
bf:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto ce
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 34359738368
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = f6
	Fn2000(m, b+120, b+488)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	jh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ji
	nW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ji
	nX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n1
	f9 = b + 404
	dt = b + 204
	al = b + 544
	v = 8
	w = bM
	I = bM
o:
	Fn2000(m, b+488, b+224)
	a = m.M
	n2 = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	n3 = *(*int64)(unsafe.Add(a, uint32(dt)))
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n4
	kB = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n5
	jj = *(*int64)(unsafe.Add(a, uint32(b)+196))
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kB
	d = *(*int32)(unsafe.Add(a, uint32(b)+188))
	du = *(*int32)(unsafe.Add(a, uint32(b)+184))
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n7
	j = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n8
	if du == -2 {
		goto cf
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kC
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oa
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kE + 1
	if du == -1 {
		goto cg
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	ob = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oc
	b2 = du
	b3 = d
	b4 = j
	cD = jj
x:
	Fn2039(m, b+184)
	a = m.M
	b5 = b2
	b6 = b3
	b7 = b4
	cE = cD
ch:
	Fn1268(m, b+68)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	if hw <= 1073741823 {
		goto ci
	}
	bd = b5
	be = b6
	bf = b7
	bt = cE
r:
	oD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oE
	lK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lK
	ac = bd
	ad = be
	ae = bf
	af = bt
	goto b
ce:
	lJ = m.G1
	Fn167(m, lJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = ht
	w = hu
	I = hv
	goto o
d:
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hp {
		goto ac
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hq
	if hq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hr {
		b2 = L
		b3 = N
		b4 = O
		cD = W
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hs
	if hs != 0 {
		b2 = L
		b3 = N
		b4 = O
		cD = W
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b2 = L
	b3 = N
	b4 = O
	cD = W
	goto x
h:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hl {
		goto ad
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hm
	if hm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hn {
		v = am
		w = an
		I = ao
		goto o
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho != 0 {
		v = am
		w = an
		I = ao
		goto o
	}
	ht = am
	hu = an
	hv = ao
	goto ab
ae:
	switch aG {
	case 0:
		goto cj
	default:
	case 2:
		goto ck
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oC
	lE = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lE
	bs = *(*int64)(unsafe.Add(a, uint32(b)+356))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if g == 0 {
		L = aG
		N = bc
		O = bb
		W = bs
		goto d
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[4])))
	if 0 < lG {
		goto cl
	}
	Fn224(m, g)
	a = m.M
	L = aG
	N = bc
	O = bb
	W = bs
	goto d
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if g == 0 {
		goto cm
	}
	Fn547(m, b+488, u, g, a9)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if lg == 0 {
		goto cn
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ou
	lh = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lh
	ov = *(*int64)(unsafe.Add(a, uint32(b)+500))
	li = *(*int32)(unsafe.Add(a, uint32(b)+496))
	L = 1
	N = dL
	O = li
	W = ov
	goto d
co:
	Fn1891(m, b+344, aV, b+300, l3)
	a = m.M
	gN = 0
	gO = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if gO != -1 {
		aG = gO
		dN = gN
		goto ae
	}
	bW = gN
	goto af
ag:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto ah
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	bd = 0
	be = lf
	bf = gJ
	bt = base.I64_extend_i32_u(gK)
	goto r
ai:
	gA = 0
	dL = base.B2i32(kG != gA) & base.B2i32(kH == -2)
	if dL != 0 {
		goto cp
	}
	gB = gA
cq:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(gB)
	if cL&1 != 0 {
		goto cr
	}
	Fn1891(m, b+344, aV, b+300, l3)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if gC == -1 {
		bW = dK
		goto af
	}
	aG = gC
	dN = dK
	goto ae
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ
	Fn1887(m, b+104)
	a = m.M
	aa = dG
	o = dH
	g = 0
	dK = dI
	goto ai
cs:
	dG = dv
	dH = ge
	dI = bP
	dJ = x + 72
	goto y
ct:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn1261(m, b+304)
	a = m.M
	am = v
	an = w
	ao = I
	goto h
cz:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = or
	la = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = la
	os = *(*int64)(unsafe.Add(a, uint32(b)+316))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+308))
	L = ga
	N = lc
	O = lb
	W = os
	goto d
cf:
	Fn2039(m, b+184)
	a = m.M
	if w != 0 {
		gJ = v
		gK = w
		goto ag
	}
	if cN == 0 {
		goto cA
	}
	gw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(gw) < uint32(aX) {
		goto cB
	}
cA:
	Fn1268(m, b+68)
	a = m.M
	bd = -1
	be = u
	bf = v
	bt = jj
	goto r
cg:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	Fn1891(m, b+304, cK, b+100, l3)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch ga + 1 {
	case 0:
	case 1:
		goto cC
	default:
		goto cz
	case 3:
		goto cy
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aa = v
	o = w
	g = k8
	dK = I
	goto ai
cC:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	gc = gb * 72
	gd = bN + gc
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	if gb == 0 {
		dG = v
		dH = w
		dI = I
		dJ = bN
		goto y
	}
	bO = 0
	dv = v
	ge = w
	bP = I
cD:
	x = bN + bO
	bQ = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if bQ == -2 {
		goto cs
	}
	od = *(*int64)(unsafe.Add(a, uint32(x+60)))
	*(*int64)(unsafe.Add(a, uint32(f9))) = od
	kJ = *(*int32)(unsafe.Add(a, uint32(x+68)))
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bQ
	oe = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = of
	og = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ok
	a6 = m.Env.Malloc(m, int32(5))
	a = m.M
	if a6 == 0 {
		goto cx
	}
	gf = m.G1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(a6)+4)) = uint8(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = kL
	if bQ == -1 {
		goto cE
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if dw != bQ {
		goto aj
	}
	bR = b + 400
	kM = m.G0
	aD = kM - 16
	m.G0 = aD
	dx = 4
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	kN = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gh = gg << 1
	if uint32(dx) < uint32(gh) {
		goto cF
	}
	dy = dx
cG:
	Fn259(m, aD+dx, gg, kN, dy, 8, 16)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if kO != 1 {
		goto cH
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, kP, kQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	dG = bU
	dH = a8
	dI = a8
	dJ = gd
	goto y
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gi
	base.MemoryCopy(m, b+488, b+344, int32(72))
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cJ:
	Fn1314(m, b+416, d)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto al
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gl
	if gl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if gm == -1 {
		goto cK
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if dA != gm {
		goto am
	}
	kT = m.G0
	aE = kT - 16
	m.G0 = aE
	dB = 4
	gn = *(*int32)(unsafe.Add(a, uint32(al)))
	kU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gp = gn << 1
	if uint32(dB) < uint32(gp) {
		goto cL
	}
	dC = dB
cM:
	Fn259(m, aE+dB, gn, kU, dC, 8, 16)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if kV != 1 {
		goto cN
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn257(m, kW, kX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	a7 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a7 == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(a7))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	gi = 1
	goto ak
aj:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+404))
	dz = kS + dw<<4
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(dz))) = 21474836480
	gi = dw + 1
	goto ak
cF:
	dy = gh
	goto cG
cH:
	kR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dy
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = kR
	m.G0 = aD + 16
	goto aj
an:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gr
	base.MemoryCopy(m, b+416, b+488, int32(72))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bP != k0 {
		bU = dv
		goto ao
	}
	bT = b + 68
	k1 = m.G0
	aF = k1 - 16
	m.G0 = aF
	dD = 4
	gs = *(*int32)(unsafe.Add(a, uint32(bT)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gt = gs << 1
	if uint32(dD) < uint32(gt) {
		goto cO
	}
	dE = dD
cP:
	Fn259(m, aF+dD, gs, k2, dE, 8, 72)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if k3 != 1 {
		goto cQ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Fn257(m, k4, k5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	bS = m.Env.Malloc(m, int32(48))
	a = m.M
	if bS == 0 {
		goto cv
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bS))) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	gr = 1
	goto an
am:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+548))
	gq = kZ + dA<<4
	ol = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(gq))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = om
	gr = dA + 1
	goto an
cL:
	dC = gp
	goto cM
cN:
	kY = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = kY
	m.G0 = aE + 16
	goto am
ao:
	gu = 72
	base.MemoryCopy(m, bU+I*72+bO, b+416, gu)
	a8 = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	gv = bO + gu
	if gc != gv {
		bO = gv
		dv = bU
		ge = a8
		bP = a8
		goto cD
	}
	goto cI
cR:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bU = k7
	goto ao
cO:
	dE = gt
	goto cP
cQ:
	k6 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dE
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = k6
	m.G0 = aF + 16
	goto cR
cB:
	bV = m.Env.Malloc(m, int32(10))
	a = m.M
	if bV == 0 {
		goto cu
	}
	gx = m.G1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(gx)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(bV)+8)) = uint16(k9)
	op = *(*int64)(unsafe.Add(a, uint32(gx)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(bV))) = op
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = m.Env.Malloc(m, int32(72))
	a = m.M
	if J == 0 {
		goto ct
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gy {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gy + 1
cS:
	gz = -1
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = gz
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = gw
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = aX
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(J))) = gz
	b5 = 0
	b6 = 1
	b7 = J
	cE = 1
	goto ch
cp:
	gB = f8
	goto cq
cr:
	if o == 0 {
		goto co
	}
	if g == 0 {
		goto s
	}
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[4])))
	if 0 < le {
		goto cT
	}
	Fn224(m, g)
	a = m.M
s:
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gF {
		goto ap
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gG
	if gG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	gH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gH {
		goto aq
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gI
	if gI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	Fn2039(m, b+184)
	a = m.M
	gJ = aa
	gK = o
	goto ag
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto s
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto s
i:
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto ar
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gV
	if gV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		v = aa
		w = o
		I = bW
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX
	if gX != 0 {
		v = aa
		w = o
		I = bW
		goto o
	}
	ht = aa
	hu = o
	hv = bW
	goto ab
cn:
	if cM == 0 {
		goto i
	}
	ll = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ll) <= uint32(aW) {
		goto i
	}
	bX = m.Env.Malloc(m, int32(10))
	a = m.M
	if bX == 0 {
		goto cU
	}
	gR = m.G1
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(gR)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(bX)+8)) = uint16(lm)
	ow = *(*int64)(unsafe.Add(a, uint32(gR)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(bX))) = ow
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = m.Env.Malloc(m, int32(72))
	a = m.M
	if K == 0 {
		goto cV
	}
	gS = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < gS {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = gS + 1
cW:
	gT = -1
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = gT
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = aW
	*(*int64)(unsafe.Add(a, uint32(K)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(K))) = gT
	L = 0
	N = 1
	O = K
	W = 1
	goto d
cm:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[4])))
	if !(0 < lk) {
		Fn224(m, a9)
		a = m.M
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gP {
		goto i
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gQ
	if gQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto i
cV:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if g == 0 {
		am = aJ
		an = aK
		ao = aL
		goto h
	}
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[4])))
	if 0 < lI {
		goto cX
	}
	Fn224(m, g)
	a = m.M
	am = aJ
	an = aK
	ao = aL
	goto h
ck:
	Fn1261(m, b+344)
	a = m.M
	aJ = aa
	aK = o
	aL = dN
	goto z
cY:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	if dL != 0 {
		goto cZ
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+356))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(ba) <= uint32(lo-o) {
		goto c0
	}
	bY = b + 68
	lp = m.G0
	aH = lp - 16
	m.G0 = aH
	dO = ba + o
	if uint32(ba) <= uint32(dO) {
		goto c1
	}
	gZ = 0
	Fn257(m, gZ, gZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn1268(m, b+344|4)
	a = m.M
	aJ = aa
	aK = o
	aL = dN
	goto z
as:
	if ln == 0 {
		goto c2
	}
	m.Env.Free(m, gY)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	aJ = hg
	aK = b1
	aL = b1
	goto z
at:
	g2 = 72
	dU = gY
	dV = dS + dT*g2
	g3 = dT
	g4 = ba * g2
c3:
	base.MemoryCopy(m, b+488, dU, int32(72))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g5 + 1
c4:
	Fn1314(m, b+416, d)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g6 {
		goto au
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g7
	if g7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if g8 == -1 {
		goto c5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if dW != g8 {
		goto av
	}
	lx = m.G0
	aI = lx - 16
	m.G0 = aI
	dX = 4
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	ly = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ha = g9 << 1
	if uint32(dX) < uint32(ha) {
		goto c6
	}
	dY = dX
c7:
	Fn259(m, aI+dX, g9, ly, dY, 8, 16)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if lz != 1 {
		goto c8
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, lA, lB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	if ba == 0 {
		hg = aa
		b1 = o
		goto as
	}
	dS = aa
	dT = o
	goto at
c9:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dS = lv
	dT = lw
	goto at
c1:
	dP = 4
	g0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	lq = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	g1 = g0 << 1
	if uint32(dO) < uint32(g1) {
		goto da
	}
	dQ = dO
db:
	if uint32(dQ) < uint32(dP) {
		goto dc
	}
	dR = dQ
dd:
	Fn259(m, aH+dP, g0, lq, dR, 8, 72)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if lr != 1 {
		goto de
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, ls, lt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	dQ = g1
	goto db
dc:
	dR = dP
	goto dd
de:
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dR
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = lu
	m.G0 = aH + 16
	goto c9
df:
	hg = dS
	b1 = he
	goto as
aw:
	b0 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = b + 416
	base.MemoryCopy(m, hd, b+488, b0)
	base.MemoryCopy(m, dV, hd, b0)
	he = g3 + 1
	hf = g4 + -72
	if hf != 0 {
		dU = dU + b0
		dV = dV + b0
		g3 = he
		g4 = hf
		goto c3
	}
	goto df
c5:
	bZ = m.Env.Malloc(m, int32(48))
	a = m.M
	if bZ == 0 {
		goto cY
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = oA
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	hc = 1
	goto aw
av:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+548))
	hb = lD + dW<<4
	ox = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(hb))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(hb)+8)) = oy
	hc = dW + 1
	goto aw
c6:
	dY = ha
	goto c7
c8:
	lC = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = lC
	m.G0 = aI + 16
	goto av
cl:
	hh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hh {
		L = aG
		N = bc
		O = bb
		W = bs
		goto d
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hi
	if hi != 0 {
		L = aG
		N = bc
		O = bb
		W = bs
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	L = aG
	N = bc
	O = bb
	W = bs
	goto d
cX:
	hj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hj {
		am = aJ
		an = aK
		ao = aL
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hk
	if hk != 0 {
		am = aJ
		an = aK
		ao = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	am = aJ
	an = aK
	ao = aL
	goto h
ci:
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hx
	if hx != 0 {
		bd = b5
		be = b6
		bf = b7
		bt = cE
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bd = b5
	be = b6
	bf = b7
	bt = cE
	goto r
bc:
	Fn189(m, b+568)
	a = m.M
	hB = cJ
	goto be
a9:
	na = m.G1
	Fn167(m, na+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = i5
	A = i6
	P = i7
	goto n
e:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i1 {
		goto ay
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i2
	if i2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	i3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i3 {
		cq = S
		cr = T
		cs = U
		cF = X
		goto p
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i4
	if i4 != 0 {
		cq = S
		cr = T
		cs = U
		cF = X
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	cq = S
	cr = T
	cs = U
	cF = X
	goto p
j:
	iX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iX {
		goto az
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iY
	if iY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		z = aq
		A = ar
		P = as
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		z = aq
		A = ar
		P = as
		goto n
	}
	i5 = aq
	i6 = ar
	i7 = as
	goto ax
aA:
	switch aP {
	case 0:
		goto dg
	default:
	case 2:
		goto dh
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pu
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m5
	bu = *(*int64)(unsafe.Add(a, uint32(b)+356))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if h == 0 {
		S = aP
		T = bn
		U = bm
		X = bu
		goto e
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[4])))
	if 0 < m7 {
		goto di
	}
	Fn224(m, h)
	a = m.M
	S = aP
	T = bn
	U = bm
	X = bu
	goto e
aB:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if h == 0 {
		goto dj
	}
	Fn547(m, b+488, y, h, bk)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if mH == 0 {
		goto dk
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pm
	mI = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mI
	pn = *(*int64)(unsafe.Add(a, uint32(b)+500))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	S = 1
	T = ek
	U = mJ
	X = pn
	goto e
dl:
	Fn1891(m, b+344, aV, b+300, l3)
	a = m.M
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if iq != -1 {
		aP = iq
		em = ip
		goto aA
	}
	ck = ip
	goto aB
aC:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	in = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < in {
		goto aD
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = io
	if io != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	bo = 0
	bp = mG
	bq = il
	bv = base.I64_extend_i32_u(im)
	goto m
aE:
	ib = 0
	ek = base.B2i32(l7 != ib) & base.B2i32(l8 == -2)
	if ek != 0 {
		goto dm
	}
	ic = ib
dn:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ic)
	if cL&1 != 0 {
		goto do
	}
	Fn1891(m, b+344, aV, b+300, l3)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if id == -1 {
		ck = ej
		goto aB
	}
	aP = id
	em = ej
	goto aA
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ei
	Fn1887(m, b+104)
	a = m.M
	ab = ef
	p = eg
	h = 0
	ej = eh
	goto aE
dp:
	ef = d4
	eg = hQ
	eh = cd
	ei = B + 72
	goto A
dq:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn1261(m, b+304)
	a = m.M
	aq = z
	ar = A
	as = P
	goto j
dw:
	pi = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pj
	mB = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mB
	pk = *(*int64)(unsafe.Add(a, uint32(b)+316))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+308))
	S = hM
	T = mD
	U = mC
	X = pk
	goto e
ba:
	Fn2039(m, b+184)
	a = m.M
	if A != 0 {
		il = z
		im = A
		goto aC
	}
	if cN == 0 {
		goto dx
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(h7) < uint32(aX) {
		goto dy
	}
dx:
	Fn1268(m, b+68)
	a = m.M
	bo = -1
	bp = y
	bq = z
	bv = jn
	goto m
bb:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	Fn1891(m, b+304, cK, b+100, l3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch hM + 1 {
	case 0:
	case 1:
		goto dz
	default:
		goto dw
	case 3:
		goto dv
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ab = z
	p = A
	h = mz
	ej = P
	goto aE
dz:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+312))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	hO = hN * 72
	hP = cb + hO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	if hN == 0 {
		ef = z
		eg = A
		eh = P
		ei = cb
		goto A
	}
	cc = 0
	d4 = z
	hQ = A
	cd = P
dA:
	B = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if ce == -2 {
		goto dp
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(B+60)))
	*(*int64)(unsafe.Add(a, uint32(hL))) = o5
	ma = *(*int32)(unsafe.Add(a, uint32(B+68)))
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ce
	o6 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pc
	bh = m.Env.Malloc(m, int32(5))
	a = m.M
	if bh == 0 {
		goto du
	}
	hR = m.G1
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bh)+4)) = uint8(mb)
	mc = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(bh))) = mc
	if ce == -1 {
		goto dB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if d5 != ce {
		goto aF
	}
	cf = b + 400
	md = m.G0
	aM = md - 16
	m.G0 = aM
	d6 = 4
	hS = *(*int32)(unsafe.Add(a, uint32(cf)))
	me = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	hT = hS << 1
	if uint32(d6) < uint32(hT) {
		goto dC
	}
	d7 = d6
dD:
	Fn259(m, aM+d6, hS, me, d7, 8, 16)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if mf != 1 {
		goto dE
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn257(m, mg, mh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	ef = ci
	eg = bj
	eh = bj
	ei = hP
	goto A
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hU
	base.MemoryCopy(m, b+488, b+344, int32(72))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hV + 1
dG:
	Fn1314(m, b+416, e)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto aH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hX
	if hX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if hY == -1 {
		goto dH
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if d9 != hY {
		goto aI
	}
	mk = m.G0
	aN = mk - 16
	m.G0 = aN
	ea = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	ml = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	h0 = hZ << 1
	if uint32(ea) < uint32(h0) {
		goto dI
	}
	eb = ea
dJ:
	Fn259(m, aN+ea, hZ, ml, eb, 8, 16)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if mm != 1 {
		goto dK
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Fn257(m, mn, mo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	bi = m.Env.Malloc(m, int32(48))
	a = m.M
	if bi == 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(bi))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	hU = 1
	goto aG
aF:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+404))
	d8 = mj + d5<<4
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(d8))) = 21474836480
	hU = d5 + 1
	goto aG
dC:
	d7 = hT
	goto dD
dE:
	mi = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(cf))) = d7
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = mi
	m.G0 = aM + 16
	goto aF
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = h2
	base.MemoryCopy(m, b+416, b+488, int32(72))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cd != mr {
		ci = d4
		goto aK
	}
	ch = b + 68
	ms = m.G0
	aO = ms - 16
	m.G0 = aO
	ec = 4
	h3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	mt = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	h4 = h3 << 1
	if uint32(ec) < uint32(h4) {
		goto dL
	}
	ed = ec
dM:
	Fn259(m, aO+ec, h3, mt, ed, 8, 72)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if mu != 1 {
		goto dN
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn257(m, mv, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cg = m.Env.Malloc(m, int32(48))
	a = m.M
	if cg == 0 {
		goto ds
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(cg))) = pg
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	h2 = 1
	goto aJ
aI:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+548))
	h1 = mq + d9<<4
	pd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(h1))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(h1)+8)) = pe
	h2 = d9 + 1
	goto aJ
dI:
	eb = h0
	goto dJ
dK:
	mp = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eb
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = mp
	m.G0 = aN + 16
	goto aI
aK:
	h5 = 72
	base.MemoryCopy(m, ci+P*72+cc, b+416, h5)
	bj = cd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	h6 = cc + h5
	if hO != h6 {
		cc = h6
		d4 = ci
		hQ = bj
		cd = bj
		goto dA
	}
	goto dF
dO:
	my = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ci = my
	goto aK
dL:
	ed = h4
	goto dM
dN:
	mx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ed
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = mx
	m.G0 = aO + 16
	goto dO
dy:
	cj = m.Env.Malloc(m, int32(10))
	a = m.M
	if cj == 0 {
		goto dr
	}
	h8 = m.G1
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(h8)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(cj)+8)) = uint16(mA)
	ph = *(*int64)(unsafe.Add(a, uint32(h8)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(cj))) = ph
	ee = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = m.Env.Malloc(m, int32(72))
	a = m.M
	if Q == 0 {
		goto dq
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < h9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = h9 + 1
dP:
	ia = -1
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = ia
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = h7
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = aX
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = cj
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(Q))) = ia
	ct = 0
	cu = 1
	cv = Q
	cG = 1
	goto D
dm:
	ic = hK
	goto dn
do:
	if p == 0 {
		goto dl
	}
	if h == 0 {
		goto t
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[4])))
	if 0 < mF {
		goto dQ
	}
	Fn224(m, h)
	a = m.M
t:
	ih = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ih {
		goto aL
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ii
	if ii != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto aM
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	Fn2039(m, b+184)
	a = m.M
	il = ab
	im = p
	goto aC
dQ:
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ie {
		goto t
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ig
	if ig != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
k:
	iw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iw {
		goto aN
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ix
	if ix != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	iy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iy {
		z = ab
		A = p
		P = ck
		goto n
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iz
	if iz != 0 {
		z = ab
		A = p
		P = ck
		goto n
	}
	i5 = ab
	i6 = p
	i7 = ck
	goto ax
dk:
	if cM == 0 {
		goto k
	}
	mM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(mM) <= uint32(aW) {
		goto k
	}
	cl = m.Env.Malloc(m, int32(10))
	a = m.M
	if cl == 0 {
		goto dR
	}
	it = m.G1
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(it)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(cl)+8)) = uint16(mN)
	po = *(*int64)(unsafe.Add(a, uint32(it)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(cl))) = po
	el = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = m.Env.Malloc(m, int32(72))
	a = m.M
	if R == 0 {
		goto dS
	}
	iu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < iu {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = iu + 1
dT:
	iv = -1
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = iv
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = aW
	*(*int64)(unsafe.Add(a, uint32(R)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = cl
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(R))) = iv
	S = 0
	T = 1
	U = R
	X = 1
	goto e
dj:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[4])))
	if !(0 < mL) {
		Fn224(m, bk)
		a = m.M
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ir {
		goto k
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = is
	if is != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto k
dS:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if h == 0 {
		aq = aS
		ar = aT
		as = aU
		goto j
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[4])))
	if 0 < m9 {
		goto dU
	}
	Fn224(m, h)
	a = m.M
	aq = aS
	ar = aT
	as = aU
	goto j
dh:
	Fn1261(m, b+344)
	a = m.M
	aS = ab
	aT = p
	aU = em
	goto B
dV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	if ek != 0 {
		goto dW
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(bl) <= uint32(mP-p) {
		goto dX
	}
	cm = b + 68
	mQ = m.G0
	aQ = mQ - 16
	m.G0 = aQ
	en = bl + p
	if uint32(bl) <= uint32(en) {
		goto dY
	}
	iB = 0
	Fn257(m, iB, iB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn1268(m, b+344|4)
	a = m.M
	aS = ab
	aT = p
	aU = em
	goto B
aO:
	if mO == 0 {
		goto dZ
	}
	m.Env.Free(m, iA)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	aS = iS
	aT = cp
	aU = cp
	goto B
aP:
	iE = 72
	et = iA
	eu = er + es*iE
	iF = es
	iG = bl * iE
d0:
	base.MemoryCopy(m, b+488, et, int32(72))
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iH {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iH + 1
d1:
	Fn1314(m, b+416, e)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iI {
		goto aQ
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ
	if iJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if iK == -1 {
		goto d2
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ev != iK {
		goto aR
	}
	mY = m.G0
	aR = mY - 16
	m.G0 = aR
	ew = 4
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iM = iL << 1
	if uint32(ew) < uint32(iM) {
		goto d3
	}
	ex = ew
d4:
	Fn259(m, aR+ew, iL, mZ, ex, 8, 16)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if m0 != 1 {
		goto d5
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn257(m, m1, m2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	if bl == 0 {
		iS = ab
		cp = p
		goto aO
	}
	er = ab
	es = p
	goto aP
d6:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	er = mW
	es = mX
	goto aP
dY:
	eo = 4
	iC = *(*int32)(unsafe.Add(a, uint32(cm)))
	mR = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	iD = iC << 1
	if uint32(en) < uint32(iD) {
		goto d7
	}
	ep = en
d8:
	if uint32(ep) < uint32(eo) {
		goto d9
	}
	eq = ep
ea:
	Fn259(m, aQ+eo, iC, mR, eq, 8, 72)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if mS != 1 {
		goto eb
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Fn257(m, mT, mU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	ep = iD
	goto d8
d9:
	eq = eo
	goto ea
eb:
	mV = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = eq
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = mV
	m.G0 = aQ + 16
	goto d6
ec:
	iS = er
	cp = iQ
	goto aO
aS:
	co = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iO
	iP = b + 416
	base.MemoryCopy(m, iP, b+488, co)
	base.MemoryCopy(m, eu, iP, co)
	iQ = iF + 1
	iR = iG + -72
	if iR != 0 {
		et = et + co
		eu = eu + co
		iF = iQ
		iG = iR
		goto d0
	}
	goto ec
d2:
	cn = m.Env.Malloc(m, int32(48))
	a = m.M
	if cn == 0 {
		goto dV
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(cn))) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	iO = 1
	goto aS
aR:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+548))
	iN = m4 + ev<<4
	pp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(iN))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(iN)+8)) = pq
	iO = ev + 1
	goto aS
d3:
	ex = iM
	goto d4
d5:
	m3 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ex
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = m3
	m.G0 = aR + 16
	goto aR
di:
	iT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iT {
		S = aP
		T = bn
		U = bm
		X = bu
		goto e
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iU
	if iU != 0 {
		S = aP
		T = bn
		U = bm
		X = bu
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	S = aP
	T = bn
	U = bm
	X = bu
	goto e
dU:
	iV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iV {
		aq = aS
		ar = aT
		as = aU
		goto j
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iW
	if iW != 0 {
		aq = aS
		ar = aT
		as = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aq = aS
	ar = aT
	as = aU
	goto j
a6:
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i9
	if i9 != 0 {
		bo = ct
		bp = cu
		bq = cv
		bv = cG
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bo = ct
	bp = cu
	bq = cv
	bv = cG
	goto m
a5:
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jb
	if jb != 0 {
		ac = cz
		ad = cA
		ae = cB
		af = cI
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ac = cz
	ad = cA
	ae = cB
	af = cI
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var oD, G, oE, oF, gF, oG, oH, gG, oI, oJ, gH, oK, oL, gI, oM, oN int32
	var gJ, gK, gL, gM, gN, gO, oO, oP, oQ, oR, q, H, d, e, l, aD int32
	var b, aR, aS, ac, ad, aE, o, r, f, p, ak, I, al, aT, P, J int32
	var am, aU, Q, K, y, an, aV, aW, aX, aY, aZ, b9, bf, gP, dQ, gQ int32
	var ca, ao, cb, gR, gS, dR, oS, oT, oU, a0, dS, dT, oV, gT, dU, gU int32
	var cc, cd, ce, cf, cg, gV, oW, gW, oX, oY, oZ, o0, gX, gY, dV, o1 int32
	var aF, aG, z, aH, ch, o2, gZ, R, ap, dW, o3, g0, g1, g2, ci, g3 int32
	var o4, g4, o5, dX, g5, o6, o7, o8, g6, dY, g7, dZ, g8, o9, aq, d0 int32
	var g9, d1, d2, d3, d4, d5, pa, ha, hb, hc, hd, he, hf, hg, d6, cj int32
	var d7, ck, hh, pb, hi, pc, pd, pe, pf, hj, d8, hk, pg, hl, d9, ph int32
	var hm, cl, bg, ea, cm, hn, pi, ho, eb, ec, ed, ee, hp, bh, hq, hr int32
	var hs, cn, co, bi, cp, ht, hu, cq, hv, hw, ef, hx, hy, bj, hz, eg int32
	var hA, bk, hB, hC, pj, eh, ei, hD, hE, hF, ej, hG, pk, ek, bl, ar int32
	var pl, bm, pm, el, pn, cr, em, hH, hI, hJ, cs, hK, hL, hM, hN, hO int32
	var aI, hP, hQ, hR, hS, hT, hU, hV, hW, po, bn, hX, pp, hY, pq, hZ int32
	var pr, ps, pt, h0, h1, en, h2, pu, h3, h4, pv, ct, pw, bo, px, as int32
	var cu, eo, ep, eq, er, es, et, py, cv, h5, h6, h7, pz, h8, h9, ia int32
	var bp, pA, pB, cw, eu, cx, pC, ev, cy, cz, ib, ic, ew, id, ex, pD int32
	var pE, ie, cA, ey, ez, ig, cB, eA, cC, bq, eB, a1, eC, eD, ih, pF int32
	var ii, ij, pG, eE, eF, ik, il, im, pH, pI, pJ, in, io, ip, iq, ir int32
	var br, a2, eG, is, pK, pL, it, iu, iv, eH, iw, cD, ix, eI, pM, bs int32
	var iy, iz, iA, eJ, iB, iC, pN, pO, iD, pP, pQ, eK, pR, bt, iE, iF int32
	var iG, eL, iH, iI, pS, pT, pU, iJ, iK, eM, pV, pW, a3, pX, iL, pY int32
	var iM, pZ, p0, cE, p1, A, p2, iN, iO, p3, p4, p5, p6, cF, iP, p7 int32
	var iQ, p8, eN, eO, p9, qa, qb, iR, iS, eP, eQ, eR, qc, iT, qd, qe int32
	var cG, qf, g, qg, qh, qi, qj, qk, ql, qm, qn, qo, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, cH, i3, qp, i4, qq, qr, qs, qt, i5, i6, eS int32
	var qu, i7, qv, i8, i9, qw, qx, qy, qz, ja, jb, qA, qB, qC, qD, jc int32
	var jd, je, jf, aJ, qE, eT, jg, qF, jh, ji, cI, n, eU, eV, eW, qG int32
	var aK, qH, jj, s, jk, qI, eX, eY, jl, qJ, eZ, qK, qL, qM, qN, jm int32
	var jn, qO, jo, jp, jq, jr, qP, js, jt, ae, af, ju, jv, jw, jx, qQ int32
	var qR, S, bu, bv, jy, jz, qS, jA, cJ, qT, L, jB, qU, jC, qV, jD int32
	var qW, jE, qX, jF, jG, a4, bw, bx, by, jH, ag, qY, jI, e0, jJ, jK int32
	var N, cK, O, jL, jM, qZ, q0, jN, cL, a5, jO, jP, q1, q2, jQ, q3 int32
	var q4, jR, q5, e1, jS, jT, aL, e2, jU, e3, e4, jV, q6, jW, e5, e6 int32
	var jX, jY, e7, a6, ah, q7, ai, q8, jZ, q9, j0, j1, cM, at, j2, ra int32
	var j3, rb, rc, j4, rd, cN, re, cO, rf, j5, j6, j7, j8, j9, aM, ka int32
	var e8, kb, a7, e9, rg, kc, fa, rh, fb, bz, E, kd, ri, cP, ke, rj int32
	var kf, rk, rl, rm, rn, ro, kg, fc, kh, rp, rq, ki, rr, t, rs, B int32
	var rt, kj, fd, kk, v, ru, w, rv, kl, fe, km, rw, kn, rx, ff, ko int32
	var ry, kp, rz, kq, kr, rA, rB, cQ, rC, h, rD, rE, rF, rG, rH, rI int32
	var rJ, rK, cR, rL, i, rM, rN, rO, rP, rQ, rR, rS, ks, fg, u, kt int32
	var ku, kv, a8, fh, kw, fi, fj, kx, ky, rT, kz, fk, fl, fm, kA, bA int32
	var fn, fo, cS, kB, kC, cT, bB, kD, rU, kE, aN, cU, fp, a9, fq, kF int32
	var ba, kG, fr, kH, bC, kI, rV, fs, kJ, kK, bD, kL, kM, rW, ft, kN int32
	var fu, kO, kP, kQ, fv, rX, fw, bE, au, rY, bF, rZ, fx, r0, cV, fy int32
	var kR, kS, kT, cW, kU, kV, kW, kX, kY, aO, kZ, k0, k1, k2, k3, k4 int32
	var k5, k6, r1, bG, k7, r2, k8, r3, k9, r4, r5, r6, la, lb, fz, lc int32
	var r7, r8, cX, r9, bH, sa, av, cY, fA, fB, fC, fD, fE, fF, sb, cZ int32
	var ld, le, lf, sc, lg, lh, li, bI, sd, se, c0, fG, c1, sf, fH, c2 int32
	var c3, lj, lk, fI, ll, fJ, sg, sh, lm, c4, fK, fL, ln, c5, fM, c6 int32
	var fN, bJ, fO, aP, fP, lo, si, lp, lq, fQ, lr, ls, sj, lt, lu, sk int32
	var c7, sl, j, sm, sn, so, sp, sq, sr, ss, st, su, sv, lv, lw, lx int32
	var ly, lz, bb, fR, bK, lA, sw, lB, lC, lD, lE, c8, lF, fS, sx, bL int32
	var lG, lH, lI, fT, lJ, lK, sy, sz, lL, sA, sB, fU, sC, bM, lM, lN int32
	var lO, fV, lP, lQ, sD, sE, sF, lR, fW, lS, sG, sH, fX, sI, sJ, bc int32
	var sK, lT, sL, lU, sM, sN, sO, sP, sQ, lV, sR, sS, sT, bd, fY, fZ int32
	var sU, sV, C, sW, lW, lX, sX, sY, sZ, s0, s1, c9, lY, s2, lZ, s3 int32
	var s4, s5, s6, l7, l8, f0, s7, s8, l9, ma, da, mb, s9, mc, ta, md int32
	var tb, tc, td, me, mf, f1, mg, te, mh, tf, tg, th, ti, tj, tk, db int32
	var tl, k, tm, tn, to, tp, tq, tr, ts, dc, mi, tt, mj, tu, f2, mk int32
	var ml, tv, tw, tx, mm, mn, f3, f4, mo, mp, ty, bN, bO, bP, dd, de int32
	var bQ, df, dg, dh, di, dj, dk, dl, bR, dm, bS, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, F, f5, aQ int32
	var T, dF, f6, tz, aw, tA, f7, tB, mq, c, f8, mr, D, ms, mt, mu int32
	var tC, tD, tE, tF, tG, mv, mw, bT, tH, bU, tI, mx, tJ, f9, my, mz int32
	var mA, mB, tK, tL, ga, tM, mC, mD, tN, gb, tO, tP, tQ, mE, U, tR int32
	var tS, mF, tT, mG, tU, tV, mH, tW, mI, be, bV, gc, dG, mJ, mK, tX int32
	var mL, mM, mN, dH, mO, ax, mP, mQ, mR, tY, tZ, t0, t1, t2, mS, mT int32
	var bW, t3, bX, t4, mU, t5, gd, mV, mW, mX, mY, t6, t7, ge, t8, mZ int32
	var m0, t9, gf, ua, ub, uc, m1, V, ud, ue, m2, m3, m4, gg, bY, m5 int32
	var m6, gh, gi, ay, m7, m8, m9, uf, ug, uh, ui, uj, na, nb, bZ, uk int32
	var b0, ul, nc, um, gj, nd, ne, nf, ng, un, uo, gk, up, nh, ni, uq int32
	var gl, ur, us, ut, nj, W, uu, uv, nk, nl, gm, nm, gn, dI, gp, az int32
	var nn, no, np, uw, ux, uy, uz, uA, nq, nr, b1, uB, b2, uC, ns, uD int32
	var gq, nt, nu, nv, nw, uE, uF, gr, uG, nx, ny, uH, gs, uI, uJ, uK int32
	var nz, X, uL, uM, nA, nB, nC, dJ, aA, nD, nE, nF, uN, uO, uP, uQ int32
	var uR, nG, nH, b3, uS, b4, uT, nI, uU, gt, nJ, nK, nL, nM, uV, uW int32
	var gu, uX, nN, nO, uY, gv, uZ, u0, u1, nP, Y, u2, u3, nQ, nR, gw int32
	var gx, aB, nS, nT, nU, u4, u5, u6, u7, u8, nV, nW, b5, u9, b6, va int32
	var nX, vb, gy, nY, nZ, n0, n1, vc, vd, gz, ve, n2, n3, vf, gA, vg int32
	var vh, vi, n4, Z, vj, vk, n5, n6, gB, aC, n7, n8, n9, vl, vm, vn int32
	var vo, vp, oa, ob, b7, vq, b8, vr, oc, vs, gC, od, oe, of, og, vt int32
	var vu, gD, vv, oh, oi, vw, gE, vx, vy, vz, oj, aa, vA, vB, ok, vC int32
	var ol, dK, vD, x int32
	var vE, vF, vG, om, on, oo, vH, vI, dL, op, oq, vJ, ab, vK, vL, vM int64
	var aj, or, vN, vO, vP, vQ, vR, vS, dM, os, ot, dN, ou, ov, ow, ox int64
	var oy, vT, vU, dO, oz, oA, dP, oB, oC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pm, pw, pC, pX, p1, qF, qH, qY, q8, rs, rU, rV, rZ, r9, sf, sK
	_, _, _ = sV, tA, tV
	oD = m.G0
	G = oD - 1040
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+136)) = -8070450530100445185
	*(*int64)(unsafe.Add(a, uint32(G)+128)) = -3170393219791847425
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	oF = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if oF != 0 {
		goto aK
	}
	gF = oE
aL:
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if oH != 0 {
		goto aM
	}
	gG = oG
aN:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if oJ != 0 {
		goto aO
	}
	gH = oI
aP:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	oL = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if oL != 0 {
		goto aQ
	}
	gI = oK
aR:
	oM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if oN != 0 {
		goto aS
	}
	gJ = oM
aT:
	gK = 4
	gL = G + 800
	gM = G + 1036
	gN = G + 792
	gO = G + 320
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+172)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+174)))
	oQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	oR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0
	H = l1
	d = l3
	e = l4
	l = l5
	aD = l6
	b = G
	aR = gF
	aS = gG
	ac = gH
	ad = gI
	aE = gJ
	o = l4 + gK
	r = l4 + 100
	f = l3 + gK
	p = l3 + 1016
	ak = l2 - l6
	I = gL
	al = gM
	aT = gN
	P = gO
	J = gL
	am = gM
	aU = gN
	Q = gO
	K = G + 220
	y = G + 148
	an = G + 216
	aV = oO
	aW = oP
	aX = oQ
	aY = base.B2i32(oR != 2)
	aZ = 0
	b9 = 1
K:
	if aD == 0 {
		goto aU
	}
	bf = 0
aV:
	gP = l + bf
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if dQ == 46 {
		goto aW
	}
	gQ = bf + 1
	if aD != gQ {
		bf = gQ
		goto aV
	}
	ca = aD
	ao = aD
	cb = l
aX:
	gR = base.B2i32(dQ != 46)
	if b9&1 != 0 {
		goto aY
	}
	cc = ca
	cd = ao
	ce = cb
	cf = gR
aZ:
	if aZ&1 == 0 {
		aF = cc
		aG = ak
		z = cd
		aH = ce
		ch = cf
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cg) < 254 {
		goto a0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if gV != cg {
		gW = gV
		goto a1
	}
	Fn2850(m, d)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = oW
a1:
	oX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(oX+gW<<2))) = 46
	oY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oY + 1
	aF = cc
	aG = ak
	z = cd
	aH = ce
	ch = cf
A:
	if z == 0 {
		goto a2
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(f)))
	gZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 253 < uint32(gZ) {
		goto a3
	}
	R = gZ
a4:
	ap = -1
a5:
	dW = l + ap
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(dW+1))))
	if o3 < 0 {
		goto a6
	}
	g0 = 1
	g1 = ap + g0
	if 0-z+g1 != -1 {
		ap = g1
		goto a5
	}
	aq = z
	d0 = g0
a7:
	if 4 <= uint32(aq) {
		goto a8
	}
	g9 = 0
	d1 = aq
	d2 = d0
	d3 = g9
	d4 = g9
	d5 = 1
a9:
	if d1 != 0 {
		hb = d1
		hc = d2
		hd = d3
		he = d4
		hf = d5
		goto L
	}
	iU = d2
	iV = d3
	iW = d4
	iX = 1
	iY = d5
ba:
	if iY != 0 {
		goto bb
	}
	iZ = iU
	i0 = iV
	i1 = iW
	i2 = iX
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cH) < 9 {
		goto bd
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if i3 != cH {
		i4 = i3
		goto be
	}
	Fn2851(m, e)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i4 = qp
be:
	qq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(qq+i4*12))) = 2
	qr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = qr + 1
bf:
	if aY != 0 {
		goto bg
	}
	i7 = 0
	i8 = i7
	i9 = i7
bh:
	qw = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	qx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aX != 0 {
		goto bi
	}
	ja = 1
	jb = 0
	jc = jb
	jd = ja
	je = jb
	jf = ja
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iZ
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aS
	*(*uint8)(unsafe.Add(a, uint32(b)+400)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+460)) = uint8(i9)
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = qw
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = qx
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = qy
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = qz
	qE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+461)) = uint8(qE)
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aW
	eT = -1
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eT
	jg = b + 316
	qF = Fn2857(m, jg, 65535, aJ)
	a = m.M
	jh = b + 796
	ji = 148
	base.MemoryCopy(m, jh, jg, ji)
	vJ = *(*int64)(unsafe.Add(a, uint32(aR)))
	base.MemoryCopy(m, b+144, jh, ji)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = vJ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b + 128
	cI = eT
	n = R
	eU = i0
	eV = i2
B:
	if cI != -1 {
		goto M
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	qH = base.B2i32(17 < uint32(aK))
	if 17 < uint32(aK) {
		goto bk
	}
	jj = aK
bl:
	if uint32(eW) < uint32(jj) {
		goto bm
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jk = -1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jk
	if s != jk {
		goto bn
	}
	ki = 1
bo:
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+1016))
	rs = base.B2i32(253 < uint32(t))
	if 253 < uint32(t) {
		goto bp
	}
	B = t
bq:
	if uint32(B) < uint32(n) {
		goto br
	}
	if uint32(B-n) < 4 {
		bd = t
		fY = eU
		fZ = eV
		goto C
	}
	rt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 253 < uint32(t) {
		goto bs
	}
	kj = f
bt:
	fd = n << 2
	kk = kj + fd
	vR = *(*int64)(unsafe.Add(a, uint32(kk)))
	vS = *(*int64)(unsafe.Add(a, uint32(kk+8)))
	if base.B2i32(vR^472446402680|(vS^193273528365) == 0) == 0 {
		bd = t
		fY = eU
		fZ = eV
		goto C
	}
	v = n + 4
	ru = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 253 < uint32(t) {
		goto bu
	}
	w = t
bv:
	if uint32(w) < uint32(v) {
		goto bw
	}
	if v == w {
		goto bx
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 253 < uint32(t) {
		goto by
	}
	kl = f
bz:
	fe = kl + v<<2
	km = w<<2 - fd + -16
bA:
	rw = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 127 < uint32(rw) {
		goto bB
	}
	kn = km + -4
	if kn != 0 {
		fe = fe + 4
		km = kn
		goto bA
	}
bx:
	rx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 253 < uint32(t) {
		goto bC
	}
	ff = t
bD:
	if ff != 0 {
		goto bE
	}
	ko = m.G1
	Fn217(m, ko+211340, 81, ko+523368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gF = l1 + 180
	goto aL
aM:
	gG = l1 + 96
	goto aN
aO:
	gH = l1 + 8
	goto aP
aQ:
	gI = l1 + 148
	goto aR
aS:
	gJ = l1 + 40
	goto aT
a:
	m.G0 = x + 1040
	return
D:
	tz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aQ)+1016))
	tA = base.B2i32(253 < uint32(aw))
	if 253 < uint32(aw) {
		goto bF
	}
	f7 = aw
bG:
	if f7 == 0 {
		dK = 0
		goto E
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 253 < uint32(aw) {
		goto bH
	}
	mq = dF
bI:
	c = *(*int32)(unsafe.Add(a, uint32(f5)+196))
	f8 = mq
	mr = f7 << 2
bJ:
	D = *(*int32)(unsafe.Add(a, uint32(f8)))
	if uint32(D) < 1424 {
		goto q
	}
	if uint32(D+-69632) < 55296 {
		goto q
	}
	if uint32(D+-65280) < 2304 {
		goto q
	}
	if uint32(D+-2304) < 61981 {
		goto q
	}
	if uint32(D+-126976) < 135168 {
		goto q
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ms != 0 {
		goto bK
	}
	mt = 65535
bL:
	if uint32(mt) < uint32(D) {
		goto bM
	}
	mu = int32(uint32(D) >> 6)
	tC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(mu) < uint32(tC) {
		goto bN
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tD + -1
d:
	tR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(U) < uint32(tS) {
		goto bO
	}
	mF = c + 44
bP:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(mF))))
	if int32(1)<<(uint(tT)%32)&8226 != 0 {
		goto bQ
	}
q:
	mG = mr + -4
	if mG != 0 {
		f8 = f8 + 4
		mr = mG
		goto bJ
	}
	dK = 0
E:
	vD = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+5)) = uint8(vD)
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	x = T
	goto a
bR:
	F = bN
	f5 = bO
	aQ = bP
	T = bQ
	dF = bR
	f6 = bS
	goto D
aY:
	if 3 < uint32(ao) {
		goto bS
	}
	if ao != 0 {
		goto F
	}
	gT = 0
bT:
	dU = 1
	gU = ak + aZ&dU + gT
	if dQ == 46 {
		l = cb
		aD = ca
		ak = gU
		aZ = dU
		b9 = dU
		goto K
	}
	F = q
	f5 = H
	aQ = d
	T = b
	dF = f
	f6 = gU
	goto D
aU:
	gS = 1
	dR = 0
	if b9&gS == dR {
		cc = dR
		cd = dR
		ce = l
		cf = gS
		goto aZ
	}
	F = q
	f5 = H
	aQ = d
	T = b
	dF = f
	f6 = ak + aZ&1
	goto D
aW:
	ca = bf ^ -1 + aD
	ao = bf
	cb = gP + 1
	goto aX
s:
	aF = ca
	aG = ak + aZ&1
	z = ao
	aH = cb
	ch = gR
	goto A
F:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 25 < uint32((oU+-97)&255) {
		goto s
	}
	a0 = 1
G:
	if ao == a0 {
		goto bU
	}
	dS = a0 + 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l+a0))))
	if dT == 45 {
		a0 = dS
		goto G
	}
	if uint32((dT+-97)&255) < 26 {
		a0 = dS
		goto G
	}
	if uint32((dT+-48)&255) < 10 {
		a0 = dS
		goto G
	}
	goto s
bS:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if oS != 45 {
		goto F
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if oT == 45 {
		goto s
	}
	goto F
bU:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l+ao+-1))))
	if oV == 45 {
		goto s
	}
	gT = ao
	goto bT
a0:
	if cg != 253 {
		gX = cg
		gY = f
		dV = p
		goto bV
	}
	Fn2850(m, d)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gX = oZ
	gY = o0
	dV = f
bV:
	*(*int32)(unsafe.Add(a, uint32(gY+gX<<2))) = 46
	o1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = o1 + 1
	aF = cc
	aG = ak
	z = cd
	aH = ce
	ch = cf
	goto A
t:
	if ch == 0 {
		q = bN
		H = bO
		d = bP
		e = dd
		l = dE
		aD = de
		b = bQ
		aR = df
		aS = dg
		ac = dh
		ad = di
		aE = dj
		o = dk
		r = dl
		f = bR
		p = dm
		ak = bS
		I = dn
		al = do
		aT = dp
		P = dq
		J = dr
		am = ds
		aU = dt
		Q = du
		K = dv
		y = dw
		an = dx
		aV = dy
		aW = dz
		aX = dA
		aY = dB
		aZ = dC
		b9 = dD
		goto K
	}
	goto bR
u:
	bN = q
	bO = H
	bP = d
	dd = e
	de = aF
	bQ = b
	df = aR
	dg = aS
	dh = ac
	di = ad
	dj = aE
	dk = o
	dl = r
	bR = f
	dm = p
	bS = aG
	dn = I
	do = al
	dp = aT
	dq = P
	dr = J
	ds = am
	dt = aU
	du = Q
	dv = K
	dw = y
	dx = an
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = 1
	dD = 0
	dE = aH
	goto t
bb:
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(dc) < 9 {
		goto bW
	}
	mi = *(*int32)(unsafe.Add(a, uint32(o)))
	if mi != dc {
		mj = mi
		goto bX
	}
	Fn2851(m, e)
	a = m.M
	tt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mj = tt
bX:
	tu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = tu + mj*12
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = l
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(f2))) = mk
	ml = 1
	tv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = tv + ml
	bN = q
	bO = H
	bP = d
	dd = e
	de = aF
	bQ = b
	df = aR
	dg = aS
	dh = ac
	di = ad
	dj = aE
	dk = o
	dl = r
	bR = f
	dm = p
	bS = aG
	dn = I
	do = al
	dp = aT
	dq = P
	dr = J
	ds = am
	dt = aU
	du = Q
	dv = K
	dw = y
	dx = an
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = ml
	dD = mk
	dE = aH
	goto t
bY:
	d9 = l + aq
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(d9+-1))))
	if ph == 45 {
		goto bZ
	}
	hm = aq + -4
	if uint32(hm) < 2001 {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	x = b
	goto a
L:
	hg = hb
	d6 = l
b1:
	vE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	vF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	m.Env.X__lshrti3(m, b+96, vE, vF, cj&127)
	a = m.M
	vG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if vG&1 == 0 {
		d7 = cj
		goto b2
	}
	if 25 < uint32((cj+-65)&255) {
		goto b3
	}
	d7 = cj | 32
b2:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ck) < 254 {
		goto b4
	}
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if hh != ck {
		hi = hh
		goto b5
	}
	Fn2850(m, d)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hi = pb
b5:
	pc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(pc+hi<<2))) = d7
	pd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pd + 1
b6:
	hl = hg + -1
	if hl != 0 {
		hg = hl
		d6 = d6 + 1
		goto b1
	}
	iU = hc
	iV = hd
	iW = he
	iX = 0
	iY = hf
	goto ba
a8:
	pa = *(*int32)(unsafe.Add(a, uint32(l)))
	if pa&-8225 == 757943896 {
		goto bY
	}
	ha = 0
	hb = aq
	hc = d0
	hd = ha
	he = ha
	hf = 1
	goto L
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ci) < 9 {
		goto b7
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g3 != ci {
		g4 = g3
		goto b8
	}
	Fn2851(m, e)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g4 = o4
b8:
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dX = o5 + g4*12
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dX))) = g5
	o6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o6 + 1
	goto u
a3:
	R = o2
	goto a4
a6:
	if ap == -1 {
		g2 = 1
		iZ = l
		i0 = g2
		i1 = z
		i2 = g2
		goto bc
	}
	if z == ap {
		aq = ap
		d0 = dW
		goto a7
	}
	d1 = ap
	d2 = dW
	d3 = 1
	d4 = z - ap
	d5 = 0
	goto a9
b7:
	if ci != 8 {
		g6 = ci
		dY = r
		g7 = o
		goto b9
	}
	Fn2851(m, e)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g6 = o7
	dY = o
	g7 = o8
b9:
	dZ = g7 + g6*12
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = g8
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dZ))) = g8
	o9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = o9 + 1
	goto u
b3:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	x = b
	goto a
b4:
	if ck != 253 {
		hj = ck
		d8 = p
		hk = f
		goto ca
	}
	Fn2850(m, d)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hj = pe
	d8 = f
	hk = pf
ca:
	*(*int32)(unsafe.Add(a, uint32(hk+hj<<2))) = d7
	pg = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = pg + 1
	goto b6
b0:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cl
	bg = l + 4
	ea = cl
cb:
	if aq+ea != 4 {
		goto cc
	}
	eb = bg
	ec = hm
	ed = cl
cd:
	if ec == 0 {
		bp = ed
		goto v
	}
	ee = eb + ec
	hp = eb
	bh = ed
ce:
	hq = hp
	hr = bh
	hs = 128
	cn = 72
	co = 0
cf:
	bi = 36
	cp = hq
	ht = co
	hu = 1
cg:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32((cq+-48)&255) < 10 {
		goto ch
	}
	hv = cq + -65
	if uint32(hv&255) < 26 {
		ef = hv
		goto N
	}
	hw = cq + -97
	if 25 < uint32(hw&255) {
		goto p
	}
	ef = hw
N:
	hx = ef & 255
	om = base.I64_extend_i32_u(hu)
	on = base.I64_extend_i32_u(hx) * om
	if base.I32_wrap_i64(int64(uint64(on)>>32)) != 0 {
		goto p
	}
	hy = base.I32_wrap_i64(on)
	bj = hy + ht
	if uint32(bj) < uint32(hy) {
		goto p
	}
	if uint32(bi) < uint32(cn+26) {
		goto ci
	}
	hz = 26
cj:
	if uint32(cn) < uint32(bi) {
		goto ck
	}
	eg = 1
cl:
	if uint32(hx) < uint32(eg) {
		goto cm
	}
	oo = om * base.I64_extend_i32_u(36-eg)
	if base.I32_wrap_i64(int64(uint64(oo)>>32)) != 0 {
		goto p
	}
	hA = cp + 1
	if hA != ee {
		bi = bi + 36
		cp = hA
		ht = bj
		hu = base.I32_wrap_i64(oo)
		goto cg
	}
p:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
O:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(qn) < 60 {
		x = b
		goto a
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, qo)
	a = m.M
	x = b
	goto a
P:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+804))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	pX = base.B2i32(59 < uint32(a3))
	if 59 < uint32(a3) {
		goto cn
	}
	iL = I
co:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if 59 < uint32(a3) {
		goto cp
	}
	iM = a3
cq:
	pZ = Fn2855(m, H, d, R, iL, iM)
	a = m.M
	if pZ != 0 {
		goto Q
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	p1 = base.B2i32(253 < uint32(cE))
	if 253 < uint32(cE) {
		goto cr
	}
	A = cE
cs:
	if uint32(A) < uint32(R) {
		goto ct
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 253 < uint32(cE) {
		goto cu
	}
	iN = f
cv:
	iO = 1
	p3 = Fn2856(m, H, iN+R<<2, A-R, iO, iO)
	a = m.M
	if p3 != 0 {
		goto Q
	}
	if uint32(a3) < 60 {
		goto cw
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.Env.Free(m, p4)
	a = m.M
cw:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(p5) < 60 {
		goto cx
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, p6)
	a = m.M
cx:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cF) < 9 {
		goto cy
	}
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	if iP != cF {
		iQ = iP
		goto cz
	}
	Fn2851(m, e)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = p7
cz:
	p8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eN = p8 + iQ*12
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = l
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	p9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p9 + eO
	iT = eO
cA:
	bN = q
	bO = H
	bP = d
	dd = e
	de = aF
	bQ = b
	df = aR
	dg = aS
	dh = ac
	di = ad
	dj = aE
	dk = o
	dl = r
	bR = f
	dm = p
	bS = aG
	dn = I
	do = al
	dp = aT
	dq = P
	dr = J
	ds = am
	dt = aU
	du = Q
	dv = K
	dw = y
	dx = an
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = iT
	dD = 0
	dE = aH
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	br = in
	a2 = io
	eG = ip
cB:
	if uint32(cz) <= uint32(br) {
		goto cC
	}
	is = ev + br<<3
	pK = *(*int32)(unsafe.Add(a, uint32(is)))
	if eG == pK {
		goto cD
	}
	if a2 != cy {
		goto S
	}
cE:
	goto cE
cF:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2748(m, pJ, ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	pH = m.G1
	pI = m.G1
	Fn217(m, pI+203691, 51, pH+523656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pA = *(*int32)(unsafe.Add(a, uint32(b)+320))
	pB = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+792))
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = eu
	cx = 59
	pC = base.B2i32(uint32(cx) < uint32(cw))
	if uint32(cx) < uint32(cw) {
		goto cH
	}
	ev = P
cI:
	cy = bg + bp
	if uint32(cx) < uint32(cw) {
		goto cJ
	}
	cz = cw
cK:
	ib = cz + bp
	if uint32(ib) < 60 {
		ig = I
		cB = 0
		eA = al
		cC = cx
		goto T
	}
	ic = ib + -1
	if ic < 0 {
		goto cL
	}
	Fn2853(m, b+120, b+796, int32(1)<<(uint(32-base.I32_clz(ic))%32))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ew == -1 {
		goto cM
	}
	if ew != 0 {
		goto cF
	}
cL:
	id = m.G1
	Fn217(m, id+202154, 35, id+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	ho = aq + cm + -4
	if ho != 0 {
		goto cO
	}
	ee = d9
	hp = bg
	bh = 0
	goto ce
cc:
	cm = ea + -1
	hn = cm + d9
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if pi != 45 {
		ea = cm
		goto cb
	}
	goto cN
cO:
	eb = hn + 1
	ec = cm ^ -1
	ed = ho
	goto cd
cP:
	pv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+792))
	pw = base.B2i32(59 < uint32(ct))
	if 59 < uint32(ct) {
		goto cQ
	}
	bo = ct
cR:
	if uint32(bo) < 2 {
		bp = bh
		goto v
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 59 < uint32(ct) {
		goto cS
	}
	as = P
cT:
	if uint32(bo) < 21 {
		goto cU
	}
	Fn2846(m, as, bo)
	a = m.M
	bp = bh
	goto v
cm:
	bk = hr + 1
	if bk == 0 {
		goto cG
	}
	if co != 0 {
		goto cV
	}
	hB = 700
cW:
	hC = base.I32_div_u_s(bj-co, hB)
	pj = base.I32_div_u_s(hC, bk)
	eh = pj + hC
	if uint32(eh) < 456 {
		ej = eh
		hG = 0
		goto cX
	}
	ei = eh
	hD = 0
cY:
	hE = hD + 36
	hF = base.I32_div_u_s(ei, int32(35))
	if 15959 < uint32(ei) {
		ei = hF
		hD = hE
		goto cY
	}
	ej = hF
	hG = hE
cX:
	pk = base.I32_div_u_s(ej*36&65532, (ej+38)&65535)
	ek = base.I32_div_u_s(bj, bk)
	bl = ek + hs
	if uint32(bl) < uint32(ek) {
		goto p
	}
	if uint32(bl^55296+-1114112) < 4293855232 {
		goto p
	}
	ar = bj - ek*bk
	pl = *(*int32)(unsafe.Add(a, uint32(b)+320))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+792))
	pm = base.B2i32(59 < uint32(bm))
	if 59 < uint32(bm) {
		goto cZ
	}
	el = bm
c0:
	if el == 0 {
		bn = bm
		goto c1
	}
	pn = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 59 < uint32(bm) {
		goto c2
	}
	cr = P
c3:
	em = 3
	hH = el << (uint(em) % 32)
	hI = hH + -8
	hJ = (int32(uint32(hI)>>(uint(em)%32)) + 1) & em
	if hJ == 0 {
		hO = cr
		goto c4
	}
	cs = cr
	hK = hJ << 3
c5:
	hL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if uint32(hL) < uint32(ar) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hL + 1
c6:
	hM = cs + 8
	hN = hK + -8
	if hN != 0 {
		cs = hM
		hK = hN
		goto c5
	}
	hO = hM
c4:
	if uint32(hI) < 24 {
		goto c7
	}
	aI = hO
c8:
	hP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(hP) < uint32(ar) {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hP + 1
c9:
	hQ = aI + 8
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if uint32(hR) < uint32(ar) {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR + 1
da:
	hS = aI + 16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if uint32(hT) < uint32(ar) {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT + 1
db:
	hU = aI + 24
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if uint32(hV) < uint32(ar) {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV + 1
dc:
	hW = aI + 32
	if hW != cr+hH {
		aI = hW
		goto c8
	}
c7:
	po = *(*int32)(unsafe.Add(a, uint32(b)+792))
	bn = po
c1:
	if uint32(bn) < 60 {
		goto dd
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hX != bn {
		hY = hX
		goto de
	}
	Fn2852(m, b+316)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hY = pp
de:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	hZ = pq + hY<<3
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ar
	pr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = pr + 1
df:
	h3 = 1
	h4 = cp + h3
	if h4 != ee {
		hq = h4
		hr = bk
		hs = bl
		cn = hG + pk
		co = ar + h3
		goto cf
	}
	goto cP
ch:
	ef = cq + -22
	goto N
ci:
	hz = 0 - cn + bi
	goto cj
ck:
	eg = hz
	goto cl
cV:
	hB = 2
	goto cW
cZ:
	el = pl
	goto c0
c2:
	cr = pn
	goto c3
dd:
	if bn != 59 {
		h0 = bn
		h1 = P
		en = aT
		goto dg
	}
	Fn2852(m, b+316)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+320))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	h0 = ps
	h1 = pt
	en = P
dg:
	h2 = h1 + h0<<3
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h2))) = ar
	pu = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = pu + 1
	goto df
cQ:
	bo = pv
	goto cR
cS:
	as = px
	goto cT
cU:
	eo = as
	eq = as + 8
	es = 0
	cu = eo
	ep = eq
	er = es
dh:
	et = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	py = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(py) <= uint32(et) {
		goto di
	}
	vH = int64(*(*uint32)(unsafe.Add(a, uint32(cu)+12)))
	cv = er
dj:
	h5 = as + cv
	vI = *(*int64)(unsafe.Add(a, uint32(h5)))
	*(*int64)(unsafe.Add(a, uint32(h5+8))) = vI
	if cv != 0 {
		goto dk
	}
	h8 = as
dl:
	*(*int64)(unsafe.Add(a, uint32(h8))) = vH<<32 | base.I64_extend_i32_u(et)
di:
	h9 = 8
	ia = ep + h9
	if ia != as+bo<<3 {
		eo = ep
		eq = ia
		es = er + h9
		cu = eo
		ep = eq
		er = es
		goto dh
	}
	bp = bh
	goto v
dm:
	h8 = h7 + 8
	goto dl
dk:
	h6 = cv + -8
	h7 = h6 + as
	pz = *(*int32)(unsafe.Add(a, uint32(h7)))
	if uint32(et) < uint32(pz) {
		cv = h6
		goto dj
	}
	goto dm
cH:
	ev = pB
	goto cI
T:
	bq = eu
	eB = ig + cB<<2
	a1 = bg
	eC = 0
	eD = cB
dn:
	if uint32(cz) <= uint32(bq) {
		goto do
	}
	ih = ev + bq<<3
	pF = *(*int32)(unsafe.Add(a, uint32(ih)))
	if eC == pF {
		goto dp
	}
	if a1 != cy {
		goto U
	}
dq:
	goto dq
cJ:
	cz = pA
	goto cK
cM:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if 60 <= uint32(ex) {
		goto dr
	}
	ie = I
	cA = ex
	ey = al
	ez = 59
ds:
	if uint32(cA) < uint32(ez) {
		ig = ie
		cB = cA
		eA = ey
		cC = ez
		goto T
	}
	in = 0
	io = bg
	ip = 0
	iq = ey
	ir = cA
	goto R
dr:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+800))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+804))
	ie = pE
	cA = pD
	ey = I
	ez = ex
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(eA))) = eD
	goto P
V:
	*(*int32)(unsafe.Add(a, uint32(eB))) = ik
	il = 1
	im = eD + il
	if cC == im {
		in = eE
		io = eF
		ip = cC - cB
		iq = eA
		ir = cC
		goto R
	}
	bq = eE
	eB = eB + 4
	a1 = eF
	eC = eC + il
	eD = im
	goto dn
dp:
	pG = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	eE = bq + 1
	eF = a1
	ik = pG
	goto V
U:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((ii+-65)&255) < 26 {
		goto du
	}
	ij = 0
dv:
	eE = bq
	eF = a1 + 1
	ik = (ij | ii) & 255
	goto V
do:
	if a1 == cy {
		goto dt
	}
	goto U
du:
	ij = 32
	goto dv
W:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if uint32(cD) < 60 {
		goto dw
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if ix != cD {
		iD = ix
		goto X
	}
	eI = b + 796
	pM = m.G0
	bs = pM - 16
	m.G0 = bs
	iy = *(*int32)(unsafe.Add(a, uint32(eI)+240))
	if uint32(iy) < 60 {
		iA = iy
		goto dx
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if iz < 0 {
		goto dy
	}
	iA = iz
dx:
	Fn2853(m, bs+8, eI, int32(1)<<(uint(32-base.I32_clz(iA))%32))
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if eJ == -1 {
		goto dz
	}
	if eJ != 0 {
		goto dA
	}
	iB = m.G1
	Fn296(m, iB+202154, 17, iB+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32((it+-65)&255) < 26 {
		goto dB
	}
	iu = 0
dC:
	iv = br
	eH = (iu | it) & 255
	iw = a2 + 1
	goto W
cC:
	if a2 == cy {
		goto P
	}
	goto S
cD:
	pL = *(*int32)(unsafe.Add(a, uint32(is)+4))
	iv = br + 1
	eH = pL
	iw = a2
	goto W
dB:
	iu = 32
	goto dC
Y:
	br = iv
	a2 = iw
	eG = eG + 1
	goto cB
dw:
	if cD != 59 {
		iJ = cD
		iK = I
		eM = al
		goto Z
	}
	eK = b + 796
	pR = m.G0
	bt = pR - 16
	m.G0 = bt
	iE = *(*int32)(unsafe.Add(a, uint32(eK)+240))
	if uint32(iE) < 60 {
		iG = iE
		goto dD
	}
	iF = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if iF < 0 {
		goto dE
	}
	iG = iF
dD:
	Fn2853(m, bt+8, eK, int32(1)<<(uint(32-base.I32_clz(iG))%32))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if eL == -1 {
		goto dF
	}
	if eL != 0 {
		goto dG
	}
	iH = m.G1
	Fn296(m, iH+202154, 17, iH+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+804))
	*(*int32)(unsafe.Add(a, uint32(pP+iD<<2))) = eH
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+800))
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = pQ + 1
	goto Y
dH:
	pO = *(*int32)(unsafe.Add(a, uint32(b)+800))
	iD = pO
	goto X
dA:
	pN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn194(m, eJ, pN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	iC = m.G1
	Fn191(m, iC+202154, 17, iC+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.G0 = bs + 16
	goto dH
Z:
	*(*int32)(unsafe.Add(a, uint32(iK+iJ<<2))) = eH
	pV = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = pV + 1
	goto Y
dI:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+800))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+804))
	iJ = pT
	iK = pU
	eM = I
	goto Z
dG:
	pS = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Fn194(m, eL, pS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	iI = m.G1
	Fn191(m, iI+202154, 17, iI+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.G0 = bt + 16
	goto dI
ct:
	qe = m.G1
	cG = qe + 523320
	qf = m.G0
	g = qf - 32
	m.G0 = g
	if uint32(A) < uint32(R) {
		goto dJ
	}
	if uint32(A) < uint32(A) {
		goto dK
	}
	qg = m.G2
	dL = base.I64_extend_i32_u(qg+32) << 32
	if uint32(R) <= uint32(A) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dL | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dL | base.I64_extend_i32_u(g+8)
	qh = m.G1
	Fn217(m, qh+1206, g+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	if uint32(a3) < 60 {
		goto O
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.Env.Free(m, qd)
	a = m.M
	goto O
cn:
	iL = pW
	goto co
cp:
	iM = pY
	goto cq
cr:
	A = p0
	goto cs
cu:
	iN = p2
	goto cv
cy:
	if cF != 8 {
		iR = cF
		iS = o
		eP = r
		goto dM
	}
	Fn2851(m, e)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iR = qa
	iS = qb
	eP = o
dM:
	eQ = iS + iR*12
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = l
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	qc = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = qc + eR
	iT = eR
	goto cA
dL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dL | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dL | base.I64_extend_i32_u(g+8)
	qm = m.G1
	Fn217(m, qm+1881, g+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	qk = m.G2
	oq = base.I64_extend_i32_u(qk+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = oq | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = oq | base.I64_extend_i32_u(g+8)
	ql = m.G1
	Fn217(m, ql+1881, g+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	qi = m.G2
	op = base.I64_extend_i32_u(qi+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = op | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = op | base.I64_extend_i32_u(g+8)
	qj = m.G1
	Fn217(m, qj+1824, g+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	if cH != 8 {
		i5 = cH
		i6 = o
		eS = r
		goto dN
	}
	Fn2851(m, e)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i5 = qs
	i6 = qt
	eS = o
dN:
	*(*int32)(unsafe.Add(a, uint32(i6+i5*12))) = 2
	qu = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = qu + 1
	goto bf
bg:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+50)))
	i8 = aE
	i9 = qv & 1
	goto bh
bi:
	qA = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	qB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(ac)))
	jc = qC
	jd = qB
	je = qA
	jf = qD
	goto bj
dO:
	tk = m.G1
	db = tk + 523400
	tl = m.G0
	k = tl - 32
	m.G0 = k
	if uint32(C) < uint32(n) {
		goto dP
	}
	if uint32(C) < uint32(C) {
		goto dQ
	}
	tm = m.G2
	dP = base.I64_extend_i32_u(tm+32) << 32
	if uint32(n) <= uint32(C) {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dP | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dP | base.I64_extend_i32_u(k+8)
	tn = m.G1
	Fn217(m, tn+1206, k+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(tg) < 18 {
		goto dS
	}
	th = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m.Env.Free(m, th)
	a = m.M
dS:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ti == 0 {
		x = b
		goto a
	}
	tj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.Env.Free(m, tj)
	a = m.M
	x = b
	goto a
m:
	if 128 <= uint32(E) {
		goto dT
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+312))
	vP = *(*int64)(unsafe.Add(a, uint32(kd)))
	vQ = *(*int64)(unsafe.Add(a, uint32(kd)+8))
	m.Env.X__lshrti3(m, b+16, vP, vQ, E)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ri&1 != 0 {
		goto aa
	}
dT:
	if E != 46 {
		goto dU
	}
	ki = 0
	goto bo
c:
	af = 0
	ju = ae
	jv = 0
	or = aj
dV:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	jx = -1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jx
	if jw == jx {
		goto dW
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	qR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bw = jw
	bx = qR
	by = qQ
w:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+216))
	qY = base.B2i32(17 < uint32(ag))
	if 17 < uint32(ag) {
		goto dX
	}
	jI = y
dY:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 17 < uint32(ag) {
		goto dZ
	}
	jJ = ag
d0:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	N = bw
	cK = jK << 2
	O = jK
d1:
	if uint32(O) < uint32(jJ) {
		goto d2
	}
	if 17 < uint32(ag) {
		goto d3
	}
	jL = 72
d4:
	jM = b + 144 + jL
	qZ = *(*int32)(unsafe.Add(a, uint32(jM)))
	if qZ == 0 {
		jN = ag
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jN = q0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	a7 = N
	e9 = jN
d6:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 17 < uint32(e9) {
		goto d7
	}
	kc = e9
d8:
	if kc != 0 {
		bz = a7
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if fa == -1 {
		bz = a7
		goto r
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if uint32(fa) < uint32(rh) {
		bz = a7
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(fb+-4449) < 98 {
		goto ab
	}
	if fb&-256 == 55296 {
		goto ab
	}
	if 1 < uint32(fb+-1) {
		bz = a7
		goto r
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = -1
	vO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	af = a7
	ju = fa
	jv = 1
	or = vO
	goto dV
M:
	ae = 0
	aj = 0
	goto c
bm:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if 17 < uint32(aK) {
		goto d9
	}
	jm = y
ea:
	jn = *(*int32)(unsafe.Add(a, uint32(jm+eW<<2)))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jo = eW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jo
	if 17 < uint32(aK) {
		goto eb
	}
	jp = aK
ec:
	if jo != jp {
		goto ed
	}
	if 17 < uint32(aK) {
		goto ee
	}
	jq = 72
ef:
	jr = b + 144 + jq
	qP = *(*int32)(unsafe.Add(a, uint32(jr)))
	if qP == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
ed:
	js = 16777215
	jt = jn & js
	if uint32(js) < uint32(jn) {
		E = jt
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jt
	goto M
bk:
	jj = qG
	goto bl
bn:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qI = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if uint32(s) < uint32(qI) {
		goto H
	}
	eX = base.I32_wrap_i64(ab)
	if uint32(eX) < 2 {
		goto H
	}
	if ab&4294967296 != 0 {
		ae = s
		aj = ab
		goto c
	}
	eY = int32(uint32(eX) >> 16)
	if eY == 0 {
		ae = s
		aj = ab
		goto c
	}
	switch eX & 65535 {
	case 0:
		goto H
	case 1:
		ae = s
		aj = ab
		goto c
	default:
	}
	if 4294967156 < uint32(s+-8188) {
		ae = s
		aj = ab
		goto c
	}
	if 4294967245 < uint32(s+-64335) {
		ae = s
		aj = ab
		goto c
	}
	if base.B2i32(eY&127 != 60)|base.B2i32(uint32((eY+-3072)&65535) < 64768) == 0 {
		ae = s
		aj = ab
		goto c
	}
H:
	Fn2858(m, b+316, b+144)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if jl == -1 {
		E = s
		goto m
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if uint32(jl) < uint32(qJ) {
		goto eh
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if eZ&-256 == 55296 {
		goto ei
	}
	if 2 <= uint32(eZ+-1) {
		goto ej
	}
ei:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = qK
	vK = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(K))) = vK
	ae = s
	aj = ab
	goto c
eh:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = qM
	vM = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(K))) = vM
	E = s
	goto m
ej:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = qL
	vL = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(K))) = vL
	if 4294967198 <= uint32(eZ+-4547) {
		ae = s
		aj = ab
		goto c
	}
	E = s
	goto m
d9:
	jm = qN
	goto ea
eb:
	jp = qO
	goto ec
ee:
	jq = 4
	goto ef
r:
	E = bz
	goto m
dW:
	S = Fn2857(m, b+144, ju, base.I32_wrap_i64(or))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if jv&1 == 0 {
		bw = S
		bx = bv
		by = bu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 1
	jy = S + -4449
	if 158 < uint32(jy) {
		goto ek
	}
	if uint32(S) < 4470 {
		goto el
	}
	if 27 <= uint32(S+-4520) {
		goto x
	}
	jz = af + -44032
	qS = base.I32_rem_u_s(jz, int32(28))
	if 11171 < uint32(jz) {
		goto x
	}
	if qS == 0 {
		bw = af + S + -4519
		bx = bv
		by = bu
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = S
	bz = af
	goto r
ek:
	cJ = b + 316
	qT = m.G0
	L = qT - 32
	m.G0 = L
	if uint32(S) < 65536 {
		jC = S
		goto ac
	}
	Fn2828(m, L+24, cJ, int32(uint32(S)>>10)+-10304)
	a = m.M
	jB = -1
	qU = *(*int32)(unsafe.Add(a, uint32(L)+24))
	switch qU + jB {
	case 0, 2:
		goto em
	default:
		a4 = jB
	}
y:
	m.G0 = L + 32
	if a4 != -1 {
		bw = a4
		bx = bv
		by = bu
		goto w
	}
	goto x
el:
	jA = af + -4352
	if 19 <= uint32(jA) {
		goto x
	}
	bw = jA*588 + jy*28 + 44032
	bx = bv
	by = bu
	goto w
ac:
	Fn2828(m, L+16, cJ, jC)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if qV != 1 {
		a4 = -1
		goto y
	}
	if uint32(af) < 65536 {
		jE = af
		goto ad
	}
	Fn2828(m, L+8, cJ, int32(uint32(af)>>10)+-10304)
	a = m.M
	jD = -1
	qW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	switch qW + jD {
	case 0, 2:
		goto en
	default:
		a4 = jD
		goto y
	}
em:
	jC = S&1023 | -9216
	goto ac
ad:
	Fn2828(m, L, cJ, jE)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(L)))
	if qX != 2 {
		a4 = -1
		goto y
	}
	jF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(jF^55296+-1114112) < 4293855232 {
		goto eo
	}
	jG = jF
ep:
	a4 = jG
	goto y
en:
	jE = af&1023 | -9216
	goto ad
eo:
	jG = -1
	goto ep
dX:
	jI = jH
	goto dY
dZ:
	jJ = e0
	goto d0
d2:
	cL = *(*int32)(unsafe.Add(a, uint32(jI+cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 1
	a5 = cL & 16777215
	jO = a5 + -4449
	if 158 < uint32(jO) {
		goto eq
	}
	if uint32(a5) < 4470 {
		goto er
	}
	if 27 <= uint32(a5+-4520) {
		goto b
	}
	jP = N + -44032
	q1 = base.I32_rem_u_s(jP, int32(28))
	if 11171 < uint32(jP) {
		goto b
	}
	if q1 != 0 {
		goto b
	}
	e8 = N + a5 + -4519
ae:
	kb = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kb
	N = e8
	cK = cK + 4
	O = kb
	goto d1
d3:
	jL = 4
	goto d4
es:
	e8 = jS*588 + jO*28 + 44032
	goto ae
b:
	if uint32(ag) < 18 {
		goto et
	}
	if uint32(O) <= uint32(e0) {
		jT = y
		aL = e0
		goto af
	}
eu:
	ka = m.G1
	Fn217(m, ka+140993, 57, ka+523240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	jS = N + -4352
	if uint32(jS) < 19 {
		goto es
	}
	goto b
eq:
	if uint32(a5) < 65536 {
		goto ev
	}
	Fn2828(m, b+88, b+316, int32(uint32(a5)>>10)+-10304)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch q2 + -1 {
	case 0, 2:
		goto ew
	default:
		goto b
	}
ag:
	Fn2828(m, b+80, b+316, jQ)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q3 != 1 {
		goto b
	}
	if uint32(N) < 65536 {
		goto ex
	}
	Fn2828(m, b+72, b+316, int32(uint32(N)>>10)+-10304)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch q4 + -1 {
	case 0, 2:
		goto ey
	default:
		goto b
	}
ew:
	jQ = cL&1023 | -9216
	goto ag
ev:
	jQ = cL
	goto ag
ah:
	Fn2828(m, b+64, b+316, jR)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q5 != 2 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(e1^55296+-1114112) < 4293855232 {
		goto b
	}
	if e1 != -1 {
		e8 = e1
		goto ae
	}
	goto b
ey:
	jR = N&1023 | -9216
	goto ah
ex:
	jR = N
	goto ah
af:
	*(*int32)(unsafe.Add(a, uint32(jT))) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(e2) < 18 {
		goto ez
	}
	if aL == O {
		goto ai
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if jU != O {
		e3 = jU
		e4 = jH
		goto aj
	}
	e5 = y
	e6 = aL
ak:
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	jX = int32(uint32(cL) >> 24)
	if jX != 0 {
		goto eA
	}
	E = N
	goto m
et:
	if uint32(ag) < uint32(O) {
		goto eu
	}
	jT = an
	aL = ag
	goto af
aj:
	jV = (aL - O) << 2
	if jV == 0 {
		goto eB
	}
	base.MemoryCopy(m, e4+e3<<2, e4+cK, jV)
eB:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if 17 < uint32(q6) {
		goto eC
	}
	jW = an
eD:
	e5 = jW
	e6 = aL + e3 - O
	goto ak
ez:
	if aL == O {
		goto ai
	}
	if e2 != O {
		e3 = e2
		e4 = y
		goto aj
	}
	e5 = an
	e6 = aL
	goto ak
eC:
	jW = y
	goto eD
eA:
	jY = N
	e7 = jX
	a6 = 1
eE:
	ah = jY
al:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
	q8 = base.B2i32(17 < uint32(ai))
	if 17 < uint32(ai) {
		goto eF
	}
	jZ = ai
eG:
	if uint32(jZ) <= uint32(a6) {
		a7 = ah
		e9 = ai
		goto d6
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if 17 < uint32(ai) {
		goto eH
	}
	j0 = y
eI:
	j1 = a6 << 2
	cM = *(*int32)(unsafe.Add(a, uint32(j0+j1)))
	at = int32(uint32(cM) >> 24)
	if at != 0 {
		goto eJ
	}
	E = ah
	goto m
n:
	jY = ah
	e7 = aM
	a6 = a6 + 1
	goto eE
eK:
	j9 = m.G1
	Fn217(m, j9+201276, 59, j9+523640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	jZ = q7
	goto eG
eJ:
	if e7&255 != at {
		goto eL
	}
	aM = e7
	goto n
eH:
	j0 = q9
	goto eI
eL:
	vN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = vN
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 1
	j2 = cM & 16777215
	if uint32(j2) < 65536 {
		j3 = cM
		goto am
	}
	Fn2828(m, b+56, b+316, int32(uint32(j2)>>10)+-10304)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch ra + -1 {
	case 0, 2:
		goto eM
	default:
		aM = at
		goto n
	}
am:
	Fn2828(m, b+48, b+316, j3)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if rb != 1 {
		aM = at
		goto n
	}
	if uint32(ah) < 65536 {
		goto eN
	}
	Fn2828(m, b+40, b+316, int32(uint32(ah)>>10)+-10304)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch rc + -1 {
	case 0, 2:
		goto eO
	default:
		aM = at
		goto n
	}
eM:
	j3 = cM&1023 | -9216
	goto am
an:
	Fn2828(m, b+32, b+316, j4)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if rd != 2 {
		aM = at
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cN^55296+-1114112) <= 4293855231 {
		aM = at
		goto n
	}
	if cN == -1 {
		aM = at
		goto n
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 17 < uint32(ai) {
		goto eP
	}
	cO = ai
eQ:
	if uint32(cO) <= uint32(a6) {
		goto eK
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if 17 < uint32(ai) {
		goto eR
	}
	j5 = 72
eS:
	*(*int32)(unsafe.Add(a, uint32(b+144+j5))) = cO + -1
	j6 = (cO + (a6 ^ -1)) << 2
	if j6 == 0 {
		ah = cN
		goto al
	}
	if 17 < uint32(ai) {
		goto eT
	}
	j7 = y
eU:
	j8 = j7 + j1
	base.MemoryCopy(m, j8, j8+4, j6)
	ah = cN
	goto al
eO:
	j4 = ah&1023 | -9216
	goto an
eN:
	j4 = ah
	goto an
eP:
	cO = re
	goto eQ
eR:
	j5 = 4
	goto eS
eT:
	j7 = rf
	goto eU
d7:
	kc = rg
	goto d8
aa:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto l
dU:
	if E == 65533 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cP) < 254 {
		goto eV
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)))
	if ke != cP {
		kf = ke
		goto eW
	}
	Fn2850(m, d)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kf = rj
eW:
	rk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(rk+kf<<2))) = E
	rl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = rl + 1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cI = rm
	goto B
eV:
	if cP != 253 {
		kg = cP
		fc = p
		kh = f
		goto eX
	}
	Fn2850(m, d)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kg = rn
	fc = f
	kh = ro
eX:
	*(*int32)(unsafe.Add(a, uint32(kh+kg<<2))) = E
	rp = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = rp + 1
	rq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cI = rq
	goto B
C:
	sU = *(*int32)(unsafe.Add(a, uint32(f)))
	sV = base.B2i32(253 < uint32(bd))
	if 253 < uint32(bd) {
		goto eY
	}
	C = bd
eZ:
	if uint32(C) < uint32(n) {
		goto dO
	}
	sW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 253 < uint32(bd) {
		goto e0
	}
	lW = f
e1:
	lX = 1
	sX = Fn2856(m, H, lW+n<<2, C-n, fZ&lX, fY&lX)
	a = m.M
	if sX != 0 {
		goto e2
	}
	if ki == 0 {
		goto e3
	}
	sY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(sY) < 18 {
		goto e4
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m.Env.Free(m, sZ)
	a = m.M
e4:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if s0 == 0 {
		goto u
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m.Env.Free(m, s1)
	a = m.M
	goto u
ao:
	if uint32(u) < uint32(v) {
		goto e5
	}
	kt = 2
	ku = u << (uint(kt) % 32)
	kv = u - v
	a8 = fg + v<<(uint(kt)%32)
	fh = fd + 16
	kw = fg
	fi = 4
e6:
	if ku != fh {
		goto e7
	}
	fk = a8
	fl = 0
	fm = kv
e8:
	if fm == 0 {
		bI = fl
		goto z
	}
	kA = fk
	bA = fl
	fn = fk + fm<<2
e9:
	fo = kA
	cS = 72
	kB = bA
	kC = 128
	cT = 0
fa:
	bB = *(*int32)(unsafe.Add(a, uint32(fo)))
	kD = bB + -97
	rU = base.B2i32(uint32(bB+-48) < 10)
	if uint32(bB+-48) < 10 {
		goto fb
	}
	if 25 < uint32(kD) {
		goto e
	}
fb:
	if uint32(bB+-48) < 10 {
		goto fc
	}
	kE = kD
fd:
	aN = fo + 4
	cU = kE
	fp = 1
	a9 = 36
	fq = cT
ap:
	ow = base.I64_extend_i32_u(fp)
	ox = base.I64_extend_i32_u(cU) * ow
	if base.I32_wrap_i64(int64(uint64(ox)>>32)) != 0 {
		goto e
	}
	kF = base.I32_wrap_i64(ox)
	ba = kF + fq
	if uint32(ba) < uint32(kF) {
		goto e
	}
	if uint32(a9) < uint32(cS+26) {
		goto fe
	}
	kG = 26
ff:
	if uint32(cS) < uint32(a9) {
		goto fg
	}
	fr = 1
fh:
	if uint32(cU) < uint32(fr) {
		goto fi
	}
	oy = ow * base.I64_extend_i32_u(36-fr)
	if base.I32_wrap_i64(int64(uint64(oy)>>32)) != 0 {
		goto e
	}
	if aN == fn {
		goto e
	}
	kH = base.I32_wrap_i64(oy)
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	kI = bC + -97
	rV = base.B2i32(uint32(bC+-48) < 10)
	if uint32(bC+-48) < 10 {
		goto fj
	}
	fs = kI
fk:
	kJ = aN + 4
	kK = a9 + 36
	if uint32(bC+-48) < 10 {
		aN = kJ
		cU = fs
		fp = kH
		a9 = kK
		fq = ba
		goto ap
	}
	if 25 < uint32(kI) {
		goto e
	}
	aN = kJ
	cU = fs
	fp = kH
	a9 = kK
	fq = ba
	goto ap
fl:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ks
	fg = f
	u = t
	goto ao
fm:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto l
bw:
	rK = m.G1
	cR = rK + 523352
	rL = m.G0
	i = rL - 32
	m.G0 = i
	if uint32(w) < uint32(v) {
		goto fn
	}
	if uint32(w) < uint32(w) {
		goto fo
	}
	rM = m.G2
	dN = base.I64_extend_i32_u(rM+32) << 32
	if uint32(v) <= uint32(w) {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dN | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dN | base.I64_extend_i32_u(i+8)
	rN = m.G1
	Fn217(m, rN+1206, i+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	rB = m.G1
	cQ = rB + 523336
	rC = m.G0
	h = rC - 32
	m.G0 = h
	if uint32(B) < uint32(n) {
		goto fq
	}
	if uint32(B) < uint32(B) {
		goto fr
	}
	rD = m.G2
	dM = base.I64_extend_i32_u(rD+32) << 32
	if uint32(n) <= uint32(B) {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dM | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dM | base.I64_extend_i32_u(h+8)
	rE = m.G1
	Fn217(m, rE+1206, h+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	B = rr
	goto bq
bs:
	kj = rt
	goto bt
bu:
	w = ru
	goto bv
bB:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto l
by:
	kl = rv
	goto bz
bE:
	ry = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 253 < uint32(t) {
		goto ft
	}
	kp = f
fu:
	rz = *(*int32)(unsafe.Add(a, uint32(kp+ff<<2+-4)))
	if rz == 45 {
		goto fm
	}
	if uint32(t) < 254 {
		goto fv
	}
	kq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(kq-n+-2005) < 4294965295 {
		goto aq
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = kr
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kr
	rA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = rA
	u = kq
	goto ao
bC:
	ff = rx
	goto bD
ft:
	kp = ry
	goto fu
aq:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto l
fv:
	if 4294965295 <= uint32(t-n+-2005) {
		goto fl
	}
	goto aq
fs:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dM | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dM | base.I64_extend_i32_u(h+8)
	rJ = m.G1
	Fn217(m, rJ+1881, h+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	rH = m.G2
	ot = base.I64_extend_i32_u(rH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ot | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ot | base.I64_extend_i32_u(h+8)
	rI = m.G1
	Fn217(m, rI+1881, h+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	rF = m.G2
	os = base.I64_extend_i32_u(rF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = os | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = os | base.I64_extend_i32_u(h+8)
	rG = m.G1
	Fn217(m, rG+1824, h+16, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dN | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dN | base.I64_extend_i32_u(i+8)
	rS = m.G1
	Fn217(m, rS+1881, i+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	rQ = m.G2
	ov = base.I64_extend_i32_u(rQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ov | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ov | base.I64_extend_i32_u(i+8)
	rR = m.G1
	Fn217(m, rR+1881, i+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	rO = m.G2
	ou = base.I64_extend_i32_u(rO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ou | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ou | base.I64_extend_i32_u(i+8)
	rP = m.G1
	Fn217(m, rP+1824, i+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(sS) < 60 {
		goto l
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, sT)
	a = m.M
	goto l
e:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto I
ar:
	sH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 253 < uint32(sH) {
		goto fw
	}
	fX = p
fx:
	sI = *(*int32)(unsafe.Add(a, uint32(fX)))
	if uint32(sI) <= uint32(n) {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = n
fy:
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+804))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	sK = base.B2i32(59 < uint32(bc))
	if 59 < uint32(bc) {
		goto fz
	}
	lT = J
fA:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if 59 < uint32(bc) {
		goto fB
	}
	lU = bc
fC:
	sM = Fn2855(m, H, d, n, lT, lU)
	a = m.M
	if sM != 0 {
		goto fD
	}
	if uint32(bc) < 60 {
		goto fE
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.Env.Free(m, sN)
	a = m.M
fE:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(sO) < 60 {
		goto fF
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, sP)
	a = m.M
fF:
	sQ = *(*int32)(unsafe.Add(a, uint32(p)))
	lV = 1
	bd = sQ
	fY = lV
	fZ = lV
	goto C
as:
	*(*int32)(unsafe.Add(a, uint32(ly))) = lz
	bb = lv
	fR = lw
	bK = lx
fG:
	if uint32(c3) <= uint32(bK) {
		goto fH
	}
	lA = fH + bK<<3
	sw = *(*int32)(unsafe.Add(a, uint32(lA)))
	if fR == sw {
		goto fI
	}
	if bb != c2 {
		goto at
	}
fJ:
	goto fJ
fK:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2748(m, sv, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	st = m.G1
	su = m.G1
	Fn217(m, su+203691, 51, st+523656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	sk = m.G1
	c7 = sk + 523384
	sl = m.G0
	j = sl - 32
	m.G0 = j
	if uint32(u) < uint32(v) {
		goto fM
	}
	if uint32(u) < uint32(u) {
		goto fN
	}
	sm = m.G2
	dO = base.I64_extend_i32_u(sm+32) << 32
	if uint32(v) <= uint32(u) {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dO | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dO | base.I64_extend_i32_u(j+8)
	sn = m.G1
	Fn217(m, sn+1206, j+16, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	sd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	se = *(*int32)(unsafe.Add(a, uint32(b)+324))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = fG
	c1 = 59
	sf = base.B2i32(uint32(c1) < uint32(c0))
	if uint32(c1) < uint32(c0) {
		goto fP
	}
	fH = Q
fQ:
	c2 = a8 + bI<<2
	if uint32(c1) < uint32(c0) {
		goto fR
	}
	c3 = c0
fS:
	lj = c3 + bI
	if uint32(lj) < 60 {
		ln = J
		c5 = 0
		fM = am
		c6 = c1
		goto au
	}
	lk = lj + -1
	if lk < 0 {
		goto fT
	}
	Fn2853(m, b+8, b+796, int32(1)<<(uint(32-base.I32_clz(lk))%32))
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fI == -1 {
		goto fU
	}
	if fI != 0 {
		goto fK
	}
fT:
	ll = m.G1
	Fn217(m, ll+202154, 35, ll+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	kz = u - n
	if kz != fj {
		goto fW
	}
	kA = a8
	bA = 0
	fn = a8 + kv<<2
	goto e9
e7:
	fj = fi + 1
	kx = kw + -4
	ky = kx + ku
	rT = *(*int32)(unsafe.Add(a, uint32(ky)))
	if rT != 45 {
		fh = fh + 4
		kw = kx
		fi = fj
		goto e6
	}
	goto fV
fW:
	fk = ky + 4
	fl = kz - fj
	fm = fi + -4
	goto e8
fX:
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+792))
	r9 = base.B2i32(59 < uint32(cX))
	if 59 < uint32(cX) {
		goto fY
	}
	bH = cX
fZ:
	if uint32(bH) < 2 {
		bI = bA
		goto z
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 59 < uint32(cX) {
		goto f0
	}
	av = Q
f1:
	if uint32(bH) < 21 {
		goto f2
	}
	Fn2839(m, av, bH)
	a = m.M
	bI = bA
	goto z
fc:
	kE = bB + -22
	goto fd
fi:
	bD = kB + 1
	if bD == 0 {
		goto fL
	}
	if cT != 0 {
		goto f3
	}
	kL = 700
f4:
	kM = base.I32_div_u_s(ba-cT, kL)
	rW = base.I32_div_u_s(kM, bD)
	ft = rW + kM
	if uint32(ft) < 456 {
		kQ = 0
		fv = ft
		goto f5
	}
	kN = 0
	fu = ft
f6:
	kO = kN + 36
	kP = base.I32_div_u_s(fu, int32(35))
	if 15959 < uint32(fu) {
		kN = kO
		fu = kP
		goto f6
	}
	kQ = kO
	fv = kP
f5:
	rX = base.I32_div_u_s(fv*36&65532, (fv+38)&65535)
	fw = base.I32_div_u_s(ba, bD)
	bE = fw + kC
	if uint32(bE) < uint32(fw) {
		goto e
	}
	if uint32(bE^55296+-1114112) < 4293855232 {
		goto e
	}
	au = ba - fw*bD
	rY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+792))
	rZ = base.B2i32(59 < uint32(bF))
	if 59 < uint32(bF) {
		goto f7
	}
	fx = bF
f8:
	if fx == 0 {
		bG = bF
		goto f9
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 59 < uint32(bF) {
		goto ga
	}
	cV = Q
gb:
	fy = 3
	kR = fx << (uint(fy) % 32)
	kS = kR + -8
	kT = (int32(uint32(kS)>>(uint(fy)%32)) + 1) & fy
	if kT == 0 {
		kY = cV
		goto gc
	}
	cW = cV
	kU = kT << 3
gd:
	kV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(kV) < uint32(au) {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kV + 1
ge:
	kW = cW + 8
	kX = kU + -8
	if kX != 0 {
		cW = kW
		kU = kX
		goto gd
	}
	kY = kW
gc:
	if uint32(kS) < 24 {
		goto gf
	}
	aO = kY
gg:
	kZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(kZ) < uint32(au) {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ + 1
gh:
	k0 = aO + 8
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if uint32(k1) < uint32(au) {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = k1 + 1
gi:
	k2 = aO + 16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if uint32(k3) < uint32(au) {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = k3 + 1
gj:
	k4 = aO + 24
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if uint32(k5) < uint32(au) {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5 + 1
gk:
	k6 = aO + 32
	if k6 != cV+kR {
		aO = k6
		goto gg
	}
gf:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	bG = r1
f9:
	if uint32(bG) < 60 {
		goto gl
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if k7 != bG {
		k8 = k7
		goto gm
	}
	Fn2852(m, b+316)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	k8 = r2
gm:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	k9 = r3 + k8<<3
	*(*int32)(unsafe.Add(a, uint32(k9)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(k9))) = au
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = r4 + 1
gn:
	if aN != fn {
		fo = aN
		cS = kQ + rX
		kB = bD
		kC = bE
		cT = au + 1
		goto fa
	}
	goto fX
fe:
	kG = 0 - cS + a9
	goto ff
fg:
	fr = kG
	goto fh
fj:
	fs = bC + -22
	goto fk
f3:
	kL = 2
	goto f4
f7:
	fx = rY
	goto f8
ga:
	cV = r0
	goto gb
gl:
	if bG != 59 {
		la = Q
		lb = bG
		fz = aU
		goto gp
	}
	Fn2852(m, b+316)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	la = r6
	lb = r5
	fz = Q
gp:
	lc = la + lb<<3
	*(*int32)(unsafe.Add(a, uint32(lc)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(lc))) = au
	r7 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = r7 + 1
	goto gn
fY:
	bH = r8
	goto fZ
f0:
	av = sa
	goto f1
f2:
	fA = av
	fC = av + 8
	fE = 0
	cY = fA
	fB = fC
	fD = fE
gq:
	fF = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if uint32(sb) <= uint32(fF) {
		goto gr
	}
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(cY)+12)))
	cZ = fD
gs:
	ld = av + cZ
	vU = *(*int64)(unsafe.Add(a, uint32(ld)))
	*(*int64)(unsafe.Add(a, uint32(ld+8))) = vU
	if cZ != 0 {
		goto gt
	}
	lg = av
gu:
	*(*int64)(unsafe.Add(a, uint32(lg))) = vT<<32 | base.I64_extend_i32_u(fF)
gr:
	lh = 8
	li = fB + lh
	if li != av+bH<<3 {
		fA = fB
		fC = li
		fE = fD + lh
		cY = fA
		fB = fC
		fD = fE
		goto gq
	}
	bI = bA
	goto z
gv:
	lg = lf + 8
	goto gu
gt:
	le = cZ + -8
	lf = le + av
	sc = *(*int32)(unsafe.Add(a, uint32(lf)))
	if uint32(fF) < uint32(sc) {
		cZ = le
		goto gs
	}
	goto gv
fP:
	fH = se
	goto fQ
au:
	fN = 0
	bJ = fG
	fO = ln + c5<<2
	aP = a8
	fP = c5
gw:
	if uint32(c3) <= uint32(bJ) {
		goto gx
	}
	lo = fH + bJ<<3
	si = *(*int32)(unsafe.Add(a, uint32(lo)))
	if fN == si {
		goto gy
	}
	if aP != c2 {
		goto av
	}
gz:
	goto gz
fR:
	c3 = sd
	goto fS
fU:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if 60 <= uint32(fJ) {
		goto gA
	}
	lm = J
	c4 = fJ
	fK = am
	fL = 59
gB:
	if uint32(c4) < uint32(fL) {
		ln = lm
		c5 = c4
		fM = fK
		c6 = fL
		goto au
	}
	lv = a8
	lw = 0
	lx = 0
	ly = fK
	lz = c4
	goto as
gA:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+800))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+804))
	lm = sh
	c4 = sg
	fK = J
	fL = fJ
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(fM))) = fP
	goto ar
aw:
	sj = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = sj
	lt = 1
	lu = fP + lt
	if c6 == lu {
		lv = lq
		lw = c6 - c5
		lx = fQ
		ly = fM
		lz = c6
		goto as
	}
	fN = fN + lt
	bJ = fQ
	fO = fO + 4
	aP = lr
	fP = lu
	goto gw
gy:
	lq = aP
	fQ = bJ + 1
	lr = aP
	ls = lo + 4
	goto aw
av:
	lp = aP + 4
	lq = lp
	fQ = bJ
	lr = lp
	ls = aP
	goto aw
gx:
	if aP == c2 {
		goto gC
	}
	goto av
fO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dO | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dO | base.I64_extend_i32_u(j+8)
	ss = m.G1
	Fn217(m, ss+1881, j+16, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	sq = m.G2
	oA = base.I64_extend_i32_u(sq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = oA | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = oA | base.I64_extend_i32_u(j+8)
	sr = m.G1
	Fn217(m, sr+1881, j+16, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	so = m.G2
	oz = base.I64_extend_i32_u(so+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = oz | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = oz | base.I64_extend_i32_u(j+8)
	sp = m.G1
	Fn217(m, sp+1824, j+16, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	lE = *(*int32)(unsafe.Add(a, uint32(lB)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if uint32(c8) < 60 {
		goto gD
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if lF != c8 {
		lL = lF
		goto ay
	}
	fS = b + 796
	sx = m.G0
	bL = sx - 16
	m.G0 = bL
	lG = *(*int32)(unsafe.Add(a, uint32(fS)+240))
	if uint32(lG) < 60 {
		lI = lG
		goto gE
	}
	lH = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if lH < 0 {
		goto gF
	}
	lI = lH
gE:
	Fn2853(m, bL+8, fS, int32(1)<<(uint(32-base.I32_clz(lI))%32))
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if fT == -1 {
		goto gG
	}
	if fT != 0 {
		goto gH
	}
	lJ = m.G1
	Fn296(m, lJ+202154, 17, lJ+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	lB = bb
	lC = bK
	lD = bb + 4
	goto ax
fH:
	if bb == c2 {
		goto ar
	}
	goto at
fI:
	lB = lA + 4
	lC = bK + 1
	lD = bb
	goto ax
az:
	bb = lD
	fR = fR + 1
	bK = lC
	goto fG
gD:
	if c8 != 59 {
		lR = c8
		fW = am
		lS = J
		goto aA
	}
	fU = b + 796
	sC = m.G0
	bM = sC - 16
	m.G0 = bM
	lM = *(*int32)(unsafe.Add(a, uint32(fU)+240))
	if uint32(lM) < 60 {
		lO = lM
		goto gI
	}
	lN = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if lN < 0 {
		goto gJ
	}
	lO = lN
gI:
	Fn2853(m, bM+8, fU, int32(1)<<(uint(32-base.I32_clz(lO))%32))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if fV == -1 {
		goto gK
	}
	if fV != 0 {
		goto gL
	}
	lP = m.G1
	Fn296(m, lP+202154, 17, lP+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+804))
	*(*int32)(unsafe.Add(a, uint32(sA+lL<<2))) = lE
	sB = *(*int32)(unsafe.Add(a, uint32(b)+800))
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = sB + 1
	goto az
gM:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+800))
	lL = sz
	goto ay
gH:
	sy = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn194(m, fT, sy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	lK = m.G1
	Fn191(m, lK+202154, 17, lK+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gG:
	m.G0 = bL + 16
	goto gM
aA:
	*(*int32)(unsafe.Add(a, uint32(lS+lR<<2))) = lE
	sG = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = sG + 1
	goto az
gN:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+800))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+804))
	lR = sE
	fW = J
	lS = sF
	goto aA
gL:
	sD = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn194(m, fV, sD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	lQ = m.G1
	Fn191(m, lQ+202154, 17, lQ+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.G0 = bM + 16
	goto gN
fw:
	fX = f
	goto fx
fD:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	if uint32(bc) < 60 {
		goto I
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.Env.Free(m, sR)
	a = m.M
	goto I
fz:
	lT = sJ
	goto fA
fB:
	lU = sL
	goto fC
eY:
	C = sU
	goto eZ
e3:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c9) < 254 {
		goto gO
	}
	lY = *(*int32)(unsafe.Add(a, uint32(f)))
	if lY != c9 {
		lZ = lY
		goto gP
	}
	Fn2850(m, d)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lZ = s2
gP:
	s3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s3+lZ<<2))) = 46
	s4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s4 + 1
gQ:
	s8 = *(*int32)(unsafe.Add(a, uint32(f)))
	l9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 253 < uint32(l9) {
		goto gR
	}
	ma = l9
gS:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(da) < 9 {
		goto gT
	}
	mb = *(*int32)(unsafe.Add(a, uint32(o)))
	if mb != da {
		mc = mb
		goto gU
	}
	Fn2851(m, e)
	a = m.M
	s9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mc = s9
gU:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ta+mc*12))) = 2
	md = 1
	tb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = tb + md
	mh = md
gV:
	tf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cI = tf
	n = ma
	eU = mh
	eV = 1
	goto B
e2:
	*(*int64)(unsafe.Add(a, uint32(q))) = 1099511627776
	goto l
e0:
	lW = sW
	goto e1
gO:
	if c9 != 253 {
		l7 = c9
		l8 = f
		f0 = p
		goto gW
	}
	Fn2850(m, d)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l7 = s5
	l8 = s6
	f0 = f
gW:
	*(*int32)(unsafe.Add(a, uint32(l8+l7<<2))) = 46
	s7 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = s7 + 1
	goto gQ
gR:
	ma = s8
	goto gS
gT:
	if da != 8 {
		me = da
		mf = o
		f1 = r
		goto gX
	}
	Fn2851(m, e)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	td = *(*int32)(unsafe.Add(a, uint32(e)+8))
	me = tc
	mf = td
	f1 = o
gX:
	*(*int32)(unsafe.Add(a, uint32(mf+me*12))) = 2
	mg = 1
	te = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = te + mg
	mh = mg
	goto gV
dR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dP | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dP | base.I64_extend_i32_u(k+8)
	ts = m.G1
	Fn217(m, ts+1881, k+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	tq = m.G2
	oC = base.I64_extend_i32_u(tq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = oC | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = oC | base.I64_extend_i32_u(k+8)
	tr = m.G1
	Fn217(m, tr+1881, k+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	to = m.G2
	oB = base.I64_extend_i32_u(to+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = oB | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = oB | base.I64_extend_i32_u(k+8)
	tp = m.G1
	Fn217(m, tp+1824, k+16, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if dc != 8 {
		mm = dc
		mn = o
		f3 = r
		goto gY
	}
	Fn2851(m, e)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mm = tw
	mn = tx
	f3 = o
gY:
	f4 = mn + mm*12
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = l
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(f4))) = mo
	mp = 1
	ty = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ty + mp
	bN = q
	bO = H
	bP = d
	dd = e
	de = aF
	bQ = b
	df = aR
	dg = aS
	dh = ac
	di = ad
	dj = aE
	dk = o
	dl = r
	bR = f
	dm = p
	bS = aG
	dn = I
	do = al
	dp = aT
	dq = P
	dr = J
	ds = am
	dt = aU
	du = Q
	dv = K
	dw = y
	dx = an
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = mp
	dD = mo
	dE = aH
	goto t
bF:
	f7 = tz
	goto bG
bH:
	mq = tB
	goto bI
bQ:
	tU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	tV = base.B2i32(253 < uint32(aw))
	if 253 < uint32(aw) {
		goto gZ
	}
	mH = dF
g0:
	tW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if 253 < uint32(aw) {
		goto g1
	}
	mI = aw
g2:
	be = mH
	bV = mI
g3:
	if bV != 0 {
		goto g4
	}
	dK = 1
	goto E
bM:
	tG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(tG) <= uint32(D) {
		goto g5
	}
	if ms != 0 {
		goto g6
	}
	mv = 1020
g7:
	mw = mv + int32(uint32(D)>>14)
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(mw) < uint32(bT) {
		goto g8
	}
	tH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tH + -1
	goto d
bK:
	mt = 4095
	goto bL
bN:
	tE = *(*int32)(unsafe.Add(a, uint32(c)))
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(tE+mu<<1))))
	U = D&63 + tF
	goto d
aB:
	U = mE + D&15
	goto d
g5:
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tQ + -2
	goto d
g8:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(bU+mw<<1))))
	mx = int32(uint32(D)>>9)&31 + tI
	if uint32(mx) < uint32(bT) {
		goto g9
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tJ + -1
	goto d
g6:
	mv = 64
	goto g7
g9:
	f9 = int32(uint32(D) >> 4)
	my = f9 & 31
	mz = int32(*(*int16)(unsafe.Add(a, uint32(bU+mx<<1))))
	mA = mz & 65535
	if mz < 0 {
		goto ha
	}
	mB = my + mA
	if uint32(mB) < uint32(bT) {
		goto hb
	}
	tK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tK + -1
	goto d
ha:
	ga = mA&32767 + (int32(uint32(my)>>3) | f9&24)
	if uint32(ga) < uint32(bT) {
		goto hc
	}
	tM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = tM + -1
	goto d
hb:
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(bU+mB<<1))))
	mE = tL
	goto aB
hc:
	mC = f9 & 7
	mD = mC + ga + 1
	if !(uint32(mD) < uint32(bT)) {
		tN = *(*int32)(unsafe.Add(a, uint32(c)+16))
		U = tN + -1
		goto d
	}
	gb = 1
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(bU+ga<<(uint(gb)%32)))))
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(bU+mD<<(uint(gb)%32)))))
	mE = tO<<(uint(mC<<(uint(gb)%32)+2)%32)&196608 | tP
	goto aB
bO:
	mF = tR + U
	goto bP
gZ:
	mH = tU
	goto g0
g1:
	mI = tW
	goto g2
hd:
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
g4:
	gc = 0
	dG = 1
he:
	mJ = be + gc
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	tX = base.B2i32(mK == 46)
	if mK == 46 {
		goto hf
	}
	mL = 4
	mM = gc + mL
	if bV<<2 != mM {
		gc = mM
		dG = dG + 1
		goto he
	}
	mN = 0
	dH = bV
	mO = mL
hg:
	if dH == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(be)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if mP != 0 {
		goto hh
	}
	mQ = 65535
hi:
	if uint32(mQ) < uint32(ax) {
		goto hj
	}
	mR = int32(uint32(ax) >> 6)
	tY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(mR) < uint32(tY) {
		goto hk
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = tZ + -1
f:
	ud = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ue = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(V) < uint32(ue) {
		goto hl
	}
	m2 = c + 44
hm:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	if int32(1)<<(uint(m3)%32)&8195 == 0 {
		goto hn
	}
	m4 = dH << 2
	gg = m4 + -12
	bY = m4
	m5 = dH
ho:
	m6 = m5 + -1
	if m6 == 0 {
		goto o
	}
	gh = -4
	gi = bY + gh
	ay = *(*int32)(unsafe.Add(a, uint32(be+bY+gh)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if m7 != 0 {
		goto hp
	}
	m8 = 65535
hq:
	if uint32(m8) < uint32(ay) {
		goto hr
	}
	m9 = int32(uint32(ay) >> 6)
	uf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(m9) < uint32(uf) {
		goto hs
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = ug + -1
g:
	uu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(uv) {
		goto ht
	}
	nk = c + 44
hu:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	gm = nl & 255
	if gm == 17 {
		gg = gg + gh
		bY = gi
		m5 = m6
		goto ho
	}
	nm = int32(1) << (uint(nl) % 32)
	if m3&255 == 0 {
		goto hv
	}
	if nm&8230 == 0 {
		goto aC
	}
	if gi == 4 {
		goto o
	}
	gn = 0
	dI = gg
hw:
	gp = be + gn
	az = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if nn != 0 {
		goto hx
	}
	no = 65535
hy:
	if uint32(no) < uint32(az) {
		goto hz
	}
	np = int32(uint32(az) >> 6)
	uw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(np) < uint32(uw) {
		goto hA
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = ux + -1
h:
	uL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(X) < uint32(uM) {
		goto hB
	}
	nA = c + 44
hC:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	if int32(1)<<(uint(nB)%32)&402558 == 0 {
		goto J
	}
	switch nB&255 + -2 {
	case 0:
		goto hD
	default:
	case 3:
		goto hE
	}
	nC = gn + 4
	if bY+-8 != nC {
		gn = nC
		dI = dI + -4
		goto hw
	}
o:
	if tX == 0 {
		dK = 1
		goto E
	}
	be = mO
	bV = mN
	goto g3
hf:
	mN = bV - dG
	dH = dG + -1
	mO = mJ + 4
	goto hg
J:
	goto hd
hF:
	if gi == 4 {
		goto o
	}
	gB = 8
hG:
	aC = *(*int32)(unsafe.Add(a, uint32(be+gB+-4)))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if n7 != 0 {
		goto hH
	}
	n8 = 65535
hI:
	if uint32(n8) < uint32(aC) {
		goto hJ
	}
	n9 = int32(uint32(aC) >> 6)
	vl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(n9) < uint32(vl) {
		goto hK
	}
	vm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vm + -1
i:
	vA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aa) < uint32(vB) {
		goto hL
	}
	ok = c + 44
hM:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	if int32(1)<<(uint(vC)%32)&394333 == 0 {
		goto hN
	}
	ol = gB + 4
	if bY == ol {
		goto o
	}
	gB = ol
	goto hG
aC:
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hv:
	if nm&5 != 0 {
		goto hF
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hO:
	if gm != 5 {
		goto o
	}
	goto aD
hE:
	gw = gp + 8
	gx = dI
hP:
	if gx == 0 {
		goto hQ
	}
	aB = *(*int32)(unsafe.Add(a, uint32(gw)))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if nS != 0 {
		goto hR
	}
	nT = 65535
hS:
	if uint32(nT) < uint32(aB) {
		goto hT
	}
	nU = int32(uint32(aB) >> 6)
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nU) < uint32(u4) {
		goto hU
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = u5 + -1
j:
	vj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(Z) < uint32(vk) {
		goto hV
	}
	n5 = c + 44
hW:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	if int32(1)<<(uint(n6)%32)&402558 == 0 {
		goto J
	}
	if n6&255 != 2 {
		gw = gw + 4
		gx = gx + -4
		goto hP
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hD:
	dJ = 0
hX:
	if dI == dJ {
		goto hO
	}
	aA = *(*int32)(unsafe.Add(a, uint32(gp+8+dJ)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if nD != 0 {
		goto hY
	}
	nE = 65535
hZ:
	if uint32(nE) < uint32(aA) {
		goto h0
	}
	nF = int32(uint32(aA) >> 6)
	uN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nF) < uint32(uN) {
		goto h1
	}
	uO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = uO + -1
k:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(Y) < uint32(u3) {
		goto h2
	}
	nQ = c + 44
h3:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ))))
	if int32(1)<<(uint(nR)%32)&402558 == 0 {
		goto J
	}
	if nR&255 != 5 {
		dJ = dJ + 4
		goto hX
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hn:
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hj:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(t2) <= uint32(ax) {
		goto h4
	}
	if mP != 0 {
		goto h5
	}
	mS = 1020
h6:
	mT = mS + int32(uint32(ax)>>14)
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(mT) < uint32(bW) {
		goto h7
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t3 + -1
	goto f
hh:
	mQ = 4095
	goto hi
hk:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)))
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(t0+mR<<1))))
	V = ax&63 + t1
	goto f
aE:
	V = m1 + ax&15
	goto f
h4:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = uc + -2
	goto f
h7:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(bX+mT<<1))))
	mU = int32(uint32(ax)>>9)&31 + t4
	if uint32(mU) < uint32(bW) {
		goto h8
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t5 + -1
	goto f
h5:
	mS = 64
	goto h6
h8:
	gd = int32(uint32(ax) >> 4)
	mV = gd & 31
	mW = int32(*(*int16)(unsafe.Add(a, uint32(bX+mU<<1))))
	mX = mW & 65535
	if mW < 0 {
		goto h9
	}
	mY = mV + mX
	if uint32(mY) < uint32(bW) {
		goto ia
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t6 + -1
	goto f
h9:
	ge = mX&32767 + (int32(uint32(mV)>>3) | gd&24)
	if uint32(ge) < uint32(bW) {
		goto ib
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t8 + -1
	goto f
ia:
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(bX+mY<<1))))
	m1 = t7
	goto aE
ib:
	mZ = gd & 7
	m0 = mZ + ge + 1
	if !(uint32(m0) < uint32(bW)) {
		t9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		V = t9 + -1
		goto f
	}
	gf = 1
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(bX+ge<<(uint(gf)%32)))))
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(bX+m0<<(uint(gf)%32)))))
	m1 = ua<<(uint(mZ<<(uint(gf)%32)+2)%32)&196608 | ub
	goto aE
hl:
	m2 = ud + V
	goto hm
hr:
	uj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(uj) <= uint32(ay) {
		goto ic
	}
	if m7 != 0 {
		goto id
	}
	na = 1020
ie:
	nb = na + int32(uint32(ay)>>14)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nb) < uint32(bZ) {
		goto ig
	}
	uk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = uk + -1
	goto g
hp:
	m8 = 4095
	goto hq
hs:
	uh = *(*int32)(unsafe.Add(a, uint32(c)))
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(uh+m9<<1))))
	W = ay&63 + ui
	goto g
aF:
	W = nj + ay&15
	goto g
ic:
	ut = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = ut + -2
	goto g
ig:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ul = int32(*(*uint16)(unsafe.Add(a, uint32(b0+nb<<1))))
	nc = int32(uint32(ay)>>9)&31 + ul
	if uint32(nc) < uint32(bZ) {
		goto ih
	}
	um = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = um + -1
	goto g
id:
	na = 64
	goto ie
ih:
	gj = int32(uint32(ay) >> 4)
	nd = gj & 31
	ne = int32(*(*int16)(unsafe.Add(a, uint32(b0+nc<<1))))
	nf = ne & 65535
	if ne < 0 {
		goto ii
	}
	ng = nd + nf
	if uint32(ng) < uint32(bZ) {
		goto ij
	}
	un = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = un + -1
	goto g
ii:
	gk = nf&32767 + (int32(uint32(nd)>>3) | gj&24)
	if uint32(gk) < uint32(bZ) {
		goto ik
	}
	up = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = up + -1
	goto g
ij:
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(b0+ng<<1))))
	nj = uo
	goto aF
ik:
	nh = gj & 7
	ni = nh + gk + 1
	if !(uint32(ni) < uint32(bZ)) {
		uq = *(*int32)(unsafe.Add(a, uint32(c)+16))
		W = uq + -1
		goto g
	}
	gl = 1
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(b0+gk<<(uint(gl)%32)))))
	us = int32(*(*uint16)(unsafe.Add(a, uint32(b0+ni<<(uint(gl)%32)))))
	nj = ur<<(uint(nh<<(uint(gl)%32)+2)%32)&196608 | us
	goto aF
ht:
	nk = uu + W
	goto hu
hz:
	uA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(uA) <= uint32(az) {
		goto il
	}
	if nn != 0 {
		goto im
	}
	nq = 1020
in:
	nr = nq + int32(uint32(az)>>14)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nr) < uint32(b1) {
		goto io
	}
	uB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uB + -1
	goto h
hx:
	no = 4095
	goto hy
hA:
	uy = *(*int32)(unsafe.Add(a, uint32(c)))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(uy+np<<1))))
	X = az&63 + uz
	goto h
aG:
	X = nz + az&15
	goto h
il:
	uK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uK + -2
	goto h
io:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	uC = int32(*(*uint16)(unsafe.Add(a, uint32(b2+nr<<1))))
	ns = int32(uint32(az)>>9)&31 + uC
	if uint32(ns) < uint32(b1) {
		goto ip
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uD + -1
	goto h
im:
	nq = 64
	goto in
ip:
	gq = int32(uint32(az) >> 4)
	nt = gq & 31
	nu = int32(*(*int16)(unsafe.Add(a, uint32(b2+ns<<1))))
	nv = nu & 65535
	if nu < 0 {
		goto iq
	}
	nw = nt + nv
	if uint32(nw) < uint32(b1) {
		goto ir
	}
	uE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uE + -1
	goto h
iq:
	gr = nv&32767 + (int32(uint32(nt)>>3) | gq&24)
	if uint32(gr) < uint32(b1) {
		goto is
	}
	uG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uG + -1
	goto h
ir:
	uF = int32(*(*uint16)(unsafe.Add(a, uint32(b2+nw<<1))))
	nz = uF
	goto aG
is:
	nx = gq & 7
	ny = nx + gr + 1
	if !(uint32(ny) < uint32(b1)) {
		uH = *(*int32)(unsafe.Add(a, uint32(c)+16))
		X = uH + -1
		goto h
	}
	gs = 1
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(b2+gr<<(uint(gs)%32)))))
	uJ = int32(*(*uint16)(unsafe.Add(a, uint32(b2+ny<<(uint(gs)%32)))))
	nz = uI<<(uint(nx<<(uint(gs)%32)+2)%32)&196608 | uJ
	goto aG
hB:
	nA = uL + X
	goto hC
h0:
	uR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(uR) <= uint32(aA) {
		goto it
	}
	if nD != 0 {
		goto iu
	}
	nG = 1020
iv:
	nH = nG + int32(uint32(aA)>>14)
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nH) < uint32(b3) {
		goto iw
	}
	uS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = uS + -1
	goto k
hY:
	nE = 4095
	goto hZ
h1:
	uP = *(*int32)(unsafe.Add(a, uint32(c)))
	uQ = int32(*(*uint16)(unsafe.Add(a, uint32(uP+nF<<1))))
	Y = aA&63 + uQ
	goto k
aH:
	Y = nP + aA&15
	goto k
it:
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = u1 + -2
	goto k
iw:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(b4+nH<<1))))
	nI = int32(uint32(aA)>>9)&31 + uT
	if uint32(nI) < uint32(b3) {
		goto ix
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = uU + -1
	goto k
iu:
	nG = 64
	goto iv
ix:
	gt = int32(uint32(aA) >> 4)
	nJ = gt & 31
	nK = int32(*(*int16)(unsafe.Add(a, uint32(b4+nI<<1))))
	nL = nK & 65535
	if nK < 0 {
		goto iy
	}
	nM = nJ + nL
	if uint32(nM) < uint32(b3) {
		goto iz
	}
	uV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = uV + -1
	goto k
iy:
	gu = nL&32767 + (int32(uint32(nJ)>>3) | gt&24)
	if uint32(gu) < uint32(b3) {
		goto iA
	}
	uX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = uX + -1
	goto k
iz:
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(b4+nM<<1))))
	nP = uW
	goto aH
iA:
	nN = gt & 7
	nO = nN + gu + 1
	if !(uint32(nO) < uint32(b3)) {
		uY = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Y = uY + -1
		goto k
	}
	gv = 1
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(b4+gu<<(uint(gv)%32)))))
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+nO<<(uint(gv)%32)))))
	nP = uZ<<(uint(nN<<(uint(gv)%32)+2)%32)&196608 | u0
	goto aH
h2:
	nQ = u2 + Y
	goto h3
hQ:
	if gm != 2 {
		goto o
	}
	goto aD
hT:
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(u8) <= uint32(aB) {
		goto iB
	}
	if nS != 0 {
		goto iC
	}
	nV = 1020
iD:
	nW = nV + int32(uint32(aB)>>14)
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(nW) < uint32(b5) {
		goto iE
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = u9 + -1
	goto j
hR:
	nT = 4095
	goto hS
hU:
	u6 = *(*int32)(unsafe.Add(a, uint32(c)))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(u6+nU<<1))))
	Z = aB&63 + u7
	goto j
aI:
	Z = n4 + aB&15
	goto j
iB:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = vi + -2
	goto j
iE:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	va = int32(*(*uint16)(unsafe.Add(a, uint32(b6+nW<<1))))
	nX = int32(uint32(aB)>>9)&31 + va
	if uint32(nX) < uint32(b5) {
		goto iF
	}
	vb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = vb + -1
	goto j
iC:
	nV = 64
	goto iD
iF:
	gy = int32(uint32(aB) >> 4)
	nY = gy & 31
	nZ = int32(*(*int16)(unsafe.Add(a, uint32(b6+nX<<1))))
	n0 = nZ & 65535
	if nZ < 0 {
		goto iG
	}
	n1 = nY + n0
	if uint32(n1) < uint32(b5) {
		goto iH
	}
	vc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = vc + -1
	goto j
iG:
	gz = n0&32767 + (int32(uint32(nY)>>3) | gy&24)
	if uint32(gz) < uint32(b5) {
		goto iI
	}
	ve = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = ve + -1
	goto j
iH:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(b6+n1<<1))))
	n4 = vd
	goto aI
iI:
	n2 = gy & 7
	n3 = n2 + gz + 1
	if !(uint32(n3) < uint32(b5)) {
		vf = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Z = vf + -1
		goto j
	}
	gA = 1
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(b6+gz<<(uint(gA)%32)))))
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(b6+n3<<(uint(gA)%32)))))
	n4 = vg<<(uint(n2<<(uint(gA)%32)+2)%32)&196608 | vh
	goto aI
hV:
	n5 = vj + Z
	goto hW
hN:
	*(*int64)(unsafe.Add(a, uint32(F))) = 1099511627776
	x = T
	goto a
hJ:
	vp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(vp) <= uint32(aC) {
		goto iJ
	}
	if n7 != 0 {
		goto iK
	}
	oa = 1020
iL:
	ob = oa + int32(uint32(aC)>>14)
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ob) < uint32(b7) {
		goto iM
	}
	vq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vq + -1
	goto i
hH:
	n8 = 4095
	goto hI
hK:
	vn = *(*int32)(unsafe.Add(a, uint32(c)))
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(vn+n9<<1))))
	aa = aC&63 + vo
	goto i
aJ:
	aa = oj + aC&15
	goto i
iJ:
	vz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vz + -2
	goto i
iM:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(b8+ob<<1))))
	oc = int32(uint32(aC)>>9)&31 + vr
	if uint32(oc) < uint32(b7) {
		goto iN
	}
	vs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vs + -1
	goto i
iK:
	oa = 64
	goto iL
iN:
	gC = int32(uint32(aC) >> 4)
	od = gC & 31
	oe = int32(*(*int16)(unsafe.Add(a, uint32(b8+oc<<1))))
	of = oe & 65535
	if oe < 0 {
		goto iO
	}
	og = od + of
	if uint32(og) < uint32(b7) {
		goto iP
	}
	vt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vt + -1
	goto i
iO:
	gD = of&32767 + (int32(uint32(od)>>3) | gC&24)
	if uint32(gD) < uint32(b7) {
		goto iQ
	}
	vv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = vv + -1
	goto i
iP:
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(b8+og<<1))))
	oj = vu
	goto aJ
iQ:
	oh = gC & 7
	oi = oh + gD + 1
	if !(uint32(oi) < uint32(b7)) {
		vw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		aa = vw + -1
		goto i
	}
	gE = 1
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(b8+gD<<(uint(gE)%32)))))
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(b8+oi<<(uint(gE)%32)))))
	oj = vx<<(uint(oh<<(uint(gE)%32)+2)%32)&196608 | vy
	goto aJ
hL:
	ok = vA + aa
	goto hM
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, l, b, n, c, v, o, j, p, k, w, q, d, r, s, t int32
	var f, g, h, u, x, e, y int32
	i = l4 + l2
	if 536870911 <= uint32(i) {
		goto c
	}
	l = 1
	b = i + l
	n = b << 2
	c = m.Env.Calloc(m, n, l)
	a = m.M
	if c == 0 {
		goto d
	}
	Fn2995(m, c, b, l1, l2, l3, l4)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c+b<<2+-4)))
	if v == 0 {
		goto e
	}
	f = b
	g = b
	h = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
f:
	Fn194(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = m.G1
	x = m.G0
	e = x - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + 208000
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u + 530776
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(int32(uint32(b)>>2)) <= uint32(d) {
		f = d
		g = b
		h = c
		goto a
	}
	if uint32(b) < uint32(d) {
		goto g
	}
	if d != 0 {
		goto h
	}
	m.Env.Free(m, c)
	a = m.M
	r = 0
	f = r
	g = r
	h = 4
	goto a
d:
	Fn194(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G1
	Fn217(m, q+202154, 35, q+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 2
	j = i << (uint(o) % 32)
	p = i + o
i:
	if j != -4 {
		goto j
	}
	d = 0
	goto b
k:
	if uint32(k) <= uint32(b) {
		d = k
		goto b
	}
	f = b
	g = b
	h = c
	goto a
j:
	k = p + -1
	w = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if w == 0 {
		j = j + -4
		p = k
		goto i
	}
	goto k
h:
	s = d << 2
	t = m.Env.Realloc(m, c, s)
	a = m.M
	if t == 0 {
		goto f
	}
	f = d
	g = d
	h = t
	goto a
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, d, j, k, T, aY, H, I, u, v, J, b, aZ, e, q, U int32
	var V, W, X, K, l, Y, Z, aa, ab, ac, ad, ae, w, af, ag, a0 int32
	var a1, ah, a2, a3, a4, a5, a6, a7, a8, x, n, y, ai, g, p, a9 int32
	var aj, z, ak, L, ba, al, am, h, an, ao, ap, A, B, aq, bb, i int32
	var bc, C, D, N, c, bd, f, r, ar, as, at, au, O, o, av, aw int32
	var ax, ay, az, aA, aB, E, aC, aD, be, bf, aE, bg, bh, bi, bj, bk int32
	var bl, bm int32
	var bn, s, aF, bo, aG, bp, F, aH, bq, aI, br, aJ, P, aK, aL, bs int64
	var aM, aN, Q, bt, bu, bv, t, aO, bw, aP, bx, G, aQ, by, aR, bz int64
	var aS, R, aT, aU, bA, aV, aW, S, bB, bC, bD int64
	aX = m.G0
	d = aX - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto l
	}
k:
	T = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
c:
	m.G0 = d + 16
	return
l:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 1 {
		goto m
	}
	if j != 1 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	v = k << 2
	J = m.Env.Malloc(m, v)
	a = m.M
	if J == 0 {
		goto o
	}
	if v == 0 {
		goto p
	}
	base.MemoryCopy(m, J, H, v)
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	b = d + 4
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	switch u {
	case 0:
		goto q
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(u) == 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	U = (q + -1) & 1073741823
	V = U + 1
	W = 3
	X = V & W
	s = base.I64_extend_i32_u(u)
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(U) < uint32(W) {
		ae = K
		aK = 0
		goto s
	}
	l = K
	Y = V & 2147483644
	aF = 0
t:
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aG = bo*s + aF
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aG)
	Z = l + 4
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	F = 32
	aH = bp*s + int64(uint64(aG)>>(uint(F)%64))
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(aH)
	aa = l + 8
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	aI = bq*s + int64(uint64(aH)>>(uint(F)%64))
	*(*uint32)(unsafe.Add(a, uint32(aa))) = uint32(aI)
	ab = l + 12
	br = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	aJ = br*s + int64(uint64(aI)>>(uint(F)%64))
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(aJ)
	P = int64(uint64(aJ) >> (uint(F) % 64))
	ac = l + 16
	ad = Y + -4
	if ad != 0 {
		l = ac
		Y = ad
		aF = P
		goto t
	}
	if X == 0 {
		Q = P
		goto u
	}
	ae = ac
	aK = P
s:
	w = ae
	af = X
	aL = aK
v:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aM = bs*s + aL
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(aM)
	aN = int64(uint64(aM) >> 32)
	ag = af + -1
	if ag != 0 {
		w = w + 4
		af = ag
		aL = aN
		goto v
	}
	Q = aN
u:
	if Q == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != a0 {
		ah = K
		goto w
	}
	Fn2893(m, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = a1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 1
	*(*int32)(unsafe.Add(a, uint32(ah+q<<2))) = base.I32_wrap_i64(Q)
a:
	m.G0 = e + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	bv = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto c
m:
	C = *(*int32)(unsafe.Add(a, uint32(H)))
	D = j << 2
	N = m.Env.Malloc(m, D)
	a = m.M
	if N == 0 {
		goto x
	}
	if D == 0 {
		goto y
	}
	base.MemoryCopy(m, N, I, D)
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	c = d + 4
	bd = m.G0
	f = bd - 16
	m.G0 = f
	switch C {
	case 0:
		goto z
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(C) == 1 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto b
	}
	ar = (r + -1) & 1073741823
	as = ar + 1
	at = 3
	au = as & at
	t = base.I64_extend_i32_u(C)
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ar) < uint32(at) {
		aB = O
		aT = 0
		goto B
	}
	o = O
	av = as & 2147483644
	aO = 0
C:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	aP = bw*t + aO
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(aP)
	aw = o + 4
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	G = 32
	aQ = bx*t + int64(uint64(aP)>>(uint(G)%64))
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(aQ)
	ax = o + 8
	by = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	aR = by*t + int64(uint64(aQ)>>(uint(G)%64))
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(aR)
	ay = o + 12
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	aS = bz*t + int64(uint64(aR)>>(uint(G)%64))
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(aS)
	R = int64(uint64(aS) >> (uint(G) % 64))
	az = o + 16
	aA = av + -4
	if aA != 0 {
		o = az
		av = aA
		aO = R
		goto C
	}
	if au == 0 {
		S = R
		goto D
	}
	aB = az
	aT = R
B:
	E = aB
	aC = au
	aU = aT
E:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aV = bA*t + aU
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(aV)
	aW = int64(uint64(aV) >> 32)
	aD = aC + -1
	if aD != 0 {
		E = E + 4
		aC = aD
		aU = aW
		goto E
	}
	S = aW
D:
	if S == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != be {
		aE = O
		goto F
	}
	Fn2893(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = bf
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	*(*int32)(unsafe.Add(a, uint32(aE+r<<2))) = base.I32_wrap_i64(S)
b:
	m.G0 = f + 16
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	bD = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto c
d:
	if uint32(int32(uint32(p)>>2)) <= uint32(h) {
		A = g
		B = p
		goto e
	}
	if uint32(p) < uint32(h) {
		goto G
	}
	if p != 0 {
		goto H
	}
	A = g
	B = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto c
I:
	Fn194(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G1
	Fn217(m, am+202154, 35, am+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = k + j
	if 1073741822 < uint32(x) {
		goto f
	}
	n = x + 1
	y = n << 2
	if 2147483645 <= uint32(y) {
		goto f
	}
	if y != 0 {
		goto J
	}
	g = 4
	p = 0
K:
	Fn2995(m, g, n, I, j, H, k)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g+n<<2+-4)))
	if a9 != 0 {
		h = n
		goto d
	}
	aj = 2
	z = x << (uint(aj) % 32)
	ak = x + aj
L:
	if z != -4 {
		goto M
	}
	h = 0
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2 == -1 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 != 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	bu = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	goto a
g:
	Fn2996(m, e, b, 0, base.I32_ctz(u))
	a = m.M
	goto h
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a6 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 17179869184
	goto h
J:
	ai = m.Env.Calloc(m, y, int32(1))
	a = m.M
	if ai == 0 {
		goto I
	}
	g = ai
	p = n
	goto K
O:
	if uint32(L) < uint32(n) {
		goto P
	}
	al = n
Q:
	h = al
	goto d
M:
	L = ak + -1
	ba = *(*int32)(unsafe.Add(a, uint32(g+z)))
	if ba == 0 {
		z = z + -4
		ak = L
		goto L
	}
	goto O
P:
	al = L
	goto Q
R:
	Fn194(m, 4, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = m.G1
	bb = m.G0
	i = bb - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq + 208000
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq + 530776
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if h == 0 {
		m.Env.Free(m, g)
		a = m.M
		A = 4
		B = 0
		goto e
	}
	an = 2
	ao = h << (uint(an) % 32)
	ap = Fn2822(m, g, p<<(uint(an)%32), 4, ao)
	a = m.M
	if ap == 0 {
		goto R
	}
	A = ap
	B = h
	goto e
x:
	Fn194(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
A:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg == -1 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bi
	bB = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bB
j:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	bC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	goto b
i:
	Fn2996(m, f, c, 0, base.I32_ctz(C))
	a = m.M
	goto j
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if bk != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 17179869184
	goto j
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var mi, b, cu, x, aK, aL, aM, aN, mj, eX, cv, cw, cx, eY, mk, ai int32
	var eZ, ml, bh, mm, d, mn, mo, mp, mq, mr, ms, mt, cy, y, bi, cz int32
	var mu, e0, cA, cB, cC, e1, mv, aj, e2, mw, bj, mx, e, my, mz, mA int32
	var mB, mC, mD, mE, z, c, cD, bk, C, p, o, D, mF, q, G, e3 int32
	var cE, U, mG, bl, mH, f, mI, mJ, mK, mL, mM, mN, mO, cF, e4, cG int32
	var cH, H, bm, e5, cI, e6, e7, bn, aO, e8, e9, fa, fb, cJ, fc, fd int32
	var fe, ff, fg, fh, fi, cK, fj, mP, fk, fl, fm, fn, mQ, bo, mR, g int32
	var mS, mT, mU, mV, mW, mX, mY, fo, mZ, V, m0, fp, m1, W, m2, m3 int32
	var aP, bp, fq, I, fr, m4, bq, m5, h, m6, m7, m8, m9, na, nb, nc int32
	var fs, ft, cL, X, fu, fv, fw, fx, fy, cM, cN, nd, cO, ne, fz, aQ int32
	var nf, cP, ng, r, nh, ni, nj, nk, nl, nm, br, nn, i, no, np, nq int32
	var nr, ns, nt, nu, nv, nw, cQ, nx, cR, cS, ny, cT, nz, fA, nA, nB int32
	var cU, nC, cV, nD, cW, nE, fB, bs, cX, cY, cZ, fC, nF, bt, nG, t int32
	var nH, J, aR, fD, fE, fF, fG, c0, ak, fH, fI, fJ, fK, fL, fM, fN int32
	var bu, fO, fP, nI, nJ, fQ, nK, nL, nM, nN, nO, nP, nQ, bv, nR, u int32
	var nS, K, aS, fR, fS, fT, fU, c1, al, fV, fW, fX, fY, fZ, f0, f1 int32
	var bw, f2, f3, nT, nU, f4, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var f5, f6, n5, n6, c2, n7, c3, c4, n8, c5, n9, f7, oa, ob, c6, oc int32
	var f8, f9, ga, gb, od, oe, c7, c8, c9, gc, gd, ge, gf, gg, da, db int32
	var dc, dd, gh, gi, gj, gk, of, og, de, df, dg, gl, gm, gn, gp, gq int32
	var dh, di, dj, dk, dl, oh, dm, oi, gr, bx, dn, do, dp, gs, oj, by int32
	var ok, v, ol, L, aT, gt, gu, gv, gw, dq, am, gx, gy, gz, gA, gB int32
	var gC, gD, bz, gE, gF, om, on, gG, oo, op, oq, or, os, ot, ou, bA int32
	var ov, w, ow, N, aU, gH, gI, gJ, gK, dr, an, gL, gM, gN, gO, gP int32
	var gQ, gR, bB, gS, gT, ox, oy, gU, oz, oA, oB, oC, oD, oE, oF, oG int32
	var oH, oI, gV, gW, oJ, oK, ds, oL, gX, gY, dt, du, dv, gZ, g0, g1 int32
	var dw, dx, dy, dz, g2, g3, az, ao, aA, bC, bD, oM, bE, bF, dA, O int32
	var bG, aB, g4, aV, dB, dC, g5, oN, oO, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, oP, oQ, dD, dE, dF, dG, dH, oR, hh, oS, oT, dI int32
	var oU, hi, oV, oW, oX, hj, oY, dJ, oZ, hk, o0, o1, dK, o2, hl, hm int32
	var aW, aC, Y, aX, o3, o4, ap, o5, o6, bH, o7, bI, bJ, o8, o9, hn int32
	var ho, dL, aY, hp, aZ, dM, dN, hq, dO, hr, hs, dP, dQ, ht, hu, hv int32
	var hw, hx, pa, pb, bK, a0, bL, aD, aE, aF, aG, hy, pc, pd, pe, pf int32
	var pg, ph, hz, pi, pj, hA, hB, hC, dR, hD, hE, bM, bN, hF, a1, pk int32
	var aq, aH, dS, E, a2, hG, dT, hH, hI, hJ, hK, bO, a3, dU, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, dV, hV, dW, dX, hW, hX, hY, hZ int32
	var h0, h1, h2, bP, h3, h4, h5, h6, h7, dY, dZ, pl, h8, pm, Z, pn int32
	var po, bQ, pp, j, pq, pr, ps, pt, pu, pv, pw, ar, as, h9, ia, ib int32
	var ic, id, bR, a4, ie, ig, ih, px, d0, ii, ij, ik, il, py, d1, im int32
	var in, io, ip, iq, d2, ir, is, it, iu, iv, pz, d3, iw, ix, iy, bS int32
	var d4, iz, pA, bT, pB, k, pC, pD, pE, pF, pG, pH, pI, iA, pJ, aa int32
	var pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, s, d5, d6, a5, iB int32
	var A, bU, P, iC, iD, iE, iF, pV, iG, iH, bV, iI, d7, pW, iJ, pX int32
	var ab, pY, Q, iK, iL, iM, pZ, ac, p0, d8, bW, R, p1, bX, p2, l int32
	var p3, p4, p5, p6, p7, p8, p9, S, F, iN, iO, bY, a6, iP, iQ, iR int32
	var qa, d9, iS, iT, iU, iV, qb, ea, iW, iX, iY, iZ, i0, eb, i1, i2 int32
	var i3, i4, i5, qc, ec, i6, ed, i7, bZ, ee, i8, at, au, i9, ef, ja int32
	var jb, jc, b0, a7, jd, je, jf, qd, eg, jg, jh, ji, jj, qe, eh, jk int32
	var jl, jm, jn, jo, ei, jp, jq, jr, js, jt, qf, ej, ju, jv, jw, b1 int32
	var ek, jx, jy, qg, b2, qh, av, el, jz, jA, qi, jB, em, jC, en, qj int32
	var qk, ql, qm, qn, aI, T, jD, jE, jF, jG, aw, qo, jH, b3, eo, qp int32
	var ep, jI, qq, ad, qr, jJ, qs, ae, qt, qu, b4, qv, n, qw, qx, qy int32
	var qz, qA, qB, qC, B, b5, jK, jL, jM, jN, qD, af, qE, eq, b6, jO int32
	var jP, b7, a8, jQ, jR, jS, qF, er, jT, jU, jV, jW, qG, es, jX, jY int32
	var jZ, j0, j1, et, j2, j3, j4, j5, j6, qH, eu, j7, j8, j9, b8, ev int32
	var ka, ax, kb, kc, kd, b9, a9, ke, kf, kg, qI, ew, kh, ki, kj, kk int32
	var qJ, ex, kl, km, kn, ko, kp, ey, kq, kr, ks, kt, ku, qK, ez, kv int32
	var eA, kw, ca, eB, kx, ky, kz, eC, qL, eD, eE, qM, kA, qN, kB, qO int32
	var ag, qP, kC, qQ, ah, qR, aJ, ba, bb, qS, qT, cb, kD, kE, kF, kG int32
	var kH, kI, kJ, kK, qU, qV, eF, cc, ay, eG, kL, kM, eH, kN, cd, bc int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, eI, kX, eJ, eK, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, ce, k6, k7, eL, eM, qW, k8, qX, qY int32
	var cf, k9, la, cg, lb, lc, ch, ld, le, eN, lf, lg, qZ, q0, lh, li int64
	var q1, q2, lj, eO, lk, q3, q4, ll, lm, ci, ln, lo, cj, lp, lq, ck int64
	var lr, cl, ls, lt, q5, q6, q7, q8, bd, lu, q9, lv, ra, cm, lw, rb int64
	var lx, rc, ly, eP, lz, lA, rd, lB, lC, eQ, re, rf, rg, rh, be, lD int64
	var ri, lE, rj, cn, lF, rk, lG, rl, lH, eR, lI, lJ, rm, lK, lL, eS int64
	var rn, ro, rp, rq, rr, rs, rt, ru, rv, bf, lM, rw, lN, rx, co, lO int64
	var ry, lP, rz, lQ, eT, lR, lS, rA, lT, lU, eU, rB, rC, rD, rE, bg int64
	var lV, rF, lW, rG, cp, lX, rH, lY, rI, lZ, eV, l6, l7, rJ, l8, l9 int64
	var eW, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY int64
	var rZ, r0, r1, r2, cq, ma, mb, cr, mc, md, cs, me, mf, ct, mg, mh int64
	mi = m.G0
	b = mi - 416
	m.G0 = b
	cu = l0
	x = l1
	aK = l2
	aL = l3
	aM = l4
	aN = l5
aC:
	if aL != 0 {
		goto aD
	}
	eX = 0
aE:
	cy = cu
	y = x
	bi = eX
	cz = aK
aF:
	if aN != 0 {
		goto aG
	}
	e0 = 0
aH:
	z = cy
	c = y
	cD = aM
	bk = e0
aI:
	if uint32(bk) <= uint32(bi) {
		goto aJ
	}
	C = cz
	p = bi
	o = bk
	D = cD
aK:
	if uint32(p) < 33 {
		goto aL
	}
	if uint32(p<<1) <= uint32(o) {
		goto aM
	}
	if uint32(p) < 257 {
		goto aN
	}
	mF = base.I32_div_u_s(o, int32(3))
	q = mF + 1
	if uint32(p) < uint32(q) {
		goto aO
	}
	G = q
aP:
	Fn2997(m, b+256, C, G)
	a = m.M
	e3 = p - G
	if uint32(e3) < uint32(q) {
		goto aQ
	}
	cE = q
aR:
	U = cE + G
	if uint32(U) <= uint32(p) {
		goto aS
	}
	mG = m.G1
	bl = mG + 524972
	mH = m.G0
	f = mH - 32
	m.G0 = f
	if uint32(p) < uint32(G) {
		goto aT
	}
	if uint32(p) < uint32(U) {
		goto aU
	}
	mI = m.G2
	ch = base.I64_extend_i32_u(mI+32) << 32
	if uint32(G) <= uint32(U) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ch | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ch | base.I64_extend_i32_u(f+8)
	mJ = m.G1
	Fn217(m, mJ+1206, f+16, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 416
	return
aN:
	s = int32(uint32(p) >> 1)
	if uint32(o) < uint32(s) {
		goto aW
	}
	d5 = p - s
	d6 = o - s
	a5 = d5 + d6
	iB = 1
	A = a5 + iB
	bU = A << 2
	P = m.Env.Calloc(m, bU, iB)
	a = m.M
	if P == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	iC = 2
	iD = s << (uint(iC) % 32)
	iE = C + iD
	iF = D + iD
	Fn2995(m, P, A, iE, d5, iF, d6)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(P+A<<(uint(iC)%32)+-4)))
	if pV != 0 {
		goto z
	}
	iG = p + o
	iH = 2
	bV = iG<<(uint(iH)%32) - s<<3
	iI = iG - s<<1 + iH
aY:
	if bV != -4 {
		goto aZ
	}
	Q = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	if uint32(int32(uint32(A)>>2)) <= uint32(Q) {
		bW = P
		R = Q
		goto A
	}
	if uint32(A) < uint32(Q) {
		goto a1
	}
	if Q != 0 {
		goto a2
	}
	m.Env.Free(m, P)
	a = m.M
	d8 = 4
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	bW = d8
	R = Q
A:
	if uint32(s) <= uint32(c) {
		goto a4
	}
	p1 = m.G1
	bX = p1 + 525020
	p2 = m.G0
	l = p2 - 32
	m.G0 = l
	if uint32(c) < uint32(s) {
		goto a5
	}
	if uint32(c) < uint32(c) {
		goto a6
	}
	p3 = m.G2
	cs = base.I64_extend_i32_u(p3+32) << 32
	if uint32(s) <= uint32(c) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cs | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cs | base.I64_extend_i32_u(l+8)
	p4 = m.G1
	Fn217(m, p4+1206, l+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fs = 2
	Fn2997(m, b+176, C+G<<(uint(fs)%32), cE)
	a = m.M
	Fn2997(m, b+240, C+U<<(uint(fs)%32), p-U)
	a = m.M
	if o == 0 {
		goto a8
	}
	Fn2997(m, b+304, D, q)
	a = m.M
	ft = o - q
	if uint32(ft) < uint32(q) {
		goto a9
	}
	cL = q
ba:
	X = cL + q
	if uint32(o) < uint32(X) {
		goto bb
	}
	fu = b + 208
	fv = 2
	Fn2997(m, fu, D+q<<(uint(fv)%32), cL)
	a = m.M
	fw = b + 288
	Fn2997(m, fw, D+X<<(uint(fv)%32), o-X)
	a = m.M
	fx = b + 160
	Fn2998(m, fx, b+256, b+240)
	a = m.M
	fy = b + 192
	Fn2998(m, fy, b+304, fw)
	a = m.M
	Fn2999(m, b+224, fx, b+176)
	a = m.M
	Fn2999(m, b+272, fy, fu)
	a = m.M
	cM = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if cN == cM {
		goto B
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	switch nd {
	default:
	case 1:
		goto B
	case 2:
		goto bc
	}
	if cN != 0 {
		goto C
	}
	cO = 2
D:
	Fn2994(m, b+120, b+256, b+304)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ne != 0 {
		goto bd
	}
	fz = 1
be:
	cQ = fz
E:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nx
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q5
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(cQ)
	cR = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if cS == cR {
		goto F
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(b)+300)))
	switch ny {
	default:
	case 1:
		goto F
	case 2:
		goto bf
	}
	if cS != 0 {
		goto G
	}
	cT = 2
H:
	Fn2994(m, b+120, b+240, b+288)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if nz != 0 {
		goto bg
	}
	fA = 1
bh:
	cU = fA
I:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nC
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q6
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(cU)
	Fn3000(m, b+352, b+160, b+176)
	a = m.M
	Fn3000(m, b+368, b+192, b+208)
	a = m.M
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+364)))
	if cV == 1 {
		goto J
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+380)))
	switch nD {
	default:
	case 1:
		goto J
	case 2:
		goto bi
	}
	if cV != 0 {
		goto K
	}
	cW = 2
L:
	Fn3001(m, b+144, b+352, b+368)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if nE != 0 {
		goto bj
	}
	fB = 1
bk:
	c2 = fB
M:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = n7
	rq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rq
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(c2)
	c3 = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if c4 == c3 {
		goto N
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	switch n8 {
	default:
	case 1:
		goto N
	case 2:
		goto bl
	}
	if c4 != 0 {
		goto O
	}
	c5 = 2
P:
	Fn2994(m, b+120, b+224, b+272)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if n9 != 0 {
		goto bm
	}
	f7 = 1
bn:
	c6 = f7
Q:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = oc
	rr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rr
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(c6)
	Fn3000(m, b+120, b+224, b+240)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f9
	if f9 == -1 {
		goto bo
	}
	if gb != 0 {
		goto R
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = od
	rs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rs
bp:
	c7 = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f8&255 == c7 {
		goto bq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gc != 0 {
		goto br
	}
	gd = 1
bs:
	da = c9
	db = c8
	dc = gd
	dd = gc
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(dc)
	Fn3002(m, b+384, b+144, b+256)
	a = m.M
	Fn3000(m, b+120, b+272, b+288)
	a = m.M
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gi
	if gi == -1 {
		goto bt
	}
	if gk != 0 {
		goto T
	}
	of = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = of
	rt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rt
bu:
	de = 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gh&255 == de {
		goto bv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gl != 0 {
		goto bw
	}
	gm = 1
bx:
	dh = dg
	di = df
	dj = gm
	dk = gl
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(dj)
	Fn3002(m, b+400, b+144, b+304)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if dl == 1 {
		goto V
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	switch oh {
	default:
	case 1:
		goto V
	case 2:
		goto by
	}
	if dl != 0 {
		goto W
	}
	dm = 2
X:
	Fn3001(m, b+144, b+384, b+400)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if oi != 0 {
		goto bz
	}
	gr = 1
bA:
	ds = gr
Y:
	oL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oL
	rN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rN
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ds)
	gX = b + 144
	Fn3003(m, gX, b+40, b+320)
	a = m.M
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	Fn3004(m, b+120, gX, 3)
	a = m.M
	dt = 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gY == dt {
		goto bB
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gZ != 0 {
		goto bC
	}
	g0 = 1
bD:
	dw = dv
	dx = g0
	dy = du
	dz = gZ
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dw
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dx)
	g2 = b + 120
	g3 = b + 336
	Fn3003(m, g2, b+320, g3)
	a = m.M
	Fn3005(m, b+72, g2)
	a = m.M
	Fn3003(m, b+88, g3, b+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if bC != 1 {
		goto bE
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bD != 0 {
		goto bF
	}
	dA = 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aA)
bG:
	if az == 0 {
		goto c
	}
	m.Env.Free(m, ao)
	a = m.M
c:
	Fn3005(m, b+144, b+120)
	a = m.M
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 24
	oY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if oY != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 17179869184
bI:
	dJ = 1
	if hj&255 == dJ {
		goto bJ
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oZ != 0 {
		goto bK
	}
	hk = 1
bL:
	dK = hk
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(dK)
	rS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rS
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o2
	hl = b + 120
	Fn3000(m, b+104, b+144, hl)
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rU
	hm = m.G1
	Fn2999(m, hl, b+72, b+24)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rV = *(*int64)(unsafe.Add(a, uint32(hm)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rV
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+101)))
	rW = *(*int64)(unsafe.Add(a, uint32(hm)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rW
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(o4)
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(o3)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if ap != 1 {
		goto bM
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+142)))
	*(*uint8)(unsafe.Add(a, uint32(b)+146)) = uint8(o5)
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(o6)
	aD = Y
	aE = aX
	aF = aW
	aG = aC
d:
	hy = b + 101
	pc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if pc == 0 {
		goto bN
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, pd)
	a = m.M
bN:
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	*(*uint16)(unsafe.Add(a, uint32(hy))) = uint16(pe)
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+146)))
	*(*uint8)(unsafe.Add(a, uint32(hy)+2)) = uint8(pf)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	pg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if pg == 0 {
		goto bO
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, ph)
	a = m.M
bO:
	rX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rY
	hz = m.G1
	rZ = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r0
	Fn3003(m, b+120, b+144, b+56)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if pi == 0 {
		goto bP
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, pj)
	a = m.M
bP:
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r2
	hA = 2
	hB = c << (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 8
	hC = b + 140
	dR = 16
bQ:
	hD = 2
	hE = int32(uint32(dR) >> (uint(hD) % 32))
	bM = q << (uint(hA) % 32) * hE
	bN = hC + -4
	hF = int32(uint32(bN-(b+120)) >> (uint(hD) % 32))
	a1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+12)))
	switch pk {
	default:
	case 1:
		goto b
	case 2:
		goto bR
	}
	aq = hF * q
	if uint32(c) < uint32(aq) {
		goto bS
	}
	aH = c - q*hE
	dS = c - aq
	E = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if uint32(dS) < uint32(E) {
		goto bT
	}
	a2 = E
bU:
	hG = a2 << 2
	dT = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto o
	}
	hH = z + aq<<2
	hI = 0
	if a2 == 1 {
		dX = hI
		hW = hI
		goto bV
	}
	if uint32(E) < uint32(aH) {
		goto bW
	}
	hJ = aH
bX:
	hK = 0
	bO = dT
	a3 = z + bM
	dU = hK
	hL = hK
bY:
	hM = *(*int32)(unsafe.Add(a, uint32(a3)))
	hN = *(*int32)(unsafe.Add(a, uint32(bO)))
	hO = hM - hN
	*(*int32)(unsafe.Add(a, uint32(a3))) = hO - dU
	hP = 4
	hQ = a3 + hP
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(bO+hP)))
	hT = hR - hS
	hU = base.B2i32(uint32(hM) < uint32(hN)) | base.B2i32(uint32(hO) < uint32(dU))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hT - hU
	dV = base.B2i32(uint32(hR) < uint32(hS)) | base.B2i32(uint32(hT) < uint32(hU))
	hV = 8
	dW = hL + 2
	if hJ&-2 != dW {
		bO = bO + hV
		a3 = a3 + hV
		dU = dV
		hL = dW
		goto bY
	}
	if a2&1 == 0 {
		goto bZ
	}
	dX = dV
	hW = dW
bV:
	hX = hW << 2
	hY = hH + hX
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dT+hX)))
	h1 = hZ - h0
	*(*int32)(unsafe.Add(a, uint32(hY))) = h1 - dX
	if uint32(hZ) < uint32(h0) {
		goto p
	}
	if uint32(h1) < uint32(dX) {
		goto p
	}
o:
	if uint32(E) < uint32(aH) {
		goto b0
	}
	h7 = aH
b1:
	dY = dT + hG
	dZ = E<<2 - h7<<2
b2:
	if dZ == 0 {
		goto b
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if pl == 0 {
		dY = dY + 4
		dZ = dZ + -4
		goto b2
	}
ac:
	h8 = m.G1
	pm = m.G0
	Z = pm - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = h8 + 203602
	pn = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+28)) = uint16(pn)
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = h8 + 524844
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = Z + 12
	Fn2772(m, Z+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m4 = m.G1
	bq = m4 + 525036
	m5 = m.G0
	h = m5 - 32
	m.G0 = h
	if uint32(c) < uint32(I) {
		goto b4
	}
	if uint32(c) < uint32(c) {
		goto b5
	}
	m6 = m.G2
	cj = base.I64_extend_i32_u(m6+32) << 32
	if uint32(I) <= uint32(c) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cj | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cj | base.I64_extend_i32_u(h+8)
	m7 = m.G1
	Fn217(m, m7+1206, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	cv = aK + 4
	cw = aL<<2 + -4
	cx = -1
b8:
	if cw == 0 {
		goto a
	}
	eY = cx + 1
	mk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if mk == 0 {
		cv = cv + 4
		cw = cw + -4
		cx = eY
		goto b8
	}
	ai = cx + 2
	if uint32(x) <= uint32(eY) {
		goto b9
	}
	eZ = ai << 2
	cy = cu + eZ
	y = x - ai
	bi = aL - ai
	cz = aK + eZ
	goto aF
aD:
	mj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if mj == 0 {
		goto b7
	}
	eX = aL
	goto aE
b9:
	ml = m.G1
	bh = ml + 524876
	mm = m.G0
	d = mm - 32
	m.G0 = d
	if uint32(x) < uint32(ai) {
		goto ca
	}
	if uint32(x) < uint32(x) {
		goto cb
	}
	mn = m.G2
	cf = base.I64_extend_i32_u(mn+32) << 32
	if uint32(ai) <= uint32(x) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cf | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf | base.I64_extend_i32_u(d+8)
	mo = m.G1
	Fn217(m, mo+1206, d+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cf | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf | base.I64_extend_i32_u(d+8)
	mt = m.G1
	Fn217(m, mt+1881, d+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	mr = m.G2
	la = base.I64_extend_i32_u(mr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = la | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = la | base.I64_extend_i32_u(d+8)
	ms = m.G1
	Fn217(m, ms+1881, d+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	mp = m.G2
	k9 = base.I64_extend_i32_u(mp+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k9 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k9 | base.I64_extend_i32_u(d+8)
	mq = m.G1
	Fn217(m, mq+1824, d+16, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	cA = aM + 4
	cB = aN<<2 + -4
	cC = -1
ce:
	if cB == 0 {
		goto a
	}
	e1 = cC + 1
	mv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if mv == 0 {
		cA = cA + 4
		cB = cB + -4
		cC = e1
		goto ce
	}
	aj = cC + 2
	if uint32(y) <= uint32(e1) {
		goto cf
	}
	e2 = aj << 2
	z = cy + e2
	c = y - aj
	cD = aM + e2
	bk = aN - aj
	goto aI
aG:
	mu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mu == 0 {
		goto cd
	}
	e0 = aN
	goto aH
cf:
	mw = m.G1
	bj = mw + 524892
	mx = m.G0
	e = mx - 32
	m.G0 = e
	if uint32(y) < uint32(aj) {
		goto cg
	}
	if uint32(y) < uint32(y) {
		goto ch
	}
	my = m.G2
	cg = base.I64_extend_i32_u(my+32) << 32
	if uint32(aj) <= uint32(y) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cg | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg | base.I64_extend_i32_u(e+8)
	mz = m.G1
	Fn217(m, mz+1206, e+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cg | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg | base.I64_extend_i32_u(e+8)
	mE = m.G1
	Fn217(m, mE+1881, e+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	mC = m.G2
	lc = base.I64_extend_i32_u(mC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lc | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lc | base.I64_extend_i32_u(e+8)
	mD = m.G1
	Fn217(m, mD+1881, e+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	mA = m.G2
	lb = base.I64_extend_i32_u(mA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lb | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lb | base.I64_extend_i32_u(e+8)
	mB = m.G1
	Fn217(m, mB+1824, e+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	C = cD
	p = bk
	o = bi
	D = cz
	goto aK
aM:
	I = int32(uint32(o) >> 1)
	Fn2995(m, z, c, C, p, D, I)
	a = m.M
	if uint32(c) < uint32(I) {
		goto cj
	}
	fr = I << 2
	cu = z + fr
	x = c - I
	aK = C
	aL = p
	aM = D + fr
	aN = o - I
	goto aC
aL:
	if p == 0 {
		goto a
	}
	cF = 2
	e4 = o << (uint(cF) % 32)
	cG = C
	cH = c << (uint(cF) % 32)
	H = 0
	bm = z
ck:
	if uint32(c) < uint32(H) {
		goto cl
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if e5 == 0 {
		goto q
	}
	cI = c - H
	if uint32(cI) < uint32(o) {
		goto cm
	}
	e6 = z + H<<2
	if o != 0 {
		goto cn
	}
	ff = 0
co:
	if cI == o {
		goto cp
	}
	fg = e6 + e4
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = fh + ff
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi
	if uint32(fh) <= uint32(fi) {
		goto q
	}
	if cI-o == 1 {
		goto ad
	}
	cK = e4 + 4
cq:
	fj = bm + cK
	mP = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = mP + 1
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk
	if fk != 0 {
		goto q
	}
	fl = cK + 4
	if cH == fl {
		goto ad
	}
	cK = fl
	goto cq
aO:
	G = p
	goto aP
aQ:
	cE = e3
	goto aR
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ch | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ch | base.I64_extend_i32_u(f+8)
	mO = m.G1
	Fn217(m, mO+1881, f+16, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	mM = m.G2
	le = base.I64_extend_i32_u(mM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = le | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = le | base.I64_extend_i32_u(f+8)
	mN = m.G1
	Fn217(m, mN+1881, f+16, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	mK = m.G2
	ld = base.I64_extend_i32_u(mK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ld | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ld | base.I64_extend_i32_u(f+8)
	mL = m.G1
	Fn217(m, mL+1824, f+16, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	m3 = m.G0
	aP = m3 - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b + 120
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bp + 212140
	fq = bp + 524812
	Fn784(m, 0, aP+8, fq, aP+12, fq, bp+203654, 75, bp+525116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	fp = m.G1
	m1 = m.G0
	W = m1 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fp + 211082
	m2 = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+28)) = uint16(m2)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = fp + 525164
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = W + 12
	Fn2772(m, W+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	fo = m.G1
	mZ = m.G0
	V = mZ - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = fo + 211082
	m0 = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = fo + 525100
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn2772(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	mQ = m.G1
	bo = mQ + 525052
	mR = m.G0
	g = mR - 32
	m.G0 = g
	if uint32(c) < uint32(H) {
		goto cr
	}
	if uint32(c) < uint32(c) {
		goto cs
	}
	mS = m.G2
	ci = base.I64_extend_i32_u(mS+32) << 32
	if uint32(H) <= uint32(c) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci | base.I64_extend_i32_u(g+8)
	mT = m.G1
	Fn217(m, mT+1206, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fm = 4
	fn = cG + fm
	if fn == C+p<<(uint(cF)%32) {
		goto a
	}
	cG = fn
	cH = cH + -4
	H = H + 1
	bm = bm + fm
	goto ck
cn:
	eN = base.I64_extend_i32_u(e5)
	e7 = 0
	lf = 0
	if o == 1 {
		fc = e7
		lk = lf
		goto cu
	}
	bn = D
	aO = bm
	e8 = e7
	lg = lf
cv:
	qZ = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	q0 = int64(*(*uint32)(unsafe.Add(a, uint32(bn))))
	lh = lg + qZ + q0*eN
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(lh)
	e9 = 4
	fa = aO + e9
	li = 32
	q1 = int64(*(*uint32)(unsafe.Add(a, uint32(fa))))
	q2 = int64(*(*uint32)(unsafe.Add(a, uint32(bn+e9))))
	lj = int64(uint64(lh)>>(uint(li)%64)) + q1 + q2*eN
	*(*uint32)(unsafe.Add(a, uint32(fa))) = uint32(lj)
	eO = int64(uint64(lj) >> (uint(li) % 64))
	fb = 8
	cJ = e8 + 2
	if o&-2 != cJ {
		bn = bn + fb
		aO = aO + fb
		e8 = cJ
		lg = eO
		goto cv
	}
	if o&1 == 0 {
		lm = eO
		goto cw
	}
	fc = cJ
	lk = eO
cu:
	fd = fc << 2
	fe = e6 + fd
	q3 = int64(*(*uint32)(unsafe.Add(a, uint32(fe))))
	q4 = int64(*(*uint32)(unsafe.Add(a, uint32(D+fd))))
	ll = lk + q3 + q4*eN
	*(*uint32)(unsafe.Add(a, uint32(fe))) = uint32(ll)
	lm = int64(uint64(ll) >> 32)
cw:
	ff = base.I32_wrap_i64(lm)
	goto co
ct:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci | base.I64_extend_i32_u(g+8)
	mY = m.G1
	Fn217(m, mY+1881, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	mW = m.G2
	lo = base.I64_extend_i32_u(mW+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = lo | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = lo | base.I64_extend_i32_u(g+8)
	mX = m.G1
	Fn217(m, mX+1881, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	mU = m.G2
	ln = base.I64_extend_i32_u(mU+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ln | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ln | base.I64_extend_i32_u(g+8)
	mV = m.G1
	Fn217(m, mV+1824, g+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	goto b3
b6:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cj | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cj | base.I64_extend_i32_u(h+8)
	nc = m.G1
	Fn217(m, nc+1881, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	na = m.G2
	lq = base.I64_extend_i32_u(na+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = lq | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lq | base.I64_extend_i32_u(h+8)
	nb = m.G1
	Fn217(m, nb+1881, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	m8 = m.G2
	lp = base.I64_extend_i32_u(m8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = lp | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lp | base.I64_extend_i32_u(h+8)
	m9 = m.G1
	Fn217(m, m9+1824, h+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2994(m, b+120, b+256, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(nv) < 4 {
		cQ = cM
		goto E
	}
	nw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, nw)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	cQ = cM
	goto E
bb:
	nm = m.G1
	br = nm + 524940
	nn = m.G0
	i = nn - 32
	m.G0 = i
	if uint32(o) < uint32(q) {
		goto cx
	}
	if uint32(o) < uint32(X) {
		goto cy
	}
	no = m.G2
	cl = base.I64_extend_i32_u(no+32) << 32
	if uint32(q) <= uint32(X) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cl | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cl | base.I64_extend_i32_u(i+8)
	np = m.G1
	Fn217(m, np+1206, i+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aQ = 0
	nf = m.G1
	cP = nf + 524956
	ng = m.G0
	r = ng - 32
	m.G0 = r
	if uint32(aQ) < uint32(q) {
		goto cA
	}
	nh = m.G2
	ck = base.I64_extend_i32_u(nh+32) << 32
	if uint32(aQ) <= uint32(q) {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ck | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ck | base.I64_extend_i32_u(r+8)
	ni = m.G1
	Fn217(m, ni+1206, r+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cL = ft
	goto ba
C:
	cO = 0
	goto D
bc:
	if cN == 0 {
		goto C
	}
	cO = 2
	goto D
bd:
	fz = cO
	goto be
cB:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ck | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ck | base.I64_extend_i32_u(r+8)
	nl = m.G1
	Fn217(m, nl+1881, r+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aQ
	nj = m.G2
	lr = base.I64_extend_i32_u(nj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = lr | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = lr | base.I64_extend_i32_u(r+8)
	nk = m.G1
	Fn217(m, nk+1881, r+16, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cl | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cl | base.I64_extend_i32_u(i+8)
	nu = m.G1
	Fn217(m, nu+1881, i+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	ns = m.G2
	lt = base.I64_extend_i32_u(ns+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lt | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lt | base.I64_extend_i32_u(i+8)
	nt = m.G1
	Fn217(m, nt+1881, i+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	nq = m.G2
	ls = base.I64_extend_i32_u(nq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ls | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ls | base.I64_extend_i32_u(i+8)
	nr = m.G1
	Fn217(m, nr+1824, i+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2994(m, b+120, b+240, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(nA) < 4 {
		cU = cR
		goto I
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, nB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	cU = cR
	goto I
G:
	cT = 0
	goto H
bf:
	if cS == 0 {
		goto G
	}
	cT = 2
	goto H
bg:
	fA = cT
	goto bh
J:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+372))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cY == 0 {
		goto cC
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cZ != 0 {
		goto cD
	}
cC:
	fC = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nF
	q7 = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q7
cE:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if n3 == 0 {
		goto ae
	}
	m.Env.Free(m, bs)
	a = m.M
ae:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if n4 == 0 {
		goto af
	}
	f5 = cX
cF:
	m.Env.Free(m, f5)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f6 = 1
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(n5) < 4 {
		c2 = f6
		goto M
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, n6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	c2 = f6
	goto M
K:
	cW = 0
	goto L
bi:
	if cV == 0 {
		goto K
	}
	cW = 2
	goto L
bj:
	fB = cW
	goto bk
cD:
	if cZ == 1 {
		goto cG
	}
	if cY != 1 {
		goto cH
	}
	bt = *(*int32)(unsafe.Add(a, uint32(cX)))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nG
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q8
	t = b + 120
	nH = m.G0
	J = nH - 16
	m.G0 = J
	switch bt {
	case 0:
		goto cI
	case 1:
		goto e
	default:
	}
	if base.I32_popcnt(bt) == 1 {
		goto cJ
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aR == 0 {
		goto e
	}
	fD = (aR + -1) & 1073741823
	fE = fD + 1
	fF = 3
	fG = fE & fF
	bd = base.I64_extend_i32_u(bt)
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(fD) < uint32(fF) {
		fN = c0
		lz = 0
		goto cK
	}
	ak = c0
	fH = fE & 2147483644
	lu = 0
cL:
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	lv = q9*bd + lu
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(lv)
	fI = ak + 4
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(fI))))
	cm = 32
	lw = ra*bd + int64(uint64(lv)>>(uint(cm)%64))
	*(*uint32)(unsafe.Add(a, uint32(fI))) = uint32(lw)
	fJ = ak + 8
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(fJ))))
	lx = rb*bd + int64(uint64(lw)>>(uint(cm)%64))
	*(*uint32)(unsafe.Add(a, uint32(fJ))) = uint32(lx)
	fK = ak + 12
	rc = int64(*(*uint32)(unsafe.Add(a, uint32(fK))))
	ly = rc*bd + int64(uint64(lx)>>(uint(cm)%64))
	*(*uint32)(unsafe.Add(a, uint32(fK))) = uint32(ly)
	eP = int64(uint64(ly) >> (uint(cm) % 64))
	fL = ak + 16
	fM = fH + -4
	if fM != 0 {
		ak = fL
		fH = fM
		lu = eP
		goto cL
	}
	if fG == 0 {
		eQ = eP
		goto cM
	}
	fN = fL
	lz = eP
cK:
	bu = fN
	fO = fG
	lA = lz
cN:
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	lB = rd*bd + lA
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(lB)
	lC = int64(uint64(lB) >> 32)
	fP = fO + -1
	if fP != 0 {
		bu = bu + 4
		fO = fP
		lA = lC
		goto cN
	}
	eQ = lC
cM:
	if eQ == 0 {
		goto e
	}
	nI = *(*int32)(unsafe.Add(a, uint32(t)))
	if aR != nI {
		fQ = c0
		goto cO
	}
	Fn2893(m, t)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fQ = nJ
cO:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(fQ+aR<<2))) = base.I32_wrap_i64(eQ)
e:
	m.G0 = J + 16
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nQ
	rg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rg
	goto ae
cH:
	Fn2895(m, b+144, cX, cY, bs, cZ)
	a = m.M
	goto cE
cG:
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	nR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nR
	rh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rh
	u = b + 120
	nS = m.G0
	K = nS - 16
	m.G0 = K
	switch bv {
	case 0:
		goto cP
	case 1:
		goto f
	default:
	}
	if base.I32_popcnt(bv) == 1 {
		goto cQ
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aS == 0 {
		goto f
	}
	fR = (aS + -1) & 1073741823
	fS = fR + 1
	fT = 3
	fU = fS & fT
	be = base.I64_extend_i32_u(bv)
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(fR) < uint32(fT) {
		f1 = c1
		lI = 0
		goto cR
	}
	al = c1
	fV = fS & 2147483644
	lD = 0
cS:
	ri = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	lE = ri*be + lD
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(lE)
	fW = al + 4
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(fW))))
	cn = 32
	lF = rj*be + int64(uint64(lE)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(fW))) = uint32(lF)
	fX = al + 8
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(fX))))
	lG = rk*be + int64(uint64(lF)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(fX))) = uint32(lG)
	fY = al + 12
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(fY))))
	lH = rl*be + int64(uint64(lG)>>(uint(cn)%64))
	*(*uint32)(unsafe.Add(a, uint32(fY))) = uint32(lH)
	eR = int64(uint64(lH) >> (uint(cn) % 64))
	fZ = al + 16
	f0 = fV + -4
	if f0 != 0 {
		al = fZ
		fV = f0
		lD = eR
		goto cS
	}
	if fU == 0 {
		eS = eR
		goto cT
	}
	f1 = fZ
	lI = eR
cR:
	bw = f1
	f2 = fU
	lJ = lI
cU:
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	lK = rm*be + lJ
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(lK)
	lL = int64(uint64(lK) >> 32)
	f3 = f2 + -1
	if f3 != 0 {
		bw = bw + 4
		f2 = f3
		lJ = lL
		goto cU
	}
	eS = lL
cT:
	if eS == 0 {
		goto f
	}
	nT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aS != nT {
		f4 = c1
		goto cV
	}
	Fn2893(m, u)
	a = m.M
	nU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f4 = nU
cV:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(f4+aS<<2))) = base.I32_wrap_i64(eS)
f:
	m.G0 = K + 16
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n1
	rp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rp
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if n2 == 0 {
		goto af
	}
	f5 = bs
	goto cF
cI:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	goto e
cJ:
	nK = *(*int32)(unsafe.Add(a, uint32(t)))
	if nK == -1 {
		goto cW
	}
	nL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nL != 0 {
		goto ag
	}
	nM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = nM
	re = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(J))) = re
ah:
	nP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = nP
	rf = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(t))) = rf
	goto e
ag:
	Fn2996(m, J, t, 0, base.I32_ctz(bt))
	a = m.M
	goto ah
cW:
	nN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+8))
	if nO != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 17179869184
	goto ah
cP:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	goto f
cQ:
	nV = *(*int32)(unsafe.Add(a, uint32(u)))
	if nV == -1 {
		goto cX
	}
	nW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nW != 0 {
		goto ai
	}
	nX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = nX
	rn = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(K))) = rn
aj:
	n0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n0
	ro = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ro
	goto f
ai:
	Fn2996(m, K, u, 0, base.I32_ctz(bv))
	a = m.M
	goto aj
cX:
	nY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+8))
	if nZ != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 17179869184
	goto aj
N:
	Fn2994(m, b+120, b+224, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(oa) < 4 {
		c6 = c3
		goto Q
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+124))
	m.Env.Free(m, ob)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 17179869184
	c6 = c3
	goto Q
O:
	c5 = 0
	goto P
bl:
	if c4 == 0 {
		goto O
	}
	c5 = 2
	goto P
bm:
	f7 = c5
	goto bn
ak:
	da = ge
	db = 0
	dc = gf
	dd = gg
	goto S
cY:
	ge = 4
	gf = 1
	gg = 0
	goto ak
R:
	Fn2996(m, b+104, b+144, 0, 1)
	a = m.M
	goto bp
bo:
	oe = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if oe == 0 {
		goto cY
	}
	goto R
bq:
	if uint32(c8) < 4 {
		da = c9
		db = c8
		dc = c7
		dd = 0
		goto S
	}
	m.Env.Free(m, c9)
	a = m.M
	ge = 4
	gf = c7
	gg = 0
	goto ak
br:
	gd = f8
	goto bs
al:
	dh = gn
	di = 0
	dj = gp
	dk = gq
	goto U
cZ:
	gn = 4
	gp = 1
	gq = 0
	goto al
T:
	Fn2996(m, b+104, b+144, 0, 1)
	a = m.M
	goto bu
bt:
	og = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	if og == 0 {
		goto cZ
	}
	goto T
bv:
	if uint32(df) < 4 {
		dh = dg
		di = df
		dj = de
		dk = 0
		goto U
	}
	m.Env.Free(m, dg)
	a = m.M
	gn = 4
	gp = de
	gq = 0
	goto al
bw:
	gm = gh
	goto bx
V:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+404))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+388))
	do = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if do == 0 {
		goto c0
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if dp != 0 {
		goto c1
	}
c0:
	gs = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oj
	ru = *(*int64)(unsafe.Add(a, uint32(gs)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ru
c2:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if oH == 0 {
		goto am
	}
	m.Env.Free(m, bx)
	a = m.M
am:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if oI == 0 {
		goto an
	}
	gV = dn
c3:
	m.Env.Free(m, gV)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gW = 1
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(oJ) < 4 {
		ds = gW
		goto Y
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, oK)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	ds = gW
	goto Y
W:
	dm = 0
	goto X
by:
	if dl == 0 {
		goto W
	}
	dm = 2
	goto X
bz:
	gr = dm
	goto bA
c1:
	if dp == 1 {
		goto c4
	}
	if do != 1 {
		goto c5
	}
	by = *(*int32)(unsafe.Add(a, uint32(dn)))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ok
	rv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rv
	v = b + 120
	ol = m.G0
	L = ol - 16
	m.G0 = L
	switch by {
	case 0:
		goto c6
	case 1:
		goto g
	default:
	}
	if base.I32_popcnt(by) == 1 {
		goto c7
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aT == 0 {
		goto g
	}
	gt = (aT + -1) & 1073741823
	gu = gt + 1
	gv = 3
	gw = gu & gv
	bf = base.I64_extend_i32_u(by)
	dq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(gt) < uint32(gv) {
		gD = dq
		lR = 0
		goto c8
	}
	am = dq
	gx = gu & 2147483644
	lM = 0
c9:
	rw = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	lN = rw*bf + lM
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(lN)
	gy = am + 4
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(gy))))
	co = 32
	lO = rx*bf + int64(uint64(lN)>>(uint(co)%64))
	*(*uint32)(unsafe.Add(a, uint32(gy))) = uint32(lO)
	gz = am + 8
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(gz))))
	lP = ry*bf + int64(uint64(lO)>>(uint(co)%64))
	*(*uint32)(unsafe.Add(a, uint32(gz))) = uint32(lP)
	gA = am + 12
	rz = int64(*(*uint32)(unsafe.Add(a, uint32(gA))))
	lQ = rz*bf + int64(uint64(lP)>>(uint(co)%64))
	*(*uint32)(unsafe.Add(a, uint32(gA))) = uint32(lQ)
	eT = int64(uint64(lQ) >> (uint(co) % 64))
	gB = am + 16
	gC = gx + -4
	if gC != 0 {
		am = gB
		gx = gC
		lM = eT
		goto c9
	}
	if gw == 0 {
		eU = eT
		goto da
	}
	gD = gB
	lR = eT
c8:
	bz = gD
	gE = gw
	lS = lR
db:
	rA = int64(*(*uint32)(unsafe.Add(a, uint32(bz))))
	lT = rA*bf + lS
	*(*uint32)(unsafe.Add(a, uint32(bz))) = uint32(lT)
	lU = int64(uint64(lT) >> 32)
	gF = gE + -1
	if gF != 0 {
		bz = bz + 4
		gE = gF
		lS = lU
		goto db
	}
	eU = lU
da:
	if eU == 0 {
		goto g
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)))
	if aT != om {
		gG = dq
		goto dc
	}
	Fn2893(m, v)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gG = on
dc:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(gG+aT<<2))) = base.I32_wrap_i64(eU)
g:
	m.G0 = L + 16
	ou = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ou
	rD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rD
	goto am
c5:
	Fn2895(m, b+144, dn, do, bx, dp)
	a = m.M
	goto c2
c4:
	bA = *(*int32)(unsafe.Add(a, uint32(bx)))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ov
	rE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rE
	w = b + 120
	ow = m.G0
	N = ow - 16
	m.G0 = N
	switch bA {
	case 0:
		goto dd
	case 1:
		goto h
	default:
	}
	if base.I32_popcnt(bA) == 1 {
		goto de
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aU == 0 {
		goto h
	}
	gH = (aU + -1) & 1073741823
	gI = gH + 1
	gJ = 3
	gK = gI & gJ
	bg = base.I64_extend_i32_u(bA)
	dr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(gH) < uint32(gJ) {
		gR = dr
		l6 = 0
		goto df
	}
	an = dr
	gL = gI & 2147483644
	lV = 0
dg:
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	lW = rF*bg + lV
	*(*uint32)(unsafe.Add(a, uint32(an))) = uint32(lW)
	gM = an + 4
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(gM))))
	cp = 32
	lX = rG*bg + int64(uint64(lW)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(gM))) = uint32(lX)
	gN = an + 8
	rH = int64(*(*uint32)(unsafe.Add(a, uint32(gN))))
	lY = rH*bg + int64(uint64(lX)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(gN))) = uint32(lY)
	gO = an + 12
	rI = int64(*(*uint32)(unsafe.Add(a, uint32(gO))))
	lZ = rI*bg + int64(uint64(lY)>>(uint(cp)%64))
	*(*uint32)(unsafe.Add(a, uint32(gO))) = uint32(lZ)
	eV = int64(uint64(lZ) >> (uint(cp) % 64))
	gP = an + 16
	gQ = gL + -4
	if gQ != 0 {
		an = gP
		gL = gQ
		lV = eV
		goto dg
	}
	if gK == 0 {
		eW = eV
		goto dh
	}
	gR = gP
	l6 = eV
df:
	bB = gR
	gS = gK
	l7 = l6
di:
	rJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	l8 = rJ*bg + l7
	*(*uint32)(unsafe.Add(a, uint32(bB))) = uint32(l8)
	l9 = int64(uint64(l8) >> 32)
	gT = gS + -1
	if gT != 0 {
		bB = bB + 4
		gS = gT
		l7 = l9
		goto di
	}
	eW = l9
dh:
	if eW == 0 {
		goto h
	}
	ox = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU != ox {
		gU = dr
		goto dj
	}
	Fn2893(m, w)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = oy
dj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(gU+aU<<2))) = base.I32_wrap_i64(eW)
h:
	m.G0 = N + 16
	oF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oF
	rM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rM
	oG = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if oG == 0 {
		goto an
	}
	gV = bx
	goto c3
c6:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	goto g
c7:
	oo = *(*int32)(unsafe.Add(a, uint32(v)))
	if oo == -1 {
		goto dk
	}
	op = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if op != 0 {
		goto ao
	}
	oq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = oq
	rB = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(L))) = rB
ap:
	ot = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ot
	rC = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(v))) = rC
	goto g
ao:
	Fn2996(m, L, v, 0, base.I32_ctz(by))
	a = m.M
	goto ap
dk:
	or = *(*int32)(unsafe.Add(a, uint32(v)+4))
	os = *(*int32)(unsafe.Add(a, uint32(or)+8))
	if os != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 17179869184
	goto ap
dd:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	goto h
de:
	oz = *(*int32)(unsafe.Add(a, uint32(w)))
	if oz == -1 {
		goto dl
	}
	oA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if oA != 0 {
		goto aq
	}
	oB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = oB
	rK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(N))) = rK
ar:
	oE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = oE
	rL = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(w))) = rL
	goto h
aq:
	Fn2996(m, N, w, 0, base.I32_ctz(bA))
	a = m.M
	goto ar
dl:
	oC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+8))
	if oD != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 17179869184
	goto ar
bB:
	if uint32(dv) < 4 {
		dw = dv
		dx = dt
		dy = du
		dz = 0
		goto Z
	}
	m.Env.Free(m, du)
	a = m.M
	g1 = 0
	dw = g1
	dx = dt
	dy = 4
	dz = g1
	goto Z
bC:
	g0 = gY
	goto bD
bE:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch aA {
	default:
	case 1:
		goto dm
	case 2:
		goto dn
	}
	if bC == 0 {
		goto as
	}
do:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	oN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3006(m, b+144, b+104, oN, oO)
	a = m.M
	rO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rO
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g6
	if g6 != 0 {
		goto dp
	}
	g7 = 1
dq:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(g7)
	goto c
dr:
	Fn194(m, 4, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = bD << 2
	bF = m.Env.Malloc(m, bE)
	a = m.M
	if bF == 0 {
		goto dr
	}
	if bE == 0 {
		dA = bF
		goto aa
	}
	base.MemoryCopy(m, bF, oM, bE)
	dA = bF
	goto aa
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	hi = b + 69
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	*(*uint16)(unsafe.Add(a, uint32(b)+133)) = uint16(oV)
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(oW)
	oX = 2 - bC
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(oX)
	goto c
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn3008(m, b+144, bG, aB, b+120)
	a = m.M
	dH = 1
	if aA == dH {
		goto dt
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if oR != 0 {
		goto du
	}
	hh = 1
dv:
	dI = hh
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(dI)
	rR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rR
	oU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oU
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(dG)
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn3007(m, b+120, bG, aB)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hf != 0 {
		goto dw
	}
	hg = 1
dx:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dD = hf
	dE = oP
	dF = oQ
	dG = hg
	goto r
dy:
	he = 0
	goto au
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn3007(m, b+120, bG, aB)
	a = m.M
	g9 = 4
	ha = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hb = 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(g9) <= uint32(hc) {
		goto dA
	}
	dD = 0
	dE = ha
	dF = hc
	dG = hb
	goto r
av:
	g8 = m.G1
	rP = *(*int64)(unsafe.Add(a, uint32(g8)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(g8)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rQ
	goto bG
dB:
	switch aA {
	default:
		he = 2
		goto au
	case 1:
		goto dz
	case 2:
		goto dy
	}
as:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == O {
		goto dC
	}
	g5 = base.B2i32(uint32(O) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(O))
dD:
	switch g5 & 255 {
	case 0:
		goto av
	case 1:
		goto ds
	default:
		goto dB
	}
dn:
	if bC == 0 {
		goto do
	}
	goto as
dC:
	g4 = -4
	aV = O << 2
dE:
	if aV == 0 {
		goto av
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bG+g4+aV)))
	dC = *(*int32)(unsafe.Add(a, uint32(ao+g4+aV)))
	if dB == dC {
		aV = aV + -4
		goto dE
	}
	g5 = base.B2i32(uint32(dC) < uint32(dB)) - base.B2i32(uint32(dB) < uint32(dC))
	goto dD
dp:
	g7 = aA
	goto dq
dA:
	m.Env.Free(m, ha)
	a = m.M
	hd = 0
	dD = hd
	dE = g9
	dF = hd
	dG = hb
	goto r
dw:
	hg = he
	goto dx
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	oS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(oS) < 4 {
		dI = dH
		goto at
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, oT)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 17179869184
	dI = dH
	goto at
du:
	hh = aA
	goto dv
bH:
	Fn2996(m, b+104, b+120, 0, 1)
	a = m.M
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(o0) < 4 {
		dK = dJ
		goto ab
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.Env.Free(m, o1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 17179869184
	dK = dJ
	goto ab
bK:
	hk = hj
	goto bL
bM:
	switch aX {
	default:
	case 1:
		goto dF
	case 2:
		goto dG
	}
	if ap != 0 {
		goto aw
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn3006(m, b+144, b+104, o8, o9)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hn != 0 {
		goto dI
	}
	ho = 1
dJ:
	hw = hn
	hx = ho
dK:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = hw
	aE = hx
	aF = pb
	aG = pa
	goto d
m:
	if aW == 0 {
		goto dL
	}
	m.Env.Free(m, aC)
	a = m.M
dL:
	aD = a0
	aE = bK
	aF = a0
	aG = bL
	goto d
aw:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Y == aY {
		goto dM
	}
	hq = base.B2i32(uint32(aY) < uint32(Y)) - base.B2i32(uint32(Y) < uint32(aY))
dN:
	switch hq & 255 {
	case 0:
		goto ax
	case 1:
		goto dO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn3008(m, b+144, dL, aY, b+104)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hr != 0 {
		goto dP
	}
	hs = 1
dQ:
	hw = hr
	hx = hs
	goto dK
dR:
	Fn194(m, 4, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	if ap != 0 {
		goto dH
	}
	goto aw
dF:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH == 0 {
		bK = ap
		a0 = 0
		bL = 4
		goto m
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bI = bH << 2
	bJ = m.Env.Malloc(m, bI)
	a = m.M
	if bJ == 0 {
		goto dR
	}
	if bI == 0 {
		bK = ap
		a0 = bH
		bL = bJ
		goto m
	}
	base.MemoryCopy(m, bJ, o7, bI)
	bK = ap
	a0 = bH
	bL = bJ
	goto m
dI:
	ho = aX
	goto dJ
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn3007(m, b+144, dL, aY)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 1 {
		goto dS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ht != 0 {
		goto dT
	}
	hu = 1
dU:
	aD = ht
	aE = hu
	aF = dQ
	aG = dP
	goto d
ax:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+146)) = uint8(dO)
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(dO)
	bK = 1
	a0 = dO
	bL = 4
	goto m
dM:
	hp = -4
	aZ = Y << 2
dV:
	if aZ == 0 {
		goto ax
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC+hp+aZ)))
	dN = *(*int32)(unsafe.Add(a, uint32(dL+hp+aZ)))
	if dM == dN {
		aZ = aZ + -4
		goto dV
	}
	hq = base.B2i32(uint32(dN) < uint32(dM)) - base.B2i32(uint32(dM) < uint32(dN))
	goto dN
dP:
	hs = ap
	goto dQ
dS:
	if 4 <= uint32(dQ) {
		goto dW
	}
	aD = 0
	aE = 1
	aF = dQ
	aG = dP
	goto d
dT:
	hu = aX
	goto dU
dW:
	m.Env.Free(m, dP)
	a = m.M
	hv = 0
	aD = hv
	aE = 1
	aF = hv
	aG = 4
	goto d
dX:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if pL == 0 {
		goto dY
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, pM)
	a = m.M
dY:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if pN == 0 {
		goto dZ
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, pO)
	a = m.M
dZ:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if pP == 0 {
		goto d0
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, pQ)
	a = m.M
d0:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pR == 0 {
		goto d1
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, pS)
	a = m.M
d1:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if pT == 0 {
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, pU)
	a = m.M
	goto a
d2:
	iA = m.G1
	pJ = m.G0
	aa = pJ - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = iA + 211082
	pK = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+28)) = uint16(pK)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = iA + 525164
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aa + 12
	Fn2772(m, aa+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	pA = m.G1
	bT = pA + 524924
	pB = m.G0
	k = pB - 32
	m.G0 = k
	if uint32(c) < uint32(ar) {
		goto d4
	}
	if uint32(c) < uint32(c) {
		goto d5
	}
	pC = m.G2
	cr = base.I64_extend_i32_u(pC+32) << 32
	if uint32(ar) <= uint32(c) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cr | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cr | base.I64_extend_i32_u(k+8)
	pD = m.G1
	Fn217(m, pD+1206, k+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if b+120 == bN {
		goto dX
	}
	hC = bN
	dR = dR + -4
	goto bQ
bR:
	ar = hF * q
	if uint32(c) < uint32(ar) {
		goto d3
	}
	as = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	h9 = c - ar
	if uint32(h9) < uint32(as) {
		goto d2
	}
	if as == 0 {
		goto b
	}
	ia = z + ar<<2
	ib = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ic = 0
	if as == 1 {
		ir = ic
		is = ic
		goto d7
	}
	id = 0
	bR = ib
	a4 = z + bM
	ie = id
	ig = id
d8:
	ih = *(*int32)(unsafe.Add(a, uint32(bR)))
	px = *(*int32)(unsafe.Add(a, uint32(a4)))
	d0 = ih + px
	ii = d0 + ie
	*(*int32)(unsafe.Add(a, uint32(a4))) = ii
	ij = 4
	ik = a4 + ij
	il = *(*int32)(unsafe.Add(a, uint32(bR+ij)))
	py = *(*int32)(unsafe.Add(a, uint32(ik)))
	d1 = il + py
	im = 1
	in = d1 + (base.B2i32(uint32(d0) < uint32(ih))|base.B2i32(uint32(ii) < uint32(d0)))&im
	*(*int32)(unsafe.Add(a, uint32(ik))) = in
	io = base.B2i32(uint32(d1) < uint32(il)) | base.B2i32(uint32(in) < uint32(d1))
	ip = io & im
	iq = 8
	d2 = ig + 2
	if as&-2 != d2 {
		bR = bR + iq
		a4 = a4 + iq
		ie = ip
		ig = d2
		goto d8
	}
	if as&1 == 0 {
		ix = io
		goto d9
	}
	ir = ip
	is = d2
d7:
	it = is << 2
	iu = ia + it
	iv = *(*int32)(unsafe.Add(a, uint32(ib+it)))
	pz = *(*int32)(unsafe.Add(a, uint32(iu)))
	d3 = iv + pz
	iw = d3 + ir
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw
	ix = base.B2i32(uint32(d3) < uint32(iv)) | base.B2i32(uint32(iw) < uint32(d3))
d9:
	if ix == 0 {
		goto b
	}
	if as == h9 {
		goto b
	}
	iy = as << 2
	bS = ia + iy
	d4 = hB + -4 - bM - iy
ea:
	iz = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = iz + 1
	if iz != -1 {
		goto b
	}
	if d4 != 0 {
		bS = bS + 4
		d4 = d4 + -4
		goto ea
	}
	goto b
bS:
	po = m.G1
	bQ = po + 524908
	pp = m.G0
	j = pp - 32
	m.G0 = j
	if uint32(c) < uint32(aq) {
		goto eb
	}
	if uint32(c) < uint32(c) {
		goto ec
	}
	pq = m.G2
	cq = base.I64_extend_i32_u(pq+32) << 32
	if uint32(aq) <= uint32(c) {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cq | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cq | base.I64_extend_i32_u(j+8)
	pr = m.G1
	Fn217(m, pr+1206, j+16, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	a2 = dS
	goto bU
p:
	if uint32(dS) <= uint32(E) {
		goto ac
	}
	if uint32(E) < uint32(aH) {
		goto ee
	}
	h2 = aH
ef:
	bP = hH + hG
	h3 = h2<<2 + (bM - hB)
eg:
	h4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h4 + -1
	if h4 != 0 {
		goto o
	}
	h5 = 4
	h6 = h3 + h5
	if h6 == 0 {
		goto ac
	}
	bP = bP + h5
	h3 = h6
	goto eg
bZ:
	if dV == 0 {
		goto o
	}
	goto p
bW:
	hJ = E
	goto bX
ee:
	h2 = E
	goto ef
b0:
	h7 = E
	goto b1
ed:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cq | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cq | base.I64_extend_i32_u(j+8)
	pw = m.G1
	Fn217(m, pw+1881, j+16, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	pu = m.G2
	mb = base.I64_extend_i32_u(pu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = mb | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = mb | base.I64_extend_i32_u(j+8)
	pv = m.G1
	Fn217(m, pv+1881, j+16, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ps = m.G2
	ma = base.I64_extend_i32_u(ps+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ma | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ma | base.I64_extend_i32_u(j+8)
	pt = m.G1
	Fn217(m, pt+1824, j+16, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cr | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cr | base.I64_extend_i32_u(k+8)
	pI = m.G1
	Fn217(m, pI+1881, k+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	pG = m.G2
	md = base.I64_extend_i32_u(pG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = md | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = md | base.I64_extend_i32_u(k+8)
	pH = m.G1
	Fn217(m, pH+1881, k+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	pE = m.G2
	mc = base.I64_extend_i32_u(pE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = mc | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mc | base.I64_extend_i32_u(k+8)
	pF = m.G1
	Fn217(m, pF+1824, k+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn194(m, 4, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	iJ = m.G1
	pX = m.G0
	ab = pX - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = iJ + 211082
	pY = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+28)) = uint16(pY)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = iJ + 524988
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ab + 12
	Fn2772(m, ab+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bW = P
	R = A
	goto A
eh:
	if uint32(d7) <= uint32(A) {
		Q = d7
		goto a0
	}
	goto z
aZ:
	d7 = iI + -1
	pW = *(*int32)(unsafe.Add(a, uint32(P+bV)))
	if pW == 0 {
		bV = bV + -4
		iI = d7
		goto aY
	}
	goto eh
a1:
	iM = m.G1
	pZ = m.G0
	ac = pZ - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = iM + 208000
	p0 = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(p0)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = iM + 530776
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn2772(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	iK = Q << 2
	iL = Fn2822(m, P, bU, 4, iK)
	a = m.M
	if iL != 0 {
		d8 = iL
		goto a3
	}
	Fn194(m, 4, iK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	S = c - s
	if uint32(S) < uint32(R) {
		goto ei
	}
	F = z + s<<2
	if R == 0 {
		goto i
	}
	iN = 0
	if R == 1 {
		i1 = iN
		i2 = iN
		goto ej
	}
	iO = 0
	bY = bW
	a6 = F
	iP = iO
	iQ = iO
ek:
	iR = *(*int32)(unsafe.Add(a, uint32(bY)))
	qa = *(*int32)(unsafe.Add(a, uint32(a6)))
	d9 = iR + qa
	iS = d9 + iP
	*(*int32)(unsafe.Add(a, uint32(a6))) = iS
	iT = 4
	iU = a6 + iT
	iV = *(*int32)(unsafe.Add(a, uint32(bY+iT)))
	qb = *(*int32)(unsafe.Add(a, uint32(iU)))
	ea = iV + qb
	iW = 1
	iX = ea + (base.B2i32(uint32(d9) < uint32(iR))|base.B2i32(uint32(iS) < uint32(d9)))&iW
	*(*int32)(unsafe.Add(a, uint32(iU))) = iX
	iY = base.B2i32(uint32(ea) < uint32(iV)) | base.B2i32(uint32(iX) < uint32(ea))
	iZ = iY & iW
	i0 = 8
	eb = iQ + 2
	if R&-2 != eb {
		bY = bY + i0
		a6 = a6 + i0
		iP = iZ
		iQ = eb
		goto ek
	}
	if R&1 == 0 {
		goto el
	}
	i1 = iZ
	i2 = eb
ej:
	i3 = i2 << 2
	i4 = F + i3
	i5 = *(*int32)(unsafe.Add(a, uint32(bW+i3)))
	qc = *(*int32)(unsafe.Add(a, uint32(i4)))
	ec = i5 + qc
	i6 = ec + i1
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	if uint32(ec) < uint32(i5) {
		goto s
	}
	if uint32(i6) < uint32(ec) {
		goto s
	}
i:
	at = p & 510
	if uint32(c) < uint32(at) {
		goto em
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+152))
	i9 = c - at
	if uint32(i9) < uint32(au) {
		goto en
	}
	if au == 0 {
		goto j
	}
	ef = z + at<<2
	ja = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jb = 0
	if au == 1 {
		jp = jb
		jq = jb
		goto eo
	}
	jc = 0
	b0 = ja
	a7 = ef
	jd = jc
	je = jc
ep:
	jf = *(*int32)(unsafe.Add(a, uint32(b0)))
	qd = *(*int32)(unsafe.Add(a, uint32(a7)))
	eg = jf + qd
	jg = eg + jd
	*(*int32)(unsafe.Add(a, uint32(a7))) = jg
	jh = 4
	ji = a7 + jh
	jj = *(*int32)(unsafe.Add(a, uint32(b0+jh)))
	qe = *(*int32)(unsafe.Add(a, uint32(ji)))
	eh = jj + qe
	jk = 1
	jl = eh + (base.B2i32(uint32(eg) < uint32(jf))|base.B2i32(uint32(jg) < uint32(eg)))&jk
	*(*int32)(unsafe.Add(a, uint32(ji))) = jl
	jm = base.B2i32(uint32(eh) < uint32(jj)) | base.B2i32(uint32(jl) < uint32(eh))
	jn = jm & jk
	jo = 8
	ei = je + 2
	if au&-2 != ei {
		b0 = b0 + jo
		a7 = a7 + jo
		jd = jn
		je = ei
		goto ep
	}
	if au&1 == 0 {
		goto eq
	}
	jp = jn
	jq = ei
eo:
	jr = jq << 2
	js = ef + jr
	jt = *(*int32)(unsafe.Add(a, uint32(ja+jr)))
	qf = *(*int32)(unsafe.Add(a, uint32(js)))
	ej = jt + qf
	ju = ej + jp
	*(*int32)(unsafe.Add(a, uint32(js))) = ju
	if uint32(ej) < uint32(jt) {
		goto t
	}
	if uint32(ju) < uint32(ej) {
		goto t
	}
j:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jy
	qg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(a5) < uint32(qg) {
		aI = jy
		goto ay
	}
	b2 = b + 144
	qh = m.G0
	av = qh - 16
	m.G0 = av
	el = a5 + 1
	if uint32(A) <= uint32(el) {
		goto er
	}
	jz = 0
	Fn257(m, jz, jz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cs | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cs | base.I64_extend_i32_u(l+8)
	p9 = m.G1
	Fn217(m, p9+1881, l+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	p7 = m.G2
	mf = base.I64_extend_i32_u(p7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = mf | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = mf | base.I64_extend_i32_u(l+8)
	p8 = m.G1
	Fn217(m, p8+1881, l+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	p5 = m.G2
	me = base.I64_extend_i32_u(p5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = me | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = me | base.I64_extend_i32_u(l+8)
	p6 = m.G1
	Fn217(m, p6+1824, l+16, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if uint32(int32(uint32(b5)>>2)) <= uint32(B) {
		b6 = T
		goto az
	}
	if uint32(b5) < uint32(B) {
		goto es
	}
	if b5 == 0 {
		b6 = T
		goto az
	}
	if B != 0 {
		goto et
	}
	m.Env.Free(m, T)
	a = m.M
	eq = 4
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	b6 = eq
az:
	if uint32(c) < uint32(B) {
		goto ev
	}
	if B == 0 {
		goto k
	}
	jO = 0
	if B == 1 {
		j2 = jO
		j3 = jO
		goto ew
	}
	jP = 0
	b7 = b6
	a8 = z
	jQ = jP
	jR = jP
ex:
	jS = *(*int32)(unsafe.Add(a, uint32(b7)))
	qF = *(*int32)(unsafe.Add(a, uint32(a8)))
	er = jS + qF
	jT = er + jQ
	*(*int32)(unsafe.Add(a, uint32(a8))) = jT
	jU = 4
	jV = a8 + jU
	jW = *(*int32)(unsafe.Add(a, uint32(b7+jU)))
	qG = *(*int32)(unsafe.Add(a, uint32(jV)))
	es = jW + qG
	jX = 1
	jY = es + (base.B2i32(uint32(er) < uint32(jS))|base.B2i32(uint32(jT) < uint32(er)))&jX
	*(*int32)(unsafe.Add(a, uint32(jV))) = jY
	jZ = base.B2i32(uint32(es) < uint32(jW)) | base.B2i32(uint32(jY) < uint32(es))
	j0 = jZ & jX
	j1 = 8
	et = jR + 2
	if B&536870910 != et {
		b7 = b7 + j1
		a8 = a8 + j1
		jQ = j0
		jR = et
		goto ex
	}
	if B&1 == 0 {
		goto ey
	}
	j2 = j0
	j3 = et
ew:
	j4 = j3 << 2
	j5 = z + j4
	j6 = *(*int32)(unsafe.Add(a, uint32(b6+j4)))
	qH = *(*int32)(unsafe.Add(a, uint32(j5)))
	eu = j6 + qH
	j7 = eu + j2
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7
	if uint32(eu) < uint32(j6) {
		goto v
	}
	if uint32(j7) < uint32(eu) {
		goto v
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(S) < uint32(ax) {
		goto ez
	}
	if ax == 0 {
		goto l
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kc = 0
	if ax == 1 {
		kq = kc
		kr = kc
		goto eA
	}
	kd = 0
	b9 = kb
	a9 = F
	ke = kd
	kf = kd
eB:
	kg = *(*int32)(unsafe.Add(a, uint32(b9)))
	qI = *(*int32)(unsafe.Add(a, uint32(a9)))
	ew = kg + qI
	kh = ew + ke
	*(*int32)(unsafe.Add(a, uint32(a9))) = kh
	ki = 4
	kj = a9 + ki
	kk = *(*int32)(unsafe.Add(a, uint32(b9+ki)))
	qJ = *(*int32)(unsafe.Add(a, uint32(kj)))
	ex = kk + qJ
	kl = 1
	km = ex + (base.B2i32(uint32(ew) < uint32(kg))|base.B2i32(uint32(kh) < uint32(ew)))&kl
	*(*int32)(unsafe.Add(a, uint32(kj))) = km
	kn = base.B2i32(uint32(ex) < uint32(kk)) | base.B2i32(uint32(km) < uint32(ex))
	ko = kn & kl
	kp = 8
	ey = kf + 2
	if ax&-2 != ey {
		b9 = b9 + kp
		a9 = a9 + kp
		ke = ko
		kf = ey
		goto eB
	}
	if ax&1 == 0 {
		goto eC
	}
	kq = ko
	kr = ey
eA:
	ks = kr << 2
	kt = F + ks
	ku = *(*int32)(unsafe.Add(a, uint32(kb+ks)))
	qK = *(*int32)(unsafe.Add(a, uint32(kt)))
	ez = ku + qK
	kv = ez + kq
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv
	if uint32(ez) < uint32(ku) {
		goto w
	}
	if uint32(kv) < uint32(ez) {
		goto w
	}
l:
	ky = b + 120
	Fn3009(m, ky, iE, d5, C, s)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	qL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	Fn3009(m, ky, iF, d6, D, s)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	qM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eD == 1 {
		goto x
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	switch qN {
	default:
	case 1:
		goto x
	case 2:
		goto eD
	}
	if eD == 0 {
		goto aA
	}
eE:
	Fn2995(m, F, S, eC, kz, eE, kA)
	a = m.M
x:
	if qM == 0 {
		goto eF
	}
	m.Env.Free(m, eE)
	a = m.M
eF:
	if qL == 0 {
		goto eG
	}
	m.Env.Free(m, eC)
	a = m.M
eG:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if qX == 0 {
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, qY)
	a = m.M
	goto a
em:
	qu = m.G1
	b4 = qu + 525004
	qv = m.G0
	n = qv - 32
	m.G0 = n
	if uint32(c) < uint32(at) {
		goto eH
	}
	if uint32(c) < uint32(c) {
		goto eI
	}
	qw = m.G2
	ct = base.I64_extend_i32_u(qw+32) << 32
	if uint32(at) <= uint32(c) {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ct | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ct | base.I64_extend_i32_u(n+8)
	qx = m.G1
	Fn217(m, qx+1206, n+16, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	jJ = m.G1
	qs = m.G0
	ae = qs - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = jJ + 211082
	qt = 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+28)) = uint16(qt)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = jJ + 525164
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ae + 12
	Fn2772(m, ae+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	jI = m.G1
	qq = m.G0
	ad = qq - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = jI + 211082
	qr = 1
	*(*uint16)(unsafe.Add(a, uint32(ad)+28)) = uint16(qr)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = jI + 525164
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ad + 12
	Fn2772(m, ad+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if R == S {
		goto i
	}
	ed = 2
	i7 = R << (uint(ed) % 32)
	bZ = F + i7
	ee = c<<(uint(ed)%32) - i7 - s<<(uint(ed)%32) + -4
eK:
	i8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i8 + 1
	if i8 != -1 {
		goto i
	}
	if ee != 0 {
		bZ = bZ + 4
		ee = ee + -4
		goto eK
	}
	goto i
el:
	if iY == 0 {
		goto i
	}
	goto s
t:
	if au == i9 {
		goto j
	}
	jv = 2
	jw = au << (uint(jv) % 32)
	b1 = ef + jw
	ek = c<<(uint(jv)%32) - jw - s&255<<3 + -4
eL:
	jx = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = jx + 1
	if jx != -1 {
		goto j
	}
	if ek != 0 {
		b1 = b1 + 4
		ek = ek + -4
		goto eL
	}
	goto j
eq:
	if jm == 0 {
		goto j
	}
	goto t
ay:
	T = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jD = T + aI<<2
	if a5 != 0 {
		goto eM
	}
	jF = jD
	jG = aI
eN:
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	aw = jG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn2995(m, T, aw, C, s, D, s)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(T+aw<<2+-4)))
	if qo != 0 {
		B = aw
		goto u
	}
	jH = aw&1073741823 + 1
	b3 = (aI+p+o)<<2 - s<<3
eO:
	if b3 != -4 {
		goto eP
	}
	ep = 0
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ep
	B = ep
	goto u
eR:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aI = qn
	goto ay
er:
	jA = *(*int32)(unsafe.Add(a, uint32(b2)))
	qi = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	jB = jA << 1
	if uint32(el) < uint32(jB) {
		goto eS
	}
	em = el
eT:
	jC = 4
	if uint32(jC) < uint32(em) {
		goto eU
	}
	en = jC
eV:
	Fn2992(m, av+4, jA, qi, en)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if qj != 1 {
		goto eW
	}
	qk = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, qk, ql)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	em = jB
	goto eT
eU:
	en = em
	goto eV
eW:
	qm = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(b2))) = en
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = qm
	m.G0 = av + 16
	goto eR
eM:
	jE = bU + -4
	if jE == 0 {
		goto eX
	}
	base.MemoryFill(m, jD, int32(0), jE)
eX:
	jF = T + (aI+A)<<2 + -4
	jG = aI + a5
	goto eN
eY:
	if uint32(aw) < uint32(eo) {
		B = aw
		goto u
	}
	ep = eo
	goto eQ
eP:
	eo = jH + -1
	qp = *(*int32)(unsafe.Add(a, uint32(T+b3)))
	if qp == 0 {
		jH = eo
		b3 = b3 + -4
		goto eO
	}
	goto eY
eJ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ct | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ct | base.I64_extend_i32_u(n+8)
	qC = m.G1
	Fn217(m, qC+1881, n+16, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	qA = m.G2
	mh = base.I64_extend_i32_u(qA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = mh | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = mh | base.I64_extend_i32_u(n+8)
	qB = m.G1
	Fn217(m, qB+1881, n+16, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	qy = m.G2
	mg = base.I64_extend_i32_u(qy+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = mg | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = mg | base.I64_extend_i32_u(n+8)
	qz = m.G1
	Fn217(m, qz+1824, n+16, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	jN = m.G1
	qD = m.G0
	af = qD - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = jN + 208000
	qE = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+28)) = uint16(qE)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = jN + 530776
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = af + 12
	Fn2772(m, af+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	jK = 2
	jL = B << (uint(jK) % 32)
	jM = Fn2822(m, T, b5<<(uint(jK)%32), 4, jL)
	a = m.M
	if jM != 0 {
		eq = jM
		goto eu
	}
	Fn194(m, 4, jL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	aJ = b + 144
	ba = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) <= uint32(ba) {
		kK = A
		goto eZ
	}
	bb = A - ba
	qS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(bb) <= uint32(qS-ba) {
		cb = ba
		goto e0
	}
	Fn2993(m, aJ, ba, bb)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cb = qT
e0:
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kE = 2
	kF = kD + cb<<(uint(kE)%32)
	if uint32(bb) < uint32(kE) {
		kI = cb
		kJ = kF
		goto e1
	}
	kG = bb<<2 + -4
	if kG == 0 {
		goto e2
	}
	base.MemoryFill(m, kF, int32(0), kG)
e2:
	kH = cb + bb
	kI = kH + -1
	kJ = kD + kH<<2 + -4
e1:
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = kI + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = kK
	qU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2995(m, qU, qV, eC, kz, eE, kA)
	a = m.M
	Fn3011(m, b+144)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(S) < uint32(cc) {
		goto e3
	}
	ay = cc
e4:
	eG = ay << 2
	if ay == 0 {
		goto y
	}
	kL = 0
	if ay == 1 {
		eK = kL
		kY = kL
		goto e5
	}
	kM = 0
	eH = kM
	kN = kM
	cd = eF
	bc = F
e6:
	kO = *(*int32)(unsafe.Add(a, uint32(bc)))
	kP = *(*int32)(unsafe.Add(a, uint32(cd)))
	kQ = kO - kP
	*(*int32)(unsafe.Add(a, uint32(bc))) = kQ - eH
	kR = 4
	kS = bc + kR
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(cd+kR)))
	kV = kT - kU
	kW = base.B2i32(uint32(kO) < uint32(kP)) | base.B2i32(uint32(kQ) < uint32(eH))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kV - kW
	eI = base.B2i32(uint32(kT) < uint32(kU)) | base.B2i32(uint32(kV) < uint32(kW))
	kX = 8
	eJ = kN + 2
	if ay&536870910 != eJ {
		eH = eI
		kN = eJ
		cd = cd + kX
		bc = bc + kX
		goto e6
	}
	if ay&1 == 0 {
		goto e7
	}
	eK = eI
	kY = eJ
e5:
	kZ = kY << 2
	k0 = F + kZ
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(eF+kZ)))
	k3 = k1 - k2
	*(*int32)(unsafe.Add(a, uint32(k0))) = k3 - eK
	if uint32(k1) < uint32(k2) {
		goto n
	}
	if uint32(k3) < uint32(eK) {
		goto n
	}
y:
	eL = eF + eG
	eM = cc<<2 - eG
e8:
	if eM == 0 {
		goto x
	}
	qW = *(*int32)(unsafe.Add(a, uint32(eL)))
	if qW == 0 {
		eL = eL + 4
		eM = eM + -4
		goto e8
	}
aB:
	k8 = m.G1
	Fn217(m, k8+203602, 105, k8+524844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	kC = m.G1
	qQ = m.G0
	ah = qQ - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = kC + 211082
	qR = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+28)) = uint16(qR)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = kC + 525164
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 12
	Fn2772(m, ah+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	kB = m.G1
	qO = m.G0
	ag = qO - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = kB + 211082
	qP = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(qP)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = kB + 525164
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2772(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if B == c {
		goto k
	}
	j8 = 2
	j9 = B << (uint(j8) % 32)
	b8 = z + j9
	ev = c<<(uint(j8)%32) - j9 + -4
e9:
	ka = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ka + 1
	if ka != -1 {
		goto k
	}
	if ev != 0 {
		b8 = b8 + 4
		ev = ev + -4
		goto e9
	}
	goto k
ey:
	if jZ == 0 {
		goto k
	}
	goto v
w:
	if ax == S {
		goto l
	}
	eA = 2
	kw = ax << (uint(eA) % 32)
	ca = F + kw
	eB = c<<(uint(eA)%32) - kw - s<<(uint(eA)%32) + -4
fa:
	kx = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = kx + 1
	if kx != -1 {
		goto l
	}
	if eB != 0 {
		ca = ca + 4
		eB = eB + -4
		goto fa
	}
	goto l
eC:
	if kn == 0 {
		goto l
	}
	goto w
eD:
	if eD == 0 {
		goto eE
	}
	goto aA
e3:
	ay = S
	goto e4
n:
	if uint32(S) <= uint32(cc) {
		goto aB
	}
	k4 = 2
	k5 = S<<(uint(k4)%32) - ay<<(uint(k4)%32)
	ce = F + eG
fb:
	k6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = k6 + -1
	if k6 != 0 {
		goto y
	}
	k7 = k5 + -4
	if k7 == 0 {
		goto aB
	}
	k5 = k7
	ce = ce + 4
	goto fb
e7:
	if eI == 0 {
		goto y
	}
	goto n
	goto n
}
func Fn3001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, k, s, t, u, B, az, l, aA, aB, c, g, C, D, E int32
	var F, v, e, G, H, I, J, K, L, N, n, O, P, aC, aD, Q int32
	var aE, aF, aG, aH, aI, aJ, aK, o, aL, aM, d, h, R, S, T, U int32
	var w, f, V, W, X, Y, Z, aa, ab, p, ac, ad, aN, aO, ae, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, af int32
	var aZ, a0, i, ag, a1, ah, a2, q, ai, a3, aj, a4, ak, x, al, am int64
	var a5, an, ao, y, a6, a7, a8, a9, j, ap, ba, aq, bb, r, ar, bc int64
	var as, bd, at, z, au, av, be, aw, ax, A, bf, bg, bh int64
	ay = m.G0
	b = ay - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 0 {
		goto j
	}
i:
	B = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	aZ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aX == 0 {
		goto c
	}
	m.Env.Free(m, k)
	a = m.M
c:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aY == 0 {
		goto d
	}
	af = s
l:
	m.Env.Free(m, af)
	a = m.M
d:
	m.G0 = b + 16
	return
j:
	if u == 1 {
		goto m
	}
	if t != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	aB = m.G0
	c = aB - 16
	m.G0 = c
	switch l {
	case 0:
		goto o
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(l) == 1 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto a
	}
	C = (g + -1) & 1073741823
	D = C + 1
	E = 3
	F = D & E
	i = base.I64_extend_i32_u(l)
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(C) < uint32(E) {
		N = v
		al = 0
		goto q
	}
	e = v
	G = D & 2147483644
	ag = 0
r:
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ah = a1*i + ag
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ah)
	H = e + 4
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	q = 32
	ai = a2*i + int64(uint64(ah)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(ai)
	I = e + 8
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aj = a3*i + int64(uint64(ai)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(aj)
	J = e + 12
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	ak = a4*i + int64(uint64(aj)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(ak)
	x = int64(uint64(ak) >> (uint(q) % 64))
	K = e + 16
	L = G + -4
	if L != 0 {
		e = K
		G = L
		ag = x
		goto r
	}
	if F == 0 {
		y = x
		goto s
	}
	N = K
	al = x
q:
	n = N
	O = F
	am = al
t:
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	an = a5*i + am
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(an)
	ao = int64(uint64(an) >> 32)
	P = O + -1
	if P != 0 {
		n = n + 4
		O = P
		am = ao
		goto t
	}
	y = ao
s:
	if y == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != aC {
		Q = v
		goto u
	}
	Fn2893(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = aD
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(Q+g<<2))) = base.I32_wrap_i64(y)
a:
	m.G0 = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto c
n:
	Fn2895(m, l0, s, t, k, u)
	a = m.M
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	aM = m.G0
	d = aM - 16
	m.G0 = d
	switch o {
	case 0:
		goto v
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(o) == 1 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto b
	}
	R = (h + -1) & 1073741823
	S = R + 1
	T = 3
	U = S & T
	j = base.I64_extend_i32_u(o)
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(R) < uint32(T) {
		ab = w
		au = 0
		goto x
	}
	f = w
	V = S & 2147483644
	ap = 0
y:
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	aq = ba*j + ap
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(aq)
	W = f + 4
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	r = 32
	ar = bb*j + int64(uint64(aq)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(ar)
	X = f + 8
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	as = bc*j + int64(uint64(ar)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(as)
	Y = f + 12
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	at = bd*j + int64(uint64(as)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(at)
	z = int64(uint64(at) >> (uint(r) % 64))
	Z = f + 16
	aa = V + -4
	if aa != 0 {
		f = Z
		V = aa
		ap = z
		goto y
	}
	if U == 0 {
		A = z
		goto z
	}
	ab = Z
	au = z
x:
	p = ab
	ac = U
	av = au
A:
	be = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	aw = be*j + av
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(aw)
	ax = int64(uint64(aw) >> 32)
	ad = ac + -1
	if ad != 0 {
		p = p + 4
		ac = ad
		av = ax
		goto A
	}
	A = ax
z:
	if A == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != aN {
		ae = w
		goto B
	}
	Fn2893(m, b)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = aO
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(ae+h<<2))) = base.I32_wrap_i64(A)
b:
	m.G0 = d + 16
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aW == 0 {
		goto d
	}
	af = k
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == -1 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	goto a
e:
	Fn2996(m, c, b, 0, base.I32_ctz(l))
	a = m.M
	goto f
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 17179869184
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP == -1 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ != 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bf
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	goto b
g:
	Fn2996(m, d, b, 0, base.I32_ctz(o))
	a = m.M
	goto h
D:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869184
	goto h
}
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, ms, cr, dE, f9, ga, gb, bO, mt, mu, gc, mv, mw, mx, dF, my int32
	var gd, mz, mA, dG, mB, ge, gf, mC, ah, mD, gg, dH, dI, dJ, gh, cs int32
	var mE, mF, gi, gj, e, dK, gk, gl, E, ct, dL, i, bP, dM, b1, cu int32
	var cv, gm, gn, N, cw, gp, gq, mG, gr, mH, mI, mJ, mK, h, gs, O int32
	var ai, b2, mL, dN, mM, mN, a4, dO, gt, mO, gu, dP, mP, mQ, mR, mS int32
	var mT, gv, gw, dQ, gx, dR, gy, gz, P, gA, H, a5, gB, gC, mU, dS int32
	var a6, mV, mW, gD, Q, cx, mX, gE, cy, b3, mY, mZ, m0, gF, m1, m2 int32
	var gG, m3, Y, m4, m5, m6, gH, aj, m7, m8, bQ, m9, a7, dT, a8, na int32
	var l, nb, nc, nd, ne, gI, ak, nf, ng, nh, ni, nj, nk, gJ, al, nl int32
	var nm, nn, no, np, gK, nq, nr, ns, nt, nu, nv, nw, nx, gL, am, ny int32
	var nz, nA, nB, gM, nC, nD, nE, nF, nG, nH, nI, nJ, gN, an, nK, nL int32
	var nM, nN, nO, nP, gO, nQ, nR, nS, nT, gP, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, gQ, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, I, dU, Z int32
	var b4, cz, dV, gR, gS, oc, od, oe, dW, gT, gU, of, gV, og, oh, oi int32
	var gW, oj, ok, a9, ol, om, on, oo, gX, ao, op, oq, or, os, ot, ou int32
	var gY, ap, ov, ow, gZ, dX, g0, ox, dY, oy, oz, ba, dZ, g1, oA, g2 int32
	var d0, oB, oC, oD, oE, oF, d1, g3, g4, d2, g5, g6, cA, d3, oG, d4 int32
	var oH, bb, d5, g7, d6, g8, oI, g9, d7, d8, oJ, oK, oL, oM, oN, b5 int32
	var ha, hb, hc, d9, hd, he, cB, hf, ea, oO, hg, hh, cC, b6, R, hi int32
	var hj, oP, cD, oQ, oR, eb, oS, hk, hl, oT, oU, ec, oV, oW, bc, ed int32
	var hm, oX, hn, ee, oY, oZ, o0, o1, o2, ho, o3, o4, o5, o6, hp, aq int32
	var o7, o8, hq, hr, hs, o9, ar, pa, pb, cE, pc, q, pd, pe, pf, pg int32
	var ph, pi, pj, pk, pl, ht, as, pm, pn, po, pp, hu, at, pq, pr, ps int32
	var pt, hv, au, pu, pv, pw, px, hw, av, py, pz, pA, pB, hx, aw, pC int32
	var pD, f, hy, hz, hA, pE, pF, hB, ax, pG, pH, pI, pJ, hC, ay, pK int32
	var pL, hD, pM, cF, pN, r, pO, pP, pQ, pR, pS, pT, pU, bd, bR, hE int32
	var hF, hG, ef, b, cG, b7, j, eg, eh, d, G, ei, ej, ek, cH, b8 int32
	var el, F, c, bS, hH, B, A, em, bT, hI, en, eo, be, hJ, ep, pV int32
	var aa, pW, pX, pY, hK, az, pZ, p0, hL, eq, p1, hM, bU, p2, bf, bg int32
	var bh, p3, cI, p4, s, p5, p6, p7, p8, p9, qa, qb, bV, qc, bi, er int32
	var bj, qd, cJ, qe, t, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, es int32
	var b9, qp, hN, qq, bW, qr, bk, bl, bm, qs, qt, et, qu, qv, bn, eu int32
	var hO, qw, hP, ev, qx, qy, qz, qA, qB, hQ, hR, ew, hS, ex, hT, hU int32
	var hV, qC, ey, bo, qD, qE, hW, S, cK, qF, hX, cL, ca, qG, qH, qI int32
	var hY, qJ, qK, hZ, qL, ab, qM, qN, qO, h0, aA, qP, qQ, bX, qR, bp int32
	var ez, bq, qS, n, qT, qU, qV, qW, qX, qY, qZ, q0, h1, aB, q1, q2 int32
	var q3, q4, q5, h2, q6, q7, q8, q9, ra, h3, rb, rc, rd, re, rf, rg int32
	var rh, ri, rj, rk, h4, rl, rm, rn, ro, h5, rp, rq, rr, rs, rt, ru int32
	var rv, rw, h6, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, J, eA, ac int32
	var cb, cM, eB, h7, h8, rH, rI, rJ, eC, h9, ia, rK, ib, rL, rM, rN int32
	var ic, rO, rP, br, rQ, rR, rS, rT, id, aC, rU, rV, ie, eD, ig, rW int32
	var eE, rX, rY, bs, eF, ih, rZ, ii, eG, r0, r1, r2, r3, r4, eH, ij int32
	var ik, eI, il, im, cN, eJ, r5, eK, r6, bt, eL, in, eM, io, r7, ip int32
	var eN, eO, r8, r9, sa, sb, sc, cc, iq, ir, is, eP, it, iu, cO, iv int32
	var eQ, sd, iw, ix, cP, cd, T, iy, iz, se, cQ, sf, sg, eR, sh, iA int32
	var iB, si, sj, eS, sk, sl, bu, eT, iC, sm, iD, eU, sn, so, sp, sq int32
	var sr, iE, ss, st, su, sv, iF, aD, sw, sx, iG, iH, iI, sy, aE, sz int32
	var sA, cR, sB, u, sC, sD, sE, sF, sG, sH, sI, sJ, sK, iJ, aF, sL int32
	var sM, sN, sO, sP, sQ, sR, iK, aG, sS, sT, g, iL, iM, iN, sU, sV int32
	var iO, aH, sW, sX, sY, sZ, iP, aI, s0, s1, iQ, s2, cS, s3, v, s4 int32
	var s5, s6, s7, s8, s9, ta, tb, tc, iR, aJ, td, te, iS, tf, tg, th int32
	var iT, aK, ti, tj, tk, eV, tl, tm, bv, eW, iU, tn, iV, eX, to, tp int32
	var tq, tr, ts, iW, iX, eY, iY, eZ, iZ, i0, i1, tt, e0, bw, tu, tv int32
	var i2, U, cT, tw, i3, cU, ce, tx, ty, tz, i4, tA, tB, i5, tC, ad int32
	var tD, tE, tF, i6, aL, tG, tH, bY, tI, bx, e1, by, tJ, C, tK, tL int32
	var tM, tN, tO, tP, i7, aM, tQ, tR, tS, tT, tU, i8, tV, tW, tX, tY int32
	var tZ, i9, t0, t1, t2, t3, t4, t5, ja, t6, t7, t8, t9, ua, ub, uc int32
	var ud, ue, uf, jb, ug, uh, ui, uj, uk, ul, um, un, uo, up, K, e2 int32
	var ae, cf, cV, e3, jc, jd, uq, ur, us, e4, je, jf, ut, jg, uu, uv int32
	var uw, jh, ux, uy, bz, uz, uA, uB, uC, uD, uE, ji, aN, uF, uG, jj int32
	var e5, jk, uH, e6, uI, uJ, bA, e7, jl, uK, jm, e8, uL, uM, uN, uO int32
	var uP, e9, jn, jo, fa, jp, jq, cW, fb, uQ, fc, uR, bB, fd, jr, fe int32
	var js, uS, jt, ff, fg, uT, uU, uV, uW, uX, cg, ju, jv, jw, fh, jx int32
	var jy, cX, jz, fi, uY, jA, jB, cY, ch, V, jC, jD, uZ, cZ, u0, u1 int32
	var fj, u2, jE, jF, u3, u4, fk, u5, u6, bC, fl, jG, u7, jH, fm, u8 int32
	var u9, va, vb, vc, jI, vd, ve, vf, vg, jJ, aO, vh, vi, jK, jL, jM int32
	var vj, aP, vk, vl, c0, vm, w, vn, vo, vp, vq, vr, vs, vt, vu, vv int32
	var jN, aQ, vw, vx, vy, vz, jO, aR, vA, vB, o, jP, jQ, jR, vC, vD int32
	var jS, aS, vE, vF, vG, vH, jT, aT, vI, vJ, jU, vK, jV, vL, bZ, vM int32
	var bD, bE, bF, vN, vO, fn, vP, vQ, bG, fo, jW, vR, jX, fp, vS, vT int32
	var vU, vV, vW, jY, jZ, fq, j0, fr, j1, j2, j3, vX, fs, bH, vY, vZ int32
	var j4, W, c1, v0, j5, c2, ci, v1, v2, v3, j6, v4, v5, j7, v6, af int32
	var v7, v8, v9, j8, aU, wa, wb, b0, wc, bI, ft, bJ, wd, D, we, wf int32
	var wg, wh, wi, wj, j9, aV, wk, wl, wm, wn, wo, ka, wp, wq, wr, ws int32
	var wt, kb, wu, wv, ww, wx, wy, wz, kc, wA, wB, wC, wD, wE, wF, wG int32
	var wH, wI, wJ, kd, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, L, fu int32
	var ag, cj, c3, fv, ke, kf, wU, wV, wW, fw, kg, kh, wX, ki, wY, wZ int32
	var w0, kj, w1, w2, bK, w3, w4, w5, w6, w7, w8, kk, aW, w9, xa, kl int32
	var fx, km, xb, fy, xc, xd, bL, fz, kn, xe, ko, fA, xf, xg, xh, xi int32
	var xj, fB, kp, kq, fC, kr, ks, c4, fD, xk, fE, xl, bM, fF, kt, fG int32
	var ku, xm, kv, fH, fI, xn, xo, xp, xq, xr, ck, kw, kx, ky, fJ, kz int32
	var kA, c5, kB, fK, xs, kC, kD, c6, cl, X, kE, kF, xt, c7, xu, xv int32
	var fL, xw, kG, kH, xx, xy, fM, xz, xA, bN, fN, kI, xB, kJ, fO, xC int32
	var xD, xE, xF, xG, kK, xH, xI, xJ, xK, kL, aX, xL, xM, kM, kN, kO int32
	var xN, aY, xO, xP, c8, xQ, x, xR, xS, xT, xU, xV, xW, xX, xY, xZ int32
	var kP, aZ, x0, x1, x2, x3, kQ, a0, x4, x5, p, kR, kS, kT, x6, x7 int32
	var kU, a1, x8, x9, ya, yb, kV, a2, yc, yd, kW, cm, c9, da, db, cn int32
	var dc, dd, de, df, dg, dh, di, dj, dk, co, dl, dm, kX, dn, cp, kY int32
	var kZ, k0, fP, k1, k2, k3, k4, k5, k6, k7, k8, k9, fQ, la, lb, lc int32
	var fR, fS, fT, fU, k, fV, fW, fX, do, fY, dp, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, dq, f8, ld, ye, yf, yg, yh, yi, yj, yk, yl, ym int32
	var yn, yo, dr, yp, y, yq, yr, ys, yt, yu, yv, yw, ds, yx, dt, yy int32
	var z, yz, yA, yB, yC, yD, yE, yF, a3 int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, du, lo, lp, lq, lr, ls int64
	var lt, lu, lv, lw, dv, lx, ly, lz, dw, lA, lB, dx, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, dy, lK, lL, lM, lN, lO, lP, dz, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, dA, l6, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, mg, mh, dB, mi, mj, mk, ml, mm, mn, yG, yH, yI, yJ, yK, yL int64
	var dC, mo, mp, dD, mq, mr int64
	cq = 0
	ms = m.G0
	cr = ms - 272
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = l5
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = cq
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cq
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f9) < uint32(dE) {
		goto af
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ga == -1 {
		goto ag
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	mt = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch mt {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bO)+304))
	my = *(*int32)(unsafe.Add(a, uint32(bO)+308))
	if dF != my {
		goto aj
	}
	dH = dF
	dI = 0
	dJ = 1
t:
	gh = 2
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	mF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gi = l0
	gj = cs
	e = l2
	dK = cs
	gk = l4
	gl = l5
	E = cr
	ct = dE
	dL = f9
	i = ga
	bP = bO
	dM = dH
	b1 = dI
	cu = dJ
	cv = base.B2i32(gb != gh) & base.B2i32(gb&1 == cs)
	gm = l5 << (uint(gh) % 32)
	gn = mE
	N = mF
	cw = dE
	gp = cq
ak:
	if gj != 0 {
		goto u
	}
	if cu&base.B2i32(uint32(ct) < uint32(cw)) != 0 {
		a3 = E
		goto j
	}
	gq = 0
	if cv|base.B2i32(dK == gq) == gq {
		a3 = E
		goto j
	}
	if b1 == 0 {
		goto u
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b1)))
	gr = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(gr)+20))
	m.T0[mI].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, E+16, mG+(mH+-1)&-8+8, N, i, cw, dL)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if mJ != 1 {
		a3 = E
		goto j
	}
	mK = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h = mK
al:
	if cu&base.B2i32(h != ct) != 0 {
		goto s
	}
	gs = 0
	if cv|base.B2i32(dK == gs) == gs {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+104))
	b2 = O - ai
	if uint32(O) < uint32(ai) {
		goto am
	}
	mL = *(*int32)(unsafe.Add(a, uint32(e)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN != mM {
		goto v
	}
	mN = m.G0
	a4 = mN - 16
	m.G0 = a4
	dO = 4
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gu = gt << 1
	if uint32(dO) < uint32(gu) {
		goto an
	}
	dP = dO
ao:
	Fn3157(m, a4+dO, gt, mO, dP, 4, 12)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if mP != 1 {
		goto ap
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, mQ, mR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = a3 + 272
	return
w:
	dH = gg
	dI = 0
	dJ = 1
	goto t
ag:
	gf = m.G1
	mC = m.G0
	ah = mC - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = gf + 207779
	mD = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+28)) = uint16(mD)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = gf + 530440
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 12
	Fn2772(m, ah+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	a3 = cr
	goto j
aj:
	gd = 0
	mz = m.G1
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if mA == 255 {
		goto aq
	}
	dG = l1 + 4
ar:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+12)))
	if mB == 2 {
		goto as
	}
	ge = dG
at:
	dH = dF
	dI = ge
	dJ = gd
	goto t
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	a3 = cr
	goto j
ai:
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(bO)+348))
	if uint32(mv) <= uint32(gc) {
		goto au
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bO)+344))
	mx = *(*int32)(unsafe.Add(a, uint32(mw+gc<<2)))
	gg = mx
	goto w
ah:
	mu = *(*int32)(unsafe.Add(a, uint32(bO)+304))
	gg = mu
	goto w
aq:
	dG = mz + 207452
	goto ar
as:
	ge = gd
	goto at
av:
	ds = 0
	yx = m.G1
	dt = yx + 531464
	yy = m.G0
	z = yy - 32
	m.G0 = z
	if uint32(bR) < uint32(ds) {
		goto aw
	}
	if uint32(bR) < uint32(bd) {
		goto ax
	}
	yz = m.G2
	dD = base.I64_extend_i32_u(yz+32) << 32
	if uint32(ds) <= uint32(bd) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dD | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dD | base.I64_extend_i32_u(z+8)
	yA = m.G1
	Fn217(m, yA+1206, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	yo = m.G1
	dr = yo + 531384
	yp = m.G0
	y = yp - 32
	m.G0 = y
	if uint32(bZ) < uint32(bD) {
		goto aA
	}
	if uint32(bZ) < uint32(bF) {
		goto aB
	}
	yq = m.G2
	dC = base.I64_extend_i32_u(yq+32) << 32
	if uint32(bD) <= uint32(bF) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dC | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dC | base.I64_extend_i32_u(y+8)
	yr = m.G1
	Fn217(m, yr+1206, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h = cw
	goto al
s:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bR) < uint32(bd) {
		goto av
	}
	hE = 2
	hF = h + 1
	hG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ef = gi
	b = e
	cG = gk
	b7 = gl
	j = E
	eg = ct
	eh = dL
	d = i
	G = bP
	ei = dM
	ej = b1
	ek = cu
	cH = cv
	b8 = gm
	el = gn
	F = N
	c = hF
	bS = h
	hH = hG + bd<<(uint(hE)%32)
	B = N + hF
	A = N + h
	em = hG
	bT = h + hE
	hI = 0
	en = gp
aD:
	if em == hH {
		cm = ef
		c9 = b
		da = cG
		db = b7
		cn = j
		dc = eg
		dd = eh
		de = d
		df = G
		dg = ei
		dh = ej
		di = ek
		dj = cH
		dk = b8
		co = el
		dl = F
		dm = c
		kX = bS
		dn = en
		goto aE
	}
	eo = em
aF:
	be = *(*int32)(unsafe.Add(a, uint32(eo)))
	hJ = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(hJ) <= uint32(be) {
		goto aG
	}
	ep = eo + 4
	pV = *(*int32)(unsafe.Add(a, uint32(G)+332))
	aa = pV + be*20
	pW = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch pW {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3, 4, 5, 6, 7:
		goto i
	case 8:
		goto aJ
	}
	if uint32(bS) < uint32(d) {
		goto aK
	}
i:
	if ep != hH {
		eo = ep
		goto aF
	}
	cm = ef
	c9 = b
	da = cG
	db = b7
	cn = j
	dc = eg
	dd = eh
	de = d
	df = G
	dg = ei
	dh = ej
	di = ek
	dj = cH
	dk = b8
	co = el
	dl = F
	dm = c
	kX = bS
	dn = en
aE:
	if hI&1 == 0 {
		goto aL
	}
	cp = cm
	kY = c9
	kZ = da
	k0 = db
	fP = cn
	k1 = dc
	k2 = dd
	k3 = de
	k4 = df
	k5 = dg
	k6 = dh
	k7 = di
	k8 = dj
	k9 = dk
	fQ = co
	la = dl
	lb = dm
	lc = kX
	fR = dn
aM:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fR
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fS
	if fQ&fS != 0 {
		a3 = fP
		goto j
	}
	fU = cp
	k = kY
	fV = fS
	fW = kZ
	fX = k0
	do = fP
	fY = k1
	dp = k2
	fZ = k3
	f0 = k4
	f1 = k5
	f2 = k6
	f3 = k7
	f4 = k8
	f5 = k9
	f6 = fQ
	f7 = la
	dq = lb
	f8 = fR
x:
	yG = *(*int64)(unsafe.Add(a, uint32(k)+12))
	yH = *(*int64)(unsafe.Add(a, uint32(k)+60))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = yH
	*(*int64)(unsafe.Add(a, uint32(k)+60)) = yG
	yI = *(*int64)(unsafe.Add(a, uint32(k)+20))
	yJ = *(*int64)(unsafe.Add(a, uint32(k)+68))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = yJ
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = yI
	yK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	yL = *(*int64)(unsafe.Add(a, uint32(k)+76))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = yL
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = yK
	ld = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ld
	ye = *(*int32)(unsafe.Add(a, uint32(k)+88))
	yf = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = yf
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ye
	yg = *(*int32)(unsafe.Add(a, uint32(k)+92))
	yh = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = yh
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = yg
	yi = *(*int32)(unsafe.Add(a, uint32(k)+96))
	yj = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = yj
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = yi
	yk = *(*int32)(unsafe.Add(a, uint32(k)+100))
	yl = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = yl
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = yk
	ym = *(*int32)(unsafe.Add(a, uint32(k)+104))
	yn = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = yn
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = ym
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = 0
	if uint32(dp) < uint32(dq) {
		a3 = do
		goto j
	}
	gi = fU
	gj = ld
	e = k
	dK = fV
	gk = fW
	gl = fX
	E = do
	ct = fY
	dL = dp
	i = fZ
	bP = f0
	dM = f1
	b1 = f2
	cu = f3
	cv = f4
	gm = f5
	gn = f6
	N = f7
	cw = dq
	gp = f8
	goto ak
am:
	pM = m.G1
	cF = pM + 531352
	pN = m.G0
	r = pN - 32
	m.G0 = r
	if uint32(O) < uint32(b2) {
		goto aN
	}
	if uint32(O) < uint32(O) {
		goto aO
	}
	pO = m.G2
	dv = base.I64_extend_i32_u(pO+32) << 32
	if uint32(b2) <= uint32(O) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dv | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dv | base.I64_extend_i32_u(r+8)
	pP = m.G1
	Fn217(m, pP+1206, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = mT + dN*12
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = dM
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	dQ = dN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dQ
	if dQ == gw {
		goto s
	}
	gx = 2
	dR = mL + b2<<(uint(gx)%32)
	gy = ai << (uint(gx) % 32)
	gz = h + 1
	P = N + h
	gA = -1
	H = h + gA
	a5 = N + H
	gB = dQ
aQ:
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gC
	mU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = mU + gC*12
	a6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(dS)))
	if mV != 1 {
		goto aR
	}
	if uint32(ai) <= uint32(a6) {
		goto aS
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	*(*int32)(unsafe.Add(a, uint32(dR+a6<<2))) = mW
c:
	hD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hD == 0 {
		goto s
	}
	gB = hD
	goto aQ
an:
	dP = gu
	goto ao
ap:
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mS
	m.G0 = a4 + 16
	goto v
aS:
	pI = m.G1
	pJ = m.G0
	hC = 32
	ay = pJ - hC
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a6
	pK = m.G2
	lw = base.I64_extend_i32_u(pK+hC) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = lw | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = lw | base.I64_extend_i32_u(ay+12)
	pL = m.G1
	Fn217(m, pL+1375, ay+16, pI+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a6
	gD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(gD) <= uint32(a6) {
		hz = gD
		hA = a6
		goto y
	}
	Q = a6
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gE = Q << 2
	cy = *(*int32)(unsafe.Add(a, uint32(mX+gE)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(b3) <= uint32(cy) {
		goto aU
	}
	if uint32(cx) <= uint32(cy) {
		goto aV
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY+cy<<2)))
	if mZ == Q {
		goto c
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b3
	if uint32(cx) <= uint32(b3) {
		goto aW
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(m0+b3<<2))) = Q
	gF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(gF) <= uint32(Q) {
		goto aX
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(m1+gE))) = b3
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = m2 + 1
	gG = *(*int32)(unsafe.Add(a, uint32(bP)+336))
	if uint32(gG) <= uint32(Q) {
		goto aY
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bP)+332))
	Y = m3 + Q*20
	m4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch m4 {
	default:
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	case 6:
		goto a2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a7 = m9 * Q
	dT = *(*int32)(unsafe.Add(a, uint32(e)+56))
	a8 = a7 + dT
	if uint32(a8) < uint32(a7) {
		goto z
	}
	if uint32(bQ) < uint32(a8) {
		goto z
	}
	if dT != ai {
		goto a3
	}
	if gy == 0 {
		goto c
	}
	na = *(*int32)(unsafe.Add(a, uint32(e)+44))
	base.MemoryCopy(m, na+a7<<2, dR, gy)
	goto c
y:
	pE = m.G1
	pF = m.G0
	hB = 32
	ax = pF - hB
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = hz
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = hA
	pG = m.G2
	lv = base.I64_extend_i32_u(pG+hB) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = lv | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = lv | base.I64_extend_i32_u(ax+12)
	pH = m.G1
	Fn217(m, pH+1375, ax+16, pE+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	hz = hy
	hA = f
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f
	hy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(f) < uint32(hy) {
		Q = f
		goto aT
	}
	goto a4
aX:
	pA = m.G1
	pB = m.G0
	hx = 32
	aw = pB - hx
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Q
	pC = m.G2
	lu = base.I64_extend_i32_u(pC+hx) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = lu | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = lu | base.I64_extend_i32_u(aw+12)
	pD = m.G1
	Fn217(m, pD+1375, aw+16, pA+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	pw = m.G1
	px = m.G0
	hw = 32
	av = px - hw
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = H
	py = m.G2
	lt = base.I64_extend_i32_u(py+hw) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = lt | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = lt | base.I64_extend_i32_u(av+12)
	pz = m.G1
	Fn217(m, pz+1375, av+16, pw+529336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ps = m.G1
	pt = m.G0
	hv = 32
	au = pt - hv
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = H
	pu = m.G2
	ls = base.I64_extend_i32_u(pu+hv) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = ls | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = ls | base.I64_extend_i32_u(au+12)
	pv = m.G1
	Fn217(m, pv+1375, au+16, ps+529288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	po = m.G1
	pp = m.G0
	hu = 32
	at = pp - hu
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	pq = m.G2
	lr = base.I64_extend_i32_u(pq+hu) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = lr | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = lr | base.I64_extend_i32_u(at+12)
	pr = m.G1
	Fn217(m, pr+1375, at+16, po+529304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	pk = m.G1
	pl = m.G0
	ht = 32
	as = pl - ht
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dT
	pm = m.G2
	lq = base.I64_extend_i32_u(pm+ht) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = lq | base.I64_extend_i32_u(as+12)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = lq | base.I64_extend_i32_u(as+8)
	pn = m.G1
	Fn217(m, pn+33113, as+16, pk+530504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pb = m.G1
	cE = pb + 531384
	pc = m.G0
	q = pc - 32
	m.G0 = q
	if uint32(bQ) < uint32(a7) {
		goto a8
	}
	if uint32(bQ) < uint32(a8) {
		goto a9
	}
	pd = m.G2
	du = base.I64_extend_i32_u(pd+32) << 32
	if uint32(a7) <= uint32(a8) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = du | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = du | base.I64_extend_i32_u(q+8)
	pe = m.G1
	Fn217(m, pe+1206, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cx
	hq = m.G2
	lm = 32
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = base.I64_extend_i32_u(hq+359)<<(uint(lm)%64) | base.I64_extend_i32_u(E+4)
	ln = base.I64_extend_i32_u(hq+39) << (uint(lm) % 64)
	hr = 12
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ln | base.I64_extend_i32_u(E+hr)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ln | base.I64_extend_i32_u(E+8)
	hs = m.G1
	o9 = m.G0
	ar = o9 - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hs + 1936
	pa = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+28)) = uint16(pa)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = hs + 531480
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ar + hr
	Fn2772(m, ar+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	o5 = m.G1
	o6 = m.G0
	hp = 32
	aq = o6 - hp
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cy
	o7 = m.G2
	ll = base.I64_extend_i32_u(o7+hp) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = ll | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ll | base.I64_extend_i32_u(aq+12)
	o8 = m.G1
	Fn217(m, o8+1375, aq+16, o5+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if h == 0 {
		f = l
		goto a
	}
	goto c
bc:
	o3 = m.G1
	o4 = m.G1
	Fn296(m, o4+76355, 43, o3+530488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	oT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(e)))
	if ec != oV {
		goto A
	}
	oW = m.G0
	bc = oW - 16
	m.G0 = bc
	ed = 4
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	oX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hn = hm << 1
	if uint32(ed) < uint32(hn) {
		goto bd
	}
	ee = ed
be:
	Fn3157(m, bc+ed, hm, oX, ee, 4, 12)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if oY != 1 {
		goto bf
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn257(m, oZ, o0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if g4 == 0 {
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	g6 = 2
	cA = g4 << (uint(g6) % 32)
	d3 = int32(uint32(cA+-4) >> (uint(g6) % 32))
	oG = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d3) <= uint32(oG-d4) {
		b5 = d4
		goto B
	}
	oH = m.G0
	bb = oH - 16
	m.G0 = bb
	d5 = d3 + d4
	if uint32(d3) <= uint32(d5) {
		goto bg
	}
	g7 = 0
	Fn257(m, g7, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(ai) <= uint32(dX) {
		f = gZ
		goto a
	}
	g0 = dR + dX<<2
	ox = *(*int32)(unsafe.Add(a, uint32(g0)))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(e)))
	if dY != oy {
		goto C
	}
	oz = m.G0
	ba = oz - 16
	m.G0 = ba
	dZ = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(e)))
	oA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = g1 << 1
	if uint32(dZ) < uint32(g2) {
		goto bh
	}
	d0 = dZ
bi:
	Fn3157(m, ba+dZ, g1, oA, d0, 4, 12)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if oB != 1 {
		goto bj
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, oC, oD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	l = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	switch base.I32_ctz(nb) {
	default:
		goto bb
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	case 4:
		goto bn
	case 5:
		goto bo
	case 6:
		goto bp
	case 7:
		goto bq
	case 8:
		goto br
	case 9:
		goto bs
	case 10:
		goto bt
	case 11:
		goto bu
	case 12:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 15:
		goto by
	case 16:
		goto bz
	case 17:
		goto bA
	}
aY:
	m5 = m.G1
	m6 = m.G0
	gH = 32
	aj = m6 - gH
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = Q
	m7 = m.G2
	le = base.I64_extend_i32_u(m7+gH) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = le | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = le | base.I64_extend_i32_u(aj+12)
	m8 = m.G1
	Fn217(m, m8+1375, aj+16, m5+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	if gK&1 == 0 {
		goto c
	}
	f = l
	goto a
bm:
	if h == i {
		f = l
		goto a
	}
	if uint32(i) <= uint32(h) {
		goto bC
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+352)))
	if or == os {
		f = l
		goto a
	}
	goto c
bl:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto bD
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+352)))
	if ol == om {
		f = l
		goto a
	}
	goto c
bA:
	ob = m.G0
	I = ob - 32
	m.G0 = I
	if uint32(i) <= uint32(h) {
		goto o
	}
	dU = N + h
	Z = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	if Z <= -1 {
		goto bE
	}
	gW = Z & 255
bF:
	oj = Fn3155(m, gW)
	a = m.M
	a9 = oj&255 ^ 1
k:
	m.G0 = I + 32
	if a9&255 != 0 {
		f = l
		goto a
	}
	goto c
bz:
	oa = Fn3151(m, N, i, h)
	a = m.M
	if oa&255 != 0 {
		f = l
		goto a
	}
	goto c
by:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+207168+n8))))
	if n9 == 0 {
		f = l
		goto a
	}
	goto c
bx:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto a5
	}
	n4 = m.G1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n4+207168+n5))))
	if n6 == 0 {
		f = l
		goto a
	}
	goto c
bw:
	n3 = Fn3150(m, N, i, h)
	a = m.M
	if n3&255 != 0 {
		f = l
		goto a
	}
	goto c
bv:
	n2 = Fn3149(m, N, i, h)
	a = m.M
	if n2&255 != 0 {
		f = l
		goto a
	}
	goto c
bu:
	if h == 0 {
		goto c
	}
	if uint32(i) <= uint32(H) {
		goto a6
	}
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nW+207168+nX))))
	if uint32(i) <= uint32(h) {
		gQ = 1
		goto bG
	}
	nZ = m.G1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ+207168+n0))))
	gQ = n1 ^ 1
bG:
	if nY&1 == 0 {
		goto c
	}
	if gQ&1 != 0 {
		f = l
		goto a
	}
	goto c
bt:
	if h != 0 {
		goto bH
	}
	if i == 0 {
		goto c
	}
	nO = m.G1
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	gO = E + 16
	base.MemoryCopy(m, gO, nO+207168, int32(256))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(nP+gO))))
	if nQ != 0 {
		f = l
		goto a
	}
	goto c
bs:
	nN = Fn3148(m, N, i, h)
	a = m.M
	if nN&255 != 0 {
		f = l
		goto a
	}
	goto c
br:
	nM = Fn3147(m, N, i, h)
	a = m.M
	if nM&255 != 0 {
		f = l
		goto a
	}
	goto c
bq:
	if h == 0 {
		goto bI
	}
	if uint32(i) <= uint32(H) {
		goto bJ
	}
	nA = m.G1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(nA+207168+nB))))
	if uint32(i) <= uint32(h) {
		goto bK
	}
	nC = m.G1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(nC+207168+nD))))
	if gM&255 == nE {
		f = l
		goto a
	}
	goto c
bp:
	if h == 0 {
		goto bL
	}
	if uint32(i) <= uint32(H) {
		goto bM
	}
	no = m.G1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(no+207168+np))))
	if uint32(i) <= uint32(h) {
		goto bB
	}
	nq = m.G1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nq+207168+nr))))
	if gK&255 != ns {
		f = l
		goto a
	}
	goto c
bo:
	if h == i {
		f = l
		goto a
	}
	if uint32(i) <= uint32(h) {
		goto bN
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch ni + -10 {
	case 0:
		goto bO
	default:
		goto c
	case 3:
		f = l
		goto a
	}
bn:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto bP
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	switch nc + -10 {
	case 0:
		f = l
		goto a
	default:
		goto c
	case 3:
		goto bQ
	}
bk:
	if h == i {
		f = l
		goto a
	}
	goto c
bQ:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if nh != 10 {
		f = l
		goto a
	}
	goto c
bP:
	nd = m.G1
	ne = m.G0
	gI = 32
	ak = ne - gI
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = H
	nf = m.G2
	lf = base.I64_extend_i32_u(nf+gI) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = lf | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = lf | base.I64_extend_i32_u(ak+12)
	ng = m.G1
	Fn217(m, ng+1375, ak+16, nd+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if h == 0 {
		f = l
		goto a
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(P+gA))))
	if nn != 13 {
		f = l
		goto a
	}
	goto c
bN:
	nj = m.G1
	nk = m.G0
	gJ = 32
	al = nk - gJ
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	nl = m.G2
	lg = base.I64_extend_i32_u(nl+gJ) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = lg | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = lg | base.I64_extend_i32_u(al+12)
	nm = m.G1
	Fn217(m, nm+1375, al+16, nj+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	nw = m.G1
	nx = m.G0
	gL = 32
	am = nx - gL
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = H
	ny = m.G2
	lh = base.I64_extend_i32_u(ny+gL) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = lh | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = lh | base.I64_extend_i32_u(am+12)
	nz = m.G1
	Fn217(m, nz+1375, am+16, nw+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if uint32(i) <= uint32(h) {
		goto c
	}
	nt = m.G1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(nt+207168+nu))))
	if nv != 0 {
		f = l
		goto a
	}
	goto c
bK:
	if gM&1 == 0 {
		f = l
		goto a
	}
	goto c
bJ:
	nI = m.G1
	nJ = m.G0
	gN = 32
	an = nJ - gN
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = H
	nK = m.G2
	li = base.I64_extend_i32_u(nK+gN) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = li | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = li | base.I64_extend_i32_u(an+12)
	nL = m.G1
	Fn217(m, nL+1375, an+16, nI+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	nF = m.G1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(nF+207168+nG))))
	if nH == 0 {
		f = l
		goto a
	}
	goto c
bH:
	if uint32(i) <= uint32(H) {
		goto a7
	}
	if uint32(i) <= uint32(h) {
		goto c
	}
	nR = m.G1
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	gP = nR + 207168
	base.MemoryCopy(m, E+16, gP, int32(256))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(gP+nT))))
	if nU != 0 {
		goto c
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(E+16+nS))))
	if nV&1 != 0 {
		f = l
		goto a
	}
	goto c
o:
	a9 = 1
	goto k
bR:
	ok = m.G1
	Fn247(m, ok+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	b4 = 0
	if uint32(Z) < 4294967232 {
		a9 = b4
		goto k
	}
	cz = i - h
	if 4294967264 <= uint32(Z) {
		goto bS
	}
	dV = 2
bT:
	if uint32(dV) <= uint32(cz) {
		gS = dV
		goto D
	}
	a9 = b4
	goto k
D:
	Fn462(m, I+12, dU, gS)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if oc != 0 {
		a9 = b4
		goto k
	}
	od = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if od == 0 {
		goto bU
	}
	if 4294967264 <= uint32(Z) {
		goto bV
	}
	dW = 2
bW:
	if uint32(dW) <= uint32(cz) {
		gU = dW
		goto E
	}
	goto o
bX:
	if 4294967287 < uint32(Z) {
		a9 = b4
		goto k
	}
	gR = 4
	if uint32(cz) < uint32(gR) {
		a9 = b4
		goto k
	}
	gS = gR
	goto D
bS:
	if 4294967280 <= uint32(Z) {
		goto bX
	}
	dV = 3
	goto bT
E:
	Fn462(m, I+12, dU, gU)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if of != 0 {
		goto o
	}
	gV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	og = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = gV + og
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = gV
	Fn3156(m, I, I+24)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(I)))
	if oh != 1 {
		goto bR
	}
	oi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gW = oi
	goto bF
bY:
	if 4294967287 < uint32(Z) {
		goto o
	}
	gT = 4
	if uint32(cz) < uint32(gT) {
		goto o
	}
	gU = gT
	goto E
bV:
	if 4294967280 <= uint32(Z) {
		goto bY
	}
	dW = 3
	goto bW
bU:
	oe = m.G1
	Fn247(m, oe+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	on = m.G1
	oo = m.G0
	gX = 32
	ao = oo - gX
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = H
	op = m.G2
	lj = base.I64_extend_i32_u(op+gX) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = lj | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = lj | base.I64_extend_i32_u(ao+12)
	oq = m.G1
	Fn217(m, oq+1375, ao+16, on+529256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ot = m.G1
	ou = m.G0
	gY = 32
	ap = ou - gY
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	ov = m.G2
	lk = base.I64_extend_i32_u(ov+gY) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = lk | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = lk | base.I64_extend_i32_u(ap+12)
	ow = m.G1
	Fn217(m, ow+1375, ap+16, ot+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = oF + dY*12
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dX
	g3 = 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = g3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dY + g3
	if gz == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = gz
	f = gZ
	goto a
bh:
	d0 = g2
	goto bi
bj:
	oE = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = oE
	m.G0 = ba + 16
	goto C
B:
	if cA != 4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b5
	f = g5
	goto a
b0:
	oN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = oN
	goto B
bg:
	d6 = 4
	g8 = *(*int32)(unsafe.Add(a, uint32(e)))
	oI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g9 = g8 << 1
	if uint32(d5) < uint32(g9) {
		goto b1
	}
	d7 = d5
b2:
	if uint32(d7) < uint32(d6) {
		goto b3
	}
	d8 = d7
b4:
	Fn3157(m, bb+d6, g8, oI, d8, 4, 12)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if oJ != 1 {
		goto b5
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn257(m, oK, oL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	d7 = g9
	goto b2
b3:
	d8 = d6
	goto b4
b5:
	oM = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = oM
	m.G0 = bb + 16
	goto b0
bZ:
	ha = d2 + cA
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hc = cA + -8
	d9 = (int32(uint32(hc)>>2) + 1) & 3
	if d9 != 0 {
		goto b6
	}
	hh = ha
	cC = b5
b7:
	if uint32(hc) < 12 {
		hl = cC
		goto b8
	}
	b6 = hh
	R = hb + cC*12
	hi = cC
b9:
	hj = 4
	oP = *(*int32)(unsafe.Add(a, uint32(b6+-4)))
	*(*int32)(unsafe.Add(a, uint32(R+hj))) = oP
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	oQ = *(*int32)(unsafe.Add(a, uint32(b6+-8)))
	*(*int32)(unsafe.Add(a, uint32(R+16))) = oQ
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cD
	oR = *(*int32)(unsafe.Add(a, uint32(b6+-12)))
	*(*int32)(unsafe.Add(a, uint32(R+28))) = oR
	*(*int32)(unsafe.Add(a, uint32(R+24))) = cD
	eb = b6 + -16
	oS = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(R+40))) = oS
	*(*int32)(unsafe.Add(a, uint32(R+36))) = cD
	hk = hi + hj
	if eb != d2+4 {
		b6 = eb
		R = R + 48
		hi = hk
		goto b9
	}
	hl = hk
b8:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hl
	f = g5
	goto a
b6:
	hd = 12
	he = ha
	cB = hb + b5*hd
	hf = d9 * hd
ca:
	ea = he + -4
	oO = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(cB+4))) = oO
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	hg = hf + -12
	if hg != 0 {
		he = ea
		cB = cB + 12
		hf = hg
		goto ca
	}
	hh = ea
	cC = b5 + d9
	goto b7
A:
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = o2 + ec*12
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = oT
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec + 1
	f = oU
	goto a
bd:
	ee = hn
	goto be
bf:
	o1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o1
	m.G0 = bc + 16
	goto A
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = du | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = du | base.I64_extend_i32_u(q+8)
	pj = m.G1
	Fn217(m, pj+1881, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	ph = m.G2
	lp = base.I64_extend_i32_u(ph+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = lp | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = lp | base.I64_extend_i32_u(q+8)
	pi = m.G1
	Fn217(m, pi+1881, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	pf = m.G2
	lo = base.I64_extend_i32_u(pf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = lo | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = lo | base.I64_extend_i32_u(q+8)
	pg = m.G1
	Fn217(m, pg+1824, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dv | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dv | base.I64_extend_i32_u(r+8)
	pU = m.G1
	Fn217(m, pU+1881, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	pS = m.G2
	ly = base.I64_extend_i32_u(pS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ly | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ly | base.I64_extend_i32_u(r+8)
	pT = m.G1
	Fn217(m, pT+1881, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	pQ = m.G2
	lx = base.I64_extend_i32_u(pQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = lx | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = lx | base.I64_extend_i32_u(r+8)
	pR = m.G1
	Fn217(m, pR+1824, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto az
aL:
	fT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if co&1 == 0 {
		fU = cm
		k = c9
		fV = fT
		fW = da
		fX = db
		do = cn
		fY = dc
		dp = dd
		fZ = de
		f0 = df
		f1 = dg
		f2 = dh
		f3 = di
		f4 = dj
		f5 = dk
		f6 = co
		f7 = dl
		dq = dm
		f8 = dn
		goto x
	}
	if fT != 0 {
		a3 = cn
		goto j
	}
	fU = cm
	k = c9
	fV = fT
	fW = da
	fX = db
	do = cn
	fY = dc
	dp = dd
	fZ = de
	f0 = df
	f1 = dg
	f2 = dh
	f3 = di
	f4 = dj
	f5 = dk
	f6 = co
	f7 = dl
	dq = dm
	f8 = dn
	goto x
aK:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(jV) < uint32(vK) {
		goto i
	}
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if uint32(vL) < uint32(jV) {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bD = vM * be
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bF = bD + bE
	if uint32(bF) < uint32(bD) {
		goto F
	}
	if uint32(bZ) < uint32(bF) {
		goto F
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(b)))
	if fn != vP {
		goto G
	}
	vQ = m.G0
	bG = vQ - 16
	m.G0 = bG
	fo = 4
	jW = *(*int32)(unsafe.Add(a, uint32(b)))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = jW << 1
	if uint32(fo) < uint32(jX) {
		goto cb
	}
	fp = fo
cc:
	Fn3157(m, bG+fo, jW, vR, fp, 4, 12)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if vS != 1 {
		goto cd
	}
	vT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn257(m, vT, vU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	tk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(b)))
	if eV != tl {
		goto H
	}
	tm = m.G0
	bv = tm - 16
	m.G0 = bv
	eW = 4
	iU = *(*int32)(unsafe.Add(a, uint32(b)))
	tn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iV = iU << 1
	if uint32(eW) < uint32(iV) {
		goto cf
	}
	eX = eW
cg:
	Fn3157(m, bv+eW, iU, tn, eX, 4, 12)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if to != 1 {
		goto ch
	}
	tp = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	tq = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Fn257(m, tp, tq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	if b7 != er {
		goto cj
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if b8 == 0 {
		goto ck
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, cG, tf+bi<<2, b8)
ck:
	if cH != 0 {
		em = ep
		hI = 1
		en = iS
		goto aD
	}
	cp = ef
	kY = b
	kZ = cG
	k0 = b7
	fP = j
	k1 = eg
	k2 = eh
	k3 = d
	k4 = G
	k5 = ei
	k6 = ej
	k7 = ek
	k8 = cH
	k9 = b8
	fQ = el
	la = F
	lb = c
	lc = bS
	fR = iS
	goto aM
cl:
	tb = m.G1
	tc = m.G0
	iR = 32
	aJ = tc - iR
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = eq
	td = m.G2
	lS = base.I64_extend_i32_u(td+iR) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = lS | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = lS | base.I64_extend_i32_u(aJ+12)
	te = m.G1
	Fn217(m, te+1375, aJ+16, tb+530904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if uint32(d) <= uint32(bS) {
		goto i
	}
	qm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	es = qn << 3
	b9 = qm + 5
cm:
	if es == 0 {
		goto i
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(b9+-1))))
	hN = qo & 255
	if uint32(hN) < uint32(qp) {
		goto i
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32(qq) < uint32(hN) {
		es = es + -8
		b9 = b9 + 8
		goto cm
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bk = qr * be
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm = bk + bl
	if uint32(bm) < uint32(bk) {
		goto I
	}
	if uint32(bW) < uint32(bm) {
		goto I
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b9+-5)))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(b)))
	if et != qu {
		goto J
	}
	qv = m.G0
	bn = qv - 16
	m.G0 = bn
	eu = 4
	hO = *(*int32)(unsafe.Add(a, uint32(b)))
	qw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hP = hO << 1
	if uint32(eu) < uint32(hP) {
		goto cn
	}
	ev = eu
co:
	Fn3157(m, bn+eu, hO, qw, ev, 4, 12)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if qx != 1 {
		goto cp
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn257(m, qy, qz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bi = qc * be
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = bi + er
	if uint32(bj) < uint32(bi) {
		goto cq
	}
	if uint32(bj) <= uint32(bV) {
		goto ci
	}
cq:
	qd = m.G1
	cJ = qd + 531384
	qe = m.G0
	t = qe - 32
	m.G0 = t
	if uint32(bV) < uint32(bi) {
		goto cr
	}
	if uint32(bV) < uint32(bj) {
		goto cs
	}
	qf = m.G2
	dx = base.I64_extend_i32_u(qf+32) << 32
	if uint32(bi) <= uint32(bj) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dx | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dx | base.I64_extend_i32_u(t+8)
	qg = m.G1
	Fn217(m, qg+1206, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if uint32(d) <= uint32(bS) {
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(hL) <= uint32(eq) {
		goto cl
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(p1+eq<<2)))
	if hM == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bf = p2 * be
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = bf + bg
	if uint32(bh) < uint32(bf) {
		goto cu
	}
	if uint32(bh) <= uint32(bU) {
		goto ce
	}
cu:
	p3 = m.G1
	cI = p3 + 531384
	p4 = m.G0
	s = p4 - 32
	m.G0 = s
	if uint32(bU) < uint32(bf) {
		goto cv
	}
	if uint32(bU) < uint32(bh) {
		goto cw
	}
	p5 = m.G2
	dw = base.I64_extend_i32_u(p5+32) << 32
	if uint32(bf) <= uint32(bh) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dw | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dw | base.I64_extend_i32_u(s+8)
	p6 = m.G1
	Fn217(m, p6+1206, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	pX = m.G1
	pY = m.G0
	hK = 32
	az = pY - hK
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = be
	pZ = m.G2
	lz = base.I64_extend_i32_u(pZ+hK) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = lz | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = lz | base.I64_extend_i32_u(az+12)
	p0 = m.G1
	Fn217(m, p0+1375, az+16, pX+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dw | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dw | base.I64_extend_i32_u(s+8)
	qb = m.G1
	Fn217(m, qb+1881, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	p9 = m.G2
	lB = base.I64_extend_i32_u(p9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = lB | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = lB | base.I64_extend_i32_u(s+8)
	qa = m.G1
	Fn217(m, qa+1881, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	p7 = m.G2
	lA = base.I64_extend_i32_u(p7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = lA | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = lA | base.I64_extend_i32_u(s+8)
	p8 = m.G1
	Fn217(m, p8+1824, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dx | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dx | base.I64_extend_i32_u(t+8)
	ql = m.G1
	Fn217(m, ql+1881, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	qj = m.G2
	lD = base.I64_extend_i32_u(qj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lD | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lD | base.I64_extend_i32_u(t+8)
	qk = m.G1
	Fn217(m, qk+1881, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	qh = m.G2
	lC = base.I64_extend_i32_u(qh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lC | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lC | base.I64_extend_i32_u(t+8)
	qi = m.G1
	Fn217(m, qi+1824, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	s2 = m.G1
	cS = s2 + 531384
	s3 = m.G0
	v = s3 - 32
	m.G0 = v
	if uint32(bW) < uint32(bk) {
		goto cy
	}
	if uint32(bW) < uint32(bm) {
		goto cz
	}
	s4 = m.G2
	dz = base.I64_extend_i32_u(s4+32) << 32
	if uint32(bk) <= uint32(bm) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bm
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dz | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dz | base.I64_extend_i32_u(v+8)
	s5 = m.G1
	Fn217(m, s5+1206, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hQ = qB + et*12
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = qs
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	ew = et + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ew
	if ew == hR {
		goto i
	}
	hS = 2
	ex = qt + bk<<(uint(hS)%32)
	hT = bl << (uint(hS) % 32)
	hU = ew
cB:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hV
	qC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = qC + hV*12
	bo = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(ey)))
	if qD != 1 {
		goto cC
	}
	if uint32(bl) <= uint32(bo) {
		goto cD
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ex+bo<<2))) = qE
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if iQ != 0 {
		hU = iQ
		goto cB
	}
	goto i
cn:
	ev = hP
	goto co
cp:
	qA = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qA
	m.G0 = bn + 16
	goto J
cD:
	sY = m.G1
	sZ = m.G0
	iP = 32
	aI = sZ - iP
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bo
	s0 = m.G2
	lP = base.I64_extend_i32_u(s0+iP) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = lP | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = lP | base.I64_extend_i32_u(aI+12)
	s1 = m.G1
	Fn217(m, s1+1375, aI+16, sY+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bo
	hW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hW) <= uint32(bo) {
		iM = hW
		iN = bo
		goto K
	}
	S = bo
cE:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hX = S << 2
	cL = *(*int32)(unsafe.Add(a, uint32(qF+hX)))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ca) <= uint32(cL) {
		goto cF
	}
	if uint32(cK) <= uint32(cL) {
		goto cG
	}
	qG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qH = *(*int32)(unsafe.Add(a, uint32(qG+cL<<2)))
	if qH == S {
		goto d
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ca
	if uint32(cK) <= uint32(ca) {
		goto cH
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(qI+ca<<2))) = S
	hY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hY) <= uint32(S) {
		goto cI
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(qJ+hX))) = ca
	qK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qK + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(hZ) <= uint32(S) {
		goto cJ
	}
	qL = *(*int32)(unsafe.Add(a, uint32(G)+332))
	ab = qL + S*20
	qM = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch qM {
	default:
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	qR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bp = qR * S
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bq = bp + ez
	if uint32(bq) < uint32(bp) {
		goto L
	}
	if uint32(bX) < uint32(bq) {
		goto L
	}
	if ez != bl {
		goto cO
	}
	if hT == 0 {
		goto d
	}
	qS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, qS+bp<<2, ex, hT)
	goto d
K:
	sU = m.G1
	sV = m.G0
	iO = 32
	aH = sV - iO
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = iN
	sW = m.G2
	lO = base.I64_extend_i32_u(sW+iO) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = lO | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = lO | base.I64_extend_i32_u(aH+12)
	sX = m.G1
	Fn217(m, sX+1375, aH+16, sU+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	iM = iL
	iN = g
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	iL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(g) < uint32(iL) {
		S = g
		goto cE
	}
	goto cP
cI:
	sQ = m.G1
	sR = m.G0
	iK = 32
	aG = sR - iK
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = hY
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = S
	sS = m.G2
	lN = base.I64_extend_i32_u(sS+iK) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = lN | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = lN | base.I64_extend_i32_u(aG+12)
	sT = m.G1
	Fn217(m, sT+1375, aG+16, sQ+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	sN = m.G1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(sN+207168+sO))))
	if sP != 0 {
		g = n
		goto b
	}
	goto d
cO:
	sJ = m.G1
	sK = m.G0
	iJ = 32
	aF = sK - iJ
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ez
	sL = m.G2
	lM = base.I64_extend_i32_u(sL+iJ) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = lM | base.I64_extend_i32_u(aF+12)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = lM | base.I64_extend_i32_u(aF+8)
	sM = m.G1
	Fn217(m, sM+33113, aF+16, sJ+530504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	sA = m.G1
	cR = sA + 531384
	sB = m.G0
	u = sB - 32
	m.G0 = u
	if uint32(bX) < uint32(bp) {
		goto cR
	}
	if uint32(bX) < uint32(bq) {
		goto cS
	}
	sC = m.G2
	dy = base.I64_extend_i32_u(sC+32) << 32
	if uint32(bp) <= uint32(bq) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bq
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dy | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dy | base.I64_extend_i32_u(u+8)
	sD = m.G1
	Fn217(m, sD+1206, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cK
	iG = m.G2
	lI = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(iG+359)<<(uint(lI)%64) | base.I64_extend_i32_u(j+4)
	lJ = base.I64_extend_i32_u(iG+39) << (uint(lI) % 64)
	iH = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = lJ | base.I64_extend_i32_u(j+iH)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = lJ | base.I64_extend_i32_u(j+8)
	iI = m.G1
	sy = m.G0
	aE = sy - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = iI + 1936
	sz = 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(sz)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = iI + 531480
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = aE + iH
	Fn2772(m, aE+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	su = m.G1
	sv = m.G0
	iF = 32
	aD = sv - iF
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cL
	sw = m.G2
	lH = base.I64_extend_i32_u(sw+iF) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = lH | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = lH | base.I64_extend_i32_u(aD+12)
	sx = m.G1
	Fn217(m, sx+1375, aD+16, su+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	if c == 0 {
		g = n
		goto b
	}
	goto d
cV:
	ss = m.G1
	st = m.G1
	Fn296(m, st+76355, 43, ss+530488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	si = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	sj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(b)))
	if eS != sk {
		goto M
	}
	sl = m.G0
	bu = sl - 16
	m.G0 = bu
	eT = 4
	iC = *(*int32)(unsafe.Add(a, uint32(b)))
	sm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = iC << 1
	if uint32(eT) < uint32(iD) {
		goto cW
	}
	eU = eT
cX:
	Fn3157(m, bu+eT, iC, sm, eU, 4, 12)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if sn != 1 {
		goto cY
	}
	so = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn257(m, so, sp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	ik = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ik == 0 {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	il = *(*int32)(unsafe.Add(a, uint32(eI)))
	im = 2
	cN = ik << (uint(im) % 32)
	eJ = int32(uint32(cN+-4) >> (uint(im) % 32))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(eJ) <= uint32(r5-eK) {
		cc = eK
		goto N
	}
	r6 = m.G0
	bt = r6 - 16
	m.G0 = bt
	eL = eJ + eK
	if uint32(eJ) <= uint32(eL) {
		goto cZ
	}
	in = 0
	Fn257(m, in, in)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if uint32(bl) <= uint32(eD) {
		g = ie
		goto b
	}
	ig = ex + eD<<2
	rW = *(*int32)(unsafe.Add(a, uint32(ig)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(b)))
	if eE != rX {
		goto O
	}
	rY = m.G0
	bs = rY - 16
	m.G0 = bs
	eF = 4
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = ih << 1
	if uint32(eF) < uint32(ii) {
		goto c0
	}
	eG = eF
c1:
	Fn3157(m, bs+eF, ih, rZ, eG, 4, 12)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if r0 != 1 {
		goto c2
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	r2 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn257(m, r1, r2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	n = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	switch base.I32_ctz(qT) {
	default:
		goto cU
	case 1:
		goto c3
	case 2:
		goto c4
	case 3:
		goto c5
	case 4:
		goto c6
	case 5:
		goto c7
	case 6:
		goto c8
	case 7:
		goto c9
	case 8:
		goto da
	case 9:
		goto db
	case 10:
		goto dc
	case 11:
		goto dd
	case 12:
		goto de
	case 13:
		goto df
	case 14:
		goto dg
	case 15:
		goto dh
	case 16:
		goto di
	case 17:
		goto dj
	}
cJ:
	qN = m.G1
	qO = m.G0
	h0 = 32
	aA = qO - h0
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = hZ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = S
	qP = m.G2
	lE = base.I64_extend_i32_u(qP+h0) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = lE | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = lE | base.I64_extend_i32_u(aA+12)
	qQ = m.G1
	Fn217(m, qQ+1375, aA+16, qN+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	if h2&1 == 0 {
		goto d
	}
	g = n
	goto b
c5:
	if c == d {
		g = n
		goto b
	}
	if uint32(d) <= uint32(c) {
		goto dl
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if rQ == rR {
		g = n
		goto b
	}
	goto d
dj:
	rG = m.G0
	J = rG - 32
	m.G0 = J
	if uint32(d) <= uint32(c) {
		goto p
	}
	eA = F + c
	ac = int32(*(*int8)(unsafe.Add(a, uint32(eA))))
	if ac <= -1 {
		goto dm
	}
	ic = ac & 255
dn:
	rO = Fn3155(m, ic)
	a = m.M
	br = rO&255 ^ 1
l:
	m.G0 = J + 32
	if br&255 != 0 {
		g = n
		goto b
	}
	goto d
di:
	rF = Fn3151(m, F, d, c)
	a = m.M
	if rF&255 != 0 {
		g = n
		goto b
	}
	goto d
dh:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	rC = m.G1
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(rC+207168+rD))))
	if rE == 0 {
		g = n
		goto b
	}
	goto d
dg:
	if c == 0 {
		g = n
		goto b
	}
	rz = m.G1
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(rz+207168+rA))))
	if rB == 0 {
		g = n
		goto b
	}
	goto d
df:
	ry = Fn3150(m, F, d, c)
	a = m.M
	if ry&255 != 0 {
		g = n
		goto b
	}
	goto d
de:
	rx = Fn3149(m, F, d, c)
	a = m.M
	if rx&255 != 0 {
		g = n
		goto b
	}
	goto d
dd:
	if c == 0 {
		goto d
	}
	rr = m.G1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(rr+207168+rs))))
	if uint32(d) <= uint32(c) {
		h6 = 1
		goto do
	}
	ru = m.G1
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(ru+207168+rv))))
	h6 = rw ^ 1
do:
	if rt&1 == 0 {
		goto d
	}
	if h6&1 != 0 {
		g = n
		goto b
	}
	goto d
dc:
	if c != 0 {
		goto dp
	}
	rj = m.G1
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	h4 = j + 16
	base.MemoryCopy(m, h4, rj+207168, int32(256))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(rk+h4))))
	if rl != 0 {
		g = n
		goto b
	}
	goto d
db:
	ri = Fn3148(m, F, d, c)
	a = m.M
	if ri&255 != 0 {
		g = n
		goto b
	}
	goto d
da:
	rh = Fn3147(m, F, d, c)
	a = m.M
	if rh&255 != 0 {
		g = n
		goto b
	}
	goto d
c9:
	if c == 0 {
		goto dq
	}
	q9 = m.G1
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q9+207168+ra))))
	if uint32(d) <= uint32(c) {
		goto dr
	}
	rb = m.G1
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(rb+207168+rc))))
	if h3&255 == rd {
		g = n
		goto b
	}
	goto d
c8:
	if c == 0 {
		goto cQ
	}
	q4 = m.G1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(q4+207168+q5))))
	if uint32(d) <= uint32(c) {
		goto dk
	}
	q6 = m.G1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q6+207168+q7))))
	if h2&255 != q8 {
		g = n
		goto b
	}
	goto d
c7:
	if c == d {
		g = n
		goto b
	}
	if uint32(d) <= uint32(c) {
		goto ds
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch qY + -10 {
	case 0:
		goto dt
	default:
		goto d
	case 3:
		g = n
		goto b
	}
c6:
	if c == 0 {
		g = n
		goto b
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch qW + -10 {
	case 0:
		g = n
		goto b
	default:
		goto d
	case 3:
		goto du
	}
c4:
	if c == 0 {
		g = n
		goto b
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if qU == qV {
		g = n
		goto b
	}
	goto d
c3:
	if c == d {
		g = n
		goto b
	}
	goto d
du:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if qX != 10 {
		g = n
		goto b
	}
	goto d
dt:
	if c == 0 {
		g = n
		goto b
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if q3 != 13 {
		g = n
		goto b
	}
	goto d
ds:
	qZ = m.G1
	q0 = m.G0
	h1 = 32
	aB = q0 - h1
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c
	q1 = m.G2
	lF = base.I64_extend_i32_u(q1+h1) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = lF | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = lF | base.I64_extend_i32_u(aB+12)
	q2 = m.G1
	Fn217(m, q2+1375, aB+16, qZ+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	if h3&1 == 0 {
		g = n
		goto b
	}
	goto d
dq:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	re = m.G1
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(re+207168+rf))))
	if rg == 0 {
		g = n
		goto b
	}
	goto d
dp:
	if uint32(d) <= uint32(c) {
		goto d
	}
	rm = m.G1
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	h5 = rm + 207168
	base.MemoryCopy(m, j+16, h5, int32(256))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(h5+ro))))
	if rp != 0 {
		goto d
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+rn))))
	if rq&1 != 0 {
		g = n
		goto b
	}
	goto d
p:
	br = 1
	goto l
dv:
	rP = m.G1
	Fn247(m, rP+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	cb = 0
	if uint32(ac) < 4294967232 {
		br = cb
		goto l
	}
	cM = d - c
	if 4294967264 <= uint32(ac) {
		goto dw
	}
	eB = 2
dx:
	if uint32(eB) <= uint32(cM) {
		h8 = eB
		goto P
	}
	br = cb
	goto l
P:
	Fn462(m, J+12, eA, h8)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if rH != 0 {
		br = cb
		goto l
	}
	rI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if rI == 0 {
		goto dy
	}
	if 4294967264 <= uint32(ac) {
		goto dz
	}
	eC = 2
dA:
	if uint32(eC) <= uint32(cM) {
		ia = eC
		goto Q
	}
	goto p
dB:
	if 4294967287 < uint32(ac) {
		br = cb
		goto l
	}
	h7 = 4
	if uint32(cM) < uint32(h7) {
		br = cb
		goto l
	}
	h8 = h7
	goto P
dw:
	if 4294967280 <= uint32(ac) {
		goto dB
	}
	eB = 3
	goto dx
Q:
	Fn462(m, J+12, eA, ia)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if rK != 0 {
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(J)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = ib + rL
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ib
	Fn3156(m, J, J+24)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(J)))
	if rM != 1 {
		goto dv
	}
	rN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ic = rN
	goto dn
dC:
	if 4294967287 < uint32(ac) {
		goto p
	}
	h9 = 4
	if uint32(cM) < uint32(h9) {
		goto p
	}
	ia = h9
	goto Q
dz:
	if 4294967280 <= uint32(ac) {
		goto dC
	}
	eC = 3
	goto dA
dy:
	rJ = m.G1
	Fn247(m, rJ+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	rS = m.G1
	rT = m.G0
	id = 32
	aC = rT - id
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c
	rU = m.G2
	lG = base.I64_extend_i32_u(rU+id) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = lG | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = lG | base.I64_extend_i32_u(aC+12)
	rV = m.G1
	Fn217(m, rV+1375, aC+16, rS+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = r4 + eE*12
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = rW
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = eD
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE + ij
	if bT == 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = bT
	g = ie
	goto b
c0:
	eG = ii
	goto c1
c2:
	r3 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r3
	m.G0 = bs + 16
	goto O
N:
	if cN != 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	g = il
	goto b
dE:
	sc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = sc
	goto N
cZ:
	eM = 4
	io = *(*int32)(unsafe.Add(a, uint32(b)))
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ip = io << 1
	if uint32(eL) < uint32(ip) {
		goto dF
	}
	eN = eL
dG:
	if uint32(eN) < uint32(eM) {
		goto dH
	}
	eO = eN
dI:
	Fn3157(m, bt+eM, io, r7, eO, 4, 12)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if r8 != 1 {
		goto dJ
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Fn257(m, r9, sa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	eN = ip
	goto dG
dH:
	eO = eM
	goto dI
dJ:
	sb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sb
	m.G0 = bt + 16
	goto dE
dD:
	iq = eI + cN
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = cN + -8
	eP = (int32(uint32(is)>>2) + 1) & 3
	if eP != 0 {
		goto dK
	}
	ix = iq
	cP = cc
dL:
	if uint32(is) < 12 {
		iB = cP
		goto dM
	}
	cd = ix
	T = ir + cP*12
	iy = cP
dN:
	iz = 4
	se = *(*int32)(unsafe.Add(a, uint32(cd+-4)))
	*(*int32)(unsafe.Add(a, uint32(T+iz))) = se
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	sf = *(*int32)(unsafe.Add(a, uint32(cd+-8)))
	*(*int32)(unsafe.Add(a, uint32(T+16))) = sf
	*(*int32)(unsafe.Add(a, uint32(T+12))) = cQ
	sg = *(*int32)(unsafe.Add(a, uint32(cd+-12)))
	*(*int32)(unsafe.Add(a, uint32(T+28))) = sg
	*(*int32)(unsafe.Add(a, uint32(T+24))) = cQ
	eR = cd + -16
	sh = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(T+40))) = sh
	*(*int32)(unsafe.Add(a, uint32(T+36))) = cQ
	iA = iy + iz
	if eR != eI+4 {
		cd = eR
		T = T + 48
		iy = iA
		goto dN
	}
	iB = iA
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iB
	g = il
	goto b
dK:
	it = 12
	iu = iq
	cO = ir + cc*it
	iv = eP * it
dO:
	eQ = iu + -4
	sd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = sd
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	iw = iv + -12
	if iw != 0 {
		iu = eQ
		cO = cO + 12
		iv = iw
		goto dO
	}
	ix = eQ
	cP = cc + eP
	goto dL
M:
	sr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iE = sr + eS*12
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = si
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS + 1
	g = sj
	goto b
cW:
	eU = iD
	goto cX
cY:
	sq = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sq
	m.G0 = bu + 16
	goto M
cT:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dy | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dy | base.I64_extend_i32_u(u+8)
	sI = m.G1
	Fn217(m, sI+1881, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	sG = m.G2
	lL = base.I64_extend_i32_u(sG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = lL | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = lL | base.I64_extend_i32_u(u+8)
	sH = m.G1
	Fn217(m, sH+1881, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	sE = m.G2
	lK = base.I64_extend_i32_u(sE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = lK | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = lK | base.I64_extend_i32_u(u+8)
	sF = m.G1
	Fn217(m, sF+1824, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dz | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dz | base.I64_extend_i32_u(v+8)
	ta = m.G1
	Fn217(m, ta+1881, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	s8 = m.G2
	lR = base.I64_extend_i32_u(s8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lR | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lR | base.I64_extend_i32_u(v+8)
	s9 = m.G1
	Fn217(m, s9+1881, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	s6 = m.G2
	lQ = base.I64_extend_i32_u(s6+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lQ | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lQ | base.I64_extend_i32_u(v+8)
	s7 = m.G1
	Fn217(m, s7+1824, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	tg = m.G1
	th = m.G0
	iT = 32
	aK = th - iT
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = b7
	ti = m.G2
	lT = base.I64_extend_i32_u(ti+iT) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = lT | base.I64_extend_i32_u(aK+12)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = lT | base.I64_extend_i32_u(aK+8)
	tj = m.G1
	Fn217(m, tj+33113, aK+16, tg+530520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = ts + eV*12
	*(*int32)(unsafe.Add(a, uint32(iW)+4)) = hM
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	eY = eV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	if eY == iX {
		goto i
	}
	iY = 2
	eZ = tk + bf<<(uint(iY)%32)
	iZ = bg << (uint(iY) % 32)
	i0 = eY
dP:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i1
	tt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = tt + i1*12
	bw = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(e0)))
	if tu != 1 {
		goto dQ
	}
	if uint32(bg) <= uint32(bw) {
		goto dR
	}
	tv = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	*(*int32)(unsafe.Add(a, uint32(eZ+bw<<2))) = tv
g:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jU != 0 {
		i0 = jU
		goto dP
	}
	goto i
cf:
	eX = iV
	goto cg
ch:
	tr = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tr
	m.G0 = bv + 16
	goto H
dR:
	vG = m.G1
	vH = m.G0
	jT = 32
	aT = vH - jT
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bw
	vI = m.G2
	mb = base.I64_extend_i32_u(vI+jT) << 32
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = mb | base.I64_extend_i32_u(aT+8)
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = mb | base.I64_extend_i32_u(aT+12)
	vJ = m.G1
	Fn217(m, vJ+1375, aT+16, vG+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bw
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(i2) <= uint32(bw) {
		jQ = i2
		jR = bw
		goto R
	}
	U = bw
dS:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i3 = U << 2
	cU = *(*int32)(unsafe.Add(a, uint32(tw+i3)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ce) <= uint32(cU) {
		goto dT
	}
	if uint32(cT) <= uint32(cU) {
		goto dU
	}
	tx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ty = *(*int32)(unsafe.Add(a, uint32(tx+cU<<2)))
	if ty == U {
		goto g
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ce
	if uint32(cT) <= uint32(ce) {
		goto dV
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(tz+ce<<2))) = U
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(i4) <= uint32(U) {
		goto dW
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(tA+i3))) = ce
	tB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tB + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(i5) <= uint32(U) {
		goto dX
	}
	tC = *(*int32)(unsafe.Add(a, uint32(G)+332))
	ad = tC + U*20
	tD = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch tD {
	default:
	case 3:
		goto dY
	case 4:
		goto dZ
	case 5:
		goto d0
	case 6:
		goto d1
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	tI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bx = tI * U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = bx + e1
	if uint32(by) < uint32(bx) {
		goto S
	}
	if uint32(bY) < uint32(by) {
		goto S
	}
	if e1 != bg {
		goto d2
	}
	if iZ == 0 {
		goto g
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, tJ+bx<<2, eZ, iZ)
	goto g
R:
	vC = m.G1
	vD = m.G0
	jS = 32
	aS = vD - jS
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = jQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = jR
	vE = m.G2
	ma = base.I64_extend_i32_u(vE+jS) << 32
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = ma | base.I64_extend_i32_u(aS+8)
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = ma | base.I64_extend_i32_u(aS+12)
	vF = m.G1
	Fn217(m, vF+1375, aS+16, vC+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	jQ = jP
	jR = o
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	jP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(o) < uint32(jP) {
		U = o
		goto dS
	}
	goto d3
dW:
	vy = m.G1
	vz = m.G0
	jO = 32
	aR = vz - jO
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = i4
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = U
	vA = m.G2
	l9 = base.I64_extend_i32_u(vA+jO) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = l9 | base.I64_extend_i32_u(aR+8)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = l9 | base.I64_extend_i32_u(aR+12)
	vB = m.G1
	Fn217(m, vB+1375, aR+16, vy+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	vu = m.G1
	vv = m.G0
	jN = 32
	aQ = vv - jN
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = e1
	vw = m.G2
	l8 = base.I64_extend_i32_u(vw+jN) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = l8 | base.I64_extend_i32_u(aQ+12)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = l8 | base.I64_extend_i32_u(aQ+8)
	vx = m.G1
	Fn217(m, vx+33113, aQ+16, vu+530504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	vl = m.G1
	c0 = vl + 531384
	vm = m.G0
	w = vm - 32
	m.G0 = w
	if uint32(bY) < uint32(bx) {
		goto d4
	}
	if uint32(bY) < uint32(by) {
		goto d5
	}
	vn = m.G2
	dA = base.I64_extend_i32_u(vn+32) << 32
	if uint32(bx) <= uint32(by) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dA | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA | base.I64_extend_i32_u(w+8)
	vo = m.G1
	Fn217(m, vo+1206, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cT
	jK = m.G2
	lY = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(jK+359)<<(uint(lY)%64) | base.I64_extend_i32_u(j+4)
	lZ = base.I64_extend_i32_u(jK+39) << (uint(lY) % 64)
	jL = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = lZ | base.I64_extend_i32_u(j+jL)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = lZ | base.I64_extend_i32_u(j+8)
	jM = m.G1
	vj = m.G0
	aP = vj - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = jM + 1936
	vk = 1
	*(*uint16)(unsafe.Add(a, uint32(aP)+28)) = uint16(vk)
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = jM + 531480
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aP + jL
	Fn2772(m, aP+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	vf = m.G1
	vg = m.G0
	jJ = 32
	aO = vg - jJ
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cU
	vh = m.G2
	lX = base.I64_extend_i32_u(vh+jJ) << 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = lX | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = lX | base.I64_extend_i32_u(aO+12)
	vi = m.G1
	Fn217(m, vi+1375, aO+16, vf+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	if c == d {
		o = C
		goto e
	}
	goto g
d8:
	vd = m.G1
	ve = m.G1
	Fn296(m, ve+76355, 43, vd+530488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	u3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if fk != u5 {
		goto T
	}
	u6 = m.G0
	bC = u6 - 16
	m.G0 = bC
	fl = 4
	jG = *(*int32)(unsafe.Add(a, uint32(b)))
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = jG << 1
	if uint32(fl) < uint32(jH) {
		goto d9
	}
	fm = fl
ea:
	Fn3157(m, bC+fl, jG, u7, fm, 4, 12)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if u8 != 1 {
		goto eb
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	va = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Fn257(m, u9, va)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	jo = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if jo == 0 {
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(fa)))
	jq = 2
	cW = jo << (uint(jq) % 32)
	fb = int32(uint32(cW+-4) >> (uint(jq) % 32))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(fb) <= uint32(uQ-fc) {
		cg = fc
		goto U
	}
	uR = m.G0
	bB = uR - 16
	m.G0 = bB
	fd = fb + fc
	if uint32(fb) <= uint32(fd) {
		goto ec
	}
	jr = 0
	Fn257(m, jr, jr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	jj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if uint32(bg) <= uint32(e5) {
		o = jj
		goto e
	}
	jk = eZ + e5<<2
	uH = *(*int32)(unsafe.Add(a, uint32(jk)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(b)))
	if e6 != uI {
		goto V
	}
	uJ = m.G0
	bA = uJ - 16
	m.G0 = bA
	e7 = 4
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	uK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = jl << 1
	if uint32(e7) < uint32(jm) {
		goto ed
	}
	e8 = e7
ee:
	Fn3157(m, bA+e7, jl, uK, e8, 4, 12)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if uL != 1 {
		goto ef
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	uN = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn257(m, uM, uN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	C = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	tK = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	switch base.I32_ctz(tK) {
	default:
		goto g
	case 1:
		goto d7
	case 2:
		goto eg
	case 3:
		goto eh
	case 4:
		goto ei
	case 5:
		goto ej
	case 6:
		goto ek
	case 7:
		goto el
	case 8:
		goto em
	case 9:
		goto en
	case 10:
		goto eo
	case 11:
		goto ep
	case 12:
		goto eq
	case 13:
		goto er
	case 14:
		goto es
	case 15:
		goto et
	case 16:
		goto eu
	case 17:
		goto ev
	}
dX:
	tE = m.G1
	tF = m.G0
	i6 = 32
	aL = tF - i6
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = i5
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = U
	tG = m.G2
	lU = base.I64_extend_i32_u(tG+i6) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = lU | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = lU | base.I64_extend_i32_u(aL+12)
	tH = m.G1
	Fn217(m, tH+1375, aL+16, tE+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if i8&1 == 0 {
		goto g
	}
	o = C
	goto e
eh:
	if c == d {
		o = C
		goto e
	}
	if uint32(d) <= uint32(c) {
		goto ex
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if uB == uC {
		o = C
		goto e
	}
	goto g
eg:
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if uz == uA {
		o = C
		goto e
	}
	goto g
ev:
	up = m.G0
	K = up - 32
	m.G0 = K
	if uint32(d) <= uint32(c) {
		goto q
	}
	e2 = F + c
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	if ae <= -1 {
		goto ey
	}
	jh = ae & 255
ez:
	ux = Fn3155(m, jh)
	a = m.M
	bz = ux&255 ^ 1
m:
	m.G0 = K + 32
	if bz&255 != 0 {
		o = C
		goto e
	}
	goto g
eu:
	uo = Fn3151(m, F, d, c)
	a = m.M
	if uo&255 != 0 {
		o = C
		goto e
	}
	goto g
et:
	if uint32(d) <= uint32(c) {
		o = C
		goto e
	}
	ul = m.G1
	um = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(ul+207168+um))))
	if un == 0 {
		o = C
		goto e
	}
	goto g
es:
	ui = m.G1
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(ui+207168+uj))))
	if uk == 0 {
		o = C
		goto e
	}
	goto g
er:
	uh = Fn3150(m, F, d, c)
	a = m.M
	if uh&255 != 0 {
		o = C
		goto e
	}
	goto g
eq:
	ug = Fn3149(m, F, d, c)
	a = m.M
	if ug&255 != 0 {
		o = C
		goto e
	}
	goto g
ep:
	ua = m.G1
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ua+207168+ub))))
	if uint32(d) <= uint32(c) {
		jb = 1
		goto eA
	}
	ud = m.G1
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(ud+207168+ue))))
	jb = uf ^ 1
eA:
	if uc&1 == 0 {
		goto g
	}
	if jb&1 != 0 {
		o = C
		goto e
	}
	goto g
eo:
	if uint32(d) <= uint32(c) {
		goto g
	}
	t5 = m.G1
	ja = t5 + 207168
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ja+t6))))
	if t7 != 0 {
		goto g
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(ja+t8))))
	if t9&1 != 0 {
		o = C
		goto e
	}
	goto g
en:
	t4 = Fn3148(m, F, d, c)
	a = m.M
	if t4&255 != 0 {
		o = C
		goto e
	}
	goto g
em:
	t3 = Fn3147(m, F, d, c)
	a = m.M
	if t3&255 != 0 {
		o = C
		goto e
	}
	goto g
el:
	tY = m.G1
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(tY+207168+tZ))))
	if uint32(d) <= uint32(c) {
		goto eB
	}
	t0 = m.G1
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(t0+207168+t1))))
	if i9&255 == t2 {
		o = C
		goto e
	}
	goto g
ek:
	tT = m.G1
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(tT+207168+tU))))
	if uint32(d) <= uint32(c) {
		goto ew
	}
	tV = m.G1
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(tV+207168+tW))))
	if i8&255 != tX {
		o = C
		goto e
	}
	goto g
ej:
	if c == d {
		o = C
		goto e
	}
	if uint32(d) <= uint32(c) {
		goto eC
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch tN + -10 {
	case 0:
		goto eD
	default:
		goto g
	case 3:
		o = C
		goto e
	}
ei:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch tL + -10 {
	case 0:
		o = C
		goto e
	default:
		goto g
	case 3:
	}
	if uint32(d) <= uint32(c) {
		o = C
		goto e
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if tM != 10 {
		o = C
		goto e
	}
	goto g
eD:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if tS != 13 {
		o = C
		goto e
	}
	goto g
eC:
	tO = m.G1
	tP = m.G0
	i7 = 32
	aM = tP - i7
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c
	tQ = m.G2
	lV = base.I64_extend_i32_u(tQ+i7) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = lV | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = lV | base.I64_extend_i32_u(aM+12)
	tR = m.G1
	Fn217(m, tR+1375, aM+16, tO+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	if i9&1 == 0 {
		o = C
		goto e
	}
	goto g
q:
	bz = 1
	goto m
eE:
	uy = m.G1
	Fn247(m, uy+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	cf = 0
	if uint32(ae) < 4294967232 {
		bz = cf
		goto m
	}
	cV = d - c
	if 4294967264 <= uint32(ae) {
		goto eF
	}
	e3 = 2
eG:
	if uint32(e3) <= uint32(cV) {
		jd = e3
		goto W
	}
	bz = cf
	goto m
W:
	Fn462(m, K+12, e2, jd)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if uq != 0 {
		bz = cf
		goto m
	}
	ur = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ur == 0 {
		goto eH
	}
	if 4294967264 <= uint32(ae) {
		goto eI
	}
	e4 = 2
eJ:
	if uint32(e4) <= uint32(cV) {
		jf = e4
		goto X
	}
	goto q
eK:
	if 4294967287 < uint32(ae) {
		bz = cf
		goto m
	}
	jc = 4
	if uint32(cV) < uint32(jc) {
		bz = cf
		goto m
	}
	jd = jc
	goto W
eF:
	if 4294967280 <= uint32(ae) {
		goto eK
	}
	e3 = 3
	goto eG
X:
	Fn462(m, K+12, e2, jf)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ut != 0 {
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(K)+16))
	uu = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = jg + uu
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = jg
	Fn3156(m, K, K+24)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(K)))
	if uv != 1 {
		goto eE
	}
	uw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jh = uw
	goto ez
eL:
	if 4294967287 < uint32(ae) {
		goto q
	}
	je = 4
	if uint32(cV) < uint32(je) {
		goto q
	}
	jf = je
	goto X
eI:
	if 4294967280 <= uint32(ae) {
		goto eL
	}
	e4 = 3
	goto eJ
eH:
	us = m.G1
	Fn247(m, us+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	uD = m.G1
	uE = m.G0
	ji = 32
	aN = uE - ji
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = c
	uF = m.G2
	lW = base.I64_extend_i32_u(uF+ji) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = lW | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = lW | base.I64_extend_i32_u(aN+12)
	uG = m.G1
	Fn217(m, uG+1375, aN+16, uD+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e9 = uP + e6*12
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = uH
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e5
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6 + jn
	if bT == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = bT
	o = jj
	goto e
ed:
	e8 = jm
	goto ee
ef:
	uO = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uO
	m.G0 = bA + 16
	goto V
U:
	if cW != 4 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	o = jp
	goto e
eN:
	uX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = uX
	goto U
ec:
	fe = 4
	js = *(*int32)(unsafe.Add(a, uint32(b)))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jt = js << 1
	if uint32(fd) < uint32(jt) {
		goto eO
	}
	ff = fd
eP:
	if uint32(ff) < uint32(fe) {
		goto eQ
	}
	fg = ff
eR:
	Fn3157(m, bB+fe, js, uS, fg, 4, 12)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if uT != 1 {
		goto eS
	}
	uU = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn257(m, uU, uV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	ff = jt
	goto eP
eQ:
	fg = fe
	goto eR
eS:
	uW = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uW
	m.G0 = bB + 16
	goto eN
eM:
	ju = fa + cW
	jv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = cW + -8
	fh = (int32(uint32(jw)>>2) + 1) & 3
	if fh != 0 {
		goto eT
	}
	jB = ju
	cY = cg
eU:
	if uint32(jw) < 12 {
		jF = cY
		goto eV
	}
	ch = jB
	V = jv + cY*12
	jC = cY
eW:
	jD = 4
	uZ = *(*int32)(unsafe.Add(a, uint32(ch+-4)))
	*(*int32)(unsafe.Add(a, uint32(V+jD))) = uZ
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	u0 = *(*int32)(unsafe.Add(a, uint32(ch+-8)))
	*(*int32)(unsafe.Add(a, uint32(V+16))) = u0
	*(*int32)(unsafe.Add(a, uint32(V+12))) = cZ
	u1 = *(*int32)(unsafe.Add(a, uint32(ch+-12)))
	*(*int32)(unsafe.Add(a, uint32(V+28))) = u1
	*(*int32)(unsafe.Add(a, uint32(V+24))) = cZ
	fj = ch + -16
	u2 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(V+40))) = u2
	*(*int32)(unsafe.Add(a, uint32(V+36))) = cZ
	jE = jC + jD
	if fj != fa+4 {
		ch = fj
		V = V + 48
		jC = jE
		goto eW
	}
	jF = jE
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jF
	o = jp
	goto e
eT:
	jx = 12
	jy = ju
	cX = jv + cg*jx
	jz = fh * jx
eX:
	fi = jy + -4
	uY = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cX+4))) = uY
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	jA = jz + -12
	if jA != 0 {
		jy = fi
		cX = cX + 12
		jz = jA
		goto eX
	}
	jB = fi
	cY = cg + fh
	goto eU
T:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jI = vc + fk*12
	*(*int32)(unsafe.Add(a, uint32(jI)+4)) = u3
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fk + 1
	o = u4
	goto e
d9:
	fm = jH
	goto ea
eb:
	vb = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vb
	m.G0 = bC + 16
	goto T
d6:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dA | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA | base.I64_extend_i32_u(w+8)
	vt = m.G1
	Fn217(m, vt+1881, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	vr = m.G2
	l7 = base.I64_extend_i32_u(vr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = l7 | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = l7 | base.I64_extend_i32_u(w+8)
	vs = m.G1
	Fn217(m, vs+1881, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	vp = m.G2
	l6 = base.I64_extend_i32_u(vp+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = l6 | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = l6 | base.I64_extend_i32_u(w+8)
	vq = m.G1
	Fn217(m, vq+1824, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jY = vW + fn*12
	*(*int32)(unsafe.Add(a, uint32(jY)+4)) = vO
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	fq = fn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	if fq == jZ {
		goto i
	}
	j0 = 2
	fr = vN + bD<<(uint(j0)%32)
	j1 = bE << (uint(j0) % 32)
	j2 = fq
eY:
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j3
	vX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = vX + j3*12
	bH = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(fs)))
	if vY != 1 {
		goto eZ
	}
	if uint32(bE) <= uint32(bH) {
		goto e0
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	*(*int32)(unsafe.Add(a, uint32(fr+bH<<2))) = vZ
h:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if kW != 0 {
		j2 = kW
		goto eY
	}
	goto i
cb:
	fp = jX
	goto cc
cd:
	vV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vV
	m.G0 = bG + 16
	goto G
e0:
	ya = m.G1
	yb = m.G0
	kV = 32
	a2 = yb - kV
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bH
	yc = m.G2
	mn = base.I64_extend_i32_u(yc+kV) << 32
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = mn | base.I64_extend_i32_u(a2+8)
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = mn | base.I64_extend_i32_u(a2+12)
	yd = m.G1
	Fn217(m, yd+1375, a2+16, ya+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bH
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(j4) <= uint32(bH) {
		kS = j4
		kT = bH
		goto Y
	}
	W = bH
e1:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j5 = W << 2
	c2 = *(*int32)(unsafe.Add(a, uint32(v0+j5)))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ci) <= uint32(c2) {
		goto e2
	}
	if uint32(c1) <= uint32(c2) {
		goto e3
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v2 = *(*int32)(unsafe.Add(a, uint32(v1+c2<<2)))
	if v2 == W {
		goto h
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ci
	if uint32(c1) <= uint32(ci) {
		goto e4
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(v3+ci<<2))) = W
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(j6) <= uint32(W) {
		goto e5
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(v4+j5))) = ci
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v5 + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(j7) <= uint32(W) {
		goto e6
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(G)+332))
	af = v6 + W*20
	v7 = *(*int32)(unsafe.Add(a, uint32(af)))
	switch v7 {
	default:
	case 3:
		goto e7
	case 4:
		goto e8
	case 5:
		goto e9
	case 6:
		goto fa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bI = wc * W
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = bI + ft
	if uint32(bJ) < uint32(bI) {
		goto Z
	}
	if uint32(b0) < uint32(bJ) {
		goto Z
	}
	if ft != bE {
		goto fb
	}
	if j1 == 0 {
		goto h
	}
	wd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, wd+bI<<2, fr, j1)
	goto h
Y:
	x6 = m.G1
	x7 = m.G0
	kU = 32
	a1 = x7 - kU
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = kS
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = kT
	x8 = m.G2
	mm = base.I64_extend_i32_u(x8+kU) << 32
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = mm | base.I64_extend_i32_u(a1+8)
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = mm | base.I64_extend_i32_u(a1+12)
	x9 = m.G1
	Fn217(m, x9+1375, a1+16, x6+531528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	kS = kR
	kT = p
	goto Y
f:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	kR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(p) < uint32(kR) {
		W = p
		goto e1
	}
	goto fc
e5:
	x2 = m.G1
	x3 = m.G0
	kQ = 32
	a0 = x3 - kQ
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = j6
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = W
	x4 = m.G2
	ml = base.I64_extend_i32_u(x4+kQ) << 32
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = ml | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = ml | base.I64_extend_i32_u(a0+12)
	x5 = m.G1
	Fn217(m, x5+1375, a0+16, x2+531496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	xY = m.G1
	xZ = m.G0
	kP = 32
	aZ = xZ - kP
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ft
	x0 = m.G2
	mk = base.I64_extend_i32_u(x0+kP) << 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = mk | base.I64_extend_i32_u(aZ+12)
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = mk | base.I64_extend_i32_u(aZ+8)
	x1 = m.G1
	Fn217(m, x1+33113, aZ+16, xY+530504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xP = m.G1
	c8 = xP + 531384
	xQ = m.G0
	x = xQ - 32
	m.G0 = x
	if uint32(b0) < uint32(bI) {
		goto fd
	}
	if uint32(b0) < uint32(bJ) {
		goto fe
	}
	xR = m.G2
	dB = base.I64_extend_i32_u(xR+32) << 32
	if uint32(bI) <= uint32(bJ) {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dB | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dB | base.I64_extend_i32_u(x+8)
	xS = m.G1
	Fn217(m, xS+1206, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c1
	kM = m.G2
	mg = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(kM+359)<<(uint(mg)%64) | base.I64_extend_i32_u(j+4)
	mh = base.I64_extend_i32_u(kM+39) << (uint(mg) % 64)
	kN = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = mh | base.I64_extend_i32_u(j+kN)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = mh | base.I64_extend_i32_u(j+8)
	kO = m.G1
	xN = m.G0
	aY = xN - 32
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = kO + 1936
	xO = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+28)) = uint16(xO)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = kO + 531480
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = aY + kN
	Fn2772(m, aY+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	xJ = m.G1
	xK = m.G0
	kL = 32
	aX = xK - kL
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c2
	xL = m.G2
	mf = base.I64_extend_i32_u(xL+kL) << 32
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = mf | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = mf | base.I64_extend_i32_u(aX+12)
	xM = m.G1
	Fn217(m, xM+1375, aX+16, xJ+531544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	if c == d {
		p = D
		goto f
	}
	goto h
fh:
	xH = m.G1
	xI = m.G1
	Fn296(m, xI+76355, 43, xH+530488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	xx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	xy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xz = *(*int32)(unsafe.Add(a, uint32(b)))
	if fM != xz {
		goto aa
	}
	xA = m.G0
	bN = xA - 16
	m.G0 = bN
	fN = 4
	kI = *(*int32)(unsafe.Add(a, uint32(b)))
	xB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = kI << 1
	if uint32(fN) < uint32(kJ) {
		goto fi
	}
	fO = fN
fj:
	Fn3157(m, bN+fN, kI, xB, fO, 4, 12)
	a = m.M
	xC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if xC != 1 {
		goto fk
	}
	xD = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	xE = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn257(m, xD, xE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	kq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if kq == 0 {
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(fC)))
	ks = 2
	c4 = kq << (uint(ks) % 32)
	fD = int32(uint32(c4+-4) >> (uint(ks) % 32))
	xk = *(*int32)(unsafe.Add(a, uint32(b)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(fD) <= uint32(xk-fE) {
		ck = fE
		goto ab
	}
	xl = m.G0
	bM = xl - 16
	m.G0 = bM
	fF = fD + fE
	if uint32(fD) <= uint32(fF) {
		goto fl
	}
	kt = 0
	Fn257(m, kt, kt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	kl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if uint32(bE) <= uint32(fx) {
		p = kl
		goto f
	}
	km = fr + fx<<2
	xb = *(*int32)(unsafe.Add(a, uint32(km)))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xc = *(*int32)(unsafe.Add(a, uint32(b)))
	if fy != xc {
		goto ac
	}
	xd = m.G0
	bL = xd - 16
	m.G0 = bL
	fz = 4
	kn = *(*int32)(unsafe.Add(a, uint32(b)))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = kn << 1
	if uint32(fz) < uint32(ko) {
		goto fm
	}
	fA = fz
fn:
	Fn3157(m, bL+fz, kn, xe, fA, 4, 12)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if xf != 1 {
		goto fo
	}
	xg = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	xh = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn257(m, xg, xh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	D = *(*int32)(unsafe.Add(a, uint32(af)+4))
	we = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch base.I32_ctz(we) {
	default:
		goto h
	case 1:
		goto fg
	case 2:
		goto fp
	case 3:
		goto fq
	case 4:
		goto fr
	case 5:
		goto fs
	case 6:
		goto ft
	case 7:
		goto fu
	case 8:
		goto fv
	case 9:
		goto fw
	case 10:
		goto fx
	case 11:
		goto fy
	case 12:
		goto fz
	case 13:
		goto fA
	case 14:
		goto fB
	case 15:
		goto fC
	case 16:
		goto fD
	case 17:
		goto fE
	}
e6:
	v8 = m.G1
	v9 = m.G0
	j8 = 32
	aU = v9 - j8
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = j7
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = W
	wa = m.G2
	mc = base.I64_extend_i32_u(wa+j8) << 32
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = mc | base.I64_extend_i32_u(aU+8)
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = mc | base.I64_extend_i32_u(aU+12)
	wb = m.G1
	Fn217(m, wb+1375, aU+16, v8+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	if ka&1 == 0 {
		goto h
	}
	p = D
	goto f
fq:
	if c == d {
		p = D
		goto f
	}
	if uint32(d) <= uint32(c) {
		goto fG
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if w5 == w6 {
		p = D
		goto f
	}
	goto h
fp:
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if w3 == w4 {
		p = D
		goto f
	}
	goto h
fE:
	wT = m.G0
	L = wT - 32
	m.G0 = L
	if uint32(d) <= uint32(c) {
		goto r
	}
	fu = F + c
	ag = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	if ag <= -1 {
		goto fH
	}
	kj = ag & 255
fI:
	w1 = Fn3155(m, kj)
	a = m.M
	bK = w1&255 ^ 1
n:
	m.G0 = L + 32
	if bK&255 != 0 {
		p = D
		goto f
	}
	goto h
fD:
	wS = Fn3151(m, F, d, c)
	a = m.M
	if wS&255 != 0 {
		p = D
		goto f
	}
	goto h
fC:
	if uint32(d) <= uint32(c) {
		p = D
		goto f
	}
	wP = m.G1
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(wP+207168+wQ))))
	if wR == 0 {
		p = D
		goto f
	}
	goto h
fB:
	wM = m.G1
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(wM+207168+wN))))
	if wO == 0 {
		p = D
		goto f
	}
	goto h
fA:
	wL = Fn3150(m, F, d, c)
	a = m.M
	if wL&255 != 0 {
		p = D
		goto f
	}
	goto h
fz:
	wK = Fn3149(m, F, d, c)
	a = m.M
	if wK&255 != 0 {
		p = D
		goto f
	}
	goto h
fy:
	wE = m.G1
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(wE+207168+wF))))
	if uint32(d) <= uint32(c) {
		kd = 1
		goto fJ
	}
	wH = m.G1
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(wH+207168+wI))))
	kd = wJ ^ 1
fJ:
	if wG&1 == 0 {
		goto h
	}
	if kd&1 != 0 {
		p = D
		goto f
	}
	goto h
fx:
	if uint32(d) <= uint32(c) {
		goto h
	}
	wz = m.G1
	kc = wz + 207168
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(kc+wA))))
	if wB != 0 {
		goto h
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(kc+wC))))
	if wD&1 != 0 {
		p = D
		goto f
	}
	goto h
fw:
	wy = Fn3148(m, F, d, c)
	a = m.M
	if wy&255 != 0 {
		p = D
		goto f
	}
	goto h
fv:
	wx = Fn3147(m, F, d, c)
	a = m.M
	if wx&255 != 0 {
		p = D
		goto f
	}
	goto h
fu:
	ws = m.G1
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ws+207168+wt))))
	if uint32(d) <= uint32(c) {
		goto fK
	}
	wu = m.G1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wu+207168+wv))))
	if kb&255 == ww {
		p = D
		goto f
	}
	goto h
ft:
	wn = m.G1
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(wn+207168+wo))))
	if uint32(d) <= uint32(c) {
		goto fF
	}
	wp = m.G1
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(wp+207168+wq))))
	if ka&255 != wr {
		p = D
		goto f
	}
	goto h
fs:
	if c == d {
		p = D
		goto f
	}
	if uint32(d) <= uint32(c) {
		goto fL
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch wh + -10 {
	case 0:
		goto fM
	default:
		goto h
	case 3:
		p = D
		goto f
	}
fr:
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch wf + -10 {
	case 0:
		p = D
		goto f
	default:
		goto h
	case 3:
	}
	if uint32(d) <= uint32(c) {
		p = D
		goto f
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if wg != 10 {
		p = D
		goto f
	}
	goto h
fM:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if wm != 13 {
		p = D
		goto f
	}
	goto h
fL:
	wi = m.G1
	wj = m.G0
	j9 = 32
	aV = wj - j9
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = c
	wk = m.G2
	md = base.I64_extend_i32_u(wk+j9) << 32
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = md | base.I64_extend_i32_u(aV+8)
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = md | base.I64_extend_i32_u(aV+12)
	wl = m.G1
	Fn217(m, wl+1375, aV+16, wi+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	if kb&1 == 0 {
		p = D
		goto f
	}
	goto h
r:
	bK = 1
	goto n
fN:
	w2 = m.G1
	Fn247(m, w2+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	cj = 0
	if uint32(ag) < 4294967232 {
		bK = cj
		goto n
	}
	c3 = d - c
	if 4294967264 <= uint32(ag) {
		goto fO
	}
	fv = 2
fP:
	if uint32(fv) <= uint32(c3) {
		kf = fv
		goto ad
	}
	bK = cj
	goto n
ad:
	Fn462(m, L+12, fu, kf)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if wU != 0 {
		bK = cj
		goto n
	}
	wV = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if wV == 0 {
		goto fQ
	}
	if 4294967264 <= uint32(ag) {
		goto fR
	}
	fw = 2
fS:
	if uint32(fw) <= uint32(c3) {
		kh = fw
		goto ae
	}
	goto r
fT:
	if 4294967287 < uint32(ag) {
		bK = cj
		goto n
	}
	ke = 4
	if uint32(c3) < uint32(ke) {
		bK = cj
		goto n
	}
	kf = ke
	goto ad
fO:
	if 4294967280 <= uint32(ag) {
		goto fT
	}
	fv = 3
	goto fP
ae:
	Fn462(m, L+12, fu, kh)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if wX != 0 {
		goto r
	}
	ki = *(*int32)(unsafe.Add(a, uint32(L)+16))
	wY = *(*int32)(unsafe.Add(a, uint32(L)+20))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = ki + wY
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = ki
	Fn3156(m, L, L+24)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if wZ != 1 {
		goto fN
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kj = w0
	goto fI
fU:
	if 4294967287 < uint32(ag) {
		goto r
	}
	kg = 4
	if uint32(c3) < uint32(kg) {
		goto r
	}
	kh = kg
	goto ae
fR:
	if 4294967280 <= uint32(ag) {
		goto fU
	}
	fw = 3
	goto fS
fQ:
	wW = m.G1
	Fn247(m, wW+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	w7 = m.G1
	w8 = m.G0
	kk = 32
	aW = w8 - kk
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = c
	w9 = m.G2
	me = base.I64_extend_i32_u(w9+kk) << 32
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = me | base.I64_extend_i32_u(aW+8)
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = me | base.I64_extend_i32_u(aW+12)
	xa = m.G1
	Fn217(m, xa+1375, aW+16, w7+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = xj + fy*12
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = xb
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = fx
	kp = 1
	*(*int32)(unsafe.Add(a, uint32(fB))) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fy + kp
	if bT == 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = bT
	p = kl
	goto f
fm:
	fA = ko
	goto fn
fo:
	xi = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xi
	m.G0 = bL + 16
	goto ac
ab:
	if c4 != 4 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	p = kr
	goto f
fW:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = xr
	goto ab
fl:
	fG = 4
	ku = *(*int32)(unsafe.Add(a, uint32(b)))
	xm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = ku << 1
	if uint32(fF) < uint32(kv) {
		goto fX
	}
	fH = fF
fY:
	if uint32(fH) < uint32(fG) {
		goto fZ
	}
	fI = fH
f0:
	Fn3157(m, bM+fG, ku, xm, fI, 4, 12)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if xn != 1 {
		goto f1
	}
	xo = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	xp = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn257(m, xo, xp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	fH = kv
	goto fY
fZ:
	fI = fG
	goto f0
f1:
	xq = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xq
	m.G0 = bM + 16
	goto fW
fV:
	kw = fC + c4
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ky = c4 + -8
	fJ = (int32(uint32(ky)>>2) + 1) & 3
	if fJ != 0 {
		goto f2
	}
	kD = kw
	c6 = ck
f3:
	if uint32(ky) < 12 {
		kH = c6
		goto f4
	}
	cl = kD
	X = kx + c6*12
	kE = c6
f5:
	kF = 4
	xt = *(*int32)(unsafe.Add(a, uint32(cl+-4)))
	*(*int32)(unsafe.Add(a, uint32(X+kF))) = xt
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	xu = *(*int32)(unsafe.Add(a, uint32(cl+-8)))
	*(*int32)(unsafe.Add(a, uint32(X+16))) = xu
	*(*int32)(unsafe.Add(a, uint32(X+12))) = c7
	xv = *(*int32)(unsafe.Add(a, uint32(cl+-12)))
	*(*int32)(unsafe.Add(a, uint32(X+28))) = xv
	*(*int32)(unsafe.Add(a, uint32(X+24))) = c7
	fL = cl + -16
	xw = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(X+40))) = xw
	*(*int32)(unsafe.Add(a, uint32(X+36))) = c7
	kG = kE + kF
	if fL != fC+4 {
		cl = fL
		X = X + 48
		kE = kG
		goto f5
	}
	kH = kG
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kH
	p = kr
	goto f
f2:
	kz = 12
	kA = kw
	c5 = kx + ck*kz
	kB = fJ * kz
f6:
	fK = kA + -4
	xs = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = xs
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	kC = kB + -12
	if kC != 0 {
		kA = fK
		c5 = c5 + 12
		kB = kC
		goto f6
	}
	kD = fK
	c6 = ck + fJ
	goto f3
aa:
	xG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kK = xG + fM*12
	*(*int32)(unsafe.Add(a, uint32(kK)+4)) = xx
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM + 1
	p = xy
	goto f
fi:
	fO = kJ
	goto fj
fk:
	xF = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xF
	m.G0 = bN + 16
	goto aa
ff:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dB | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dB | base.I64_extend_i32_u(x+8)
	xX = m.G1
	Fn217(m, xX+1881, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	xV = m.G2
	mj = base.I64_extend_i32_u(xV+32) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = mj | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = mj | base.I64_extend_i32_u(x+8)
	xW = m.G1
	Fn217(m, xW+1881, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	xT = m.G2
	mi = base.I64_extend_i32_u(xT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = mi | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = mi | base.I64_extend_i32_u(x+8)
	xU = m.G1
	Fn217(m, xU+1824, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dC | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dC | base.I64_extend_i32_u(y+8)
	yw = m.G1
	Fn217(m, yw+1881, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	yu = m.G2
	mp = base.I64_extend_i32_u(yu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = mp | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = mp | base.I64_extend_i32_u(y+8)
	yv = m.G1
	Fn217(m, yv+1881, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	ys = m.G2
	mo = base.I64_extend_i32_u(ys+32) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = mo | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = mo | base.I64_extend_i32_u(y+8)
	yt = m.G1
	Fn217(m, yt+1824, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dD | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dD | base.I64_extend_i32_u(z+8)
	yF = m.G1
	Fn217(m, yF+1881, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	yD = m.G2
	mr = base.I64_extend_i32_u(yD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = mr | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = mr | base.I64_extend_i32_u(z+8)
	yE = m.G1
	Fn217(m, yE+1881, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	yB = m.G2
	mq = base.I64_extend_i32_u(yB+32) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = mq | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = mq | base.I64_extend_i32_u(z+8)
	yC = m.G1
	Fn217(m, yC+1824, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, f, d, g, e, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
	if f == d {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if g&255 != d {
		b = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + e
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
