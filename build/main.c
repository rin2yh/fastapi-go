/* go-fastapi-wasm2go guest: CPython as a WASI reactor whose event loop waits in the Go host. */
#include <Python.h>
#include <stdint.h>
#include <stdlib.h>

#define IMPORT(n) __attribute__((import_module("host"), import_name(n)))
#define EXPORT(n) __attribute__((export_name(n)))
/* Waits up to timeout_ms (-1: forever). Returns the next frame's length, -1 on timeout, -2 on shutdown. */
IMPORT("poll") extern int32_t host_poll(int64_t timeout_ms);
IMPORT("read") extern void host_read(int32_t ptr);
IMPORT("send") extern void host_send(int32_t ptr, int32_t len);

static PyObject *guest_poll(PyObject *m, PyObject *arg) {
    long long t = PyLong_AsLongLong(arg);
    if (t == -1 && PyErr_Occurred()) return NULL;
    int32_t n = host_poll(t);
    if (n == -1) Py_RETURN_NONE;
    if (n < 0) { PyErr_SetNone(PyExc_EOFError); return NULL; }
    PyObject *b = PyBytes_FromStringAndSize(NULL, n);
    if (b) host_read((int32_t)(uintptr_t)PyBytes_AS_STRING(b));
    return b;
}
static PyObject *guest_send(PyObject *m, PyObject *arg) {
    Py_buffer v;
    if (PyObject_GetBuffer(arg, &v, PyBUF_SIMPLE) < 0) return NULL;
    host_send((int32_t)(uintptr_t)v.buf, (int32_t)v.len);
    PyBuffer_Release(&v);
    Py_RETURN_NONE;
}
static PyMethodDef methods[] = {
    {"poll", guest_poll, METH_O, NULL}, {"send", guest_send, METH_O, NULL}, {NULL}};
static struct PyModuleDef mod = {PyModuleDef_HEAD_INIT, "_fastapigo", NULL, 0, methods};
static PyObject *init_mod(void) { return PyModuleDef_Init(&mod); }
extern PyObject *PyInit__pydantic_core(void);

EXPORT("fg_alloc") void *fg_alloc(int32_t n) { return malloc(n > 0 ? n : 1); }

EXPORT("fg_init") int32_t fg_init(void) {
    PyImport_AppendInittab("_fastapigo", init_mod);
    PyImport_AppendInittab("pydantic_core._pydantic_core", PyInit__pydantic_core);
    PyConfig c;
    PyConfig_InitIsolatedConfig(&c);
    c.site_import = 0; c.write_bytecode = 0; c.install_signal_handlers = 0;
    c.module_search_paths_set = 1;
    PyWideStringList_Append(&c.module_search_paths, L"/lib/python.zip");
    PyWideStringList_Append(&c.module_search_paths, L"/app");
    PyConfig_SetString(&c, &c.program_name, L"python");
    PyConfig_SetString(&c, &c.prefix, L"/"); PyConfig_SetString(&c, &c.exec_prefix, L"/");
    PyConfig_SetString(&c, &c.base_prefix, L"/"); PyConfig_SetString(&c, &c.base_exec_prefix, L"/");
    PyConfig_SetString(&c, &c.stdlib_dir, L"/lib"); PyConfig_SetString(&c, &c.executable, L"");
    PyStatus s = Py_InitializeFromConfig(&c);
    PyConfig_Clear(&c);
    if (PyStatus_Exception(s)) { fprintf(stderr, "init: %s\n", s.err_msg ? s.err_msg : "?"); return -1; }
    return 0;
}
/* Runs NUL-terminated source in __main__ and frees it. */
EXPORT("fg_exec") int32_t fg_exec(char *src) {
    int r = PyRun_SimpleString(src);
    free(src); fflush(stdout); fflush(stderr);
    return r;
}
/* Run once at build time by wizer: the interpreter, with FastAPI imported, becomes the module's initial memory. */
EXPORT("fg_wizer") void fg_wizer(void) {
    if (fg_init() || PyRun_SimpleString("import fastapigo_guest, gc; gc.collect(); gc.freeze()")) abort();
    fflush(stdout); fflush(stderr);
}
