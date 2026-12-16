#!/usr/local/bin/php
<?php

require_once 'config.inc';

use OPNsense\Pangolin\Settings;

$settings = new Settings();
if ((string)$settings->enabled !== '1') {
    exit(3);
}
$endpoint = rtrim((string)$settings->endpoint, '/');
$siteId = (string)$settings->siteId;
$secret = (string)$settings->siteSecret;
$network = (string)$settings->clientNetwork;
if (
    !filter_var($endpoint, FILTER_VALIDATE_URL)
    || !preg_match('~\Ahttps://(?:[A-Za-z0-9.-]+|\[[a-fA-F0-9:]+\])(?::[0-9]{1,5})?\z~', $endpoint)
    || !preg_match('~\A[A-Za-z0-9_-]{1,128}\z~', $siteId)
    || !preg_match('~\A[A-Za-z0-9_+/=-]{1,512}\z~', $secret)
    || !Settings::isClientNetwork($network)
) {
    exit(1);
}
$mtu = (int)(string)$settings->mtu;
if ($mtu < 1280 || $mtu > 1500) {
    exit(1);
}

$runtime = '/var/run/pangolin';
$config = json_encode([
    'endpoint' => $endpoint,
    'id' => $siteId,
    'secret' => $secret,
    'mtu' => $mtu,
    'interface' => 'pangolin0',
    'native' => true,
    'nativeMain' => false,
    'disableSsh' => true,
    'healthFile' => "$runtime/healthy",
], JSON_THROW_ON_ERROR);
if (!file_put_contents("$runtime/site.json", "$config\n", LOCK_EX)) {
    exit(1);
}
echo "$network\n";
