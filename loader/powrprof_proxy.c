#include <windows.h>

static HMODULE g_real_powrprof = NULL;
static HMODULE g_aimfix = NULL;

static const char suppress_loading_env[] = "EAF_SUPPRESS_LOADING";
static const char aimfix_file_name[] = "EnshroudedAimFix.dll";

static DWORD WINAPI missing_export(void)
{
    return ERROR_CALL_NOT_IMPLEMENTED;
}

static const char *const g_powrprof_names[] = {
#define POWRPROF_EXPORT(idx, name) #name,
#include "powrprof_exports.inc"
#undef POWRPROF_EXPORT
};

void *g_powrprof_procs[ARRAYSIZE(g_powrprof_names)];

#define POWRPROF_EXPORT(idx, name) \
    __asm__(".globl " #name "\n" #name ":\n\tjmp *(g_powrprof_procs + " #idx "*8)(%rip)\n");
#include "powrprof_exports.inc"
#undef POWRPROF_EXPORT

static void resolve_powrprof_exports(void)
{
    for (int i = 0; i < (int)ARRAYSIZE(g_powrprof_procs); ++i)
    {
        g_powrprof_procs[i] = (void *)&missing_export;
    }

    char path[MAX_PATH];
    UINT len = GetSystemDirectoryA(path, MAX_PATH);
    if (len == 0 || len + sizeof("\\powrprof.dll") > MAX_PATH)
    {
        return;
    }
    lstrcatA(path, "\\powrprof.dll");

    g_real_powrprof = LoadLibraryA(path);
    if (!g_real_powrprof)
    {
        return;
    }

    for (int i = 0; i < (int)ARRAYSIZE(g_powrprof_names); ++i)
    {
        FARPROC proc = GetProcAddress(g_real_powrprof, g_powrprof_names[i]);
        if (proc)
        {
            g_powrprof_procs[i] = (void *)proc;
        }
    }
}

static BOOL dir_relative_path(HMODULE self, const char *leaf, char *out, size_t out_size)
{
    char base[MAX_PATH] = {0};
    DWORD len = GetModuleFileNameA(self, base, MAX_PATH);
    if (len == 0 || len >= MAX_PATH)
    {
        return FALSE;
    }

    int sep = -1;
    for (int i = (int)len - 1; i >= 0; --i)
    {
        if (base[i] == '\\' || base[i] == '/')
        {
            base[i] = '\0';
            sep = i;
            break;
        }
    }
    if (sep < 0)
    {
        return FALSE;
    }

    size_t leaf_len = (size_t)lstrlenA(leaf);
    if ((size_t)sep + 1 + leaf_len + 1 > out_size)
    {
        return FALSE;
    }

    lstrcpyA(out, base);
    lstrcatA(out, "\\");
    lstrcatA(out, leaf);
    return TRUE;
}

static BOOL should_load_extension(void)
{
    if (GetEnvironmentVariableA(suppress_loading_env, NULL, 0) != 0)
    {
        return FALSE;
    }

    char path[MAX_PATH] = {0};
    GetModuleFileNameA(NULL, path, MAX_PATH);
    const char *leaf = path;
    for (const char *c = path; *c; ++c)
    {
        if (*c == '\\' || *c == '/')
        {
            leaf = c + 1;
        }
    }
    return lstrcmpiA(leaf, "enshrouded.exe") == 0;
}

static DWORD WINAPI load_aimfix(LPVOID param)
{
    char path[MAX_PATH];
    if (dir_relative_path((HMODULE)param, aimfix_file_name, path, sizeof(path)))
    {
        g_aimfix = LoadLibraryA(path);
    }
    return 0;
}

static void pin_self(void)
{
    HMODULE pinned = NULL;
    GetModuleHandleExA(GET_MODULE_HANDLE_EX_FLAG_PIN | GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS,
                       (LPCSTR)(void *)&load_aimfix, &pinned);
}

BOOL APIENTRY DllMain(HMODULE self, DWORD reason, LPVOID reserved)
{
    (void)reserved;
    if (reason == DLL_PROCESS_ATTACH)
    {
        DisableThreadLibraryCalls(self);
        pin_self();
        resolve_powrprof_exports();

        if (!should_load_extension())
        {
            return TRUE;
        }

        HANDLE t = CreateThread(NULL, 0, load_aimfix, self, 0, NULL);
        if (t)
        {
            CloseHandle(t);
        }
    }
    return TRUE;
}
