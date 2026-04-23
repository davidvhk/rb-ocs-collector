Name:           rb-ocs-collector
Version:        1.0.0
Release:        1%{?dist}
Summary:        A high-performance OCS Collector for redborder NDR
License:        MIT

Source0:        main.go
Source1:        config.yaml
Source2:        rb-ocs-collector.service
Source3:        go.mod
Source4:        go.sum
Source5:        ocs-paths.go

BuildRequires:  golang
Requires:       systemd
Requires(pre):  shadow-utils

%description
RB OCS Collector is a Go-based service that handles OCS Inventory requests and forwards them to Kafka as JSON.

%pre
getent group rb-ocs-collector >/dev/null || groupadd -r rb-ocs-collector
getent passwd rb-ocs-collector >/dev/null || \
    useradd -r -g rb-ocs-collector -d /etc/rb-ocs-collector -s /sbin/nologin \
    -c "RB OCS Collector user" rb-ocs-collector
exit 0

%prep
# Create build directory structure
mkdir -p %{_builddir}/%{name}-%{version}/cmd/rb-ocs-collector
mkdir -p %{_builddir}/%{name}-%{version}/cmd/ocs-paths
cp %{SOURCE0} %{_builddir}/%{name}-%{version}/cmd/rb-ocs-collector/main.go
cp %{SOURCE5} %{_builddir}/%{name}-%{version}/cmd/ocs-paths/ocs-paths.go
cp %{SOURCE1} %{SOURCE2} %{SOURCE3} %{SOURCE4} %{_builddir}/%{name}-%{version}/

%build
cd %{_builddir}/%{name}-%{version}
go build -o rb-ocs-collector ./cmd/rb-ocs-collector
go build -o ocs-paths ./cmd/ocs-paths

%install
rm -rf %{buildroot}
mkdir -p %{buildroot}/usr/bin
mkdir -p %{buildroot}/etc/rb-ocs-collector
mkdir -p %{buildroot}/usr/lib/systemd/system

cd %{_builddir}/%{name}-%{version}
install -m 755 rb-ocs-collector %{buildroot}/usr/bin/rb-ocs-collector
install -m 755 ocs-paths %{buildroot}/usr/bin/ocs-paths
install -m 644 config.yaml %{buildroot}/etc/rb-ocs-collector/config.yaml
install -m 644 rb-ocs-collector.service %{buildroot}/usr/lib/systemd/system/rb-ocs-collector.service

%post
%systemd_post rb-ocs-collector.service

%preun
%systemd_preun rb-ocs-collector.service

%postun
%systemd_postun_with_restart rb-ocs-collector.service

%files
/usr/bin/rb-ocs-collector
/usr/bin/ocs-paths
/usr/lib/systemd/system/rb-ocs-collector.service
%attr(0750, root, rb-ocs-collector) %dir /etc/rb-ocs-collector
%config(noreplace) %attr(0640, root, rb-ocs-collector) /etc/rb-ocs-collector/config.yaml

%changelog
* Thu Apr 23 2026 David <david@example.com> - 1.0.0-1
- Initial release as rb-ocs-collector
