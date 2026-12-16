<?php

namespace OPNsense\Pangolin\Api;

use OPNsense\Base\ApiMutableServiceControllerBase;
use OPNsense\Core\Backend;
use OPNsense\Pangolin\Settings;

class ServiceController extends ApiMutableServiceControllerBase
{
    protected static $internalServiceEnabled = 'enabled';
    protected static $internalServiceClass = Settings::class;
    protected static $internalServiceName = 'pangolin';

    public function reconfigureAction()
    {
        if (!$this->request->isPost()) {
            return ['status' => 'failed'];
        }
        $result = trim((new Backend())->configdRun('pangolin apply'));
        return $result === 'OK' ? ['status' => 'ok'] : [
            'status' => 'failed',
            'status_msg' => gettext('Pangolin could not apply its settings. Check the system log.'),
        ];
    }

    public function tunnelAction()
    {
        $response = trim((new Backend())->configdRun('pangolin tunnel'));
        return ['tunnel' => in_array($response, ['up', 'waiting', 'stopped'], true) ? $response : 'unknown'];
    }
}
