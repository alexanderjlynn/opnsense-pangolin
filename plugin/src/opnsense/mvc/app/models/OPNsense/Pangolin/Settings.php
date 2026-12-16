<?php

namespace OPNsense\Pangolin;

use OPNsense\Base\BaseModel;

class Settings extends BaseModel
{
    public static function isClientNetwork(string $network): bool
    {
        if (!preg_match('~^([0-9.]+)/([1-9]|[12][0-9]|3[0-2])$~D', $network, $parts)) {
            return false;
        }
        $address = ip2long($parts[1]);
        $hostMask = (1 << (32 - (int)$parts[2])) - 1;
        return $address !== false && ($address & $hostMask) === 0;
    }
}
