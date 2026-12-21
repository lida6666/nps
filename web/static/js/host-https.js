$(function () {
    function toggleHttpsFields() {
        var scheme = $("#scheme_select").val();
        var https = scheme === "all" || scheme === "https";
        $("#auto_ssl").prop("disabled", !https);
        var automatic = https && $("#auto_ssl").val() === "1";
        $("#https_section, #cert_mode").toggle(https);
        $("#AutoHttps").toggle(scheme === "all");
        $("#auto_ssl_help, #auto_ssl_key_group").toggle(automatic);
        $("#auto_ssl_key_type").prop("disabled", !automatic);
        $("#cert_file, #key_file").toggle(https && !automatic);
        $("#pemText, #pemKey").prop("disabled", automatic);
    }
    $("#scheme_select, #auto_ssl").on("change", toggleHttpsFields);
    toggleHttpsFields();

    // Keep drag-and-drop available for manual certificates and keys.
    $(document).on("dragover", function (event) {
        event.preventDefault();
    });
    $("#pemText, #pemKey").on("drop", function (event) {
        event.preventDefault();
        var file = event.originalEvent.dataTransfer.files[0];
        if (!file || this.disabled) return;
        var field = this;
        var reader = new FileReader();
        reader.onload = function () {
            field.value = reader.result;
        };
        reader.readAsText(file);
    });
});
