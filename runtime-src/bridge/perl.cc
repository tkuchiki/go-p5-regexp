/* perl.cc — Perl embedding bridge (implements pl.h) for wasm32-wasi + Go.
 *
 * This is the wasmify CustomBridgeSource: it wraps libperl.a behind the
 * regex-only pl.h surface that the generator exports to Go.
 *
 * Layering note on headers: our public API lives in "pl.h" (NOT perl.h) so it
 * does not collide with Perl's own <perl.h>, which we pull in below. The bridge
 * source itself is still perl.cc.
 *
 * Threading: one wasm instance == one PerlInterpreter. Perl is built
 * -Dusemultiplicity (implicit pTHX) but WITHOUT ithreads, so a single global
 * interpreter with PERL_SET_CONTEXT before each entry point is sufficient; a
 * second interpreter means a second wasm2go module instance with its own
 * linear memory and its own copy of these globals.
 */
#include "pl.h"

extern "C" {
#include "perl5/EXTERN.h"
#include "perl5/perl.h"
#include "perl5/XSUB.h"
}

#include <cstdint>
#include <string>

/* ---- static extension bootstraps ----------------------------------------
 * The regex-only build has no optional static XS extensions. DynaLoader's
 * no-op static bootstrap is still registered because perl_parse expects the
 * embedding xs_init callback to provide it. */
extern "C" {
void boot_DynaLoader(pTHX_ CV *cv);
}

static void xs_init(pTHX) {
    static const char file[] = __FILE__;
    dXSUB_SYS;
    PERL_UNUSED_CONTEXT;

    /* DynaLoader is the special embedding bootstrap. Dynamic loading remains
     * disabled in the WASI configuration. */
    newXS("DynaLoader::boot_DynaLoader", boot_DynaLoader, file);
}

/* ---- interpreter state --------------------------------------------------- */
static PerlInterpreter *g_my_perl = nullptr;

/* ---- helpers ------------------------------------------------------------- */
static std::string sv_to_std(pTHX_ SV *sv) {
    if (!sv || !SvOK(sv)) return std::string();
    STRLEN len = 0;
    const char *p = SvPV(sv, len);
    return std::string(p, static_cast<size_t>(len));
}

/* ---- public API (pl.h) --------------------------------------------------- */
uint64_t perl_new() {
    if (g_my_perl) return 0; /* one interpreter per instance */

    /* Pin the C locale before the interpreter initialises its own. wasi-libc's
     * setlocale(LC_ALL, "") returns a positional composite (e.g.
     * "C.UTF-8;C;C;C;C;C") that Perl's LC_ALL parser rejects — it treats the
     * ';'-joined values as name=value pairs and panics ("needs an '=' to split
     * name=value") during construct. Forcing LC_ALL=C makes every category
     * uniform so the query returns a single "C". overwrite=0 respects a locale
     * the host deliberately put in the guest environment. */
    setenv("LC_ALL", "C", 0);

    static bool sys_inited = false;
    if (!sys_inited) {
        int sargc = 0;
        char **sargv = nullptr;
        char **senv = nullptr;
        PERL_SYS_INIT3(&sargc, &sargv, &senv);
        sys_inited = true;
    }

    g_my_perl = perl_alloc();
    if (!g_my_perl) return 0;
    PERL_SET_CONTEXT(g_my_perl);
    perl_construct(g_my_perl);
    PL_exit_flags |= PERL_EXIT_DESTRUCT_END;

    /* Parse an empty program so the interpreter is ready to compile regexes. */
    const char *argv[4];
    int argc = 0;
    argv[argc++] = "perl";
    argv[argc++] = "-e";
    argv[argc++] = "0";
    argv[argc] = nullptr;

    if (perl_parse(g_my_perl, xs_init, argc, const_cast<char **>(argv), nullptr)) {
        perl_destruct(g_my_perl);
        perl_free(g_my_perl);
        g_my_perl = nullptr;
        return 0;
    }
    perl_run(g_my_perl); /* runs the empty program; leaves the interp live */

    return 1; /* opaque handle */
}

uint64_t perl_regex_compile(uint64_t h, const char *pattern,
                            uint64_t pattern_len, std::string *error) {
    if (error) error->clear();
    if (!g_my_perl || h == 0) {
        if (error) *error = "no interpreter";
        return 0;
    }
    PERL_SET_CONTEXT(g_my_perl);
    dTHX;

    SV *pattern_sv = newSVpvn(pattern ? pattern : "",
                              static_cast<STRLEN>(pattern_len));
    REGEXP *rx = nullptr;
    int jump_status = 0;
    dJMPENV;
    JMPENV_PUSH(jump_status);
    if (jump_status == 0) {
        rx = CALLREGCOMP(pattern_sv, 0);
    }
    JMPENV_POP;
    SvREFCNT_dec(pattern_sv);

    if (jump_status != 0 || !rx) {
        if (error) {
            *error = SvTRUE(ERRSV) ? sv_to_std(aTHX_ ERRSV)
                                   : std::string("regex compilation failed");
        }
        return 0;
    }
    return static_cast<uint64_t>(reinterpret_cast<uintptr_t>(rx));
}

int32_t perl_regex_exec(uint64_t h, uint64_t regex_h,
                        const char *subject, uint64_t subject_len,
                        uint64_t start_offset, std::string *offsets,
                        std::string *error) {
    if (offsets) offsets->clear();
    if (error) error->clear();
    if (!g_my_perl || h == 0 || regex_h == 0) {
        if (error) *error = "invalid interpreter or regex handle";
        return -1;
    }
    if (start_offset > subject_len) {
        if (error) *error = "regex start offset is past the subject end";
        return -1;
    }
    PERL_SET_CONTEXT(g_my_perl);
    dTHX;

    REGEXP *rx = reinterpret_cast<REGEXP *>(static_cast<uintptr_t>(regex_h));
    SV *subject_sv = newSVpvn(subject ? subject : "",
                              static_cast<STRLEN>(subject_len));
    STRLEN len = 0;
    char *begin = SvPV(subject_sv, len);
    int32_t matched = -1;
    int jump_status = 0;
    dJMPENV;
    JMPENV_PUSH(jump_status);
    if (jump_status == 0) {
        matched = CALLREGEXEC(rx, begin + start_offset, begin + len, begin, 0,
                              subject_sv, nullptr, 0) ? 1 : 0;
        if (matched && offsets) {
            const U32 nparens = RX_NPARENS(rx);
            for (U32 i = 0; i <= nparens; ++i) {
                if (i != 0) offsets->push_back(',');
                offsets->append(std::to_string(
                    static_cast<long long>(RX_OFFS_START(rx, i))));
                offsets->push_back(',');
                offsets->append(std::to_string(
                    static_cast<long long>(RX_OFFS_END(rx, i))));
            }
        }
    }
    JMPENV_POP;
    SvREFCNT_dec(subject_sv);

    if (jump_status != 0) {
        if (error) {
            *error = SvTRUE(ERRSV) ? sv_to_std(aTHX_ ERRSV)
                                   : std::string("regex match failed");
        }
        return -1;
    }
    return matched;
}

void perl_regex_free(uint64_t h, uint64_t regex_h) {
    if (!g_my_perl || h == 0 || regex_h == 0) return;
    PERL_SET_CONTEXT(g_my_perl);
    dTHX;
    REGEXP *rx = reinterpret_cast<REGEXP *>(static_cast<uintptr_t>(regex_h));
    CALLREGFREE(rx);
}
