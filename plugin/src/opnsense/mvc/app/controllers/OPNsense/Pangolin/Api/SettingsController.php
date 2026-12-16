<?php

namespace OPNsense\Pangolin\Api;

use OPNsense\Base\ApiMutableModelControllerBase;
use OPNsense\Core\Config;
use OPNsense\Pangolin\Settings;

class SettingsController extends ApiMutableModelControllerBase
{
    protected static $internalModelName = 'settings';
    protected static $internalModelClass = Settings::class;

    protected function getModelNodes()
    {
        $settings = parent::getModelNodes();
        $settings['siteSecret'] = '';
        unset($settings['%siteSecret']);
        return $settings;
    }

    public function setAction()
    {
        if (!$this->request->isPost() || !is_array($values = $this->request->getPost('settings'))) {
            return ['result' => 'failed'];
        }

        Config::getInstance()->lock();
        $model = $this->getModel();
        if (($values['siteSecret'] ?? '') === '') {
            unset($values['siteSecret']);
        }
        $model->setNodes($values);
        $result = $this->validate();
        if (!empty($result['result'])) {
            return $result;
        }

        $errors = [];
        if ((string)$model->enabled === '1') {
            foreach (['endpoint', 'siteId', 'siteSecret', 'clientNetwork'] as $field) {
                if ((string)$model->$field === '') {
                    $errors["settings.$field"] = gettext('Required to enable Pangolin.');
                }
            }
            if ((string)$model->clientNetwork !== '' && !Settings::isClientNetwork((string)$model->clientNetwork)) {
                $errors['settings.clientNetwork'] = gettext('Enter a canonical IPv4 network and prefix, such as 100.100.0.0/16.');
            }
        }
        return $errors ? ['result' => 'failed', 'validations' => $errors] : $this->save(false, true);
    }
}
