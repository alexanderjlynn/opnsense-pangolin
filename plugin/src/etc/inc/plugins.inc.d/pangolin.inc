<?php

function pangolin_devices()
{
    return [[
        'pattern' => '^pangolin0$',
        'configurable' => false,
        'spoofmac' => false,
        'volatile' => true,
        'names' => ['pangolin0' => ['descr' => gettext('Pangolin Site')]],
        'type' => 'pangolin',
        'typedescr' => gettext('Pangolin'),
    ]];
}

function pangolin_services()
{
    if ((string)(new \OPNsense\Pangolin\Settings())->enabled !== '1') {
        return [];
    }

    return [[
        'name' => 'pangolin',
        'description' => gettext('Pangolin Site'),
        'pidfile' => '/var/run/pangolin/supervisor.pid',
        'configd' => [
            'start' => ['pangolin start'],
            'stop' => ['pangolin stop'],
            'restart' => ['pangolin apply'],
        ],
    ]];
}
