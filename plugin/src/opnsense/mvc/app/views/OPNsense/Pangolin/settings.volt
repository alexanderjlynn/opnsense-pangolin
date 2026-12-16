<script>
    $(document).ready(() => {
        const states = {
            up: {{ lang._('pangolin0 is up') | json_encode() }},
            waiting: {{ lang._('Waiting for Pangolin to configure pangolin0') | json_encode() }},
            stopped: {{ lang._('Pangolin is stopped') | json_encode() }},
            unknown: {{ lang._('Tunnel status is unavailable') | json_encode() }}
        };

        function refreshTunnel() {
            $.getJSON('/api/pangolin/service/tunnel')
                .done(data => $('#pangolinTunnel').text(states[data.tunnel] ?? states.unknown))
                .fail(() => $('#pangolinTunnel').text(states.unknown));
        }

        mapDataToFormUI({frmPangolin: '/api/pangolin/settings/get'}).done(() => {
            updateServiceControlUI('pangolin');
            refreshTunnel();
        });
        setInterval(refreshTunnel, 5000);

        $('#reconfigureAct').SimpleActionButton({
            onPreAction: () => {
                const saved = $.Deferred();
                saveFormToEndpoint('/api/pangolin/settings/set', 'frmPangolin',
                    () => {
                        $('[id="settings.siteSecret"]').val('');
                        saved.resolve();
                    }, true, () => saved.reject());
                return saved;
            },
            onAction: () => {
                updateServiceControlUI('pangolin');
                refreshTunnel();
            }
        });
    });
</script>
<div class="content-box">
    <div class="alert alert-info" id="pangolinTunnel" role="status"></div>
    {{ partial('layout_partials/base_form', ['fields': settingsForm, 'id': 'frmPangolin']) }}
</div>
{{ partial('layout_partials/base_apply_button', {'data_endpoint': '/api/pangolin/service/reconfigure', 'data_service_widget': 'pangolin'}) }}
