%define debug_package   %{nil}
%define _build_id_links none
%define _name stubber
%define _prefix /opt
%define _version 3.4.0
%define _rel 1
%define _arch x86_64
%define _binaryname stubber

Name:       stubber
Version:    %{_version}
Release:    %{_rel}
Summary:    GO project scaffolding tool

Group:      Packaging tool
License:    GPL-3.0-or-later
URL:        https://git.famillegratton.net:3000/mainline/stubber

Source0:    %{name}-%{_version}.tar.gz
#BuildArchitectures: x86_64
BuildRequires: gcc
#Requires: sudo
#Obsoletes: vmman1 > 1.140

%description
GO project scaffolding tool

%prep
%autosetup

%build
cd src
go mod download
PATH=$PATH:/opt/go/bin go vet ./...
PATH=$PATH:/opt/go/bin go test ./...
MODPATH=$(PATH=$PATH:/opt/go/bin go list -m)
BUILDDATE=$(date -u +%Y-%m-%d)
PATH=$PATH:/opt/go/bin CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid= -X ${MODPATH}/cmd.buildVersion=%{_version} -X ${MODPATH}/cmd.buildDate=${BUILDDATE}" -o %{_builddir}/%{name}-%{version}/%{_binaryname} .

%clean
rm -rf $RPM_BUILD_ROOT

%pre

%install
rm -rf %{buildroot}
install -Dpm 0755 %{_builddir}/%{name}-%{version}/%{_binaryname} %{buildroot}%{_bindir}/%{_binaryname}

%post

%preun

%postun

%files
%defattr(0755,root,root,-)
%{_bindir}/%{_binaryname}


%changelog
* Mon Dec 28 2026 Binary package builder <builder@famillegratton.net> 3.4.0-1
- migration: helperFunctions/v5 -> v6
- Merge branch 'main' into develop
- chore: update changelog for 3.3.0-1

* Sat Dec 12 2026 Binary package builder <builder@famillegratton.net> 3.3.0-1
- Merge branch 'develop'
- Merge branch 'feature/v3' into develop
- feature: added support for an ssh-based git remote; see CHANGELOG
- chore: update changelog for 3.2.1-1

* Wed Nov 25 2026 Binary package builder <builder@famillegratton.net> 3.2.1-1
- version-bump.sh now allows goversion and defaultreleasenumber changes
- Merge branch 'actions' into develop
- chore: update changelog for 3.2.0-1

* Wed Nov 11 2026 Binary package builder <builder@famillegratton.net> 3.2.0-1
- fix: ensure that the docker socket is reachable
- Version bump
- Merge branch 'develop' into actions
- PoC : forgejo actions
- feature: Arch Linux support removed, version bump to 3.2.0
- Merge branch 'main' into develop
- chore: update changelog for 3.1.0-1

* Fri Oct 30 2026 Binary package builder <builder@famillegratton.net> 3.1.0-1
- housekeeping: version bump
- Merge branch 'feature/v3' into develop
- enhancement: helper scripts updates, builddeps update
- chore: update changelog for 3.0.0-1

* Thu Oct 22 2026 Binary package builder <builder@famillegratton.net> 3.0.0-1
- feature: git repo creation support
- prepping code for stubber3
- enhancement: file location refactoring
- chore: update changelog for 2.10.0-1

* Sun Sep 27 2026 Binary package builder <builder@famillegratton.net> 2.10.0-1
- enhancement: changed all destination nexus repos
- chore: update changelog for 2.9.1-2
- cosmetic changes on the version string
- Merge branch 'main' into develop
- chore: update changelog for 2.9.1-1
- windows: builds are disabled for now
- chore: update changelog for 2.9.0-1

* Tue Sep 15 2026 Binary package builder <builder@famillegratton.net> 2.9.1-2
- cosmetic changes on the version string
- Merge branch 'main' into develop
- chore: update changelog for 2.9.1-1
- windows: builds are disabled for now
- chore: update changelog for 2.9.0-1

* Tue Sep 15 2026 Binary package builder <builder@famillegratton.net> 2.9.1-1
- enhancement: added GOARCH to version string
- chore: doc update

* Tue Sep 15 2026 Binary package builder <builder@famillegratton.net> 2.9.0-1
- chore: version bump
- Added tests to build stages, and a new way to handle version numbering in projects
- chore: update changelog for 2.8.3-1

* Wed Sep 09 2026 Binary package builder <builder@famillegratton.net> 2.8.3-1
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- chore: minor update to dontexec, GO version bump
- chore: update changelog for 2.8.2-2
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- bug(WINBUILDER): Fixed missing backslash in targetdir
- chore: update changelog for 2.8.2-1

* Sun Aug 30 2026 Binary package builder <builder@famillegratton.net> 2.8.2-2
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- bug(WINBUILDER): Fixed missing backslash in targetdir
- chore: update changelog for 2.8.2-1

* Sun Aug 30 2026 Binary package builder <builder@famillegratton.net> 2.8.2-1
- feat(WINBUILDER): $targetdir now defaults to c:utils
- chore: update changelog for 2.8.1-1

* Wed Aug 26 2026 Binary package builder <builder@famillegratton.net> 2.8.1-1
- feat(WINBUILDER): new target directory flag to override INSTALLDIR
- prevent all builds but windows
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- renamed the wixfile
- chore: update changelog for 2.8.0-1

* Wed Aug 26 2026 Binary package builder <builder@famillegratton.net> 2.8.0-1
- version bump
- Added a new asset, __windows/
- chore: update changelog for 2.7.2-1

* Fri Aug 21 2026 Binary package builder <builder@famillegratton.net> 2.7.2-1
- bugfix(ARCHBUILDER): added safeguard when cleaning up environment
- Merge branch 'main' into develop
- ARCHBUILD: build failures because go test was still expecting the -e flag to be mandatory
- chore: update changelog for 2.7.1-1

* Sun Aug 16 2026 Binary package builder <builder@famillegratton.net> 2.7.1-1
- removed mandatory -e flag
- chore: update changelog for 2.7.0-1

