// The row contains configuration only. Fetch current certificate state on expand.
function showHostCertificate(panel, row) {
    if (!panel.length) return;
    var timer;
    var header = $('<div class="cert-line">').appendTo(panel);
    $('<strong>').attr('langtag', row.AutoSSL ? 'word-autosslbadge' : 'word-certmode').appendTo(header);
    var badge = $('<span class="label">').appendTo(header);
    var actions = $('<div class="cert-actions">').appendTo(header);
    var retry = $('<button type="button" class="btn btn-primary btn-xs">').hide().appendTo(actions);
    var refresh = $('<button type="button" class="btn btn-default btn-xs" langtag="cert-refresh">').appendTo(actions);
    var validity = $('<div class="cert-validity">').appendTo(panel);
    var facts = $('<div class="cert-line">').appendTo(panel);
    var notes = $('<div>').appendTo(panel);
    var failure = $('<p class="text-danger" role="alert">').hide().appendTo(panel);

    function attached() {
        return document.documentElement.contains(panel[0]);
    }

    function field(key, value, line) {
        var item = $('<span>').appendTo(line || facts);
        $('<b>').attr('langtag', 'cert-' + key).appendTo(item);
        return $('<span>').text(' ' + value).appendTo(item);
    }

    function date(seconds) {
        return new Date(seconds * 1000).toLocaleString();
    }

    function keyLabel(value) {
        return value.replace(/^rsa(\d+)$/, 'RSA $1').replace(/^ecdsa(\d+)$/, 'ECDSA P-$1');
    }

    function render(state) {
        var busy = state.State === 'issuing' || state.State === 'renewing';
        var colors = {
            valid: 'primary', manual: 'primary', renewing: 'info', issuing: 'info',
            paused: 'danger', invalid: 'danger', expired: 'danger', unavailable: 'danger',
            backoff: 'warning', pending: 'warning'
        };
        badge.attr('class', 'label label-' + (colors[state.State] || 'default'))
            .attr('langtag', 'cert-' + state.State);
        facts.empty();
        validity.empty();
        notes.empty();
        if (state.AutoSSLKeyType) field('keytype', keyLabel(state.AutoSSLKeyType));
        if (state.KeyChangePending && state.State === 'valid') {
            $('<p langtag="cert-keypending">').appendTo(notes);
        }
        var certs = state.Certificates || (state.ExpiresAt ? [state] : []);
        $.each(certs, function (_, cert) {
            var line = $('<div class="cert-line">').appendTo(validity);
            if (cert.KeyType || cert.Algorithm) $('<strong>').text(keyLabel(cert.KeyType || cert.Algorithm)).appendTo(line);
            var days = field('remaining', cert.DaysLeft, line);
            days.append(' ').append($('<span langtag="cert-days">'));
            if (cert.DaysLeft <= 7) days.addClass('text-danger');
            field('expiry', date(cert.ExpiresAt), line);
        });
        if (state.FailureLimit) {
            field('failures', state.Failures);
            if (state.Failures && !state.Paused) field('limit', state.FailureLimit);
            if (state.LastAttempt) field('attempt', date(state.LastAttempt));
            if (state.NextRetry) field('next', date(state.NextRetry));
        }
        if (state.Paused && !busy && state.State !== 'stopped') {
            $('<p class="text-danger" langtag="cert-pausedhint">').appendTo(notes);
            if (state.DaysLeft > 0) $('<p langtag="cert-stillvalid">').appendTo(notes);
        }
        if (state.LastError) {
            var error = $('<p class="text-danger">').appendTo(notes);
            $('<b langtag="cert-error">').appendTo(error);
            $('<span class="cert-error">').text(' ' + state.LastError).appendTo(error);
        }
        var cooldown = state.RetryAfter * 1000 - Date.now();
        var waiting = !state.CanRetry && !busy && cooldown > 0 && state.State !== 'stopped';
        if (waiting) field('available', date(state.RetryAfter));
        var action = state.State === 'pending' ? 'cert-apply' : 'cert-retry';
        if (state.KeyChangePending && state.State === 'valid') action = 'cert-reissue';
        retry.attr('langtag', action)
            .toggle(!!state.CanRetry || waiting).prop('disabled', !state.CanRetry);
        $('body').setLang('.host-cert-panel');

        // Only poll while an operation is active. A collapsed row stops polling.
        var delay = busy ? 2500 : 0;
        if (waiting) delay = cooldown + 1000;
        if (state.NextRetry) {
            var next = Math.max(15000, state.NextRetry * 1000 - Date.now() + 1000);
            delay = delay ? Math.min(delay, next) : next;
        }
        if (delay) timer = setTimeout(load, Math.min(delay, 3600000));
    }

    function request(action, done) {
        if (!attached()) return;
        clearTimeout(timer);
        actions.find('button').prop('disabled', true);
        failure.hide();
        $.ajax({
            type: 'POST',
            url: window.nps.web_base_url + '/index/' + action,
            data: {id: row.Id},
            dataType: 'json',
            timeout: 15000
        }).done(function (response) {
            if (!attached()) return;
            if (response && response.status === 1) {
                done(response);
            } else {
                showError(response && response.msg);
            }
        }).fail(function () {
            if (attached()) showError();
        });
    }

    function showError(message) {
        badge.attr('class', 'label label-danger').attr('langtag', 'cert-loaderror');
        if (message) failure.text(langreply(message)).show();
        retry.hide();
        refresh.prop('disabled', false);
        $('body').setLang('.host-cert-panel');
    }

    function load() {
        request('hostcertstatus', function (response) {
            refresh.prop('disabled', false);
            render(response.data);
        });
    }

    refresh.on('click', load);
    retry.on('click', function () {
        request('hostcertretry', load);
    });
    badge.attr('langtag', 'cert-loading');
    $('body').setLang('.host-cert-panel');
    load();
}
